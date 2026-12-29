package game

// Release is scoped to one tower attempt. The catching turn, the answering
// turn and the end of the hold are all distinct, including after a reload.
const (
	latchFree = iota
	heelHeld
	forkArmed
	touchArmed
	latchSpent
)

// Both can find the soundless copy. Only Iva with a completed lesson can
// separate the chair scraping in it without first comparing both grates.
// The other seat gets a clue only if its discoverer points to the grating.
func (s *screen) riverProbe() {
	g, i := s.g, s.Seat
	k := "grateProbe" + num(i)
	s.World["probeLeft"] = g.W[k] & 1
	s.World["probeRight"] = g.W[k] >> 1
	s.World["gratePoint"] = g.W["gratePoint"]
	if g.W["gratePoint"] != 0 {
		return
	}
	if g.W[k] == 3 {
		s.add("pointGrate", "Указать на левую решётку", "Показать спутнику только место говорящей меди.", panel, func() {
			g.W["gratePoint"] = 1
			g.say("Слева говорит медь. У настоящей защёлки справа каждое звено трогает соседнее.")
		})
		return
	}
	if s.Hero == "I" && g.Facts["lesson"] == "1" {
		s.personal("room", "Отделить скрип стула", "Как учил Еремей. Никакой замены в ладони.", panel, func() {
			g.W[k] = 3
			g.note(i, "Между ударами у левой решётки ножка стула дважды цепляется за сучок. Здесь и сесть негде. Слева копия.")
		})
	}
	for j, label := range []string{"Коснуться левой скобы", "Коснуться правой скобы"} {
		if g.W[k]&(1<<j) != 0 {
			continue
		}
		s.personal("grate"+num(j), label, "Проба без движения рычага. Не расходует ход.", panel, func() {
			g.W[k] |= 1 << j
			g.note(i, either(j == 0, "Слышу удар, а пальцы не дрогнули. Вдоха нет.", "Решётка дрожит чуть раньше удара. Шевельнулась и соседняя скоба."))
		})
	}
}

func (s *screen) reachLatch() {
	g, b := s.g, s.g.Fight
	s.World["heel"] = either(b.Release == heelHeld, 1, 0)
	s.World["pawl"] = either(b.Release == forkArmed || b.Release == touchArmed, 1, 0)
	if b.Release == heelHeld {
		if s.Hero == "Y" {
			s.pick("anchor", "Остаться на зубце", "Держать цепь до конца этого хода. Любое другое действие освободит её.")
		}
		s.Text += " На зубце каблук Яра. Если он останется, Ива может одна подменить петлю под знакомую тягу."
	}
	if b.Release == forkArmed || b.Release == touchArmed {
		s.Text += " Собачка повторит движение сама. Обе руки свободны. Один из вас может подменить петлю под знакомую тягу."
	}
	if s.Hero == "Y" {
		if g.Story.Choice(2) == "L" && b.Release == latchFree {
			s.pick("heel", "Встать каблуком на зубец", "Удержать обе цепи сейчас. Можно остаться ещё на один ход, но уйдёшь — отпустишь.")
		}
		return
	}
	if b.gifted(s.Seat) || b.Release == latchSpent || b.Release == heelHeld || g.Round >= 5 {
		return
	}
	s.Hint = either(g.Facts["riverReach"] == "save", "Собиралась беречь ладонь. Могу передумать.", "Вот и собачка. Примерилась ещё у колеса.")
	if g.keptKnock() {
		s.Hint += " Новый отголосок вытеснит стук кольца."
	}
	if g.Story.Choice(2) == "R" {
		s.pick("prong", "Подхватить вилкой через решётку", "С соседнего места, вне удара. Отголосок удержит цепь в следующий ход. Дар уйдёт.")
	} else {
		s.pick("touch", "Дотянуться рукой сбоку", "Выйду под удар. Яру нужно прикрыть меня или встать на зубец. Повтор на следующий ход займёт отголосок.")
	}
}

// Apply this to the copy used by the normal battle preview. Never write to
// Facts here. A rejected plan cannot cost a gift or teach the Collector.
func (b *Battle) catchLatch(g *Game, x *echoStep) string {
	yar, iva := g.side("Y"), g.side("I")
	held := func() {
		x.guarded = [2]bool{true, true}
	}
	switch b.Release {
	case heelHeld:
		b.Release = latchSpent
		if g.Hands[yar] == "anchor" {
			held()
			x.swap = g.Hands[iva] == "switch"
			return "Цепь на зубце, обе доски целы. "
		}
		return "Яр сойдёт с зубца. Цепь свободна. "
	case forkArmed, touchArmed:
		b.Release = latchSpent
		held()
		x.swap = g.Hands[yar] == "switch" || g.Hands[iva] == "switch"
		return "Собачка поймает обе цепи. "
	}
	switch g.Hands[iva] {
	case "prong":
		b.useGift(iva)
		b.Release = forkArmed
		return "Вилка достанет с соседнего места. Следующий ход без удара. "
	case "touch":
		x.shown[iva] = true
		if g.Hands[yar] != "guard" && g.Hands[yar] != "heel" {
			return "Без опоры пальцы соскользнут. Дар останется. "
		}
		if g.Hands[yar] == "heel" {
			held()
		}
		b.useGift(iva)
		b.Release = touchArmed
		return "Ива возьмёт движение ладонью. Следующий ход без удара. "
	}
	if g.Hands[yar] == "heel" {
		held()
		b.Release = heelHeld
		return "Каблук поймает цепь под обеими досками. "
	}
	return ""
}

func (b *Battle) latchPositions(g *Game) {
	for i, h := range g.Hands {
		switch h {
		case "heel", "anchor":
			b.Positions[i] = cell(4, 4)
		case "prong":
			b.Positions[i] = cell(6, 5)
		case "touch":
			b.Positions[i] = cell(6, 4)
		}
	}
}
