package domain

import (
	"strings"
	"testing"
)

func stars(n int) *int { return &n }

func TestReviewInputValidate(t *testing.T) {
	cases := []struct {
		name string
		in   ReviewInput
		want error
	}{
		{"zero stars is allowed", ReviewInput{CheckID: "c1", Stars: stars(0)}, nil},
		{"five stars with text", ReviewInput{CheckID: "c1", Stars: stars(5), Text: "огонь"}, nil},
		{"missing stars", ReviewInput{CheckID: "c1"}, ErrReviewStarsRange},
		{"negative stars", ReviewInput{CheckID: "c1", Stars: stars(-1)}, ErrReviewStarsRange},
		{"six stars", ReviewInput{CheckID: "c1", Stars: stars(6)}, ErrReviewStarsRange},
		{"missing check", ReviewInput{Stars: stars(3)}, ErrReviewCheckRequired},
		{"check with separator", ReviewInput{CheckID: "a#b", Stars: stars(3)}, ErrReviewCheckInvalid},
		{"text at limit", ReviewInput{CheckID: "c1", Stars: stars(3), Text: strings.Repeat("я", MaxReviewText)}, nil},
		{"text over limit", ReviewInput{CheckID: "c1", Stars: stars(3), Text: strings.Repeat("я", MaxReviewText+1)}, ErrReviewTextTooLong},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.in.Normalize().Validate(); got != tc.want {
				t.Fatalf("Validate() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestReviewInputNormalize(t *testing.T) {
	got := ReviewInput{CheckID: " c1 ", Text: "  раз\r\n\r\n\r\n\r\nдва  ", Locale: " EN-us-extra "}.Normalize()
	if got.CheckID != "c1" || got.Text != "раз\n\nдва" || got.Locale != "en-us-ex" {
		t.Fatalf("Normalize() = %+v", got)
	}
}

func TestReviewName(t *testing.T) {
	if got := ReviewName("  Анна   Петрова "); got != "Анна" {
		t.Fatalf("ReviewName() = %q", got)
	}
	if got := ReviewName("   "); got != "" {
		t.Fatalf("ReviewName(blank) = %q", got)
	}
}

func TestNewReviewStats(t *testing.T) {
	empty := NewReviewStats([MaxReviewStars + 1]int{})
	if empty.Count != 0 || empty.Average != 0 {
		t.Fatalf("empty stats = %+v", empty)
	}
	// 5+5+4 = 14 / 3 = 4.67 → 4.7
	got := NewReviewStats([MaxReviewStars + 1]int{0, 0, 0, 0, 1, 2})
	if got.Count != 3 || got.Average != 4.7 {
		t.Fatalf("stats = %+v", got)
	}
	zeros := NewReviewStats([MaxReviewStars + 1]int{2, 0, 0, 0, 0, 0})
	if zeros.Count != 2 || zeros.Average != 0 {
		t.Fatalf("zero-star stats = %+v", zeros)
	}
}
