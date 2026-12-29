package game

// Public work on the metal happens before the private exchanges at each stop.
// Keep the listening position out of World. Only the listener sees the tremor.
func (s *screen) forgeFloor() bool {
	g := s.g
	if g.Mode != "night" || g.pair() != "DG" {
		return false
	}
	switch g.Node {
	case "M07":
		if g.W["feltRound"] >= 2 {
			return false
		}
		s.World["iron"] = 1
		s.ironSheet()
	case "R09":
		if g.W["breath"] >= 2 {
			return false
		}
		s.World["iron"] = 2
		s.whistle()
	case "C04":
		if g.W["secondBlow"] > 0 {
			return false
		}
		s.World["iron"] = 3
		s.wedge()
	default:
		return false
	}
	return true
}

var ribs = [3]string{"у колеса", "на середине", "у берега"}

func rib(n, y int) Point { return cell(2*n+1, y) }

func (s *screen) ironSheet() {
	g, w := s.g, s.g.W
	reversed := w["feltRound"] == 1
	listener := g.side(either(reversed, "G", "D"))
	// The hinge moves when the sheet is turned over. The two hands have
	// complementary evidence: deflection on top, where the seam runs below.
	pocket := either(reversed, 3, 1)
	clamp := 2
	if w["wheel"] == 1 {
		clamp, pocket = pocket, clamp
	}
	mine := listener == s.Seat
	s.World["grip"] = w["grip"]
	s.World["press"] = w["press"]
	s.World["side"] = w["feltRound"]
	s.describe(either(reversed, "Изнанка листа", "Стук под колесом"),
		either(reversed, "Поменялись. С этой стороны заклёпки утоплены в лист. Пустота теперь в другом месте.", "«Кто здесь самый маленький?» Снизу деловито осведомились. «По годам или пролезть?» Над головами тонкий лист меди."),
		"Пропустите один удар до дальней руки, не разбудив железо над людьми.")
	if mine {
		s.Text += " Подушечкой пальца чувствуешь, где лист поддаётся. Оттуда и надо снять дрожь."
		for n, l := range ribs {
			s.add("feel"+num(n), "Прижать лист "+l, "Пока нет удара, руку можно переставить.", rib(n, 5), func() {
				w["press"] = n + 1
				g.Last[s.Seat] = either(n+1 == pocket, "Под пальцами пружинит. Кто-то внизу придержал лист ладонью.", "Холодная сплошная клёпка. Даже ноготь не подсунуть.")
			})
		}
		if w["press"] == pocket {
			s.World["vibration"] = pocket
		}
		if w["press"] != 0 && w["grip"] != 0 {
			s.add("gentle", "Передать стук костяшкой", "Можно повторить здесь без риска для людей.", cell(8, 5), func() {
				switch {
				case w["press"] != pocket:
					g.say("Медь запела над самой головой. «Тише там». Где-то под листом отдёрнули руку.")
				case w["grip"] != clamp:
					g.say("Пустота молчит, но стук обрывается у самых клещей. Надо натянуть край по шву.")
				default:
					w["feltRound"]++
					g.say(either(reversed, "В дальнюю ладонь пришёл один толчок. Над входом совершенно тихо. Из трубы вынули детскую варежку.", "Ровно один стук. Гордей перевернул лист. «Теперь я с той стороны. Дашь послушать?»"))
				}
				w["press"], w["grip"] = 0, 0
			})
		}
	} else {
		s.World["seam"] = clamp
		s.Text += " Из-под листа видна светлая дорожка " + ribs[clamp-1] + ". По этому шву ещё держит натяжение."
		for n, l := range ribs {
			if w["grip"] == n+1 {
				continue
			}
			s.add("grip"+num(n), "Натянуть край "+l, "Другой рукой здесь не дотянуться до пустоты.", rib(n, 3), func() {
				w["grip"] = n + 1
				g.Last[s.Seat] = "Клещи сомкнулись " + l + "."
			})
		}
	}
}

// There is no reaction timer. A breath lasts two beats. On the second pass
// either hand may enter first. A gap loses the tone, never the whole scene.
func (s *screen) whistle() {
	g, w := s.g, s.g.W
	i := s.Seat
	second := w["breath"] == 1
	s.World["breath"] = w["breath"] + 1
	s.World["voice"] = w["voice"]
	s.World["overlap"] = w["overlap"]
	s.describe(either(second, "Второе дыхание", "Кто свистит в трубе"),
		"Цепь обвисла. В чёрной струе один тонкий свист. Над водой видна его дрожь, ровная, в ширину волоса.",
		"Подхватите звук до того, как первый наберёт воздуха. Затем смените друг друга ещё раз.")
	if !second {
		if s.Hero == "D" {
			s.add("tune", "Взять ноту над струёй", "Гордею пора перевести дух.", cell(3, 4), func() {
				w["breath"] = 1
				g.say("Гордей ещё только набирает воздух, а в железе уже две ноты. Кто-то снизу свистнул за него. «Ещё разок. Без меня».")
			})
		} else {
			s.Goal = "Дарья слышит свист. Приготовься подхватить."
		}
		return
	}
	if w["voice"] == 0 {
		s.add("sing", "Повести свист", "Другой вступит у дальнего края.", cell(3+i*4, 4), func() {
			w["voice"] = i + 1
			g.say("Одна нитка протянулась над водой. Воздуха хватит до смены.")
		})
		return
	}
	if w["voice"] != i+1 {
		if w["overlap"] == 0 {
			s.add("carryTone", "Вступить на том же звуке", "Оставить обе ноты рядом до вдоха.", cell(3+i*4, 4), func() {
				w["overlap"] = 1
				g.say("Две нитки легли в одну. Теперь первый может вдохнуть.")
			})
		} else {
			s.Goal = "Держишь обе ноты. Пусть первый вдохнёт."
		}
		return
	}
	s.add("inhale", "Перевести дух", either(w["overlap"] == 1, "Подхват есть.", "Одна нота оборвётся. Придётся искать заново."), panel, func() {
		if w["overlap"] == 0 {
			g.say("Свист оборвался. В камыше повисла капля. Пока держится, можно начать снова.")
			w["voice"], w["changes"] = 0, 0
			return
		}
		w["voice"], w["overlap"] = 2-i, 0
		w["changes"]++
		if w["changes"] == 2 {
			w["breath"] = 2
			g.say("Обе двери отозвались на одном дыхании. За нижней плещется вода. Выше проступила вывеска.")
		} else {
			g.say("За струёй проступил нижний порог. Ещё раз передайте ноту в обратную сторону.")
		}
	})
}
