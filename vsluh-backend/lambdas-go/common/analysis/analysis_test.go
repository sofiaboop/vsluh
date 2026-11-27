package analysis

import "testing"

func TestBuildCountsWordsAndPace(t *testing.T) {
	words := []Word{
		{Text: "я", Begin: 0, End: 0.4},
		{Text: "думаю", Begin: 0.5, End: 1.0},
		{Text: "что", Begin: 2.8, End: 3.0},
	}

	m := Build("Я думаю, что...", words, 60)

	if m.WordCount != 3 {
		t.Fatalf("word count = %d, ожидалось 3", m.WordCount)
	}
	if m.SpeechSec != 3 {
		t.Fatalf("speech sec = %v, ожидалось 3", m.SpeechSec)
	}
	if m.WordsPerMin != 60 {
		t.Fatalf("wpm = %d, ожидалось 60", m.WordsPerMin)
	}
	// Заминка в середине и 57 секунд тишины в хвосте записи.
	if m.LongPauses != 2 {
		t.Fatalf("long pauses = %d, ожидалось 2", m.LongPauses)
	}
	if m.LongestPause != 57 {
		t.Fatalf("longest pause = %v, ожидалось 57", m.LongestPause)
	}
	if m.SilenceSec != 57 {
		t.Fatalf("silence sec = %v, ожидалось 57", m.SilenceSec)
	}
}

func TestBuildCountsSilenceBeforeFirstWord(t *testing.T) {
	words := []Word{
		{Text: "привет", Begin: 8, End: 9},
		{Text: "всем", Begin: 9.2, End: 10},
	}

	m := Build("Привет всем", words, 10)

	// Восемь секунд собирался с мыслями — это пауза, а не идеальная речь.
	if m.LongPauses != 1 {
		t.Fatalf("long pauses = %d, ожидалась 1", m.LongPauses)
	}
	if m.LongestPause != 8 {
		t.Fatalf("longest pause = %v, ожидалось 8", m.LongestPause)
	}
	if m.SilenceSec != 8 {
		t.Fatalf("silence sec = %v, ожидалось 8", m.SilenceSec)
	}
}

func TestBuildFallsBackToPlannedDuration(t *testing.T) {
	m := Build("одно слово", nil, 60)

	if m.SpeechSec != 60 {
		t.Fatalf("speech sec = %v, ожидалось 60", m.SpeechSec)
	}
	if m.WordsPerMin != 2 {
		t.Fatalf("wpm = %d, ожидалось 2", m.WordsPerMin)
	}
}

func TestCountFillersPrefersLongestMatch(t *testing.T) {
	m := Build("Ну как бы я вот не знаю, как бы объяснить", nil, 60)

	counts := map[string]int{}
	for _, f := range m.FillerWords {
		counts[f.Word] = f.Count
	}

	if counts["как бы"] != 2 {
		t.Fatalf("«как бы» = %d, ожидалось 2", counts["как бы"])
	}
	if counts["ну"] != 1 || counts["вот"] != 1 {
		t.Fatalf("неожиданный разбор паразитов: %#v", counts)
	}
	if m.FillerCount != 4 {
		t.Fatalf("всего паразитов = %d, ожидалось 4", m.FillerCount)
	}
}

func TestFillersDoNotMatchInsideWords(t *testing.T) {
	m := Build("Нужно вотум доверия", nil, 60)

	if m.FillerCount != 0 {
		t.Fatalf("паразиты внутри слов: %#v", m.FillerWords)
	}
}

func TestHesitationSpellingsCountAsOneFiller(t *testing.T) {
	m := Build("Ээээ, я, э-э-э, думаю. Мм, эмм, а потом ааа", nil, 60)

	counts := map[string]int{}
	for _, f := range m.FillerWords {
		counts[f.Word] = f.Count
	}
	if counts["эээ"] != 2 || counts["ммм"] != 1 || counts["эм"] != 1 || counts["ааа"] != 1 {
		t.Fatalf("запинки не сведены: %#v", counts)
	}
	if m.FillerCount != 5 {
		t.Fatalf("всего паразитов = %d, ожидалось 5 (союз «а» не паразит)", m.FillerCount)
	}
}

func TestRepeatsIgnoreStopWords(t *testing.T) {
	m := Build("и и я я думаю думаю", nil, 60)

	if m.RepeatCount != 1 {
		t.Fatalf("повторы = %d, ожидался 1", m.RepeatCount)
	}
}

func TestTipsCoverPaceAndFillers(t *testing.T) {
	clean := Build("Сегодня я расскажу о том, как работает привычка говорить вслух каждый день подряд", nil, 40)
	tips := Tips(clean)

	if len(tips) == 0 || tips[0] != "fillers_none" {
		t.Fatalf("без паразитов ожидался fillers_none, получили %v", tips)
	}

	noisy := Build("ну ну вот вот типа короче блин значит", nil, 60)
	if got := Tips(noisy); got[0] != "fillers_many" {
		t.Fatalf("при восьми паразитах ожидался fillers_many, получили %v", got)
	}
}

func TestTipsPutShortAnswerAbovePace(t *testing.T) {
	words := []Word{
		{Text: "и", Begin: 2.8, End: 3.4},
		{Text: "короче", Begin: 5.2, End: 7.4},
		{Text: "жопа", Begin: 10.5, End: 13.3},
	}

	m := Build("и короче жопа жопа жопа жопа жопа жопа", words, 35)
	tips := Tips(m)

	// Восемь слов на 35 секунд записи: говорить про темп бессмысленно,
	// главное — что ответа почти не было.
	for _, tip := range tips {
		if tip == "pace_slow" || tip == "pace_fast" || tip == "pace_good" {
			t.Fatalf("на коротком ответе совет о темпе лишний: %v", tips)
		}
	}
	if tips[len(tips)-1] != "short_answer" {
		t.Fatalf("ожидался short_answer, получили %v", tips)
	}
	if m.SilenceSec < 20 {
		t.Fatalf("silence sec = %v, ожидалось больше 20", m.SilenceSec)
	}
}

func TestTipsReportMostlySilentAnswer(t *testing.T) {
	words := make([]Word, 0, 20)
	text := ""
	for i := 0; i < 20; i++ {
		begin := float64(i) * 0.5
		words = append(words, Word{Text: "слово", Begin: begin, End: begin + 0.4})
		text += "слово раз два три "
	}

	m := Build(text, words, 60)
	tips := Tips(m)

	if tips[len(tips)-1] != "silence_many" {
		t.Fatalf("при половине записи в тишине ожидался silence_many, получили %v", tips)
	}
}
