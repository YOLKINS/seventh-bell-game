package story

import (
	"strconv"
	"strings"
)

// A scene key is globally unique within a night, except that B05 and B07
// are mutually exclusive opportunities to take the same last two decisions.
var sequence = map[string][]string{
	"O03": {"start", "why", "trial"},
	"O06": {"table", "c1", "focus1", "gY", "gI"},
	"M01": {"gL", "gS", "c2", "focus2"},
	"M07": {"early", "d1", "d2"},
	"T01": {"gD", "gM", "c3", "focus3"},
	"T06": {"d3", "d4"},
	"P01": {"gZ"},
	"P02": {"c4", "focus4"},
	"P08": {"turn", "turn2", "spring", "middle", "murmur"},
	"R01": {"gG", "c5", "focus5"},
	"R09": {"d5", "d6"},
	"C01": {"c6", "focus6"},
	"C04": {"d7", "d8"},
	"U01": {"c7", "focus7"},
	"U03": {"street", "visits1", "visits2", "joint"},
	"U06": {"privateMill", "late"},
	"B05": {"d9", "d10"},
	"B07": {"d9", "d10"},
	"D03": {"mill", "branch", "dawn"},
	"D06": {"share"},
}

var originalSequence = map[string][]string{
	"T06": {"d3", "lesson", "d4"},
	"P01": {"gZ", "d5"},
	"R01": {"gG", "c5", "boot", "heel", "clue"},
	"R06": {"d6"},
	"R09": nil,
	"C03": {"d7", "tell"},
	"C04": {"d8"},
	"U06": {"late", "name", "d9"},
	"B05": nil, "B07": nil,
	"D02": {"d10", "hook"},
	"D03": nil,
	"D04": {"dawn", "shift"},
}

func number(k string) int { n, _ := strconv.Atoi(k[1:]); return n }
func (s State) controller(k string) int {
	if h := s.script().owners[k]; h != "" {
		return s.seat(h)
	}
	if k[0] == 'd' && number(k) > 0 {
		return s.owner(number(k))
	}
	switch k {
	case "boot", "heel", "clue", "name", "tell":
		return s.seat("Y")
	case "lesson", "hook", "shift":
		return s.seat("I")
	}
	return -1
}
func (s State) complete(k string) bool {
	a := s.Answers[k]
	if seat := s.controller(k); seat >= 0 {
		return a[seat] != ""
	}
	return a[0] != "" && a[1] != ""
}

func (s State) next(node string) string {
	code := s.pair()
	if code == "" {
		return ""
	}
	keys := sequence[node]
	if q, ok := originalSequence[node]; ok && code == "YI" {
		keys = q
	}
	script := s.script()
	if q, ok := script.keys[node]; ok {
		keys = q
	}
	for _, k := range keys {
		if script.skip != nil && script.skip(s, k) {
			continue
		}
		if strings.HasPrefix(k, "focus") {
			if k != "focus"+strconv.Itoa(s.story().Chapter) {
				continue
			}
			k = "focus"
		}
		switch k {
		case "gY", "gI", "gL", "gS", "gD", "gM", "gZ", "gG":
			if strings.Contains(code, k[1:]) {
				continue
			}
		case "lesson":
			if s.Choice(3) != "R" {
				continue
			}
		case "clue":
			if s.Answers["heel"][s.seat("Y")] != "L" {
				continue
			}
		case "privateMill":
			if code != "LS" {
				continue
			}
		case "heel":
			if s.Choice(5) != "R" || s.Answers["boot"][s.seat("Y")] != "ask" {
				continue
			}
		case "mill":
			if code != "LS" || s.Fallen {
				continue
			}
		case "branch":
			if s.Fallen {
				continue
			}
		case "turn2":
			if _, rest := divide(s.turn()); rest == "" {
				continue
			}
		case "share":
			return k
		}
		if !s.complete(k) {
			return k
		}
	}
	return ""
}

// Only the seven valley episodes are put to a vote. The similarly named
// "clue" is Yar's private choice whether to show Iva the heel.
func valleyEpisode(k string) bool { return len(k) == 2 && k[0] == 'c' && k[1] >= '1' && k[1] <= '7' }
func common(k string) bool        { return valleyEpisode(k) || k[0] == 'g' || k == "joint" }

// IDs encode both the scene and the option. A click from a previous screen
// can never answer a second question with a similarly placed option.
func option(id, label, hint string) Option { return Option{id, label, hint} }
func choices(title, body string, opts ...Option) Page {
	return Page{Title: title, Text: body, Options: opts}
}
func look(title, body, action string) Page { return choices(title, body, option("go", action, "")) }
func wait(title string) Page {
	return Page{Title: title, Text: "По ту сторону двери скрипнула половица.", Waiting: true}
}

