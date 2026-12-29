package game

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"seventhbell/internal/story"
)

// Game contains only serializable state. A copy for a retry is scoped to the
// current battle; all acts of the night before its entry remain in force.
type Game struct {
	Mode, Node        string
	Heroes            [2]string
	Pos               [2]Point
	Notes             [2][]string
	Last              [2]string
	Story             story.State
	Facts             map[string]string
	W                 map[string]int
	Coins, HP         int
	Offer             string
	Author            int
	Revision          uint64
	Personal          [2]uint64
	Step, Round       int
	Hands, HandLabels [2]string
	Ready             [2]bool
	Cargo             [2]int
	Fight             Battle
	History           []string
}

// Clone returns an isolated working state. Database rollback must also
// discard every tentative change to the board, journal and private answers.
func (g *Game) Clone() *Game {
	next := *g
	next.W = maps.Clone(g.W)
	next.Facts = maps.Clone(g.Facts)
	next.History = slices.Clone(g.History)
	for i := range 2 {
		next.Notes[i] = slices.Clone(g.Notes[i])
	}
	next.Story = g.Story.Clone()
	return &next
}

type Battle struct {
	Shield, Shut, Counter             [2]int
	Double                            [2]bool
	After, Pending, Predict           int
	Delay, BlockUntil                 [2]int
	Wedge                             int
	LeftMiss                          bool
	Route, Crossing, F3Occupied, Held bool
	Target, Avoid                     Point
	AvoidUntil                        int

	VestWet, PairUsed, Gift1, Gift2                   int
	Locks                                             [2]int
	Chain, Pin                                        int
	First, Braking, Block, Salt, Saved, Pair, Release int
	History                                           [3]string
	Echo, Previous                                    string
	Positions                                         [2]Point
	Hit                                               [2]int
}

func New(mode string) *Game {
	if mode != "demo" {
		mode = "night"
	}
	g := &Game{Mode: mode, HP: 8, Facts: map[string]string{}, W: map[string]int{"raft": 2, "upper": -1}}
	g.enter("O01")
	return g
}

func (g *Game) pair() string { return story.Pair(g.Heroes[0], g.Heroes[1]) }
func (g *Game) yi() bool     { return g.pair() == "YI" }
func (g *Game) side(h string) int {
	if g.Heroes[0] == h {
		return 0
	}
	return 1
}

// Stored with the note, not reconstructed from the current scene. A player
// sees only the places at which their own notebook actually gained a line.
var fieldStops = map[string]string{
	"O04": "Крыльцо", "O05": "Корчма", "M01": "Мельница", "M02": "Мельница", "M03": "Мельница", "M04": "Мельница", "M05": "Мельница",
	"T02": "Тихий торг", "T04": "Соляной двор", "U04": "Соляной двор", "P04": "Плот", "P06": "Плот",
	"R01": "Белая лодка", "R09": "Два огня", "R10": "Два огня", "R11": "За печью", "R12": "Заводь", "R13": "Семеро", "C06": "Семеро",
	"C01": "У ограды", "C02": "Доска Бора", "C03": "Окно Руты", "D05": "Утро",
}

func (g *Game) note(s int, msg string) {
	if msg == "" {
		return
	}
	g.Last[s] = msg
	if place := fieldStops[g.Node]; place != "" {
		msg = "⌖ " + place + " · " + msg
	}
	if !slices.Contains(g.Notes[s], msg) {
		g.Notes[s] = append(g.Notes[s], msg)
	}
}
func (g *Game) say(msg string)   { g.note(0, msg); g.note(1, msg) }
func (g *Game) award(key string) { g.W["score."+key] = 1 }
func (g *Game) resetPlan()       { g.Hands = [2]string{}; g.HandLabels = [2]string{}; g.Ready = [2]bool{} }

