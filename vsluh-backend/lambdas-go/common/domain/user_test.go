package domain

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  User@Example.COM "); got != "user@example.com" {
		t.Fatalf("NormalizeEmail = %q", got)
	}
}

func TestValidateEmail(t *testing.T) {
	valid := []string{"user@example.com", "a.b+tag@mail.co.uk"}
	for _, email := range valid {
		if err := ValidateEmail(email); err != nil {
			t.Errorf("ValidateEmail(%q) = %v, want nil", email, err)
		}
	}

	invalid := []string{"", "user", "user@", "@example.com", "user@example", "us er@example.com",
		strings.Repeat("a", 250) + "@example.com"}
	for _, email := range invalid {
		if err := ValidateEmail(email); !errors.Is(err, ErrInvalidEmail) {
			t.Errorf("ValidateEmail(%q) = %v, want ErrInvalidEmail", email, err)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	if err := ValidatePassword("secret"); err != nil {
		t.Errorf("ValidatePassword(6 chars) = %v, want nil", err)
	}
	if err := ValidatePassword("парол"); !errors.Is(err, ErrInvalidPassword) {
		t.Errorf("ValidatePassword(5 runes) = %v, want ErrInvalidPassword", err)
	}
	if err := ValidatePassword(strings.Repeat("a", 73)); !errors.Is(err, ErrInvalidPassword) {
		t.Errorf("ValidatePassword(73 bytes) = %v, want ErrInvalidPassword", err)
	}
}

func TestValidateName(t *testing.T) {
	if err := ValidateName("Роман"); err != nil {
		t.Errorf("ValidateName = %v, want nil", err)
	}
	if err := ValidateName(""); !errors.Is(err, ErrInvalidName) {
		t.Error("пустое имя должно отклоняться")
	}
	if err := ValidateName(strings.Repeat("я", MaxNameLen+1)); !errors.Is(err, ErrInvalidName) {
		t.Error("слишком длинное имя должно отклоняться")
	}
}

func TestDailyQuotaAndSpendOrder(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	today := QuotaDay(now)

	fresh := User{Credits: 3}
	if got := fresh.DailyLeft(now); got != FreeDailyChecks {
		t.Fatalf("новый пользователь: DailyLeft = %d", got)
	}
	if got := fresh.NextSpendSource(now); got != SpendDaily {
		t.Fatalf("сначала тратится суточный лимит, а не %q", got)
	}

	spentToday := User{Credits: 3, QuotaDay: today, QuotaUsed: 1}
	if got := spentToday.NextSpendSource(now); got != SpendCredits {
		t.Fatalf("лимит исчерпан — списываем кредиты, а не %q", got)
	}
	if got := spentToday.AnalysesLeft(now); got != 3 {
		t.Fatalf("AnalysesLeft = %d, want 3", got)
	}

	// Сутки сменились — счётчик прошлого дня не действует.
	yesterday := User{QuotaDay: QuotaDay(now.AddDate(0, 0, -1)), QuotaUsed: 1}
	if got := yesterday.DailyLeft(now); got != FreeDailyChecks {
		t.Fatalf("после полуночи DailyLeft = %d", got)
	}

	empty := User{QuotaDay: today, QuotaUsed: 1}
	if got := empty.NextSpendSource(now); got != SpendNone {
		t.Fatalf("списывать нечего, а получили %q", got)
	}

	plan := User{Plan: "basic", PlanUntil: FormatPlanUntil(now.Add(time.Hour)), QuotaDay: today, QuotaUsed: 1}
	if got := plan.DailyLeft(now); got != 4 {
		t.Fatalf("подписка: DailyLeft = %d, want 4", got)
	}
	expired := User{Plan: "basic", PlanUntil: FormatPlanUntil(now.Add(-time.Hour))}
	if _, ok := expired.ActivePlan(now); ok || expired.DailyLimit(now) != FreeDailyChecks {
		t.Fatalf("истёкшая подписка считается действующей")
	}
}

func TestProfileJSON(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	until := FormatPlanUntil(now.AddDate(0, 0, 30))
	user := User{ID: "u1", Email: "a@b.co", Name: "Аня", PasswordHash: "hash", Credits: 2,
		Plan: "basic", PlanUntil: until, PlanPayment: "card_ru", QuotaDay: QuotaDay(now), QuotaUsed: 2}

	raw, err := json.Marshal(user.Profile(now))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	_ = json.Unmarshal(raw, &got)
	if got["daily_limit"] != 5.0 || got["daily_left"] != 3.0 || got["analyses_left"] != 5.0 || got["credits"] != 2.0 {
		t.Fatalf("остатки в профиле: %s", raw)
	}
	plan, _ := got["plan"].(map[string]any)
	if plan["id"] != "basic" || plan["daily_checks"] != 5.0 || plan["until"] != until || plan["payment_method"] != "card_ru" {
		t.Fatalf("подписка в профиле: %s", raw)
	}
	if strings.Contains(string(raw), "hash") || strings.Contains(string(raw), "quota") {
		t.Fatalf("наружу ушли служебные поля: %s", raw)
	}

	raw, _ = json.Marshal(User{Email: "a@b.co"}.Profile(now))
	if !strings.Contains(string(raw), `"plan":null`) {
		t.Fatalf("без подписки plan должен быть null: %s", raw)
	}
}

func TestValidateProfileName(t *testing.T) {
	if err := ValidateProfileName(NormalizeName("  Аня ")); err != nil {
		t.Fatalf("корректное имя: %v", err)
	}
	if err := ValidateProfileName(NormalizeName("   ")); !errors.Is(err, ErrNameRequired) {
		t.Fatalf("пустое имя: %v", err)
	}
	if err := ValidateProfileName(strings.Repeat("я", MaxProfileNameLen)); err != nil {
		t.Fatalf("60 символов допустимы: %v", err)
	}
	if err := ValidateProfileName(strings.Repeat("я", MaxProfileNameLen+1)); !errors.Is(err, ErrNameTooLong) {
		t.Fatalf("61 символ: %v", err)
	}
}

func TestExercisesLeftResetsDaily(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	u := User{ExerciseDay: QuotaDay(now), ExerciseUsed: 7}
	if got := u.ExercisesLeft(now); got != ExerciseDailyLimit-7 {
		t.Fatalf("сегодня: %d", got)
	}
	if got := u.ExercisesLeft(now.Add(24 * time.Hour)); got != ExerciseDailyLimit {
		t.Fatalf("завтра: %d", got)
	}
}

func TestShouldSendVerify(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	fresh := User{}
	recent := User{VerifySentAt: now.Add(-5 * time.Minute).Unix()}
	hourAgo := User{VerifySentAt: now.Add(-time.Hour).Unix()}
	dayAgo := User{VerifySentAt: now.Add(-25 * time.Hour).Unix()}
	done := User{EmailVerified: true}

	cases := []struct {
		name   string
		user   User
		reason VerifyReason
		want   bool
	}{
		{"register always", recent, VerifyOnRegister, true},
		{"login first", fresh, VerifyOnLogin, true},
		{"login too soon", recent, VerifyOnLogin, false},
		{"login after gap", hourAgo, VerifyOnLogin, true},
		{"visit first", fresh, VerifyOnVisit, true},
		{"visit same day", hourAgo, VerifyOnVisit, false},
		{"visit next day", dayAgo, VerifyOnVisit, true},
		{"verified never", done, VerifyOnRegister, false},
	}
	for _, c := range cases {
		if got := c.user.ShouldSendVerify(now, c.reason); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestVerifyOverdue(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	if (User{}).VerifyOverdue(now) {
		t.Fatal("never asked should not be overdue")
	}
	asked := User{VerifyAskedAt: now.Add(-23 * time.Hour).Unix()}
	if asked.VerifyOverdue(now) {
		t.Fatal("within grace should not be overdue")
	}
	if !asked.VerifyOverdue(now.Add(2 * time.Hour)) {
		t.Fatal("after grace should be overdue")
	}
	asked.EmailVerified = true
	if asked.VerifyOverdue(now.Add(48*time.Hour)) || asked.VerifyDeadline() != 0 {
		t.Fatal("verified account has no deadline")
	}
}
