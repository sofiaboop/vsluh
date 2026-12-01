// Package mail собирает письма сервиса. Отправка живёт в лямбде, здесь только тексты.
package mail

import (
	"html"
	"net/url"
	"strings"
)

// Message — готовое письмо: тема, текстовая и HTML-версии.
type Message struct {
	Subject string
	Text    string
	HTML    string
}

type verifyCopy struct {
	Subject string
	Hello   string // %s — имя
	Body    string
	Button  string
	Expires string
	Ignore  string
}

// verifyTexts — письмо подтверждения на языках сайта. Ключ совпадает с локалью.
var verifyTexts = map[string]verifyCopy{
	"ru": {
		Subject: "Подтверди почту во ВСЛУХ",
		Hello:   "Привет, %s!",
		Body:    "Остался один шаг: подтверди, что это твоя почта, чтобы аккаунт ВСЛУХ не сгорел.",
		Button:  "Подтвердить почту",
		Expires: "Ссылка действует 7 дней.",
		Ignore:  "Если ты не регистрировался во ВСЛУХ, просто удали это письмо.",
	},
	"en": {
		Subject: "Confirm your email for VSLUH",
		Hello:   "Hi, %s!",
		Body:    "One last step: confirm this is your email so your VSLUH account doesn't expire.",
		Button:  "Confirm email",
		Expires: "The link is valid for 7 days.",
		Ignore:  "If you didn't sign up for VSLUH, just delete this email.",
	},
	"es": {
		Subject: "Confirma tu correo en VSLUH",
		Hello:   "¡Hola, %s!",
		Body:    "Un último paso: confirma que este es tu correo para que tu cuenta de VSLUH no caduque.",
		Button:  "Confirmar correo",
		Expires: "El enlace es válido durante 7 días.",
		Ignore:  "Si no te registraste en VSLUH, simplemente borra este correo.",
	},
	"pt": {
		Subject: "Confirme seu e-mail no VSLUH",
		Hello:   "Olá, %s!",
		Body:    "Falta só um passo: confirme que este é o seu e-mail para que sua conta VSLUH não expire.",
		Button:  "Confirmar e-mail",
		Expires: "O link é válido por 7 dias.",
		Ignore:  "Se você não se cadastrou no VSLUH, basta apagar este e-mail.",
	},
	"fr": {
		Subject: "Confirme ton e-mail sur VSLUH",
		Hello:   "Salut, %s !",
		Body:    "Plus qu'une étape : confirme que c'est bien ton e-mail pour que ton compte VSLUH n'expire pas.",
		Button:  "Confirmer l'e-mail",
		Expires: "Le lien est valable 7 jours.",
		Ignore:  "Si tu ne t'es pas inscrit sur VSLUH, supprime simplement cet e-mail.",
	},
	"de": {
		Subject: "Bestätige deine E-Mail bei VSLUH",
		Hello:   "Hallo, %s!",
		Body:    "Nur noch ein Schritt: Bestätige, dass das deine E-Mail ist, damit dein VSLUH-Konto nicht verfällt.",
		Button:  "E-Mail bestätigen",
		Expires: "Der Link ist 7 Tage gültig.",
		Ignore:  "Wenn du dich nicht bei VSLUH registriert hast, lösche diese E-Mail einfach.",
	},
	"it": {
		Subject: "Conferma la tua email su VSLUH",
		Hello:   "Ciao, %s!",
		Body:    "Manca un ultimo passo: conferma che questa è la tua email, così il tuo account VSLUH non scade.",
		Button:  "Conferma email",
		Expires: "Il link è valido per 7 giorni.",
		Ignore:  "Se non ti sei registrato su VSLUH, elimina pure questa email.",
	},
	"pl": {
		Subject: "Potwierdź e-mail w VSLUH",
		Hello:   "Cześć, %s!",
		Body:    "Został jeden krok: potwierdź, że to Twój e-mail, aby konto VSLUH nie wygasło.",
		Button:  "Potwierdź e-mail",
		Expires: "Link jest ważny przez 7 dni.",
		Ignore:  "Jeśli nie zakładałeś konta w VSLUH, po prostu usuń tę wiadomość.",
	},
	"tr": {
		Subject: "VSLUH için e-postanı onayla",
		Hello:   "Merhaba, %s!",
		Body:    "Son bir adım kaldı: VSLUH hesabının süresi dolmasın diye bu e-postanın sana ait olduğunu onayla.",
		Button:  "E-postayı onayla",
		Expires: "Bağlantı 7 gün geçerlidir.",
		Ignore:  "VSLUH'a kaydolmadıysan bu e-postayı silmen yeterli.",
	},
	"ar": {
		Subject: "أكّد بريدك الإلكتروني في VSLUH",
		Hello:   "مرحبًا، %s!",
		Body:    "بقيت خطوة واحدة: أكّد أن هذا بريدك الإلكتروني حتى لا تنتهي صلاحية حسابك في VSLUH.",
		Button:  "تأكيد البريد الإلكتروني",
		Expires: "الرابط صالح لمدة 7 أيام.",
		Ignore:  "إذا لم تسجّل في VSLUH، فاحذف هذه الرسالة فحسب.",
	},
}

