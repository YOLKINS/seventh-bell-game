package game

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func kidAction(g *Game, i int, id string) bool {
	for _, a := range g.View(i).Actions {
		if a.ID == id && a.Disabled == "" {
			return true
		}
	}
	return false
}

func TestChildrenStakeChangesHands(t *testing.T) {
	w := workAt(t, "YI", "R01")
	w.story()
	before := w.g.View(0)
	w.run("1childHeight")
	if !reflect.DeepEqual(before, w.g.View(0)) || w.g.View(1).World["fieldKidBefore"] != 1 {
		t.Fatal("lower viewpoint not personal")
	}
	w.run("0carve1 0hang1")
	w.reject(1, "teachBoat", w.g.View(1).Actions[0].Target)
	w.run("1atRail 0hang0 @")
	w.reject(1, "teachBoat", w.g.View(1).Actions[0].Target)
	w.run("1atRail 1teachBoat 0passloop 0passloop")
	for i := range 2 {
		v := w.g.View(i)
		if v.World["fieldKidRail"] != 1 || v.World["fieldKidTagSide"] != 1 || v.World["fieldKidShape"] != 2 || v.World["fieldKidLesson"] != 1 {
			t.Fatal("missing pre-fight mark or undo")
		}
	}
	w.run("bmount 0probe bfight 0stepC3 1stepF3 0cover 1salt bready 0stepC2 1stepF2 0lock0 1lock1 bready 0lock0 1lock1 bready 0sluice 0sign")
	w.story()
	if w.g.View(1).World["fieldKidTagSide"] != 4 || w.g.W["kidLesson"] != 1 {
		t.Fatal("tag or learned bearing stayed behind")
	}
	w.run("1smokeGlass 0wave bsignal1")
	if w.g.Facts["riverFirst"] != "Nura" || w.g.W["children"] != 1 {
		t.Fatal("lesson was lost on crossing")
	}
}

func TestChildrenPrivateObservationAndTwoHeights(t *testing.T) {
	for _, i := range []int{0, 1} {
		w := workAt(t, "YI", "R09")
		w.story()
		other := 1 - i
		w.g.W["skiff"], w.g.W["mirror"] = 1, i+1
		before := w.g.View(other)
		rev := w.g.View(i).Actions[0].Target
		w.apply(i, "soot")
		w.reject(i, "soot", rev)
		if w.g.View(i).World["fieldKidLook"] != hullSide || strings.Contains(w.g.View(i).Thought, "настоящий") {
			t.Fatal("soot reveals the answer")
		}
		w.apply(i, "bothShores")
		w.apply(i, "smokeGlass")
		if !reflect.DeepEqual(before, w.g.View(other)) || w.g.W["show"] != 0 {
			t.Fatal("an inspection moved a witness or signalled the children")
		}
		w.apply(i, "wave")
		w.reject(other, "signal2", w.g.View(other).Actions[0].Target)
		w.apply(other, "unwave")
		w.apply(i, "highmark")
		w.reject(i, "move", "3,6,0")
		w.reject(i, "kneel", w.g.View(i).Actions[0].Target)
		w.reject(other, "lowmark", w.g.View(other).Actions[0].Target)
		before = w.g.View(i)
		w.apply(other, "kneel")
		w.restore()
		if !reflect.DeepEqual(before, w.g.View(i)) || w.g.View(other).World["fieldKidEye"] != hullSide {
			t.Fatal("observer's position leaked")
		}
		w.apply(other, "challenge")
		w.apply(i, "highmark")
		w.reject(other, "lowmark", w.g.View(other).Actions[0].Target)
		w.apply(other, "stoop")
		w.apply(other, "lowmark")
		if w.g.W["show"] != 0 || w.g.W["kidReply"] != 0 || w.g.W["marker"] != 0 {
			t.Fatal("parallax accepted or did not release after mismatch")
		}
		w.apply(other, "highlamp")
		w.apply(other, "unmark")
		w.apply(other, "highmark")
		w.apply(i, "kneel")
		target := w.g.View(i).Actions[0].Target
		w.apply(i, "lowmark")
		w.reject(i, "lowmark", target)
		w.run("1wave 0signal2 @ 0signal2 1unwave")
		if w.g.Node != "R09" || w.g.Offer != "" || w.g.Facts["riverFirst"] != "" {
			t.Fatal("withdrawn signal set the first journey")
		}
		w.run("1wave 1signal2 @")
		target = w.g.View(0).Actions[0].Target
		w.apply(0, "signal2")
		w.reject(0, "signal2", target)
		if w.g.W["children"] != 1 || w.g.Facts["riverGuide"] != "shown" || w.g.W["lost"] != 0 {
			t.Fatal("gesture did not reach children")
		}
	}
}