func (g *Game) enter(node string) {
	prev := g.Node
	g.Offer = ""
	g.Node = node
	g.Step = 0
	g.Round = 1
	g.resetPlan()
	if len(g.History) == 0 || g.History[len(g.History)-1] != node {
		g.History = append(g.History, node)
	}
	if area[prev] != area[node] || prev == "" || node == "R01" || node == "R09" || node == "T04" {
		g.Pos = [2]Point{cell(3, 6), cell(7, 6)}
	}
	switch node {
	case "O04":
		g.Pos = [2]Point{cell(3, 6), cell(9, 5)}
	case "O06":
		if g.Facts["call"] == "" {
			g.Facts["call"] = "knock"
		}
	case "C02":
		g.saltRestoreCall()
		g.Pos = [2]Point{cell(2, 6), cell(8, 6)}
	case "B02":
		delete(g.Facts, "riverTool")
		delete(g.Facts, "riverGift")
		g.W["ripples"] = 0
		g.HP = 8
	case "U02":
		g.W["lift"] = 1
		g.W["deck"] = 1
	case "M01":
		g.Pos = [2]Point{high(1, 1), cell(1, 4)}
	case "M05":
		g.Pos[g.W["upper"]] = cell(9, 5)
		g.Pos[1-g.W["upper"]] = cell(5, 1)
	case "P06":
		g.Pos = [2]Point{cell(3, 3), cell(7, 5)}
	case "P08", "C01":
		g.HP = 8
	case "R03", "B03":
		g.Fight = Battle{VestWet: g.W["wet"], PairUsed: g.W["paired"], Gift1: g.W["gift0"], Gift2: g.W["gift1"]}
		if node == "R03" {
			g.award("lead")
			g.Pos[g.W["swap"]] = cell(1, 2)
			g.Pos[1-g.W["swap"]] = cell(4, 2)
		} else {
			g.Pos = [2]Point{cell(3, 4), cell(7, 4)}
		}
		g.Fight.Positions = g.Pos
	case "R02":
		g.Pos = [2]Point{cell(3, 6), cell(7, 6)}
	case "B07":
		g.Facts["ending"] = "loss"
	case "B08":
		g.Facts["ending"] = "split"
	case "B09":
		g.Facts["ending"] = "word"
	case "B10":
		g.Facts["ending"] = "song"
	}
}

var area = map[string]string{
	"O01": "01", "O02": "01", "O03": "01", "O04": "02", "O05": "01", "O06": "01",
	"M01": "03", "M02": "03", "M03": "03", "M04": "03", "M05": "04", "M06": "05", "M07": "05", "M08": "05", "M09": "06", "M10": "07", "M11": "05", "M12": "08",
	"T01": "09", "T02": "09", "T03": "09", "T04": "11", "T05": "09", "T06": "09",
	"P01": "12", "P02": "12", "P03": "13", "P04": "13", "P05": "13", "P06": "13", "P07": "14", "P08": "14",
	"R01": "14", "R02": "14", "R03": "14", "R04": "15", "R05": "15", "R06": "15", "R07": "15", "R08": "15", "R09": "15", "R10": "16", "R11": "15", "R12": "15", "R13": "16",
	"C01": "17", "C02": "17", "C03": "18", "C04": "17", "C05": "17", "C06": "16",
	"U01": "19", "U02": "21", "U03": "22", "U04": "11", "U05": "23", "U06": "25",
	"B01": "26", "B02": "26", "B03": "27", "B04": "27", "B05": "27", "B06": "27", "B07": "27", "B08": "27", "B09": "27", "B10": "27",
	"D01": "28", "D02": "28", "D03": "28", "D04": "28", "D05": "01", "D06": "01",
}

// The legal command surface is built once per request. Effects are closures,
// never serialized. No client-supplied coordinates imply an interaction.
type screen struct {
	View
	g           *Game
	effects     []func() error
	local       []bool
	inspectOnly map[int]bool
	target      string
	routes      reachability
}

