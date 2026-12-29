package game

import (
	"fmt"
	"seventhbell/internal/story"
)

func grid(p Point) string { return string(rune('A'+p.X)) + num(p.Y+1) }
func dist(a, b Point) int { return abs(a.X-b.X) + abs(a.Y-b.Y) }
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
func (b *Battle) strike(g *Game, i, power int, guard bool) int {
	if guard {
		return 0
	}
	if b.Braking == 1 && dist(b.Positions[g.W["brake"]-1], b.Positions[i]) <= 1 {
		b.Braking = 2
		return 0
	}
	if g.W["vest"] == i+1 && b.VestWet == 0 {
		b.VestWet = 1
		return max(0, power-3)
	}
	return power
}
func (s *screen) tactics() {
	g := s.g
	b := &g.Fight
	i := s.Seat
	if g.W["brake"] == i+1 && b.Braking < 2 {
		s.add("brake", either(b.Braking == 1, "✓ Тормоз · снять", "Добавить тормоз"), "Этот ход, у себя или у соседа. Не занимает руку.", panel, func() { b.Braking = 1 - b.Braking; g.Ready = [2]bool{} })
	}
	if b.PairUsed == 0 && !g.yi() {
		name, _ := g.Story.PairMove()
		desc := pairText[g.pair()][either(g.Node == "R03", 0, 1)]
		if name != "" {
			bit := 1 << i
			label := either(b.Pair&bit != 0, "✓ ", "") + name + either(b.Pair&(1<<(1-i)) != 0, " · ждут вас", "")
			s.add("pair", label, desc+" Согласовать на обоих экранах. Раз за ночь.", panel, func() { b.Pair ^= bit; g.Ready = [2]bool{} })
		}
	}
	s.add("order", "Первым · "+story.Name(g.Heroes[b.First])+" ⇄", "Поменять порядок исполнения рук.", panel, func() { b.First = 1 - b.First; g.Ready = [2]bool{} })
}
func (g *Game) turn(action func(*Game) (Battle, int, string, string)) {
	b, hp, node, msg := action(g)

	b.Pair = 0
	if b.Braking == 1 {
		b.Braking = 0
	}
	g.Fight = b
	if g.yi() && g.Node == "B03" {
		if b.gifted(g.side("I")) {
			g.Facts["riverGift"] = "spent"
		}
		switch b.Release {
		case heelHeld:
			g.Facts["riverTool"] = "heel"
		case forkArmed:
			g.Facts["riverTool"] = "fork"
		case touchArmed:
			g.Facts["riverTool"] = "touch"
		}
	}
	g.HP = hp
	g.Pos = b.Positions
	g.say(msg)
	if node == "" {
		g.Round++
		return
	}
	if node == "R02" {
		g.HP = 8
		g.Fight = Battle{}
		g.enter(node)
		return
	}
	if node == "B04" {
		g.enter(node)
		return
	}
	g.W["wet"] = b.VestWet
	g.W["paired"] = b.PairUsed
	g.W["gift0"] = b.Gift1
	g.W["gift1"] = b.Gift2
	if node == "R04" || node == "R05" {
		g.W["broken"] = either(node == "R05", 1, 0)
		g.W["salt"] = b.Salt
		g.W["quiet"] = b.Saved
		if b.Route {
			g.W["show"] = 1
		}
		if b.Crossing {
			g.W["oneCrossing"] = 1
		}
		g.award("stag")
	}
	if node == "B05" {
		g.award("bell")
	}
	g.enter(node)
}

