package game

func (s *screen) threshold(next int) {
	g, w, i := s.g, s.g.W, s.Seat
	away := g.Facts["morningLeader"] == "kids"
	unknown := g.Facts["ending"] == "loss"
	s.World["fieldDoor"] = 1
	s.World["fieldSupport"] = w["doorWeight"]
	s.World["fieldGlove"] = w["doorGlove"]
	s.World["fieldAway"] = either(away, 1, 0)
	s.Goal = "У стены на козлах дверь в пробной раме."
	if w["saidMeasure0"] != 0 || w["saidMeasure1"] != 0 {
		s.Text += " У Бора под мышкой доска с двумя чертами. На ней детским почерком «до руки»."
	}
	door := cell(3, 3)
	if w["doorWeight"] != 0 && w["doorGlove"] == 0 {
		door = panel
	}
	s.both("door", "Открыть дверь", "Хозяйка и возница закончат пробу, если мы пойдём к столу.", door, func() {
		g.award("door")
		g.Step = next
		tail := "Хозяйка с возницей вынули нижнюю чеку. Теперь дверь можно снять без молотка."
		if w["doorGlove"] != 0 {
			tail = "Чека звякнула о дно ведра. Малыш сам повесил рукавицу сушиться."
		}
		if w["wall"] != 0 {
			tail += " Из-под побелки проступила вчерашняя лесенка. Над ней свежая зарубка."
		} else {
			tail += " На обороте новой доски свежая детская зарубка."
		}
		if !away {
			tail += " Хозяйка подписала под ней «Нюра»."
		}
		g.say(tail)
	})
	if w["doorGlove"] != 0 {
		s.Goal = "Дверь на одной верхней петле. Можно открыть."
	} else if w["doorWeight"] == 0 {
		s.add("braceDoor", "Подпереть дверь плечом", "Принять вес новой рамы.", cell(3, 4), func() {
			w["doorWeight"] = i + 1
			g.say(either(away, "На дужке ведра сохнет рукавица. Нюра ещё на плоту. Малыш встал на цыпочки.", "Хозяйка намочила рукавицу. Кольцо дошло Нюре до запястья. Она сняла рукавицу и отдала самому маленькому. «Я с той весны выросла»."))
		})
	} else if w["doorWeight"] != i+1 {
		s.add("giveGlove", "Дать малышу продеть руку", "Пока кто-то держит полотно.", cell(4, 4), func() {
			w["doorGlove"] = 1
			g.say("Малыш сжал кулак в мокрой рукавице. Чека вышла. Верхняя петля качнулась в открытом крюке." + either(unknown, " Тот, чьего имени не помню, всё ещё держит дверь.", ""))
		})
	} else {
		s.Goal = "Поддерживаю дверь." + either(away, " Рукавица на дужке ведра. Нюра ещё на плоту.", " Малыш ждёт.")
	}

}
