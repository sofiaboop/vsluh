package domain

import (
	"strings"
	"testing"
)

func TestSupportValidate(t *testing.T) {
	ok := SupportMessage{Message: "Привет", Telegram: "@vsluh_club"}
	if err := ok.Normalize().Validate(); err != nil {
		t.Fatalf("корректное обращение: %v", err)
	}

	cases := map[string]struct {
		msg  SupportMessage
		want error
	}{
		"empty":    {SupportMessage{Message: "   ", Email: "a@b.co"}, ErrSupportMessageRequired},
		"long":     {SupportMessage{Message: strings.Repeat("я", MaxSupportMessage+1), Email: "a@b.co"}, ErrSupportMessageTooLong},
		"contact":  {SupportMessage{Message: "текст"}, ErrSupportContactRequired},
		"email":    {SupportMessage{Message: "текст", Email: "not-an-email"}, ErrSupportInvalidEmail},
		"telegram": {SupportMessage{Message: "текст", Telegram: "@a b"}, ErrSupportInvalidTelegram},
		"name":     {SupportMessage{Message: "текст", Email: "a@b.co", Name: strings.Repeat("я", MaxSupportName+1)}, ErrSupportNameTooLong},
	}
	for name, c := range cases {
		if err := c.msg.Normalize().Validate(); err != c.want {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
}
