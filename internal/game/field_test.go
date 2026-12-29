package game

import (
	"reflect"
	"strings"
	"testing"
)

func fieldAct(w *walkThrough, seat int, id string) Action {
	w.t.Helper()
	for _, a := range w.g.View(seat).Actions {
		if a.ID == id && a.Disabled == "" {
			return a
		}
	}
	return Action{}
}

func observe(w *walkThrough, i int, ids ...string) {
	w.t.Helper()
	v := w.g.View(1 - i)
	for _, id := range ids {
		a := fieldAct(w, i, id)
		w.apply(i, id)
		w.reject(i, id, a.Target)
		if !reflect.DeepEqual(v, w.g.View(1-i)) {
			w.t.Fatalf("%s private %s leaked to %d", w.g.Node, id, 1-i)
		}
	}
}

func TestFieldPorch(t *testing.T) {
	w := workAt(t, "IY", "O04")
	w.run("1gutter")
	observe(w, 1, "look", "crouch")
	if w.g.View(0).World["fieldView"] != 0 || w.g.View(1).World["fieldView"] != 2 {
		t.Fatal("shared viewpoint")
	}
	w.run("1drip")
	if fieldAct(w, 1, "look").ID != "" {
		t.Fatal("reflection survived a drop")
	}
	w.run("1settle 0tap2 1prop @")
	w.reject(0, "move", "8,5,0")
	w.reject(1, "move", "3,6,0")
	w.reject(1, "pin0", w.g.View(1).Actions[0].Target)
	w.run("0pin0 0tap0 1prop 0pin1 0tap1 1dispute 1switch 0gutter")
	if w.g.W["looseHandle"] != 1 || w.g.W["wall"] != 0 || w.g.W["porchMiss"] != 2 {
		t.Fatal("reset undid attempts")
	}
	w.run("1tap0 0prop @ 1pin0")
	observe(w, 1, "ditch")
	if w.g.W["porchPin0"] != 0 || w.g.W["wall"] != 0 {
		t.Fatal("hinge gave both players the notches")
	}
	w.run("0turnBoard 0inn")
	if w.g.Node != "O05" || w.g.W["wall"] != 1 {
		t.Fatal("missing proof")
	}
	w = workAt(t, "DG", "O04")
	w.run("0skip")
	observe(w, 1, "wall")
	w.run("1skip")
	if w.g.Node != "O05" || w.g.W["wall"] != 0 {
		t.Fatal("private inspection disturbed decision or earned unobserved notches")
	}
}

func TestFieldOrder(t *testing.T) {
	for mask := 0; mask < 16; mask++ {
		w := workAt(t, "YI", "R09")
		w.story()
		x := w.g.W
		x["case"] = 1
		if mask&1 == 0 {
			x["case"] = 2
		}
		x["nails"] = 1 + ((mask >> 1) & 1)
		x["paper0"] = (mask >> 2) & 1
		if mask&8 != 0 {
			observe(w, 1, "soot")
		}
		w.restore()
		if fieldAct(w, 1, "case").ID == "" {
			if mask&3 == 3 {
				t.Fatal("missing bench")
			}
			continue
		}
		observe(w, 1, "case")
		if mask&11 != 11 {
			if fieldAct(w, 1, "rub").ID != "" || fieldAct(w, 1, "peg1").ID != "" {
				t.Fatalf("supplied missing trace %d", mask)
			}
			continue
		}
		observe(w, 1, "peg0", "rub", "peg1", "rub")
		if w.g.W["orderDate1"] != 0 {
			t.Fatal("wrong impression passed")
		}
		observe(w, 1, "flipSlip", "rub")
		if w.g.W["orderDate1"] == 0 || fieldAct(w, 1, "ink1").ID != "" {
			t.Fatal("timing disclosed identity")
		}
		if mask&4 != 0 {
			w.run("0copySign @")
			observe(w, 1, "ink0", "ink1", "fold")
			if w.g.W["orderProof1"] != 1 || w.g.W["orderProof0"] != 0 {
				t.Fatal("copied signature became a shared verdict")
			}
			w.g.enter("R11")
			if fieldAct(w, 0, "showProof").ID != "" || fieldAct(w, 1, "showProof").ID == "" {
				t.Fatal("wrong presenter")
			}
		}
	}
}