func TestChildrenWrongLightAndEscort(t *testing.T) {
	for _, route := range []string{"escort", "ford", "cradle"} {
		t.Run(route, func(t *testing.T) {
			w := workAt(t, "YI", "R09")
			w.g.W["quiet"] = 1
			w.run("0highmark 1kneel 1lowmark 1highlamp 0stoop 0lowlamp 0wave bsignal2 @")
			if w.g.W["lost"] != 1 || w.g.W["children"] != 0 || w.g.Facts["riverFirst"] != "Nura" {
				t.Fatal("latest wrong pointing must have consequences")
			}
			switch route {
			case "escort":
				w.run("bescort")
				if w.g.View(0).Area != "10" || w.g.W["late"] == 0 {
					t.Fatal("children not at smokehouse or time not spent")
				}
				w.reject(0, "ford", w.g.View(0).Actions[0].Target)
				w.reject(1, "lead0", w.g.View(1).Actions[0].Target)
				w.run("1trail 1dropTrail 0trail @")
				w.reject(0, "traceTurn", w.g.View(0).Actions[0].Target)
				w.run("1traceGlass")
				w.reject(0, "lead0", w.g.View(0).Actions[0].Target)
				w.run("0trail 1traceTurn blead0")
			case "ford":
				w.run("bford")
				if w.g.HP != 3 || w.g.W["heard"] != 0 || w.g.W["children"] != 0 || strings.Contains(w.g.View(0).Text, "Стана") {
					t.Fatal("ford learned the conversation or saved children")
				}
				w.run("0listen")
				w.g.enter("B01")
				w.run("0shoes0 bchoir")
				w.reject(1, "verse0", w.g.View(1).Actions[0].Target)
				w.run("bback bchoir 1trail 0traceTurn blead0 0verse0 bback bchoir 1verse1 binvite bback")
				if w.g.Node != "B01" || w.g.W["song"] != 1 {
					t.Fatal("choir not restored")
				}
			case "cradle":
				w.run("bbank")
				before := w.g.View(1)
				w.run("0cradleSight @")
				if !reflect.DeepEqual(before, w.g.View(1)) || w.g.W["children"] != 0 {
					t.Fatal("private sight changed the road")
				}
				w.run("0cradleSmoke 1stoop 1lowlamp")
				if w.g.W["children"] != 0 {
					t.Fatal("second wrong light corrected itself")
				}
				w.run("0cradleHull 1kneel @ 1lowmark 0chapel")
			}
			if w.g.W["children"] != 1 || w.g.W["lost"] != 1 || w.g.Facts["riverLost"] != "yes" || w.g.Facts["riverFirst"] != "Nura" || w.g.Facts["riverSecondLook"] != "yes" || w.g.Facts["leader"] != "kids" {
				t.Fatal("correction erased first trip or did not reach choir")
			}
		})
	}
}

func TestChildrenRemedyCostAndRepair(t *testing.T) {
	for j, item := range []string{"ribbon", "fire", "light"} {
		w := workAt(t, "YI", "R09")
		w.story()
		if j < 2 {
			w.g.W[item] = 2
			w.reject(0, item, w.g.View(0).Actions[0].Target)
		} else {
			w.apply(0, item)
			if w.g.W["late"] != 0 {
				t.Fatal("one vote lost ford")
			}
		}
		target := w.g.View(1).Actions[0].Target
		w.apply(1, item)
		w.restore()
		w.reject(1, item, target)
		if j < 2 && w.g.W[item] != -1 || w.g.W["kidAid"] != j+1 {
			t.Fatal("wrong remedy price", item)
		}
		w.run("1wave bsignal2")
		if w.g.W["children"] != 1 || kidAction(w.g, 0, "ford") != (j < 2) {
			t.Fatal("wrong ford outcome", item)
		}
	}
	w := workAt(t, "YI", "R09")
	w.g.W["quiet"], w.g.W["broken"] = 1, 1
	w.run("0wave bsignal1 bbank 0cradleSight 0cradleHull 1kneel 1lowmark")
	if w.g.Facts["riverFirst"] != "Bor" || w.g.W["children"] != 0 || w.g.W["patch"] != 0 {
		t.Fatal("light crossed the missing board")
	}
	w.g.enter("C05")
	w.run("bchoir")
	w.reject(0, "lead0", w.g.View(0).Actions[0].Target)
	w.reject(1, "move", "6,6,0")
	w.run("0patch @")
	if slices.Contains(w.g.View(0).Walk, cell(6, 6)) {
		t.Fatal("one player laid the board")
	}
	w.run("1patch")
	if !slices.Contains(w.g.View(0).Walk, cell(6, 6)) || w.g.W["broken"] == 0 {
		t.Fatal("board not repaired or first break erased")
	}
	w.run("blead0")
	if w.g.W["children"] != 1 || w.g.Facts["riverFirst"] != "Bor" {
		t.Fatal("escort replaced first journey")
	}
}

// The two safe inputs enter
// through different public actions: learning the fixed mark before the
// fight, and communicating a correction now. Frequencies are not odds.
func TestChildrenSignalGrid(t *testing.T) {
	got := [5]int{}
	for mask := 0; mask < 128; mask++ {
		for hp := 1; hp <= 8; hp++ {
			w := workAt(t, "YI", "R09")
			w.story()
			g := w.g
			g.HP = hp
			g.Facts["boat"] = either(mask&1 != 0, "kids", "porch")
			g.W["broken"] = 1 - ((mask >> 1) & 1)
			g.W["passloop"] = 1 - ((mask >> 2) & 1)
			g.W["kidLesson"] = 1 - ((mask >> 4) & 1)
			g.W["late"] = (mask >> 6) & 1
			if mask&32 != 0 {
				w.run("0highmark 1kneel 1lowmark")
			}
			w.run("1wave bsignal" + num((mask>>3)&1))
			want := 0
			if mask&1 == 0 {
				want = either(mask&14 == 14, 2, 1)
			}
			first := []string{"Ulyana", "Bor", "Nura"}[want]
			lost := want == 2 && mask&48 == 16
			ford := hp >= 6 && mask&64 == 0
			if g.Facts["riverFirst"] != first || (g.W["lost"] != 0) != lost || kidAction(g, 1, "ford") != ford || (g.W["children"] != 0) != (want != 1 && !lost) {
				t.Fatalf("mask %07b hp %d first %s lost %t ford %t", mask, hp, first, lost, ford)
			}
			got[want]++
			if lost {
				got[3]++
			}
			if ford {
				got[4]++
			}
		}
	}
	if got != [5]int{512, 448, 64, 16, 192} {
		t.Fatal(got)
	}
}
