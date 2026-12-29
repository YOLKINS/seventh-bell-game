package game

import (
	"strings"
	"testing"

	"seventhbell/internal/story"
)

func scenario(t *testing.T, code, node string) *walkThrough {
	g := New("night")
	g.Heroes = [2]string{code[:1], code[1:]}
	g.Story = story.New(g.Heroes)
	g.enter(node)
	return &walkThrough{g: g, t: t}
}

func TestOncePerNight(t *testing.T) {
	for _, h := range careers {
		t.Run(h.id, func(t *testing.T) {
			w := scenario(t, h.id+either(h.id == "Y", "I", "Y"), "P06")
			w.g.Cargo = [2]int{0, 1}
			id := ""
			for _, a := range w.g.View(0).Actions {
				if strings.HasPrefix(a.ID, "gift") {
					id = a.ID
					break
				}
			}
			if id == "" {
				t.Fatal("no cargo gift")
			}
			w.apply(0, id)
			w.run("1nail 0ready @ 1ready")
			if w.g.W["gift0"] != 1 || w.g.W["gift1"] != 0 {
				t.Fatal("wrong owner")
			}
			for _, n := range []string{"P06", "R03", "B03"} {
				w.g.enter(n)
				for _, a := range w.g.View(0).Actions {
					if isGift(a.ID) {
						t.Fatal(n, "gift reused")
					}
				}
			}
		})
	}
}
func TestPairMoveApprovals(t *testing.T) {
	if len(pairText) != 27 || len(giftText) != 8 {
		t.Fatal("incomplete tactical catalogue")
	}
	for pair, text := range pairText {
		for _, n := range []string{"R03", "B03"} {
			t.Run(pair+n, func(t *testing.T) {
				if text[0] == "" || text[1] == "" {
					t.Fatal("missing technique hint")
				}
				w := scenario(t, pair, n)
				w.run("0pair")
				if w.g.Fight.Pair == 3 || w.g.Fight.PairUsed != 0 {
					t.Fatal("unilateral spend")
				}
				w.run("1pair")
				if n == "R03" {
					w.run("0stepC3 1stepF3 0cover 1salt")
				} else {
					w.run("0work 1work")
				}
				w.run("0ready @ 1ready")
				if w.g.Fight.Pair != 0 || w.g.Round != 2 {
					t.Fatal("two-party action did not complete")
				}
			})
		}
	}
}
func TestSpecificPairEffects(t *testing.T) {
	t.Run("LS delays right strike", func(t *testing.T) {
		w := scenario(t, "LS", "R03")
		w.run("0stepC3 1stepF3 0cover 1salt bready 0stepC2 1stepF2 0lock0 1lock1 bpair bready 0lock0 1lock1 bready")
		if w.g.Node != "R04" || w.g.W["paired"] != 1 || w.g.HP != 8 {
			t.Fatal("LS missed the delayed blow")
		}
		w.g.enter("B03")
		w.reject(0, "pair", w.g.View(0).Actions[0].Target)
	})
	t.Run("LS gains intermediate turn", func(t *testing.T) {
		w := scenario(t, "LS", "B03")
		w.run("0turn 1turn bpair bready")
		if w.g.Fight.Locks != [2]int{2, 1} || w.g.Fight.PairUsed != 1 {
			t.Fatal("additional notch missing")
		}
	})
	t.Run("MG shortens reversed recovery", func(t *testing.T) {
		w := scenario(t, "MG", "B03")
		w.run("1order 0work 1work bready 0work 1work bready 0flip 1wrap bpair bready 0switch 1switch bready")
		if w.g.Node != "B05" || w.g.W["paired"] != 1 {
			t.Fatal("no post recovery")
		}
	})
	t.Run("personal action conflicts with pair", func(t *testing.T) {
		w := scenario(t, "DM", "B03")
		w.run("0gift 1work bpair")
		w.reject(1, "ready", w.g.View(1).Actions[0].Target)
		w.run("0pair bready")
		if w.g.Fight.Echo != "" || !w.g.Fight.gifted(0) {
			t.Fatal("dampened movement was recorded")
		}
	})
}
func TestLiftExits(t *testing.T) {
	for _, tc := range []struct {
		title, script string
		exit          int
	}{
		{"ground", "0bolt 1stop0 bready 0plank 1clutch bready", 1},
		{"roof", "0bolt 1stop1 bready 0stairs 1stop0 bready 0plank 1clutch bready", 3},
		{"net", "0bolt 1stop1 bready 0stairs 1stop0 bready 0stairs 1stop1 bready bmanual", 4},
	} {
		t.Run(tc.title, func(t *testing.T) {
			w := scenario(t, "YI", "U02")
			w.run(tc.script)
			if w.g.Node != "U03" || w.g.W["exit"] != tc.exit {
				t.Fatal(w.g.Node, w.g.W["exit"])
			}
		})
	}
}
func TestChildrenReturn(t *testing.T) {
	for _, from := range []string{"C05", "B01", "B06"} {
		w := scenario(t, "YI", from)
		w.g.W["shoes"] = 1
		w.g.W["broken"] = 1
		w.g.W["bor"] = 1
		w.run("bchoir bpatch @ blead1 0verse0 1verse1 binvite bback")
		if w.g.Node != from || w.g.W["patch"] != 1 || w.g.W["broken"] != 1 || w.g.Facts["leader"] != "adult" || w.g.W["song"] != 1 {
			t.Fatal("incorrect return", from)
		}
	}
}
