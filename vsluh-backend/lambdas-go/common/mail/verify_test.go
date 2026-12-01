package mail

import (
	"strings"
	"testing"

	"common/domain"
)

func TestVerifyTextsCoverSiteLocales(t *testing.T) {
	for lang := range domain.MailLangs {
		if _, ok := verifyTexts[lang]; !ok {
			t.Errorf("no verify email for %q", lang)
		}
	}
}

func TestConfirmLinkUsesLocalePrefix(t *testing.T) {
	cases := map[string]string{
		"ru": "https://vsluh.club/confirm?token=a%2Bb",
		"en": "https://vsluh.club/en/confirm?token=a%2Bb",
		"xx": "https://vsluh.club/confirm?token=a%2Bb",
	}
	for lang, want := range cases {
		if got := ConfirmLink("https://vsluh.club/", lang, "a+b"); got != want {
			t.Errorf("ConfirmLink(%q) = %q, want %q", lang, got, want)
		}
	}
}

func TestVerifyEmailEscapesNameAndFallsBack(t *testing.T) {
	msg := VerifyEmail("xx", "<b>Рома</b>", "https://vsluh.club/confirm?token=t&x=1")
	if msg.Subject != verifyTexts["ru"].Subject {
		t.Fatalf("unknown lang should fall back to ru, got %q", msg.Subject)
	}
	if strings.Contains(msg.HTML, "<b>Рома</b>") || !strings.Contains(msg.HTML, "&lt;b&gt;Рома") {
		t.Fatal("name is not escaped in HTML")
	}
	if !strings.Contains(msg.HTML, `href="https://vsluh.club/confirm?token=t&amp;x=1"`) {
		t.Fatal("link is not in HTML")
	}
	if !strings.Contains(msg.Text, "https://vsluh.club/confirm?token=t&x=1") {
		t.Fatal("link is not in text")
	}
	if got := VerifyEmail("ar", "", "l"); !strings.Contains(got.HTML, `dir="rtl"`) || strings.Contains(got.Text, "%s") {
		t.Fatalf("arabic without name: %q", got.Text)
	}
}
