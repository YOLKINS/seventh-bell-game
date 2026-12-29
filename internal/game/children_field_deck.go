package game

// Two narrow approaches to the stakes. The same missing span at (6,6)
// affects both sides of the crossing until the clamps actually go in. A
// player can walk round the gap; that is not a handrail for seven children.
func (g *Game) kidDeck() []Point {
	switch g.Node {
	case "R01", "R09", "R10", "R12", "R13":
	case "C06":
		if g.W["children"] != 0 {
			return nil
		}
	default:
		return nil
	}
	out := make([]Point, 0, 55)
	for y, row := range []string{
		".========.",
		".========.",
		"..======..",
		".===.====.",
		".====x===.",
		".========.",
		"...====...",
	} {
		for x, c := range row {
			if c != '.' && (c != 'x' || g.W["broken"] == 0 || g.W["patch"] != 0) {
				out = append(out, cell(x+1, y+2))
			}
		}
	}
	return out
}

func (g *Game) holdingKidSign(i int) bool {
	return (g.Node == "R09" && g.W["kidGrip"] == i+1) ||
		((g.Node == "R09" || g.Node == "R12") && g.W["marker"] == i+1) ||
		((g.Node == "R13" || g.Node == "C06") && g.W["kidTrail"] == i+1)
}

// A simple wave grants permission. An explicit direction can contradict
// the fixed landmark the children already know, even after relighting it.
func (g *Game) kidBearing() int {
	w := g.W
	if w["kidLesson"] != 0 || w["kidMoved"] != 0 || w["show"] != 0 || w["kidReply"] == hullSide {
		return hullSide
	}
	return smokeSide
}

const lampInHand = 3

func (g *Game) kidLamp(stage int) int {
	w := g.W
	switch {
	case w["kidGrip"] != 0 || w["kidTrail"] != 0:
		return lampInHand
	case stage == 1 || w["kidMoved"] != 0:
		return hullSide
	default:
		return smokeSide
	}
}

func (s *screen) carryLamp() {
	g, w := s.g, s.g.W
	s.describe("Горячая дужка", "За огнём потянулась тень. Пальцы Нюры на поручне всё ещё неподвижны.", "Если перевесить фонарь, Стана успеет уйти.")
	if w["kidGrip"] == s.Seat+1 {
		s.add("putLampBack", "Вернуть под дымник", "Спутник ещё не принял дужку.", cell(7, 4), func() {
			w["kidGrip"] = 0
			g.say("Железо звякнуло под дымником. Нюра не двинулась.")
		})
		return
	}
	s.add("catchLamp", "Принять у белого носа", "Под дымником погаснет свет. Вброд уже не успеем.", cell(4, 4), func() {
		w["kidGrip"], w["kidMoved"], w["late"] = 0, 1, 1
		g.say("Мы сели по обе стороны сваи. Над белым носом качаются две рыбы на стекле. К тому времени под дымником уже никого.")
	})
	s.add("declineLamp", "Попросить повесить обратно", "Оставить всё на месте.", panel, func() {
		w["kidGrip"] = 0
		g.say("Фонарь вернулся на дужку. Младший дует на обожжённые пальцы старшей.")
	})
}
