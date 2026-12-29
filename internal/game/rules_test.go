package game

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestCargoEnumeration(t *testing.T) {
	for _, tc := range []struct {
		label    string
		c        cargoTurn
		expected [4]int
	}{
		{"raft", cargoTurn{Bags: [2]int{0, 1}}, [4]int{6, 50, 16, 0}},
		{"left sled", cargoTurn{Bags: [2]int{0, 1}, Sled: 1}, [4]int{0, 42, 30, 1}},
		{"right sled", cargoTurn{Bags: [2]int{0, 1}, Sled: 2}, [4]int{0, 28, 44, 4}},
		{"carry", cargoTurn{}, [4]int{0, 42, 30, 2}},
		{"right vest", cargoTurn{Bags: [2]int{0, 1}, Vest: 2}, [4]int{0, 28, 44, 4}},
	} {
		var outcomes [4]int
		for _, a := range []string{"brace0", "brace1", "ring"} {
			for _, b := range []string{"save0", "save1", "nail"} {
				one := tc.c.run(a, b)
				for _, c := range []string{"brace0", "brace1", "ring"} {
					if one.Rang && c == "ring" {
						continue
					}
					for _, d := range []string{"save0", "save1", "nail"} {
						two := one.run(c, d)
						n := count(two.Bags)
						outcomes[n]++
						if n == 2 && two.Nails == 2 {
							outcomes[3]++
						}
					}
				}
			}
		}
		if outcomes != tc.expected {
			t.Errorf("%s: %v, want %v", tc.label, outcomes, tc.expected)
		}
	}
}

