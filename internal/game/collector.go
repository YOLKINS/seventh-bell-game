package game

func echoName(e string) string {
	if e == "HC" {
		return "крюк → цепь"
	}
	if e == "CH" {
		return "цепь → крюк"
	}
	if e == "L" {
		return "левая доска −4"
	}
	if e == "" {
		return "смотрит на руки"
	}
	return "удар по обеим доскам"
}
func (s *screen) collector() {
	g := s.g
	i := s.Seat
	b := &g.Fight
	left := g.W["hookSeat"]
	side := i ^ left
	s.World["echo"] = either(b.Echo == "", 0, 1)
	s.describe("Сборщик · "+num(g.Round)+"/5", "За тумбой безопасно. Он выучит повтор двух рабочих рук по порядку. Сейчас · "+echoName(b.Echo)+". Скобы "+num(b.Locks[0])+"/3, "+num(b.Locks[1])+"/3. Последний виток только с одной стороны за ход.", "")
	if b.Echo == "CH" {
		s.Text += " Перехлёст у столба " + num(b.Chain) + "/2."
	}
	if b.Shut[i] != g.Round && b.Shut[i] != 6 {
		s.pick("work", either(side == 0, "Подвести крюк", "Натянуть цепь"), "На доске. Сначала крюк, потом цепь поднимут ухо.")

		if b.Locks[side] < 3 {
			s.pick("turn", "Виток · "+edges[side]+" зажим", "Третий снимет зажим. На доске.")
		}
	} else if b.Shut[i] == 6 {
		s.pick("remove", "Вынуть клин", "Открыть рабочую доску.")
	}
	s.pick("switch", either(side == 0, "Подвести правое кольцо", "Отвести петлю"), "Вместе из-за тумб. Нужна чужая тяга крюка, затем цепи.")
	s.pick("guard", "Прикрыть соседа", "Уйти за тумбу и поставить распорку со стороны спутника.")
	s.pick("hide", "Укрыться", "За тумбу, вне полосы удара.")
	if side == 0 && b.Chain == 0 {
		s.pick("flip", "Перевернуть ухо", "Первый шаг перехлёста. Нужна натянутая цепь.")
	}
	if side == 1 && (b.Chain == 1 || g.pair() == "MG" && b.Echo == "CH") {
		s.pick("wrap", "Завести трос за столб", "Обратный порядок поднимет ухо. На доске.")
	}
	if g.yi() {
		s.riverProbe()
		s.reachLatch()
	}
	s.collectorGift()
	s.tactics()
	if !s.pairReady() {
		return
	}
	if g.Hands[0] != "" && g.Hands[1] != "" {
		_, _, _, msg := collectorTurn(g)
		s.Text += "\n" + msg
	}
	s.resolve(func() { g.turn(collectorTurn) })
}
func collectorTurn(g *Game) (Battle, int, string, string) {
	b := g.Fight
	hp := g.HP
	left := g.W["hookSeat"]
	x := echoStep{strength: [2]int{4, 4}, swap: g.Hands == [2]string{"switch", "switch"}}
	if b.Echo != "" {
		x.hits[left] = 1
		if b.Echo != "L" {
			x.hits[1-left] = 1
		}
	}
	if b.Pending > 0 {
		b.turnLock(b.Pending - 1)
		b.Pending = 0
	}
	signature := ""
	last := false
	for _, i := range []int{b.First, 1 - b.First} {
		j := i ^ left
		switch g.Hands[i] {
		case "work":
			x.code[i] = either(j == 0, "H", "C")
			x.shown[i] = true
		case "turn":
			x.shown[i] = true
			if b.Locks[j] == 2 && last {
				break
			}
			if b.Double[i] && b.Locks[j] < 2 {
				b.Locks[j] = 2
				b.Double[i] = false
			} else {
				b.Locks[j]++
			}
			if b.Locks[j] == 3 {
				last = true
			}
			x.code[i] = either(j == 0, "L", "R")
		case "remove":
			b.Shut[i] = 0
		case "guard":
			x.guarded[1-i] = true
		case "wrap":
			if b.Chain == 1 {
				b.Chain = 2
			}
			x.shown[i] = true
		}

	}
	b.collectorArts(g, &x)
	b.collectorPair(g, &x)
	tool := ""
	if g.yi() {
		tool = b.catchLatch(g, &x)
	}
	for _, i := range []int{b.First, 1 - b.First} {
		b.Positions[i] = cell(3+(i^left)*4, either(x.shown[i], 4, 6))
		if !x.omit[i] {
			signature += x.code[i]
		}
	}
	if x.fake != "" {
		signature = x.fake
	}
	if g.yi() {
		b.latchPositions(g)
	}
	if b.Locks == [2]int{3, 3} {
		return b, hp, "B05", "Последний зажим снят до удара. Язык свободен."
	}
	if g.Hands[left] == "flip" && g.Hands[1-left] == "work" {
		b.Chain = 1
		if g.Story.Helped("G") {
			x.guarded[1-left] = true
		}
	}
	if b.Echo != "" {
		if x.swap && (b.Echo == "HC" || b.Echo == "CH" && b.Chain == 2) {
			return b, hp, "B05", "Петля подменена. Сборщик выдернет язык сам."
		}
		hp = b.echoAttack(g, &x)
	}
	if hp <= 0 || g.Round == 5 {
		return b, max(hp, 0), "B04", either(hp <= 0, "Стойкость иссякнет.", "Язык останется у него.") + " Можно сменить план."
	}
	// Only executed pairs of working actions are retained. Once learned, the
	// attack is fixed. Mixed steps cannot erase it or supply an older secret.
	if b.Echo == "" {
		if len(signature) == 2 {
			for _, v := range b.History {
				if signature == v {
					b.Echo = signature
				}
			}
			b.History[g.Round-1] = signature
			b.Previous = signature
		}
		if g.Round >= 3 && b.Echo == "" {
			b.Echo = either(b.Previous == "", "L", b.Previous)
		}
	}
	msg := tool + "После хода · " + num(hp) + ". "
	if b.Echo != "" {
		msg += "Дальше · " + echoName(b.Echo) + "."
	} else if signature == "CH" {
		msg += "Ухо останется пустым."
	} else if signature == "HC" {
		msg += "Ухо поднимется."
	}
	if b.Pair == 3 {
		msg += either(b.PairUsed != 0, " Связка сработает.", " Связка не сложится, останется на потом.")
	}
	return b, hp, "", msg
}
