package game

// Local board effects resolve against a copy during planning. The old
// signature is read before this round's working hands can enter memory.
type echoStep struct {
	shown, guarded, omit [2]bool
	hits, strength       [2]int
	code                 [2]string
	fake                 string
	swap                 bool
}

func (b *Battle) turnLock(side int) {
	if b.Locks[side] < 2 {
		b.Locks[side]++
	}
}
func (b *Battle) collectorArts(g *Game, x *echoStep) {
	left := g.W["hookSeat"]
	for i, h := range g.Hands {
		if !isGift(h) {
			continue
		}
		b.useGift(i)
		switch g.Heroes[i] {
		case "Y":
			x.shown[i] = true
			b.Shield[1-i] = g.Round + 1
		case "I":
			x.shown[i] = true
			b.Double[i] = true
		case "L":
			x.guarded[1-i] = true
			b.Shut[i] = g.Round + 1
		case "S":
			if g.Hands[1-i] == "turn" {
				x.shown[1-i] = false
				x.omit[1-i] = true
			}
		case "D":
			if b.Echo != "" {
				x.guarded[1-i] = true
			} else {
				x.omit[1-i] = true
			}
		case "M":
			b.Shield[i] = 5
		case "Z":
			seat := left ^ int(h[4]-'0')
			x.guarded[seat] = true
			x.omit[seat] = true
			if g.Hands[seat] == "turn" {
				b.Locks[seat^left] = g.Fight.Locks[seat^left]
			}
		case "G":
			x.shown[i] = true
			b.Counter[i] = g.Round + 1
		}
	}
}
func (b *Battle) collectorPair(g *Game, x *echoStep) {
	pair := b.pairCode(g)
	if pair == "" {
		return
	}
	left := g.W["hookSeat"]
	right := 1 - left
	i := b.First
	j := 1 - i
	side := i ^ left
	if !x.shown[i] && x.shown[j] {
		i, j = j, i
		side = i ^ left
	}
	used := false
	switch pair {
	case "DG":
		if x.hits[i]*x.hits[j] > 0 && g.Hands[i] == "turn" {
			x.hits[i] = 0
			b.Shut[i] = 6
			used = true
		}
	case "DM":
		if b.Previous != "" && b.Echo == "" && !x.shown[i] && !x.shown[j] {
			x.fake = b.Previous
			used = true
		}
	case "DZ":
		if i == b.First && g.Hands[i] == "turn" && !x.shown[j] {
			x.guarded[i] = true
			used = true
		}
	case "ID":
		if len(b.Echo) == 2 {
			last := left
			if b.Echo[1] == 'C' || b.Echo[1] == 'R' {
				last = right
			}
			x.hits[last] = 0
			used = true
		}
	case "IG", "YD":
		want := either(pair == "IG", 2, 0)
		if g.Hands[i] == "turn" && g.Fight.Locks[side] == want {
			x.shown[i] = false
			x.omit[i] = true
			used = true
		}
	case "IL", "YZ":
		if b.Echo == "" && x.code[j] != "" && x.code[i] != "" {
			x.omit[j] = true
			used = true
		}
	case "IM":
		if x.hits[i] > 0 {
			x.hits[i]--
			x.hits[j]++
			used = true
		}
	case "IS":
		if g.Hands[j] == "switch" && x.shown[i] {
			x.swap = true
			used = true
		}
	case "IZ":
		if x.hits[i] > 0 && g.Hands[i] == "turn" {
			x.guarded[i] = true
			used = true
		}
	case "LD":
		if x.hits[right] > 0 {
			x.hits[right] = 0
			x.swap = false
			x.omit[right] = true
			used = true
		}
	case "LG":
		if x.hits[i] > 0 && x.shown[i] {
			x.guarded[i] = true
			b.Pending = 2 - side
			used = true
		}
	case "LM":
		if g.Hands[i] == "turn" && b.Echo == "" {
			x.code[i] = either(i == left, "H", "C")
			used = true
		}
	case "LS":
		if b.Locks[0] > 0 && b.Locks[1] > 0 && b.Locks[side] == 1 {
			b.turnLock(side)
			used = true
		}
	case "LZ":
		if g.Hands[i] == "turn" && g.Hands[j] == "turn" && b.Echo != "" {
			x.guarded[i] = true
			x.strength[j]++
			used = true
		}
	case "MG":
		if g.Hands[left] == "flip" && g.Hands[right] == "wrap" && b.Echo == "CH" {
			b.Chain = 2
			used = true
		}
	case "MZ", "SZ":
		if b.Echo == "" && !x.shown[j] && x.code[i] != "" {
			if pair == "MZ" {
				x.code[j] = either(j == left, "L", "R")
			} else {
				x.code[j] = either(j == left, "H", "C")
			}
			used = true
		}
	case "SD":
		if !x.shown[i] && !x.shown[j] && x.hits[i] > 0 && b.Locks[side] < 2 {
			b.turnLock(side)
			used = true
		}
	case "SG":
		if x.hits[i] > 0 && g.Hands[j] == "guard" {
			x.guarded[i] = true
			x.guarded[j] = true
			used = true
		}
	case "SM":
		if x.shown[i] && !x.shown[j] && g.Pos[j].Y == 6 {
			x.shown[i] = false
			used = true
		}
	case "YG":
		if x.shown[i] && x.hits[i] != 0 && b.Locks[side] < 2 {
			b.After = side + 1
			used = true
		}
	case "YL":
		if b.Chain == 0 && b.Echo == "CH" {
			b.Chain = 1
			used = true
		}
	case "YM":
		if !x.shown[j] && x.hits[i] > 0 && x.shown[i] {
			x.hits[i] = 0
			used = true
		}
	case "YS":
		if x.shown[i] && x.hits[i] > 0 {
			x.guarded[i] = true
			used = true
		}
	case "ZG":
		if b.Echo == "" {
			b.Predict = b.First + 1
			used = true
		}
	}
	if used {
		b.PairUsed = 1
	}
}

func (b *Battle) echoAttack(g *Game, x *echoStep) int {
	hp := g.HP
	left := g.W["hookSeat"]
	for i, shown := range x.shown {
		if !shown {
			continue
		}
		for range x.hits[i] {
			switch {
			case x.guarded[i]:
				x.guarded[i] = false
			case b.Shield[i] >= g.Round:
				b.Shield[i] = 0
			case b.Counter[i] >= g.Round:
				b.Counter[i] = 0
				b.turnLock(1 - (i ^ left))
			case b.Predict == i+1 && len(b.Echo) > 0 && ((b.Echo[0] == 'H' || b.Echo[0] == 'L') == (i == left)):
				b.Predict = 0
			default:
				hp -= b.strike(g, i, x.strength[i], false)
			}
		}
	}
	if hp > 0 && b.After > 0 {
		b.turnLock(b.After - 1)
		b.After = 0
	}
	return max(0, hp)
}
