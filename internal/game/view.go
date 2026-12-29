// Package game owns all of a night's rules. Both clients and offline replays
// issue the same commands. Only View, never Game, crosses the wire.
package game

import (
	"fmt"
	"strconv"
	"strings"
)

type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
	Z int `json:"z"`
}
type Actor struct {
	Point
	Seat int    `json:"seat"`
	Hero string `json:"hero"`
}

type Action struct {
	Point
	ID       string `json:"id"`
	Target   string `json:"target"`
	Label    string `json:"label"`
	Hint     string `json:"hint"`
	Disabled string `json:"disabled"`
}

type View struct {
	Feeling   string         `json:"feeling"`
	Seat      int            `json:"seat"`
	Hero      string         `json:"hero"`
	Partner   string         `json:"partner"`
	Node      string         `json:"node"`
	Area      string         `json:"area"`
	Title     string         `json:"title"`
	Text      string         `json:"text"`
	Goal      string         `json:"goal"`
	Thought   string         `json:"thought"`
	Hint      string         `json:"hint"`
	Coins     int            `json:"coins"`
	HP        int            `json:"hp"`
	Inventory []string       `json:"inventory"`
	Journal   []string       `json:"journal"`
	Ready     bool           `json:"ready"`
	Waiting   bool           `json:"waiting"`
	CanMove   bool           `json:"can_move"`
	Private   bool           `json:"private"`
	End       bool           `json:"end"`
	Actions   []Action       `json:"actions"`
	Walk      []Point        `json:"walk"`
	Actors    []Actor        `json:"actors"`
	World     map[string]int `json:"world"`
	Water     string         `json:"water"`
}

func cell(x, y int) Point { return Point{x, y, 0} }
func high(x, y int) Point { return Point{x, y, 1} }

var panel = cell(-1, -1)

func (p Point) String() string { return fmt.Sprintf("%d,%d,%d", p.X, p.Y, p.Z) }

func parsePoint(a string) (Point, error) {
	vals := strings.Split(a, ",")
	if len(vals) == 3 {
		x, e := strconv.Atoi(vals[0])
		y, f := strconv.Atoi(vals[1])
		z, h := strconv.Atoi(vals[2])
		if e == nil && f == nil && h == nil {
			return Point{x, y, z}, nil
		}
	}
	return Point{}, fmt.Errorf("нужна точка пути")
}

func (g *Game) View(seat int) View {
	if seat < 0 || seat > 1 {
		return View{}
	}
	return g.present(seat).View
}
