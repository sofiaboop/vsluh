// Package ai — клиент Alibaba Model Studio: распознавание речи и текстовый совет.
package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"
)

// ErrNotConfigured — ключ или эндпоинт не заданы, вызывать модель нечем.
var ErrNotConfigured = errors.New("model studio is not configured")

// ErrNoSpeech — модель не нашла в дорожке слов.
var ErrNoSpeech = errors.New("no speech recognized")

// StatusError — Model Studio ответила не 200.
type StatusError struct {
	Code int
	Body string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("model studio %d: %s", e.Code, truncate(e.Body, 300))
}

// IsTransient сообщает, есть ли смысл повторить вызов: перегрузка, 5xx
// или обрыв соединения. Истёкший контекст повтором не лечится.
func IsTransient(err error) bool {
	if err == nil || errors.Is(err, ErrNotConfigured) ||
		errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return false
	}
	var status *StatusError
	if errors.As(err, &status) {
		return status.Code == http.StatusTooManyRequests || status.Code >= 500
	}
	return true
}

// Word — слово расшифровки с таймингами в секундах.
type Word struct {
	Text  string
	Begin float64
	End   float64
}

// Transcript — результат распознавания.
type Transcript struct {
	Text  string
	Words []Word
}

// Client обращается к нативному мультимодальному эндпоинту Model Studio.
// OpenAI-совместимый режим для ASR не используется: там нет таймингов слов.
type Client struct {
	apiKey   string
	baseURL  string
	asrModel string
	llmModel string
	http     *http.Client
}

// Config — настройки клиента, приходят из переменных окружения лямбды.
type Config struct {
	APIKey   string
	BaseURL  string
	ASRModel string
	LLMModel string
}

func New(cfg Config) *Client {
	return &Client{
		apiKey:   cfg.APIKey,
		baseURL:  strings.TrimSuffix(cfg.BaseURL, "/"),
		asrModel: cfg.ASRModel,
		llmModel: cfg.LLMModel,
		// Границу задаёт контекст запроса, здесь — только страховка от зависшего сокета.
		http: &http.Client{Timeout: 28 * time.Second},
	}
}

// ASRReady сообщает, можно ли распознавать речь.
func (c *Client) ASRReady() bool {
	return c != nil && c.apiKey != "" && c.baseURL != "" && c.asrModel != ""
}

// LLMReady сообщает, задана ли текстовая модель. Доступ к ней может отсутствовать
// и при заданном имени — тогда Advise вернёт ошибку, а разбор обойдётся метриками.
func (c *Client) LLMReady() bool {
	return c != nil && c.apiKey != "" && c.baseURL != "" && c.llmModel != ""
}

// asrOutput повторяет форму ответа ASR. Эндпоинт отдаёт результат вложенным
// (output.output) и кладёт разбор в один объект sentence, а не в массив —
// проверено на живом ответе, доки описывают иначе.
type asrOutput struct {
	Text     string `json:"text"`
	Sentence struct {
		Text  string `json:"text"`
		Words []struct {
			Text        string  `json:"text"`
			Punctuation string  `json:"punctuation"`
			Begin       float64 `json:"begin_time"`
			End         float64 `json:"end_time"`
		} `json:"words"`
	} `json:"sentence"`
}

type asrResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Output  struct {
		asrOutput
		Output asrOutput `json:"output"`
	} `json:"output"`
}

// result выбирает заполненный уровень ответа.
func (r asrResponse) result() asrOutput {
	if r.Output.Output.Text != "" || len(r.Output.Output.Sentence.Words) > 0 {
		return r.Output.Output
	}
	return r.Output.asrOutput
}

// Transcribe распознаёт дорожку. format — контейнер записи («webm», «wav», «mp3»):
// параметр обязателен, из data-URI модель его не читает.
func (c *Client) Transcribe(ctx context.Context, audio []byte, format, language string) (Transcript, error) {
	if !c.ASRReady() {
		return Transcript{}, ErrNotConfigured
	}

	payload := map[string]any{
		"model": c.asrModel,
		"input": map[string]any{
			"messages": []map[string]any{{
				"role": "user",
				"content": []map[string]any{{
					"audio": "data:audio/" + format + ";base64," + base64.StdEncoding.EncodeToString(audio),
				}},
			}},
		},
		"parameters": map[string]any{
			"format": format,
			"asr_options": map[string]any{
				"language":   language,
				"enable_lid": true,
				"enable_itn": true,
			},
		},
	}

	var out asrResponse
	if err := c.post(ctx, "/api/v1/services/aigc/multimodal-generation/generation", payload, &out); err != nil {
		if isNoSpeech(err) {
			return Transcript{}, ErrNoSpeech
		}
		return Transcript{}, err
	}

	res := out.result()
	tr := Transcript{Text: strings.TrimSpace(res.Text)}
	if tr.Text == "" {
		tr.Text = strings.TrimSpace(res.Sentence.Text)
	}
	// Модель отдаёт не слова, а куски: « путешеств» + «ия». Новое слово
	// начинается с пробела, продолжение идёт без него — по этому признаку и склеиваем.
	// После знака препинания и пустого куска на стыке предложений слово приходит
	// без пробела, но это тоже граница. Тайминги приходят в миллисекундах.
	boundary := true
	for _, w := range res.Sentence.Words {
		text := strings.TrimSpace(w.Text)
		if text == "" {
			boundary = true
			continue
		}
		if !boundary && strings.TrimLeft(w.Text, " \t\n") == w.Text {
			last := &tr.Words[len(tr.Words)-1]
			last.Text += text
			last.End = w.End / 1000
		} else {
			tr.Words = append(tr.Words, Word{Text: text, Begin: w.Begin / 1000, End: w.End / 1000})
		}
		boundary = strings.TrimSpace(w.Punctuation) != ""
	}
	if tr.Text == "" {
		return Transcript{}, ErrNoSpeech
	}
	tr.Text = sentenceCase(tr.Text)
	return tr, nil
}

