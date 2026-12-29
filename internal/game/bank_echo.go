package game

// The small ring at the mill and a spent combat gift are different facts.
// Softly replaying a stored sound does not occupy a new slot. In a battle
// even the inventory must reflect the executed turn, not a pending order.
func (g *Game) keptKnock() bool {
	i := g.side("I")
	if g.Facts["ivaRing"] != "keep" || g.W["gift"+num(i)] != 0 {
		return false
	}
	return (g.Node != "R03" && g.Node != "B03" && g.Node != "B04") || !g.Fight.gifted(i)
}

// A private comparison at the quay. Who heard which version is distinct
// from what is in Iva's hand later at the chapel.
func (s *screen) firstCup() {
	g, i := s.g, s.Seat
	if g.Facts["riverHeard"] != "" {
		return
	}
	if !g.keptKnock() {
		s.personal("loose", "Качнуть дужку кружки", "В руке остался только свой стук.", panel, func() {
			g.note(i, "Ударила один раз. Дужка дрогнула после. Отсюда уже не разобрать, что было у колеса.")
		})
		return
	}
	switch g.W["ringTest"] {
	case 0:
		s.personal("cup", "Приложить стук к кружке", "Тихая проба. Слышишь только ты.", panel, func() {
			g.W["ringTest"] = 1
			g.note(i, "Два. Пауза. Третий со скрежетом. А когда я уже отпустила, ещё разок, потише. Рута с другого берега машет мне напёрстком.")
		})
	case 1:
		s.personal("clamp", "Придержать дужку", "Повторить в ладонь.", panel, func() {
			g.W["ringTest"] = 2
			g.note(i, "Три. Дужка упёрлась в палец. С берега кричат «Ив, и мне дай послушать!».")
		})
	case 2:
		s.personal("singThree", "Руте · зажать дужку", "Услышит три. Отголосок останется с тобой.", panel, func() {
			g.Facts["riverHeard"] = "three"
			g.note(i, "Три раза за водой качнулся напёрсток. На четвёртый Рута распрямила палец.")
		})
	}
	if g.W["ringTest"] > 0 {
		s.personal("singExtra", "Руте · отпустить дужку", "Она услышит и поздний звон. Сможешь ли потом объяснить?", panel, func() {
			g.Facts["riverHeard"] = "extra"
			g.note(i, "Рута показала мне четыре пальца. Дужка всё ещё ходит.")
		})
		s.personal("later", "Попросить Руту подождать", "В часовне. Если донесёшь.", panel, func() {
			g.Facts["riverHeard"] = "later"
			g.note(i, "«Ну смотри. А то вот так всё до завтра». Напёрсток пропал в рукаве.")
		})
	}
}

// Only a gesture Ruta actually heard may be corrected. Scratch marks can
// be withdrawn while the board is on the sill. Leaving closes the matter.
func (s *screen) chapelCup() {
	g, i := s.g, s.Seat
	extra := g.Facts["riverHeard"] == "extra"
	switch g.Facts["riverCup"] {
	case "old", "loose", "unsure", "erased":
		return
	case "claim":
		s.Text = "Рута провела три черты. «Тогда вот здесь, пока я опять не забыла». Стилус лёг ручкой к тебе."
		s.personal("cut", "Начертить четвёртую", "Пока дощечка здесь, можно стереть.", panel, func() {
			g.Facts["riverCup"] = "four"
			g.note(i, "В последней черте застряла щепка. Подцепила ногтем, а щепка только глубже вошла.")
		})
		s.personal("stop", "Вернуть стилус", "Признать, что сверить уже нечем.", panel, func() {
			g.Facts["riverCup"] = "unsure"
			g.note(i, "«А остальные три мне тоже надо самой проверять?» Рута прячет стилус.")
		})
		return
	case "four":
		s.Text += " Три тонких зарубки и одна в щепках. У двери Рута перенесёт их на дерево."
		s.personal("erase", "Соскоблить последнюю черту", "Сказать Руте про дужку. Останется след от стилуса.", panel, func() {
			g.Facts["riverCup"] = "erased"
			g.note(i, "«А остальные три мне тоже надо самой проверять?» На месте четвёртой теперь две маленькие занозы.")
		})
		return
	}
	if g.keptKnock() {
		if g.W["cupAgain"] == 0 {
			s.personal("replay", "Приложить стук к напёрстку", "Дать Руте услышать железное кольцо без кружки.", panel, func() {
				g.W["cupAgain"] = 1
				g.note(i, "Рута повторила все три движения."+either(extra, " Чуть помолчала и добавила четвёртое сама.", " Напёрсток остался у подбородка."))
			})
		} else {
			s.personal("compare", "Переложить на кружку", "Сперва отпустить, потом придержать дужку.", panel, func() {
				g.Facts["riverCup"] = "old"
				g.note(i, either(extra, "«Так вот чей четвёртый».", "«Одно кольцо, а сколько рук».")+" Дужка бьёт, только если её отпустить. На напёрстке стуков три.")
			})
		}
		return
	}
	if extra {
		s.Text += " «Ив, я про железку под настилом. Там четвёртый был?» Рута добавила один удар напёрстком."
		s.personal("claim", "«Четыре. Я сама считала»", "Старого стука у тебя уже нет.", panel, func() { g.Facts["riverCup"] = "claim" })
		s.personal("unsure", "«Сейчас не проверю»", "Рута оставит место пустым.", panel, func() {
			g.Facts["riverCup"] = "unsure"
			g.note(i, "«Ещё бы по разу помнили, а то при каждом рассказе по-новому». Стилус лёг поперёк дощечки.")
		})
	}
	s.personal("handle", "Показать Руте люфт дужки", "Свой стук сегодня. Сверить с прежним уже нельзя.", panel, func() {
		g.Facts["riverCup"] = "loose"
		g.note(i, "Палец убираю, и дужка отвечает сама."+either(extra, " «А я уж четвёртый на дереве резать собралась».", " Рута придержала её напёрстком.")+" Прежнего стука у меня больше нет.")
	})
}
