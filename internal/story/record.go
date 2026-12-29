package story

func (s *State) record(k string, i int, a string, o Option, facts map[string]string) {
	h := s.Heroes[i]
	p := s.story()
	v := p.Private[h]
	switch k {
	case "start":
		r := book.Heroes[h]
		s.note(i, r.Opening)
		s.note(i, r.Plea+" · "+first[h][index(a)])
	case "why":
		s.note(i, v.Why)
	case "trial":
		q := trials[h]
		s.note(i, q.title+" · "+q.consequence[index(a)])
	case "spring":
		if a != "pass" {
			s.note(i, trials[h].finding[index(a)])
		}
	case "murmur":
		if s.featured() {
			if a != "silent" && a != "go" {
				s.note(i, s.recognise(i))
			}
			return
		}
		if a == "correct" {
			s.note(i, trials[h].answer)
		}
		if a == "yes" {
			s.note(i, trials[h].reconsider)
		}
	case "early", "middle", "late":
		if k == "middle" {
			s.note(i, v.Secret)
		}
		if k == "late" && s.pair() != "YI" {
			s.note(i, v.Ask)
		}
		if a != "silent" {
			s.note(i, o.Label+".")
		}
	case "street":
		s.note(i, p.Street[index(s.Choice(p.Streetno))])
	case "visits1", "visits2":
		s.note(i, s.visitors(number(k[5:])-1))
	case "dawn":
		s.note(i, s.dawn(facts))
	case "branch":
		s.note(i, s.branch())
	case "mill":
		s.note(i, s.mill(i))
	case "privateMill":
		s.note(i, o.Label+". "+o.Hint)
	case "turn":
		s.note(i, s.turn())
	case "focus":
		s.note(i, p.Focus)
	case "hook":
		s.note(i, o.Label)
	case "lesson":
		s.note(i, o.Hint)
	case "boot":
		if a == "hint" {
			s.note(i, "После подсказки Нюра кивнула. Другого ответа уже не получить.")
		}
	case "heel":
		if a == "L" {
			s.note(i, "Дырочки на пятке совпали. Нюра назвала обе до показа. Значит, в ту ночь я искал Нюру.")
		}
	case "clue":
		if a == "L" {
			s.both("Яр показал подошву. Нюра первой назвала два прокола на пятке. Тогда под гатью застрял её сапог.")
		}
	case "tell":
		switch a {
		case "own":
			s.both("Яр · «Я отрезал два локтя на перила. А плашку повесил обратно. Думал, лишних три».")
		case "take":
			s.both("Яр · «Спрашивайте с меня».")
		}
	case "name":
		s.note(i, v.Ask+" · "+o.Label)
		if facts != nil {
			facts["declined"] = pick(a, "1", "0")
			if a == "L" {
				facts["master"] = "Bor"
			}
		}
	case "shift":
		s.note(i, o.Label)
		if facts != nil {
			facts["shift"] = pick(a, "I", "D")
		}
	}
}
