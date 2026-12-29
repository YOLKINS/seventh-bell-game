package game

import "seventhbell/internal/story"

func (s *screen) pick(id, label, hint string) {
	g := s.g
	i := s.Seat
	if id == g.Hands[i] {
		label = "✓ " + label
	}
	s.add(id, label, hint, panel, func() { g.Hands[i] = id; g.HandLabels[i] = label; g.Ready = [2]bool{} })
}
func (s *screen) resolve(f func()) {
	g := s.g
	i := s.Seat
	a, b := g.HandLabels[0], g.HandLabels[1]
	if a == "" {
		a = "…"
	}
	if b == "" {
		b = "…"
	}
	s.Goal = story.Name(g.Heroes[0]) + " · " + a + "   /   " + story.Name(g.Heroes[1]) + " · " + b
	if g.Hands[i] == "" || g.Hands[1-i] == "" {
		if g.Hands[i] != "" {
			s.Waiting = true
		}
		return
	}
	label := either(g.Ready[i], "Снять готовность", "Подтвердить ход")
	if g.Ready[1-i] {
		label = "Выполнить оба действия"
	}
	s.add("ready", label, "Если кто-то передумает, подтвердите новый план вместе.", panel, func() {
		g.Ready[i] = !g.Ready[i]
		if g.Ready[0] && g.Ready[1] {
			f()
			g.resetPlan()
		}
	})
}

func (s *screen) hounds() {
	g := s.g
	w := g.W
	i := s.Seat
	s.describe("Сушильня · "+num(g.Round), "Две гончие из старой шерсти. Каждая тянется к звуку своей катушки на два хода, тележка отвлечёт на один. Уведите обеих от рамы, затем откройте обе ручки.", "")
	if g.Step == 1 {
		s.Text = either(w["rope"] == 1, "Псы вцепились каждый в своё колесо. В сухом проходе осталась целая верёвочная дорожка.", "Псы слились в тяжёлую мокрую тень. Верёвка лопнула. Раму придётся обойти снизу.")
		s.next("work", "К шестам", "", "M07", panel)
		return
	}
	s.Text += "\n" + either(i == 0, "Ваш ряд наверху.", "Ваш ряд внизу.")
	for j, r := range []string{"Верх", "Низ"} {
		s.Text += "  " + r + " · " + either(w["dog"+num(j)] == 1, "занят", "свободен") + either(w["latch"+num(j)] == 1, ", открыто", "")
	}
	s.pick("spool", "Крутить катушку", "Приманка ещё на следующий ход.")
	s.pick("cart", "Выкатить тележку", "Пока держу её, сосед откроет ручку.")
	s.pick("open", "Открыть ручку", "На следующий ход храповик её запомнит.")
	s.resolve(func() {
		live := true
		for k, h := range g.Hands {
			key := "dog" + num(k)
			if h == "open" && w[key] == 0 {
				live = false
			}
			w[key] = either(h == "spool", 1, 0)
		}
		if live {
			for k, h := range g.Hands {
				if h == "open" {
					w["latch"+num(k)] = 1
				}
			}
			if w["latch0"]+w["latch1"] == 2 {
				w["rope"] = 1
				g.Step = 1
				g.award("rope")
			}
		} else if g.Hands[0] == "open" && g.Hands[1] == "open" {
			g.Step = 1
		} else {
			g.say("Одна из голов вернулась на середину. Держите обеих в стороне.")
		}
		g.Round++
	})
	s.depart("detour", "Мокрая лестница", "Дорожка останется гончим.", "M07", panel)
}