func (w *walkThrough) reject(i int, id, target string) {
	w.t.Helper()
	before, _ := json.Marshal(w.g)
	if w.g.Apply(i, id, target) == nil {
		w.t.Fatalf("unexpectedly accepted seat %d %s", i, id)
	}
	after, _ := json.Marshal(w.g)
	if string(before) != string(after) {
		w.t.Fatal("invalid command changed game state")
	}
}
func TestPrivateEntryAndRoleCollision(t *testing.T) {
	w := walkThrough{t: t, g: New("night")}
	initial := w.g.View(0)
	w.run("1reply2 1reply1 1reply2")
	if !reflect.DeepEqual(initial, w.g.View(0)) {
		t.Fatal("the other screen disclosed a private answer")
	}
	w.reject(0, "move", "3,3,0")
	w.reject(-1, "skip", "")
	w.reject(2, "skip", "")
	w.run("0skip 0heroY 0choose 1heroY")
	for i := range 2 {
		view := w.g.View(i)
		if view.Partner != "" || len(view.Actors) != 1 || len(view.Actions) < 7 {
			t.Fatal("role collision blocks selection")
		}
		w.reject(i, "choose", view.Actions[0].Target)
	}
	w.run("0heroD 1choose 0choose")
	if w.g.Node != "O03" || w.g.pair() != "YD" {
		t.Fatal("ready confirmation failed")
	}
}
func TestReplayAndShopConsent(t *testing.T) {
	w := walkThrough{t: t, g: New("demo")}
	w.begin("Y", "I")
	w.mill()
	w.run("bdown bwear1")
	v := w.g.View(0)
	w.run("0buyvest")
	if w.g.Coins != 5 {
		t.Fatal("charged without consent")
	}
	w.reject(0, "buyvest", v.Actions[0].Target)
	w.run("1buywax")
	if w.g.Coins != 5 {
		t.Fatal("price changed while negotiating")
	}
	confirm := w.g.View(0).Actions[0].Target
	w.run("0buywax")
	if w.g.Coins != 3 || w.g.W["wax"] != 2 {
		t.Fatal("wrong owner or price")
	}
	w.reject(0, "buywax", confirm)
	w.run("1buyvest 0buyvest")
	if w.g.Coins != 0 {
		t.Fatal("incorrect balance")
	}
	w.reject(1, "buymirror", w.g.View(1).Actions[0].Target)
	w.run("bsellwax")
	if w.g.Coins != 1 || w.g.W["wax"] != -1 {
		t.Fatal("sale not final")
	}
	w.reject(0, "sellwax", w.g.View(0).Actions[0].Target)
}
func TestMillRecoveryAndMovement(t *testing.T) {
	w := walkThrough{t: t, g: New("demo")}
	w.begin("I", "Y")
	if err := w.g.Apply(0, "move", "3,2,1"); err != nil {
		t.Fatal(err)
	}
	w.reject(0, "move", "8,2,0")
	w.reject(0, "move", "100,100,-1")
	w.reject(0, "move", "2,2,1,2")
	w.run("1winch 0pole 1pull 0hook0 1strain 0feelTow 1haul @ 0hook1 1strain 0feelTow 1haul 1lever 0stop 1bridge 0drive 1ride 0gate2 1grip 1cast")
	if w.g.Node != "M04" || w.g.W["splash"] == 0 || w.g.W["bridge"] != 1 || w.g.W["cover"] != 1 {
		t.Fatal("failure erased world changes")
	}
	w.run("0windBack 1ride 0gate1 1grip 1cast bcage")
	if w.g.Node != "M05" || w.g.Coins != 5 {
		t.Fatal("recovery failed")
	}
	w.reject(1, "cage", w.g.View(1).Actions[0].Target)
}
func TestEditedPlanResetsConfirmation(t *testing.T) {
	w := walkThrough{t: t, g: New("demo")}
	w.begin("I", "Y")
	w.mill()
	w.run("bfoot bkeep bleave braft 0hooks 0ring 1nail 0ready")
	v := w.g.View(1)
	w.run("1save1")
	if w.g.Ready[0] || w.g.Ready[1] {
		t.Fatal("a consent survived a plan change")
	}
	w.reject(1, "ready", v.Actions[0].Target)
	w.run("bready")
	w.reject(0, "ring", w.g.View(0).Actions[0].Target)
	if w.g.W["nails"] != 0 || w.g.Round != 2 {
		t.Fatal("cancelled hand took effect")
	}
}
func TestStagPlans(t *testing.T) {
	for _, tc := range []struct {
		name   string
		items  map[string]int
		script string
		hp     int
		node   string
	}{
		{"bare", nil, "0stepC3 1stepF3 0cover 1salt bready 0stepC2 1stepF2 0lock0 1lock1 bready 0lock0 1lock1 bready", 4, "R04"},
		{"vest", map[string]int{"vest": 2}, "0stepC3 1stepF3 0cover 1salt bready 0stepC2 1stepF2 0lock0 1lock1 bready 0lock0 1lock1 bready", 7, "R04"},
		{"line", map[string]int{"line": 2}, "0stepC3 0cover 1cover bready 0stepC2 0lock0 1lock1 bready 0lock0 1lock1 bready", 8, "R04"},
		{"delay", map[string]int{"delay": 1}, "0stepC3 1stepF3 0cover 1salt bready 0stepC2 1stepF2 0lock0 1lock1 bready 0lock0 1lock1 bready", 8, "R04"},
		{"anchor", nil, "0stepC3 1stepD3 0chain 1other bready 0chain 1pin bready 0chain 1pin 0order bready", 8, "R05"},
		{"order", nil, "0stepC3 1stepD3 0chain 1other bready 0chain 1pin bready 0chain 1pin bready", 8, "R02"},
		{"moved", map[string]int{"shifted": 1}, "0stepC3 1stepD3 0chain 1other bready 0chain 1pin bready 0chain 1pin 1order bready", 8, "R02"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := walkThrough{t: t, g: New("night")}
			w.g.Heroes = [2]string{"Y", "I"}
			for k, v := range tc.items {
				w.g.W[k] = v
			}
			w.g.enter("R03")
			w.run(tc.script)
			if w.g.HP != tc.hp || w.g.Node != tc.node {
				t.Fatalf("%s hp %d, wanted %s hp %d", w.g.Node, w.g.HP, tc.node, tc.hp)
			}
		})
	}
}

func TestCollectorRecoveryAndRetry(t *testing.T) {
	w := walkThrough{t: t, g: New("night")}
	w.g.Heroes = [2]string{"Y", "I"}
	w.g.W["vest"] = 2
	w.g.enter("B03")
	w.run("1order 0work 1work bready 0work 1work bready @")
	if w.g.Fight.Echo != "CH" {
		t.Fatal("ordered pair forgotten")
	}
	w.run("0turn 1turn bready")
	if w.g.HP != 3 {
		t.Fatal("vest did not mitigate one board")
	}
	w.run("0turn 1turn bready")
	if w.g.Node != "B04" {
		t.Fatal("expected pause before irreversible choice")
	}
	w.run("0lose 1retry bfight")
	if w.g.HP != 8 || w.g.W["wet"] != 0 || w.g.Fight.Echo != "" {
		t.Fatal("retry did not restore pre-combat state")
	}
	w.run("1order 0work 1work bready 0work 1work bready 0flip 1work bready 0guard 1wrap bready 0switch 1switch bready")
	if w.g.Node != "B05" || w.g.W["wet"] != 1 || w.g.HP != 7 {
		t.Fatal("reverse order recovery failed", w.g.Node, w.g.HP)
	}
}
