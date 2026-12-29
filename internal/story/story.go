// Package story presents two private storylines in the same night. A State
// belongs to one game only. Only Page and Journal may cross the player seam.
package story

import (
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// A two-letter code always follows the order of the manuscript, not login order.
const heroes = "YILSDMZG"

var names = map[string]string{"Y": "Яр", "I": "Ива", "L": "Лада", "S": "Савва", "D": "Дарья", "M": "Мирон", "Z": "Злата", "G": "Гордей"}

func Name(hero string) string { return names[hero] }

func Pair(a, b string) string {
	if a == b || Name(a) == "" || Name(b) == "" {
		return ""
	}
	if strings.Index(heroes, a) > strings.Index(heroes, b) {
		return b + a
	}
	return a + b
}

type Option struct{ ID, Label, Hint string }
type Page struct {
	Title, Text   string
	Options       []Option
	Done, Waiting bool
}

type State struct {
	Heroes [2]string
	// Responses are private until the scene itself shows a consequence.
	Answers       map[string][2]string
	Votes         [2]string
	VoteKey       string
	Fallen        bool
	Preview       [2]string
	Letter        [2]string
	Log           [2][]string
	Reveal        [2][]string
	Recollections [2][]Recollection
	Keeps         [2]Keepsake
	Draft         [2]string
	Spoken        [10]Appeal
	DecisionText  [10]string
}

// Clone detaches every mutable collection for an uncommitted command.
func (s State) Clone() State {
	s.Answers = maps.Clone(s.Answers)
	for i := range 2 {
		s.Log[i] = slices.Clone(s.Log[i])
		s.Reveal[i] = slices.Clone(s.Reveal[i])
		s.Recollections[i] = slices.Clone(s.Recollections[i])
	}
	return s
}

func New(h [2]string) State {
	return State{Heroes: h, Answers: make(map[string][2]string)}
}
func (s State) pair() string { return Pair(s.Heroes[0], s.Heroes[1]) }
func (s State) seat(hero string) int {
	if s.Heroes[0] == hero {
		return 0
	}
	return 1
}
func (s State) order(i int) int {
	if s.Heroes[0] == s.pair()[:1] {
		return i
	}
	return 1 - i
}
func (s State) owner(n int) int {
	i := (n - 1) % 2
	if s.pair() == "YI" {
		i = int("IYYIIYIYIY"[n-1])
		return s.seat(string(rune(i)))
	}
	return s.order(i)
}
func (s State) Choice(n int) string {
	if n < 1 || n > 10 || s.pair() == "" {
		return ""
	}
	return s.Answers["d"+strconv.Itoa(n)][s.owner(n)]
}
func (s State) Journal(seat int) []string {
	if seat < 0 || seat > 1 {
		return nil
	}
	return append([]string(nil), s.Log[seat]...)
}
func (s State) Feeling(seat int) string {
	if seat < 0 || seat > 1 {
		return ""
	}
	for _, k := range []string{"late", "middle", "early"} {
		if a := s.Answers[k][seat]; a != "" {
			return a
		}
	}
	return ""
}

var errUnavailable = errors.New("Это движение уже недоступно")

// Done is true for unused nodes, e.g. R06 outside YI. The host owns the
// sequence of nodes, including whether a visit to D06 can follow the dawn.
func (s State) Done(node string) bool { return s.next(node) == "" }
func (s State) Page(node string, seat int, facts map[string]string) Page {
	k := s.next(node)
	if seat < 0 || seat > 1 || k == "" {
		return Page{Done: true}
	}
	return s.page(k, seat, facts)
}
func (s *State) Act(node string, seat int, id string, facts map[string]string) error {
	p := s.Page(node, seat, facts)
	for _, o := range p.Options {
		if o.ID == id {
			k := s.next(node)
			if err := s.apply(k, seat, o, facts); err != nil {
				return err
			}
			if s.featured() && (strings.HasPrefix(k, "rv") || strings.HasPrefix(k, "fg") || k == "hook" || k == "tell" || k == "shift" || k == "murmur" || k == "name") {
				s.remember(seat, p, o)
			}
			return nil
		}
	}
	return errUnavailable
}
