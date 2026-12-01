package mailer

import "testing"

func TestNewEncodesSenderName(t *testing.T) {
	s, err := New(nil, "noreply@vsluh.club")
	if err != nil || s.from != "=?utf-8?b?0JLQodCb0KPQpQ==?= <noreply@vsluh.club>" || !s.Ready() {
		t.Fatalf("New = %q, %v", s.from, err)
	}
}

func TestNewBadAddressDisablesMail(t *testing.T) {
	s, err := New(nil, "ВСЛУХ")
	if err == nil || s.Ready() {
		t.Fatal("bad address must disable mail, not crash")
	}
	if empty, _ := New(nil, ""); empty.Ready() {
		t.Fatal("empty address must disable mail")
	}
}