// DefaultLang — язык письма, если пользователь пришёл без языка.
const DefaultLang = "ru"

// ConfirmLink строит ссылку на страницу подтверждения с учётом префикса локали:
// русский — без префикса, остальные — /<код>/confirm.
func ConfirmLink(siteURL, lang, token string) string {
	path := "/confirm"
	if _, ok := verifyTexts[lang]; ok && lang != DefaultLang {
		path = "/" + lang + path
	}
	return strings.TrimRight(siteURL, "/") + path + "?token=" + url.QueryEscape(token)
}

// VerifyEmail собирает письмо подтверждения. Незнакомый язык — русский.
func VerifyEmail(lang, name, link string) Message {
	c, ok := verifyTexts[lang]
	if !ok {
		lang, c = DefaultLang, verifyTexts[DefaultLang]
	}
	hello := strings.Replace(c.Hello, "%s", name, 1)
	if strings.TrimSpace(name) == "" {
		hello = strings.Replace(strings.Replace(c.Hello, ", %s", "", 1), "، %s", "", 1)
	}

	text := strings.Join([]string{hello, "", c.Body, "", c.Button + ": " + link, "", c.Expires, c.Ignore, "", "— ВСЛУХ"}, "\n")

	dir := "ltr"
	align := "left"
	if lang == "ar" {
		dir, align = "rtl", "right"
	}
	e := html.EscapeString
	body := `<!doctype html><html lang="` + lang + `" dir="` + dir + `"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>` + e(c.Subject) + `</title></head>` +
		`<body style="margin:0;padding:0;background:#f3f6fa;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Arial,sans-serif;color:#0a1020">` +
		`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background:#f3f6fa;padding:32px 16px"><tr><td align="center">` +
		`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:480px;background:#ffffff;border-radius:24px;padding:32px;text-align:` + align + `">` +
		`<tr><td style="font-size:20px;font-weight:800;letter-spacing:.04em;padding-bottom:24px">ВСЛУХ</td></tr>` +
		`<tr><td style="font-size:18px;font-weight:700;padding-bottom:12px">` + e(hello) + `</td></tr>` +
		`<tr><td style="font-size:15px;line-height:22px;padding-bottom:24px">` + e(c.Body) + `</td></tr>` +
		`<tr><td style="padding-bottom:24px"><a href="` + e(link) + `" style="display:inline-block;background:#5ea9ff;color:#ffffff;text-decoration:none;font-weight:700;font-size:15px;padding:14px 24px;border-radius:14px">` + e(c.Button) + `</a></td></tr>` +
		`<tr><td style="font-size:13px;line-height:19px;color:#526b86">` + e(c.Expires) + `<br>` + e(c.Ignore) + `</td></tr>` +
		`</table></td></tr></table></body></html>`

	return Message{Subject: c.Subject, Text: text, HTML: body}
}
