package game

// The gate is a real detour. A shoulder under the bar allows the direct
// crossing. When the gate swings shut its threshold stays on the west deck,
// so a player standing on it can step back. The wet way is always open.
func (g *Game) saltWalk() []Point {
	walk := make([]Point, 0, 70)
	for y := 2; y <= 8; y++ {
		for x := 1; x <= 10; x++ {
			if x == 6 && y <= 6 && y != 4 {
				continue
			}
			if x == 6 && y == 4 && g.W["saltBrace"] == 0 && g.Pos[0] != cell(x, y) && g.Pos[1] != cell(x, y) {
				continue
			}
			if x == 9 && (y == 5 || y == 6) {
				continue
			}
			walk = append(walk, cell(x, y))
		}
	}
	return walk
}

func (g *Game) marketCall() string {
	switch g.Facts["call"] {
	case "whistle":
		return "тонкий свист с коротким обрывом"
	case "laugh":
		return "тихий смешок на вдохе"
	}
	return "стук ложки о край кружки"
}

func (s *screen) saltChapel() {
	g := s.g
	if g.W["spoon"] != 0 {
		return
	}
	s.Text += " Еремей у ограды. С его ладони на край кружки соскользнул медный лепесток."
	s.add("spoon", "Подставить вторую ложку", "Забрать свою медь. Торг уже закрыт.", cell(3, 4), func() {
		g.W["spoon"] = 1
		g.say("Еремей накрыл сдачу тёплой ладонью. Снова " + g.marketCall() + ". «И ведь ни одной ночи мне от вас покоя».")
	})
}

func (s *screen) saltMorning() {
	w := s.g.W
	switch {
	case w["saltFriday"] != 0:
		s.Text += " В щели ворот туда-сюда ездит дощечка. Сегодня наружу смотрит «пятница»."
	case w["saltBar"] != 0 && w["saltCleared"] == 0:
		s.Text += " У ворот высоко подвешено ведро. Тянутся за ним теперь вдвоём."
	case w["sled"] == 1:
		s.Text += " Старик в окне выбивает последний городок, откинув клюшку через плечо."
	case w["sled"] == 2 || w["saltVisited"] != 0:
		s.Text += " Со склона летят снежные брызги. «Варь, я ж тебе говорил, на правом заносит!»"
	}
}

func (g *Game) saltRestoreCall() {
	if g.Mode == "night" && g.W["spoon"] == 0 {
		g.W["spoon"] = 1
		g.say("«Эй, сдачу!» Еремей продел лепесток в ушко ложки и сунул обе в карман у двери. Из кармана ещё раз донёсся " + g.marketCall() + ".")
	}
}
