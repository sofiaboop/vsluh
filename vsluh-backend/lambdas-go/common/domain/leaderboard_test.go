package domain

import "testing"

func TestBuildBoardTopAndNeighbours(t *testing.T) {
	users := []BoardUser{
		{Email: "a", Name: "Мария Ковалёва", CreatedAt: 1, AttemptsTotal: 50},
		{Email: "b", Name: "Илья", CreatedAt: 2, AttemptsTotal: 40},
		{Email: "c", Name: "Олег Смирнов", CreatedAt: 3, AttemptsTotal: 30},
		{Email: "d", Name: "Дина Р", CreatedAt: 4, AttemptsTotal: 20},
		{Email: "me", Name: "Анна Тестова", CreatedAt: 5, AttemptsTotal: 10},
		{Email: "f", Name: "Фёдор", CreatedAt: 0, AttemptsTotal: 10},
		{Email: "g", Name: "Гоша", CreatedAt: 7, AttemptsTotal: 1},
	}

	board := BuildBoard(users, BoardAll, "2026-11-29", "me")
	if board.Total != 7 || len(board.Top) != 3 || board.Top[0].Name != "Мария К." || board.Top[0].Initials != "МК" {
		t.Fatalf("лидеры собраны неверно: %+v", board.Top)
	}
	// Фёдор пришёл раньше при равных попытках — он выше.
	if board.Me == nil || board.Me.Place != 6 || !board.Me.Me {
		t.Fatalf("место пользователя неверно: %+v", board.Me)
	}
	if len(board.Around) != 3 || board.Around[0].Place != 5 || board.Around[2].Place != 7 {
		t.Fatalf("соседи неверны: %+v", board.Around)
	}
}

func TestBuildBoardTodayIgnoresStaleCounters(t *testing.T) {
	users := []BoardUser{
		{Email: "a", AttemptsTotal: 99, AttemptsDay: "2026-11-28", AttemptsToday: 9},
		{Email: "b", AttemptsTotal: 1, AttemptsDay: "2026-11-29", AttemptsToday: 1},
	}
	board := BuildBoard(users, BoardToday, "2026-11-29", "")
	if board.Total != 1 || board.Top[0].Attempts != 1 || board.Me != nil {
		t.Fatalf("вчерашние попытки попали в сегодня: %+v", board)
	}
}

func TestBuildBoardLeaderHasNoNeighbours(t *testing.T) {
	board := BuildBoard([]BoardUser{{Email: "me", AttemptsTotal: 3}, {Email: "x"}}, BoardAll, "", "me")
	if board.Me.Place != 1 || len(board.Around) != 0 {
		t.Fatalf("лидеру соседи не нужны: %+v", board)
	}
}

func TestBuildBoardSkipsIdleButKeepsViewer(t *testing.T) {
	users := []BoardUser{{Email: "a", AttemptsTotal: 2}, {Email: "idle"}, {Email: "me", CreatedAt: 9}}
	board := BuildBoard(users, BoardAll, "", "me")
	if board.Total != 2 || board.Me == nil || board.Me.Place != 2 || board.Me.Attempts != 0 {
		t.Fatalf("без попыток в рейтинге только зритель: %+v", board)
	}
}

func TestShortNameHidesEmails(t *testing.T) {
	if got := ShortName("t2@t.t"); got != "" {
		t.Fatalf("ShortName(email) = %q, want empty", got)
	}
	if got := Initials("anna@mail.ru"); got != "" {
		t.Fatalf("Initials(email) = %q, want empty", got)
	}
	if got := ShortName("Мария Котова"); got != "Мария К." {
		t.Fatalf("ShortName = %q", got)
	}
}

func TestBuildBoardSkipsHiddenEvenForViewer(t *testing.T) {
	users := []BoardUser{
		{Email: "a", Name: "Аня", AttemptsTotal: 5},
		{Email: "b", Name: "Боря", AttemptsTotal: 9, Hidden: true},
	}
	board := BuildBoard(users, BoardAll, "", "b")
	if board.Total != 1 || board.Top[0].Name != "Аня" || board.Me != nil || !board.Hidden {
		t.Fatalf("скрытый участник попал в рейтинг: %+v", board)
	}
	if BuildBoard(users, BoardAll, "", "a").Hidden {
		t.Fatal("hidden должен относиться только к зрителю")
	}
}
