package domain

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Периоды рейтинга.
const (
	BoardAll   = "all"
	BoardToday = "today"
)

// BoardTop — сколько лидеров показываем над разделителем.
const BoardTop = 3

// BoardUser — участник рейтинга, как он лежит в таблице пользователей.
type BoardUser struct {
	Email         string `dynamodbav:"email"`
	Name          string `dynamodbav:"name"`
	CreatedAt     int64  `dynamodbav:"created_at"`
	AttemptsTotal int    `dynamodbav:"attempts_total"`
	AttemptsDay   string `dynamodbav:"attempts_day"`
	AttemptsToday int    `dynamodbav:"attempts_today"`
	Hidden        bool   `dynamodbav:"board_hidden"`
}

// BoardRow — строка рейтинга наружу. Почты в ней нет: рейтинг публичный.
type BoardRow struct {
	Place    int    `json:"place"`
	Name     string `json:"name"`
	Initials string `json:"initials"`
	Attempts int    `json:"attempts"`
	Me       bool   `json:"me"`
}

// Board — рейтинг за период: лидеры, соседи пользователя и его место.
type Board struct {
	Period string     `json:"period"`
	Total  int        `json:"total"`
	Top    []BoardRow `json:"top"`
	// Around — соседи пользователя (±1), если он не в лидерах.
	Around []BoardRow `json:"around"`
	Me     *BoardRow  `json:"me"`
	// Hidden — зритель скрыл себя из рейтинга: его места нет ни у кого, и у него тоже.
	Hidden bool `json:"hidden"`
}

// Attempts — попытки участника за период; вчерашний суточный счётчик — ноль.
func (u BoardUser) Attempts(period, today string) int {
	if period == BoardToday {
		if u.AttemptsDay != today {
			return 0
		}
		return u.AttemptsToday
	}
	return u.AttemptsTotal
}

// BuildBoard ранжирует участников. При равенстве выше тот, кто раньше пришёл:
// порядок стабилен и не прыгает между запросами. me — почта зрителя или пусто.
// В рейтинге только те, у кого за период есть попытки; зритель без попыток
// стоит последним, чтобы видел, откуда начинает. Скрытые участники не ранжируются.
func BuildBoard(users []BoardUser, period, today, me string) Board {
	ranked := make([]BoardUser, 0, len(users))
	hidden := false
	for _, u := range users {
		if u.Hidden {
			hidden = hidden || (me != "" && u.Email == me)
			continue
		}
		if u.Attempts(period, today) > 0 || (me != "" && u.Email == me) {
			ranked = append(ranked, u)
		}
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		a, b := ranked[i].Attempts(period, today), ranked[j].Attempts(period, today)
		if a != b {
			return a > b
		}
		if ranked[i].CreatedAt != ranked[j].CreatedAt {
			return ranked[i].CreatedAt < ranked[j].CreatedAt
		}
		return ranked[i].Email < ranked[j].Email
	})

	row := func(i int) BoardRow {
		u := ranked[i]
		return BoardRow{
			Place:    i + 1,
			Name:     ShortName(u.Name),
			Initials: Initials(u.Name),
			Attempts: u.Attempts(period, today),
			Me:       me != "" && u.Email == me,
		}
	}

	board := Board{Period: period, Total: len(ranked), Top: []BoardRow{}, Around: []BoardRow{}, Hidden: hidden}
	for i := 0; i < len(ranked) && i < BoardTop; i++ {
		board.Top = append(board.Top, row(i))
	}

	mine := -1
	for i, u := range ranked {
		if me != "" && u.Email == me {
			mine = i
			break
		}
	}
	if mine < 0 {
		return board
	}
	r := row(mine)
	board.Me = &r
	if mine >= BoardTop {
		for i := max(BoardTop, mine-1); i <= mine+1 && i < len(ranked); i++ {
			board.Around = append(board.Around, row(i))
		}
	}
	return board
}

// ShortName — «Мария К.»: имя и первая буква фамилии. Полное имя в публичный
// рейтинг не выводим, а имя, похожее на почту, — тем более: участник станет анонимным.
func ShortName(name string) string {
	parts := strings.Fields(publicName(name))
	if len(parts) == 0 {
		return ""
	}
	if len(parts) == 1 {
		return parts[0]
	}
	r, _ := utf8.DecodeRuneInString(parts[1])
	return parts[0] + " " + string(unicode.ToUpper(r)) + "."
}

// Initials — две буквы для аватара: «МК».
func Initials(name string) string {
	var out []rune
	for _, p := range strings.Fields(publicName(name)) {
		r, _ := utf8.DecodeRuneInString(p)
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			out = append(out, unicode.ToUpper(r))
		}
		if len(out) == 2 {
			break
		}
	}
	return string(out)
}

// publicName отбрасывает имя, в которое вписали почту.
func publicName(name string) string {
	if strings.Contains(name, "@") {
		return ""
	}
	return name
}