func TestFieldMeasure(t *testing.T) {
	for _, route := range []string{"straight", "front", "behind"} {
		for _, line := range []string{"white", "tar"} {
			w := workAt(t, "GD", "C02")
			if strings.Contains(w.g.View(1).Text, "пятом") {
				t.Fatal("premature measurement")
			}
			w.run("1hold")
			observe(w, 1, "measure")
			observe(w, 0, "glove")
			w.reject(1, "tar", w.g.View(1).Actions[0].Target)
			w.run("0" + line + " 0" + route)
			n := 4
			if line == "white" && route != "straight" {
				n = 6
			}
			for k := 0; k < n; k += 2 {
				w.reject(0, "draw", w.g.View(0).Actions[0].Target)
				a := fieldAct(w, 1, "feed")
				w.run("1feed @")
				w.reject(1, a.ID, a.Target)
				w.run("0draw")
			}
			w.run("0testReach")
			if (w.g.W["cordWhite"] == 1) != (route == "behind" && line == "white") || (w.g.W["cordTar"] == 1) != (route == "behind" && line == "tar") {
				t.Fatal(line, route)
			}
			if line == "tar" && route == "behind" {
				w.run("1letGo @ 0reachGlove")
				if fieldAct(w, 0, "drop").ID != "" || w.g.View(1).World["fieldKnotX0"] != 4 {
					t.Fatal("single measurement passed or anchor did not move")
				}
			}
			w.run("1rewind 1freeHand 0hold")
		}
	}
	w := workAt(t, "LS", "C02")
	w.run("0hold 1white 1behind 0feed 1draw 0feed 1draw 0feed 1draw 1testReach 1rewind 1tar 1behind 0feed 1draw 0feed 1draw 1testReach")
	observe(w, 0, "tag", "stamp0", "stamp1")
	w.run("0letGo @ 1reachGlove 1drop")
	observe(w, 0, "think2")
	w.run("0drop")
	if w.g.Node != "C03" || fieldAct(w, 0, "rule").ID == "" || fieldAct(w, 1, "rule").ID != "" || w.g.W["saidMeasure0"] != 0 {
		t.Fatal("disclosed private comparison or interpretation")
	}
}

func TestFieldMorning(t *testing.T) {
	w := workAt(t, "LS", "D05")
	w.g.Facts["morningLeader"] = "kids"
	w.run("1braceDoor @")
	w.reject(1, "move", "4,7,0")
	w.reject(1, "giveGlove", w.g.View(1).Actions[0].Target)
	w.run("0giveGlove bdoor")
	if strings.Contains(w.g.Last[0], "Нюра") || w.g.W["doorGlove"] == 0 {
		t.Fatal("absent child appeared or glove lost")
	}
}

func TestFieldMovingLight(t *testing.T) {
	w := workAt(t, "YI", "R09")
	w.story()
	w.g.Facts["boat"] = "porch"
	w.run("0liftLamp @")
	w.reject(0, "move", "6,3,0")
	w.reject(0, "catchLamp", w.g.View(0).Actions[0].Target)
	w.run("1declineLamp 1liftLamp 0catchLamp")
	if w.g.View(0).World["fieldKidLamp"] != hullSide || w.g.W["late"] != 1 {
		t.Fatal("lamp moved without its cost")
	}
	w.run("0wave bsignal1")
	if w.g.W["children"] != 1 || fieldAct(w, 0, "ford").ID != "" {
		t.Fatal("late wave ignored transfer")
	}
	w = workAt(t, "YI", "R09")
	w.story()
	w.g.Facts["boat"] = "porch"
	w.run("0wave bsignal1")
	if w.g.Facts["leader"] != "" || w.g.W["lost"] != 1 {
		t.Fatal("a wrong turn is not an arrival")
	}
	w.run("bescort 1trail 0traceTurn blead0")
	if w.g.Facts["leader"] != "kids" || w.g.Facts["riverLost"] != "yes" {
		t.Fatal("escort erased the first turn")
	}
	w = workAt(t, "GD", "R10")
	w.g.W["broken"], w.g.W["bor"] = 1, 1
	w.run("bescort bpatch 0trail 1traceTurn blead0")
	if w.g.W["children"] != 1 {
		t.Fatal("gap left kids stranded")
	}
}

func TestFieldSignalBeforeCrouching(t *testing.T) {
	var first View
	for _, gesture := range []string{"highmark", "highlamp"} {
		w := workAt(t, "YI", "R09")
		w.story()
		w.apply(1, gesture)
		v := w.g.View(0)
		if !v.Private || len(v.Actors) != 1 || v.World["fieldKidAim"] != 0 {
			t.Fatal("visible hand through reeds")
		}
		if gesture == "highmark" {
			first = v
		} else if !reflect.DeepEqual(first, v) {
			t.Fatal("low observer can infer the sign before looking")
		}
		observe(w, 0, "kneel")
	}
}