func (s *screen) stagPlan() {
	g := s.g
	i := s.Seat
	b := &g.Fight
	p := b.Positions[i]
	s.World["plan_x"] = p.X
	s.World["plan_y"] = p.Y
	if g.Round > 1 && g.Story.Helped("Z") {
		s.Hint = "Пыльца Златы на месте прошлого замаха · " + either(g.Round == 2 || g.W["delay"] == 1, "C3", "F2") + "."
	}
	before := *b
	before.Target = cell(5, 1)
	threat := s.stagDanger(before)
	if s.Hero == "I" && g.keptKnock() {
		s.Hint = "За движение защёлки отдам стук кольца. Руте останется показать дужку."
	}
	s.describe("Рогач · "+num(g.Round)+"/3 · "+threat,
		fmt.Sprintf("Шаг %s → %s. Спутник → %s. Замки C2 и F2 · %d/2, %d/2. Цепь C3 · %d/3, тормоз D3 · %d/2. Соль F3.", grid(g.Pos[i]), grid(p), grid(b.Positions[1-i]), b.Locks[0], b.Locks[1], b.Chain, b.Pin), "")
	for _, q := range s.Walk {
		if (dist(q, g.Pos[i]) > 1 && !g.farStep(i, q)) || q == b.Avoid && g.Round <= b.AvoidUntil || q == p || q == cell(2, 0) || q == cell(5, 0) || q == cell(0, 1) || q == cell(6, 1) {
			continue
		}
		s.add("step"+grid(q), either(q == g.Pos[i], "Остаться · ", "Шаг · ")+grid(q), "Затем выберите действие.", q, func() { b.Positions[i] = q; g.Hands[i] = ""; g.HandLabels[i] = ""; g.Ready = [2]bool{} })
	}
	for j, q := range []Point{cell(2, 1), cell(5, 1)} {
		if b.Locks[j] == 2 {
			continue
		}
		reach := g.W["line"] == i+1 && dist(p, q) == 2
		if reach && (p.X == q.X || p.Y == q.Y) && b.Positions[1-i] == cell((p.X+q.X)/2, (p.Y+q.Y)/2) {
			reach = false
		}
		if p == q || reach {
			s.pick("lock"+num(j), either(b.Locks[j] == 0, "Снять крышку ", "Штифт ")+grid(q), "Открыть оба замка до рывка.")
		}
	}
	if p == cell(2, 2) && b.Chain < 3 {
		s.pick("chain", []string{"Зацепить", "Натянуть", "Отпустить"}[b.Chain]+" · C3", "Отпускайте после взвода тормоза D3.")
	}
	if p == cell(3, 2) && b.Pin < 2 {
		s.pick("pin", either(b.Pin == 0, "Снять стопор", "Взвести тормоз")+" · D3", "Нужен до отпускания цепи на C3.")
	}
	if p == cell(5, 2) && g.Round == 1 {
		s.pick("salt", "Высыпать соль", "Открыть пряжку на шее зверя.")
		if g.W["passloop"] == 1 {
			s.pick("loop", "Набросить петлю", "Крюк не ударит по F2.")
		}
		if s.Hero == "I" && !b.gifted(i) {
			s.pick("echo", "Подхватить защёлку", "Отменить удар справа. Прежний отголосок исчезнет.")
		}
		if g.W["reserve"] == 1 {
			s.pick("float", "Спустить люльку", "Спокойная заводь на обратном пути.")
		}
	}
	s.pick("cover", "Прикрыть себя", "От цепи до четырёх.")
	if dist(p, b.Positions[1-i]) <= 1 {
		s.pick("other", "Прикрыть спутника", "Только с соседней доски.")
	}
	s.stagGift()
	s.tactics()
	if !s.pairReady() {
		return
	}
	for j, q := range b.Positions {
		if dist(q, g.Pos[j]) > 1 && !g.farStep(j, q) {
			s.Goal = "Второй шаг возможен только с согласованным приёмом. Вернитесь на клетку рядом."
			return
		}
	}
	if b.Positions[0] == b.Positions[1] {
		s.Goal = "Одну клетку вдвоём занять нельзя."
		return
	}
	if g.Hands[0] != "" && g.Hands[1] != "" {
		for j, h := range g.Hands {
			if h == "other" && dist(b.Positions[0], b.Positions[1]) != 1 {
				s.Goal = "До спутника не дотянуться. Смените защиту."
				return
			}
			if len(h) == 5 && h[:4] == "lock" {
				q := cell(either(h == "lock0", 2, 5), 1)
				r := b.Positions[j]
				if dist(q, r) == 2 && cell((q.X+r.X)/2, (q.Y+r.Y)/2) == b.Positions[1-j] && (q.X == r.X || q.Y == r.Y) {
					s.Goal = "На пути конца стоит спутник."
					return
				}
			}
		}
		preview, _, _, msg := stagTurn(g)
		s.Title = "Рогач · " + num(g.Round) + "/3 · " + s.stagDanger(preview)
		s.Text += "\n" + msg
	}
	s.resolve(func() { g.turn(stagTurn) })
}

func stagTurn(g *Game) (Battle, int, string, string) {
	b := g.Fight
	hp := g.HP
	guard := [2]bool{}
	msg := ""
	if g.Round == 1 {
		b.F3Occupied = b.on(cell(5, 2))
	}
	b.Target = cell(5, 1)
	for _, i := range []int{b.First, 1 - b.First} {
		switch g.Hands[i] {
		case "gift":
			b.stagGifts(g, i, &guard)
		case "lock0":
			b.Locks[0] = min(2, b.Locks[0]+1)
		case "lock1":
			b.Locks[1] = min(2, b.Locks[1]+1)
		case "pin":
			b.Pin++
		case "chain":
			if b.Chain == 2 && b.Wedge == g.Round {
				b.Pin = 2
			}
			if b.Chain == 2 && b.Pin < 2 && b.pairCode(g) == "YG" {
				b.Held = true
				b.Chain = 3
				break
			}
			if b.Chain == 2 && b.Pin < 2 {
				b.Chain = 0
				msg = "Без тормоза опора упадёт. "
			} else {
				b.Chain++
			}
		case "salt":
			b.Salt = 1
			msg = "Под цепью детская пряжка. "
		case "float":
			b.Saved = 1
		case "echo":
			if i == 0 {
				b.Gift1 = 1
			} else {
				b.Gift2 = 1
			}
			b.Block = 1
		case "loop":
			b.Block = 1
		case "cover":
			guard[i] = true
		case "other":
			guard[1-i] = true
		}
	}
	msg += b.stagPair(g, &guard)
	if b.Locks == [2]int{2, 2} {
		return b, hp, "R04", "Цепи сняты до рывка. Настил цел. Осталось " + num(hp) + "."
	}
	danger := b.threats(g)
	for i, p := range b.Positions {
		if power := danger.at(p); power > 0 {
			hp -= b.strike(g, i, power, guard[i])
		}
	}
	if g.Round == 3 {
		if b.Chain < 3 || b.Pin < 2 || g.W["shifted"] == 1 {
			return b, hp, "R02", msg + either(g.W["shifted"] == 1, "Опора на D1, зверь пройдёт мимо. ", "") + "Ворота снесёт. Повтор с берега."
		}
		for _, p := range b.Positions {
			if danger.at(p) == charge {
				hp = 0
			}
		}
		if hp > 0 {
			return b, hp, "R05", "Таран в D2 сорвёт цепи и настил. Осталось " + num(hp) + "."
		}
	}
	if hp <= 0 {
		return b, 0, "R02", "Столкновение. Повтор с берега."
	}
	return b, hp, "", msg + "Стойкость после хода · " + num(hp) + "."
}