func (s *screen) describe(title, text, goal string) { s.Title = title; s.Text = text; s.Goal = goal }
func (s *screen) add(id, label, hint string, p Point, fn func()) {
	s.push(id, label, hint, p, false, func() error { fn(); return nil })
}
func (s *screen) push(id, label, hint string, p Point, private bool, fn func() error) {
	if s.target == "" {
		s.target = fmt.Sprintf("%s:%d:%d", s.Node, s.g.Revision, s.g.Personal[s.Seat])
	}
	a := Action{ID: id, Target: s.target, Label: label, Hint: hint, Point: p}
	if p.X >= 0 && !s.reaches(p) {
		a.Disabled = "Нет прохода к этой стороне"
	}
	s.Actions = append(s.Actions, a)
	s.effects = append(s.effects, fn)
	s.local = append(s.local, private)
}
func (s *screen) personal(id, label, hint string, p Point, fn func()) {
	s.push(id, label, hint, p, true, func() error { fn(); return nil })
}

// Looking at a reachable object never moves the shared avatar or publishes
// the cursor. A deliberate physical gesture uses add/both instead.
func (s *screen) inspect(id, label, hint string, p Point, fn func()) {
	if s.inspectOnly == nil {
		s.inspectOnly = make(map[int]bool)
	}
	s.inspectOnly[len(s.Actions)] = true
	s.personal(id, label, hint, p, fn)
}
func (s *screen) unable(id, label, why string) {
	s.add(id, label, "", panel, func() {})
	s.Actions[len(s.Actions)-1].Disabled = why
}
func (s *screen) next(id, label, hint, node string, p Point) {
	s.add(id, label, hint, p, func() { s.g.enter(node) })
}

// Shared actions bind both votes to one immutable offer. Any conflicting
// operation clears the pending vote. A menu hover or inspection is private.
func (s *screen) both(id, label, hint string, p Point, fn func()) {
	g := s.g
	chosen := g.Offer == id
	if chosen {
		s.Goal = "Вместе · " + label
		if g.Author == s.Seat {
			s.Ready = true
			s.Waiting = true
			label = "Отозвать · " + label
		} else {
			label = "Согласиться · " + label
		}
	} else {
		label = "Вдвоём · " + label
	}
	s.add(id, label, hint, p, func() {
		if chosen {
			if g.Author != s.Seat {
				fn()
			}
			return
		}
		g.Offer = id
		g.Author = s.Seat
	})
}
func (s *screen) depart(id, label, hint, node string, p Point) {
	s.both(id, label, hint, p, func() { s.g.enter(node) })
}

func (g *Game) Apply(seat int, action, target string) error {
	if seat < 0 || seat >= 2 {
		return fmt.Errorf("неверное место")
	}
	s := g.present(seat)
	if action == "move" {
		p, err := parsePoint(target)
		if err != nil || !s.reaches(p) || g.fixed() || !s.CanMove {
			return fmt.Errorf("сюда сейчас не пройти")
		}
		if g.Pos[1-seat] == p && !s.hiddenPartner() {
			return fmt.Errorf("на площадке спутник")
		}
		g.Pos[seat] = p
		return nil
	}
	for i, a := range s.Actions {
		if a.ID != action || a.Target != target || a.Disabled != "" {
			continue
		}
		before := g.Node
		if a.X >= 0 && !g.fixed() && !s.inspectOnly[i] && s.World["keepsake"] == 0 {
			if !s.reaches(a.Point) {
				return fmt.Errorf("путь изменился")
			}
			if a.Point == g.Pos[1-seat] && !s.hiddenPartner() { // cooperate from adjacent edge
				g.Pos[seat] = s.adjacent(a.Point)
			} else {
				g.Pos[seat] = a.Point
			}
		}
		old := g.Offer
		if !s.local[i] {
			g.Offer = ""
		}
		if err := s.effects[i](); err != nil {
			g.Offer = old
			return err
		}
		if s.local[i] && before == g.Node {
			g.Personal[seat]++
		} else {
			g.Revision++
		}
		return nil
	}
	return fmt.Errorf("условия изменились. Проверьте действие ещё раз")
}

func (g *Game) fixed() bool {
	return g.Node == "B03" || g.Node == "R03" || g.Node == "P06" || g.Node == "M06" || g.Node == "U02"
}

