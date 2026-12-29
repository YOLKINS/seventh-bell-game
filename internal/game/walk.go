package game

// Ladder edges connect planes only at these posts. All interaction targets
// are approaches on the actor's walk graph, never a point across the water.
func (g *Game) millDecks() bool { return g.Node >= "M01" && g.Node <= "M05" }
func (g *Game) walk() []Point {
	if deck := g.kidDeck(); deck != nil {
		return deck
	}
	if g.Node == "T04" {
		return g.saltWalk()
	}
	a := make([]Point, 0, 80)
	if g.millDecks() {
		for z, rows := range [2][]string{
			{".u===c......", ".==..=..v==.", ".==..b..=...", ".a=..l..=q=.", ".==......==.", ".==......=e.", ".==......==.", ".====g=====."},
			{".u=========.", ".==123==v==.", ".==....==...", ".==........."},
		} {
			for y, row := range rows {
				for x, c := range row {
					if c == '.' || c == 'g' && g.W["gate"] == 0 {
						continue
					}
					a = append(a, Point{x, y + 1, z})
				}
			}
		}
		if g.W["bridge"] != 0 {
			for x := 3; x < 6; x++ {
				a = append(a, high(x, 4))
			}
		}
		return a
	}
	if g.Node == "R03" {
		for y := 0; y < 4; y++ {
			for x := 0; x < 7; x++ {
				a = append(a, cell(x, y))
			}
		}
		return a
	}
	for y := 2; y <= 8; y++ {
		for x := 1; x <= 10; x++ {
			if g.Node == "C02" && x >= 3 && x <= 7 && y >= 4 && y <= 6 {
				continue
			}
			if g.Node == "O04" && (x == 6 && y == 5 || x >= 5 && x <= 7 && y >= 6 && y <= 7) {
				continue
			}
			a = append(a, cell(x, y))
		}
	}
	return a
}
func (g *Game) linked(a, b Point) bool {
	if a.Z != b.Z {
		return a.X == b.X && a.Y == b.Y && ((a.X == 1 && a.Y == 1) || (g.W["bridge"] == 1 && a.X == 5 && a.Y == 4) || (g.W["land"] == 1 && a.X == 8 && a.Y == 2))
	}
	x, y := a.X-b.X, a.Y-b.Y
	return x*x+y*y == 1
}

// Compute the connected component once per projected screen. A new
// screen always starts empty, even for a move with no revision change.
type reachability [12][10][2]uint8

const (
	blocked uint8 = iota
	available
	visited
)

func inBounds(p Point) bool {
	return p.X >= 0 && p.X < 12 && p.Y >= 0 && p.Y < 10 && p.Z >= 0 && p.Z < 2
}

func (s *screen) reaches(p Point) bool {
	start := s.g.Pos[s.Seat]
	if !inBounds(p) || !inBounds(start) {
		return false
	}
	if s.routes[start.X][start.Y][start.Z] != visited {
		for _, c := range s.Walk {
			s.routes[c.X][c.Y][c.Z] = available
		}
		if s.routes[start.X][start.Y][start.Z] == blocked {
			return false
		}
		q := [240]Point{start}
		s.routes[start.X][start.Y][start.Z] = visited
		end := 1
		for k := 0; k < end; k++ {
			c := q[k]
			for _, n := range [...]Point{{c.X - 1, c.Y, c.Z}, {c.X + 1, c.Y, c.Z}, {c.X, c.Y - 1, c.Z}, {c.X, c.Y + 1, c.Z}, {c.X, c.Y, 1 - c.Z}} {
				if inBounds(n) && s.routes[n.X][n.Y][n.Z] == available && s.g.linked(c, n) {
					s.routes[n.X][n.Y][n.Z] = visited
					q[end] = n
					end++
				}
			}
		}
	}
	return s.routes[p.X][p.Y][p.Z] == visited
}

func (s *screen) adjacent(p Point) Point {
	for _, c := range s.Walk {
		if s.g.linked(c, p) && s.reaches(c) {
			return c
		}
	}
	return s.g.Pos[s.Seat]
}