func split(v string) (string, string) {
	a, b, _ := strings.Cut(v, ". ")
	return strings.TrimSuffix(a, "."), b
}
func fork(title, body string, lines [2]string) Page {
	a, b := split(lines[0])
	c, d := split(lines[1])
	return choices(title, body, option("L", a, b), option("R", c, d))
}
func index(a string) int {
	switch a {
	case "R":
		return 1
	case "pass":
		return 2
	}
	return 0
}

func divide(v string) (string, string) {
	if len([]rune(v)) <= 475 {
		return v, ""
	}
	a := []rune(v)
	for i := len(a) / 2; i < 470; i++ {
		if strings.ContainsRune(".?!»", a[i]) && a[i+1] == ' ' {
			return string(a[:i+1]), string(a[i+2:])
		}
	}
	n := strings.LastIndex(string(a[:460]), " ")
	if n < 0 {
		return string(a[:460]), string(a[460:])
	}
	return v[:n], v[n+1:]
}

func (s State) page(k string, seat int, facts map[string]string) Page {
	if k == "share" {
		return s.sharePage(seat, facts)
	}
	if s.Answers[k][seat] != "" {
		return wait("На другом берегу")
	}
	if k == "murmur" && !s.featured() && !s.contradiction(seat) {
		return look("У перил", "На перилах две сырые полосы от чьих-то рукавов. Вода поднимается. С нижней ступени ещё можно увидеть, как качается в ней свет.", "Оглядеться")
	}
	if i := s.controller(k); i >= 0 && i != seat {
		if k[0] == 'd' {
			return s.waitDecision(number(k), facts)
		}
		return wait("Своя минута")
	}
	p := s.show(k, seat, facts)
	if common(k) {
		if s.VoteKey == k {
			mine, theirs := s.Votes[seat], s.Votes[1-seat]
			for i, o := range p.Options {
				if o.ID == theirs {
					p.Options[i].Label = "Спутник · " + o.Label
				}
				if o.ID == mine {
					p.Title = "Ваш выбор · " + o.Label
				}
			}
			if mine != "" {
				filtered := p.Options[:0]
				for _, o := range p.Options {
					if o.ID != mine {
						filtered = append(filtered, o)
					}
				}
				p.Options = filtered
				if theirs == "" {
					p.Waiting = true
				}
			}
		}
	}
	for j := range p.Options {
		p.Options[j].ID = k + "." + p.Options[j].ID
	}
	return p
}

func (s *State) both(line string) {
	for i := range s.Log {
		s.note(i, line)
	}
}
func (s *State) note(i int, line string) {
	if line != "" {
		s.Log[i] = append(s.Log[i], line)
	}
}

func (s *State) apply(k string, i int, o Option, facts map[string]string) error {
	if k == "share" {
		return s.reveal(i, o.ID, facts)
	}
	if s.Answers == nil {
		s.Answers = make(map[string][2]string)
	}
	a := strings.TrimPrefix(o.ID, k+".")
	if k[0] == 'g' && a == "try" {
		at := s.Answers["try"+k]
		at[i] = "1"
		s.Answers["try"+k] = at
		s.note(i, book.Guests[k[1:]].Tryit[s.Heroes[i]])
		return nil
	}
	if common(k) {
		if s.VoteKey != k {
			s.VoteKey = k
			s.Votes = [2]string{}
		}
		s.Votes[i] = a
		if s.Votes[1-i] != a {
			return nil
		}
		s.Votes = [2]string{}
		s.VoteKey = ""
		s.Answers[k] = [2]string{a, a}
		s.resolve(k, a)
		return nil
	}
	answers := s.Answers[k]
	answers[i] = a
	s.Answers[k] = answers
	if ending(facts) < 0 {
		s.Fallen = true
	}
	if k[0] == 'd' && number(k) > 0 {
		n := number(k)
		_, lines := s.decision(n, facts)
		line := lines[index(a)]
		s.DecisionText[n-1] = line
		s.note(i, Name(s.Heroes[i])+" · "+line)
		_, after := split(line)
		if after == "" {
			after = line
		}
		// These stories stage the discovery later. Don't preempt it in the journal.
		if !s.featured() {
			s.note(1-i, after)
		}
		if s.pair() == "YI" && facts != nil {
			if n == 9 {
				facts["master"] = "Bor"
				if !retired(facts) && a == "L" {
					facts["master"] = "Y"
				}
			}
			if n == 10 {
				facts["morningLeader"] = pick(a, "adult", "kids")
			}
		}
		return nil
	}
	script := s.script()
	if script.handles != nil && script.handles(k) {
		if !script.replaceRecord {
			s.record(k, i, a, o, facts)
		}
		script.record(s, k, i, a, o, facts)
	} else {
		s.record(k, i, a, o, facts)
	}
	return nil
}
func pick(key, a, b string) string {
	if key == "L" {
		return a
	}
	return b
}
