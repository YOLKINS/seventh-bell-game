package game

import "strings"

// Pair execution is authoritative in both the preview and the real turn.
// A failed setup leaves the clasp available. A retry restores the clasp.
func (s *screen) pairReady() bool {
	g := s.g
	if g.Fight.Pair == 3 {
		if isGift(g.Hands[0]) || isGift(g.Hands[1]) {
			s.Goal = "Личный дар и общий приём требуют разных ходов. Снимите один из них."
			return false
		}
	}
	return true
}
func (b *Battle) on(p Point) bool { return b.Positions[0] == p || b.Positions[1] == p }
func (b *Battle) pairCode(g *Game) string {
	if b.Pair == 3 {
		return g.pair()
	}
	return ""
}

func (b *Battle) stagPair(g *Game, guard *[2]bool) string {
	code := b.pairCode(g)
	if code == "" {
		return ""
	}
	r := g.Round
	first := b.First
	a, c := b.Positions[first], b.Positions[1-first]
	left := r == 1+b.Delay[0]
	right := r == 2+g.W["delay"]+b.Delay[1]
	target := either(left, cell(2, 2), cell(5, 1))
	free := func(p Point) bool { return !b.on(p) }
	used := false
	switch code {
	case "DG":
		for j, p := range []Point{cell(2, 1), cell(5, 1)} {
			if b.Locks[j] == 1 && min(dist(p, a), dist(p, c)) <= 1 {
				b.BlockUntil[j] = 3
				used = true
				break
			}
		}
	case "DM":
		if left || right {
			for x := 1; x <= 5; x++ {
				if free(cell(x, target.Y)) {
					used = true
					break
				}
			}
		}
	case "DZ":
		if b.on(cell(5, 2)) && dist(a, c) == 1 && b.Locks[1] == 0 {
			b.Locks[1] = 1
			used = true
		}
	case "ID":
		if left || right {
			b.Delay[either(left, 0, 1)]++
			used = true
		}
	case "IG":
		for j, q := range []Point{cell(2, 1), cell(5, 1)} {
			if b.Locks[j] == 1 && g.Fight.Locks[j] == 1 && free(q) && (g.Pos[0] == q || g.Pos[1] == q) {
				b.Locks[j] = 2
				used = true
				break
			}
		}
	case "IL":
		if b.Pin == 1 && min(dist(a, cell(3, 2)), dist(c, cell(3, 2))) == 1 {
			b.Pin = 2
			used = true
		}
	case "IM", "YL":
		for j, q := range []Point{cell(2, 1), cell(5, 1)} {
			if b.Locks[j] != 1 || !b.on(q) {
				continue
			}
			if code == "IM" && b.Locks[1-j] == 0 {
				b.Locks[1-j] = 1
				used = true
			}
			if code == "YL" && b.on(cell(3, 2)) {
				b.Locks[j] = 2
				used = true
			}
			if used {
				break
			}
		}
	case "IS":
		used = right && free(cell(5, 2))
	case "IZ":
		b.Salt = 1
		b.Route = true
		used = true
	case "LD":
		used = left && a.Y == 2 && c.Y == 2 && g.Hands[0] != "pin" && g.Hands[1] != "pin"
	case "LG":
		used = b.Chain == 3 && b.Pin == 2 && r == 3
	case "LM":
		if right {
			b.Target = cell(5, 2)
			used = true
		}
	case "LS":
		if right {
			b.Delay[1]++
			used = true
		}
	case "LZ":
		if left || right {
			for _, dx := range []int{-1, 1} {
				q := cell(target.X+dx, target.Y)
				if free(q) && q.X < 6 {
					b.Avoid = q
					b.AvoidUntil = r + 1
					used = true
					break
				}
			}
		}
	case "MG":
		if b.Chain >= 2 && b.on(cell(3, 2)) && b.Pin < 2 {
			b.Pin = 2
			used = true
		}
	case "MZ":
		used = right && free(cell(5, 2)) && free(cell(5, 1))
	case "SD":
		used = left && b.Locks == [2]int{} && free(cell(5, 1))
	case "SG":
		if a.Y == 2 {
			for _, dx := range []int{1, -1} {
				q := cell(a.X+dx, 2)
				if q.X >= 0 && q.X < 7 && free(q) {
					b.Positions[first] = q
					used = true
					break
				}
			}
		}
	case "SM":
		used = right && free(cell(4, 2))
	case "SZ":
		used = right && !b.F3Occupied
	case "YD":
		used = left && free(cell(1, 2))
	case "YG":
		used = b.Held
	case "YM":
		used = right && (b.on(cell(1, 2)) || b.on(cell(2, 2)))
	case "YS":
		used = dist(a, g.Pos[first]) == 2 || dist(c, g.Pos[1-first]) == 2
	case "YZ":
		used = left
	case "ZG":
		if b.Chain == 3 && r == 3 {
			used = true
			b.Crossing = true
		}
	}
	if !used {
		return "Связка не сложится, останется на потом. "
	}
	switch code {
	case "DM", "IS", "LD", "LZ", "MZ", "SD", "SM", "SZ", "YD", "YM", "YZ":
		for i, p := range b.Positions {
			if p == target {
				guard[i] = true
			}
		}
	}
	b.PairUsed = 1
	return "Связка сработает. "
}

// The same projected threats drive hit resolution, text and both maps.
// A completed plan includes changes in attack timing and target.
const charge = -1

type stagThreat struct {
	left, right, rush bool
	target            Point
}

func (b Battle) threats(g *Game) stagThreat {
	if b.Locks == [2]int{2, 2} {
		return stagThreat{}
	}
	return stagThreat{
		left:   g.Round == 1+b.Delay[0] && b.Locks[0] < 2 && !b.LeftMiss && b.BlockUntil[0] < g.Round,
		right:  g.Round == 2+g.W["delay"]+b.Delay[1] && b.Locks[1] < 2 && b.Block == 0 && b.BlockUntil[1] < g.Round,
		target: b.Target,
		rush:   g.Round == 3 && b.pairCode(g) != "LG",
	}
}

func (d stagThreat) at(p Point) int {
	switch {
	case d.left && p == cell(2, 2):
		return 3
	case d.right && p == d.target:
		return 4
	case d.rush && p.Y == 1 && p.X <= 3:
		return charge
	default:
		return 0
	}
}

func (s *screen) stagDanger(b Battle) string {
	d := b.threats(s.g)
	for _, q := range s.Walk {
		k := "danger" + grid(q)
		if power := d.at(q); power != 0 {
			s.World[k] = power
		} else {
			delete(s.World, k)
		}
	}
	hits := []string{}
	if d.left {
		hits = append(hits, "C3 −3")
	}
	if d.right {
		hits = append(hits, grid(d.target)+" −4")
	}
	if d.rush {
		hits = append(hits, "рывок по ряду 2")
	}
	if len(hits) == 0 {
		return either(b.Locks == [2]int{2, 2}, "оба замка открыты", "свободный такт")
	}
	return strings.Join(hits, ", ")
}
func (g *Game) farStep(i int, q Point) bool {
	start := g.Pos[i]
	if g.Fight.pairCode(g) != "YS" || g.Round != 2 || start.Y != 2 || q.Y != 2 || (start.X != 1 && start.X != 4) || dist(start, q) != 2 {
		return false
	}
	return g.Fight.Positions[1-i] != cell((start.X+q.X)/2, 2)
}