// The host still needs to be running. Disconnect never authorises a new
// disclosure. Apply also checks the exact fragment, seat and revision.
func (g *Game) CanReadAlone(i int, id string) bool {
	return i >= 0 && i < 2 && g.Node == "D06" && g.Mode == "night" &&
		(id == "chronicle" || id == "story.share.letter" || id == "story.share.close" || strings.HasPrefix(id, "story.share.read."))
}
func (s *screen) hiddenPartner() bool {
	return s.Private || s.Node == "O02" || s.Node == "O01" || s.Node == "M02" || s.Node == "M03"
}
func (g *Game) present(i int) *screen {
	s := &screen{g: g, View: View{Seat: i, Node: g.Node, Area: area[g.Node], Hero: g.Heroes[i], Partner: g.Heroes[1-i], Coins: g.Coins, HP: g.HP, World: map[string]int{}, Journal: []string{}, Inventory: []string{}, Actions: []Action{}, Actors: []Actor{}, Ready: g.Ready[i], Waiting: g.Ready[i], Thought: g.Last[i]}}
	if g.Node == "T01" && g.Story.Guest("D") != "" {
		s.Area = "10"
	}
	if g.Node == "U03" && g.W["exit"] != 3 {
		s.Area = "19"
	}
	if g.Node == "U01" {
		s.Area = "20"
	}

	if g.Node == "U02" && g.W["lift"] >= 3 {
		s.Area = "22"
	}
	if g.Node == "U05" && g.Facts["bank"] == "shoal" {
		s.Area = "24"
	}
	s.Walk = g.walk()
	s.Feeling = g.Story.Feeling(i)
	for _, k := range []string{"raft", "cover", "bridge", "upper", "land", "broken", "patch", "wall", "wheel", "lift", "tide", "lost", "keys", "gate", "ride", "cage", "dog0", "dog1", "deck", "bolt", "delay", "splash", "score.bridge"} {
		s.World[k] = g.W[k]
	}
	s.World["stage"] = g.Step
	s.World["round"] = g.Round
	s.World["lock0"] = g.Fight.Locks[0]
	s.World["lock1"] = g.Fight.Locks[1]
	s.World["pin"] = g.Fight.Pin
	s.World["chain"] = g.Fight.Chain
	if g.Mode == "demo" {
		s.World["demo"] = 1
	}
	if g.Node == "M04" || g.Node == "M02" || g.Node == "M05" || g.Node == "O04" || g.Node == "C03" || g.Node == "B02" {
		if g.W["ripples"] == 1 {
			s.Water = "ripple"
		} else {
			s.Water = "still"
		}
	}
	s.Journal = append(s.Journal, g.Notes[i]...)
	if g.Heroes[0] != "" && g.Heroes[1] != "" && g.Mode == "night" && g.Node != "O02" {
		s.Journal = append(s.Journal, g.Story.Journal(i)...)
	}
	s.inventory()
	if g.yi() && g.Node == "U05" {
		s.World["load"] = either(g.Facts["bank"] == "shoal", 2, 1)
		for _, k := range []string{"adjust", "loadPass", "gateSide", "loadOrder"} {
			s.World[k] = g.W[k]
		}
	}
	if s.forgeFloor() {
		// A shared experiment precedes the personal choices at this stop.
	} else if g.Mode == "night" && !(g.Node == "C03" && g.Step == 0) && hasStory(g.Node) && (!g.Story.Done(g.Node) || g.Node == "D06") {
		s.page()
	} else {
		s.scene()
	}
	s.CanMove = !s.Private && !g.fixed() && !s.End && !g.holdingKidSign(i) && !s.saltHolding() && !s.holdsProp()
	if g.Node == "O02" || (g.Facts["ending"] == "loss" && (g.yi() || g.pair() == "DG") && g.Node[0] == 'D' && g.W["named"+num(1-i)] != 1) {
		s.Partner = ""
	}
	if !s.hiddenPartner() {
		s.Actors = append(s.Actors, Actor{g.Pos[1-i], 1 - i, g.Heroes[1-i]})
	}
	here := g.Pos[i]
	if s.World["keepsake"] != 0 {
		here = cell(5, 7)
	}
	s.Actors = append(s.Actors, Actor{here, i, s.Hero})
	if len(s.Actions) == 0 && !s.End {
		s.Waiting = true
	}
	return s
}

