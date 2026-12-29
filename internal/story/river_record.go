package story

// Only outcomes needed by a world rule enter facts. A closed hand, a
// private guess and a correction remain on the character's own page.
func (s *State) riverRecord(k string, i int, a string, o Option, f map[string]string) {
	switch k {
	case "rvDay":
		s.note(i, s.dawn(f)+"\n"+o.Label+". "+o.Hint)
		return
	case "rvOutcome":
		s.note(i, s.riverDayPage(k, i, f).Text)
		return
	case "rvTools":
		if s.Heroes[i] == "Y" {
			if f != nil {
				f["riverPlan"] = a
			}
		} else if f != nil {
			f["riverReach"] = "save"
			if a == "prong" || a == "palm" {
				f["riverReach"] = "spend"
			}
		}
	case "rvRing":
		if f != nil {
			f["ivaRing"] = a
		}
	case "rvOath":
		if f != nil {
			f["riverOath"] = "none"
			if a == "guide" || a == "after" {
				f["riverOath"] = "promise"
			}
		}
	case "lesson":
		// Staying only buys one attempt. No learned skill until the test.
		delete(f, "lesson")
		return
	case "rvListen":
		if a == "chair" {
			if f != nil {
				f["lesson"] = "1"
			}
			s.note(i, "Под пальцем перестала петь ножка. Теперь умею отделять фон от голоса.")
		} else {
			s.note(i, "Стул задвинули под прилавок. Скрип остался в копии. Я так и не выучилась.")
		}
		return
	case "boot":
		if a == "remember" {
			s.note(i, "Нюра назвала две дырочки на пятке. Сравнить не с чем.")
		}
		return
	case "tell", "hook", "shift":
		return
	case "rvDuty":
		s.both(o.Hint)
		if f != nil {
			f["quaySignal"] = o.Hint
		}
		return
	case "rvQuay":
		s.both(o.Hint)
		if f != nil {
			f["riverCall"] = "after"
			if a == "answer" || a == "guideLight" {
				f["riverCall"] = "before"
			}
		}
		return
	case "rvHand":
		s.both(o.Hint)
		return
	}
	s.note(i, o.Label+" · "+o.Hint)
}