// isNoSpeech отличает тишину и шум от поломки. Тишина — обычный исход, но модель
// отвечает на неё по-разному: кодом ASR_RESPONSE_HAVE_NO_WORDS, пустым «{}»
// или 400 с пустой расшифровкой — проверено на живых ответах.
func isNoSpeech(err error) bool {
	var status *StatusError
	if !errors.As(err, &status) || status.Code != http.StatusBadRequest {
		return false
	}
	if strings.Contains(status.Body, "ASR_RESPONSE_HAVE_NO_WORDS") {
		return true
	}
	body := strings.TrimSpace(status.Body)
	if body == "" || body == "{}" {
		return true
	}
	// Пустая расшифровка: модель дорожку прочитала, но слов не нашла.
	// Ошибки формата и параметров приходят без sentence и сюда не попадают.
	if !strings.Contains(body, `"sentence"`) {
		return false
	}
	var out asrResponse
	var bare asrOutput
	if json.Unmarshal([]byte(body), &out) != nil || json.Unmarshal([]byte(body), &bare) != nil {
		return false
	}
	res := out.result()
	return res.Text == "" && res.Sentence.Text == "" && len(res.Sentence.Words) == 0 &&
		bare.Text == "" && bare.Sentence.Text == "" && len(bare.Sentence.Words) == 0
}

// sentenceCase поднимает начала предложений, если модель отдала текст целиком
// строчными — так она делает на части записей из браузера. Текст, где заглавные
// уже есть, не трогаем: там регистр расставила модель, и он точнее нашего.
func sentenceCase(text string) string {
	for _, r := range text {
		if unicode.IsUpper(r) {
			return text
		}
	}
	runes := []rune(text)
	start := true
	for i, r := range runes {
		switch {
		case r == '.' || r == '!' || r == '?' || r == '…':
			start = true
		case start && unicode.IsLetter(r):
			runes[i] = unicode.ToUpper(r)
			start = false
		case start && !unicode.IsSpace(r) && r != '«' && r != '"' && r != '(' && r != '—' && r != '-':
			start = false
		}
	}
	return string(runes)
}

// Advise просит текстовую модель разобрать ответ. Вызов не обязателен:
// если модель недоступна, разбор остаётся на метриках и подсказках по правилам.
func (c *Client) Advise(ctx context.Context, prompt string) (string, error) {
	if !c.LLMReady() {
		return "", ErrNotConfigured
	}

	payload := map[string]any{
		"model": c.llmModel,
		"messages": []map[string]any{
			{"role": "system", "content": adviceSystemPrompt},
			{"role": "user", "content": prompt},
		},
		"max_tokens":  400,
		"temperature": 0.6,
		// Гибридные Qwen по умолчанию «думают» вслух: это десятки секунд
		// и сотни токенов, которые не влезают в 29 секунд API Gateway.
		"enable_thinking": false,
	}

	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := c.post(ctx, "/compatible-mode/v1/chat/completions", payload, &out); err != nil {
		return "", err
	}
	if len(out.Choices) == 0 {
		return "", errors.New("model returned no choices")
	}
	return strings.TrimSpace(out.Choices[0].Message.Content), nil
}

const adviceSystemPrompt = `Ты — тренер по спонтанной речи. Тебе дают расшифровку устного ответа и измерения.
Ответь на языке, указанном в запросе, 3–5 предложений, обращайся на «ты», без списков и заголовков.
Сначала отметь сильную сторону ответа, затем назови одну главную проблему и дай конкретный приём,
как её убрать в следующий раз. Не выдумывай того, чего нет в расшифровке.
Пиши только на языке ответа: без вставок на других языках и без терминов вроде «filler».`

func (c *Client) post(ctx context.Context, path string, payload any, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("call model studio: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return &StatusError{Code: resp.StatusCode, Body: string(raw)}
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
