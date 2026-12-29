package game

import "strings"

func (b *Battle) gifted(i int) bool { return either(i == 0, b.Gift1, b.Gift2) > 0 }
func (b *Battle) useGift(i int) {
	if i == 0 {
		b.Gift1 = 1
	} else {
		b.Gift2 = 1
	}
}
func isGift(h string) bool { return strings.HasPrefix(h, "gift") || h == "echo" }
func (s *screen) cargoGift() {
	g := s.g
	i := s.Seat
	if g.W["gift"+num(i)] != 0 {
		return
	}
	hint := giftText[s.Hero][0] + ". Один раз за ночь."
	label := map[string]string{"Y": "Петля", "I": "Отголосок", "L": "Ремень", "S": "Свести борта", "D": "Вызвать отклик", "M": "Силуэт", "Z": "Пыльца", "G": "Клин"}[s.Hero]
	switch s.Hero {
	case "S", "L", "D":
		s.pick("gift"+s.Hero, label, hint)
	case "G", "I":
		if g.Round != 1 {
			return
		}
		fallthrough
	case "Y", "M", "Z":
		for j, n := range edges {
			s.pick("gift"+s.Hero+num(j), label+" · "+n, hint)
		}
	}
}

func (s *screen) stagGift() {
	g := s.g
	i := s.Seat
	b := &g.Fight
	if b.gifted(i) {
		return
	}
	p := b.Positions[i]
	on := func(x, y int) bool { return p == cell(x, y) }
	j := either(p.X == 2, 0, 1)
	offered := false
	switch s.Hero {
	case "Y":
		offered = (on(2, 2) || on(4, 2)) && b.Locks[j] == 1 && g.W["passloop"] == 0 && g.W["looped"] == 0
	case "I":
		offered = on(2, 2) && g.Round == 1
	case "L":
		offered = on(3, 2) && g.Round == 1
	case "S":
		offered = p.Y == 2 && b.Positions[1-i].Y == 2 && dist(p, b.Positions[1-i]) == 2
	case "D":
		offered = (on(2, 1) || on(5, 1)) && b.Locks[j] == 1
	case "M":
		offered = on(4, 2)
	case "Z":
		offered = true
	case "G":
		offered = on(3, 2) && b.Chain > 0
	}
	if offered {
		s.pick("gift", "Дар · "+giftName(s.Hero), giftText[s.Hero][1]+". Один раз за ночь.")
	}
}
func giftName(hero string) string {
	return map[string]string{"Y": "ловчая петля", "I": "отголосок", "L": "переброс ремня", "S": "пустая рама", "D": "пауза", "M": "чужая тень", "Z": "пыльца", "G": "клин"}[hero]
}

func (b *Battle) stagGifts(g *Game, i int, guard *[2]bool) {
	b.useGift(i)
	p := b.Positions[i]
	j := either(p.X == 2, 0, 1)
	switch g.Heroes[i] {
	case "Y":
		b.Locks[j] = 2
	case "I":
		b.Delay[j]++
	case "L":
		b.LeftMiss = true
	case "S":
		other := b.Positions[1-i]
		if dist(p, other) == 2 && other.Y == 2 && p.Y == 2 {
			b.Positions[1-i] = cell((p.X+other.X)/2, 2)
		}
	case "D":
		b.BlockUntil[j] = g.Round + 1
	case "M":
		b.BlockUntil[1] = g.Round + 1
	case "Z":
		guard[i] = true
	case "G":
		b.Wedge = g.Round + 1
	}
}

func (s *screen) collectorGift() {
	g := s.g
	b := g.Fight
	i := s.Seat
	if b.gifted(i) || s.Hero == "Y" && (g.W["passloop"] != 0 || g.W["looped"] != 0) {
		return
	}
	if s.Hero == "Z" {
		for j, l := range edges {
			s.pick("gift"+num(j), "Пыльца · "+l, giftText["Z"][2])
		}
		return
	}
	s.pick("gift", "Дар · "+giftName(s.Hero), giftText[s.Hero][2]+". Один раз за ночь.")
}