func hasStory(n string) bool {
	return strings.Contains(" O03 O06 M01 M07 T01 T06 P01 P02 P08 R01 R06 R09 C01 C03 C04 U01 U03 U06 B05 B07 D02 D03 D04 D06 ", " "+n+" ")
}
func (s *screen) page() {
	g := s.g
	i := s.Seat
	if g.Story.AtDecision(g.Node) != 0 {
		s.decision()
		return
	}
	p := g.Story.Page(g.Node, i, g.Facts)
	s.describe(p.Title, p.Text, "Выберите, что сделать")
	s.Private = true
	s.Waiting = p.Waiting
	if s.Waiting {
		s.Goal = "Время напарника"
	}
	var points map[string]Point
	if g.Node == "D06" {
		if tokens := g.Story.Tokens(i); len(tokens) == 5 && g.Story.Keeps[i].Done {
			points = s.tray(tokens, "share.read.trace")
			s.Journal = append(s.Journal, g.Story.Keeps[i].Result)
		}
		s.End = true
		s.Goal = "Личное останется между вами и героем."
		k := "chronicle" + num(i)
		if g.W[k] == 1 {
			s.Goal = g.score()
		}
		s.personal("chronicle", either(g.W[k] == 1, "Скрыть хронику", "Открыть хронику"), "Только общие дела.", panel, func() { g.W[k] = 1 - g.W[k] })
	}
	for _, o := range p.Options {
		at, ok := points[o.ID]
		if !ok {
			at = panel
		}
		s.push("story."+o.ID, o.Label, o.Hint, at, true, func() error {
			if err := g.Story.Act(g.Node, i, o.ID, g.Facts); err != nil {
				return err
			}
			if g.Story.Done(g.Node) && g.Node != "D06" {
				g.afterStory()
			}
			return nil
		})
	}
}
func (g *Game) afterStory() {
	if g.Node == "T01" {
		g.W["mark"] = either(g.Story.Chapter(3) == "R", 1, 0)
		g.enter("T02")
		return
	}
	if g.Node == "U01" {
		g.W["mitya"] = either(g.Story.Chapter(7) == "L", 1, 2)
		g.enter("U02")
		return
	}

	if g.yi() {
		if l := g.Story.Choice(1); l != "" {
			g.Facts["bank"] = either(l == "L", "hearth", "shoal")
		}
		if l := g.Story.Choice(4); l != "" {
			g.Facts["boat"] = either(l == "L", "kids", "porch")
		}
		if g.Node == "U06" && g.Facts["declined"] != "1" {
			g.Facts["master"] = either(g.Story.Choice(9) == "L", "Y", "Bor")
		}
	}
	if n := map[string]string{"O03": "O04", "O06": "M01", "M07": "M08", "T06": "P01", "P08": "R01", "C04": "C05", "U06": "B01", "B05": "B06", "B07": "D01", "D03": "D05", "D04": "D05", "D02": "D04"}[g.Node]; n != "" {
		g.enter(n)
		return
	}
	if g.Node == "R06" && g.yi() {
		g.shield(g.Story.Choice(6) == "L")
	}
}
func either[T any](q bool, a, b T) T {
	if q {
		return a
	}
	return b
}
func num(i int) string { return strconv.Itoa(i) }
func (s *screen) scene() {
	switch s.Node[0] {
	case 'O':
		s.inn()
	case 'M':
		s.mill()
	case 'T':
		s.market()
	case 'P':
		s.cargo()
	case 'R':
		s.stag()
	case 'C', 'U':
		s.street()
	case 'B', 'D':
		s.tower()
	}
}
