package game

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// Send an actual command with the current revision. An inspection must
// leave even the partner's pending action targets and journal unchanged.
func (w *walkThrough) millProbe(i int, id string) {
	w.t.Helper()
	before := w.g.View(1 - i)
	mine := w.g.View(i)
	pub := w.g.score()
	w.apply(i, id)
	if !reflect.DeepEqual(before, w.g.View(1-i)) || pub != w.g.score() {
		w.t.Fatalf("%s leaked seat %d's %s", mine.Node, i, id)
	}
	w.reject(i, id, mine.Actions[0].Target)
}

func (w *walkThrough) millReject(i int, ids ...string) {
	w.t.Helper()
	target := fmt.Sprintf("%s:%d:%d", w.g.Node, w.g.Revision, w.g.Personal[i])
	for _, id := range ids {
		w.reject(i, id, target)
	}
}

func TestMillFieldTension(t *testing.T) {
	for top := range 2 {
		t.Run(num(top), func(t *testing.T) {
			w := workAt(t, "YI", "M01")
			w.story()
			low := 1 - top
			w.millProbe(top, "testRod")
			w.millProbe(low, "dryPull")
			w.millReject(top, "stop", "pull", "lever")
			w.apply(low, "pole")
			if err := w.g.Apply(low, "move", "5,3,0"); err != nil {
				t.Fatal(err)
			}
			w.apply(top, "winch")
			if w.g.Pos[top] != high(3, 2) || w.g.Pos[low] != cell(1, 4) {
				t.Fatal("crew did not return to the rope")
			}
			for i := range 2 {
				v := w.g.View(i)
				if !v.Private || v.CanMove || len(v.Actors) != 1 || v.Actors[0].Seat != i {
					t.Fatal("cross-deck view", v.Node)
				}
			}
			w.millProbe(top, "test")
			w.millProbe(low, "ghost")
			w.millProbe(low, "ripples")
			if w.g.View(low).Water != "ripple" || w.g.View(top).Water != "" {
				t.Fatal("local disturbance missing or leaked")
			}
			w.millProbe(low, "tapIron")
			w.millProbe(low, "ripples")
			w.millProbe(low, "chip")
			if w.g.View(low).World["fieldChip"] != 1 || w.g.View(top).World["fieldChip"] != 0 {
				t.Fatal("floating chip")
			}
			w.apply(top, "wheel")
			if w.g.View(low).World["fieldChip"] != 0 {
				t.Fatal("outdated chip after brake")
			}
			w.millProbe(low, "chip")
			if w.g.View(low).World["fieldChip"] != 2 {
				t.Fatal("brake did not change drift")
			}
			w.millReject(top, "showFoam", "chip", "feelTow")
			w.apply(low, "showFoam")
			if w.g.W["score.water"] != 1 || !strings.Contains(w.g.View(top).Thought, "Железо осталось") {
				t.Fatal("explicit signal missing")
			}
			w.millReject(low, "showFoam", "hook0")
			w.apply(top, "pull")
			w.apply(low, "hook0")
			w.millReject(top, "haul", "feelTow")
			w.millReject(low, "feelTow", "haul", "strain")
			w.apply(top, "strain")
			w.restore()
			if w.g.View(top).World["fieldBob"] != 0 || w.g.View(top).World["fieldWrap"] != 0 {
				t.Fatal("upper view knows hidden wrap before testing it")
			}
			w.apply(low, "feelTow")
			if w.g.View(top).World["fieldBob"] != 1 || w.g.View(low).World["fieldBob"] != 0 {
				t.Fatal("plumb bob must only be visible above")
			}
			w.apply(low, "millSign2")
			if w.g.View(top).World["fieldSignal"] != 2 || w.g.View(low).World["fieldSignal"] != 0 {
				t.Fatal("intentional stop signal missing")
			}
			old := w.g.View(top).Actions[0].Target
			w.apply(top, "slack")
			if w.g.W["cover"] != 0 || w.g.Step != 1 {
				t.Fatal("safe retreat damaged the cover")
			}
			w.apply(low, "hook1")
			w.apply(top, "strain")
			w.apply(low, "feelTow")
			w.restore()
			w.reject(top, "haul", old)
			if w.g.View(top).World["fieldBob"] != 2 || w.g.View(top).World["fieldSignal"] != 0 {
				t.Fatal("reversed wrap left stale signal or direction")
			}
			w.apply(top, "haul")
			if w.g.Node != "M03" || w.g.W["cover"] != 0 || w.g.W["raft"] != 5 {
				t.Fatal("tow did not reach pocket")
			}
		})
	}
}

const millToLock = "0winch 1pole 0pull 1hook1 0strain 1feelTow 0haul"
const millToFerry = millToLock + " 0lever 1stop 0bridge"
const millToBank = millToFerry + " 1drive 0ride 1gate1 0grip 0cast"

func TestMillFieldLantern(t *testing.T) {
	w := workAt(t, "YI", "M01")
	w.g.W["porchPin1"] = 1
	w.run(millToLock)
	w.millProbe(1, "tryStop")
	w.millProbe(1, "slit")
	w.millReject(1, "matchPin", "showSlit", "stop", "lever")
	w.run("0lever 0testBridge")
	stop := w.g.View(1).Actions[0].Target
	w.run("0lowerLever @ 0lever")
	w.reject(1, "stop", stop)
	w.run("1tilt1 1fingers0")
	if w.g.View(0).World["fieldFingers"] != 1 {
		t.Fatal("finger signal missing")
	}
	w.run("0lamp2 1tilt1 0lamp1 1tilt0")
	w.millReject(0, "watchLight", "showSlit")
	w.millReject(1, "matchPin", "showSlit")
	w.run("1tilt1 @")
	if w.g.View(1).World["fieldSeen"] != 2 || w.g.View(0).World["fieldSeen"] != 0 {
		t.Fatal("turning the loop revealed both halves")
	}
	w.millProbe(1, "matchPin")
	w.millProbe(0, "watchLight")
	w.millReject(0, "matchPin")
	w.run("0lamp0 @")
	w.millReject(0, "watchLight")
	if w.g.View(1).World["fieldMatched"] != 1 || w.g.View(0).World["fieldSeen"] != 1 || w.g.View(0).World["fieldSlit"] != 0 {
		t.Fatal("changing light erased a memory or kept the slit open")
	}
	if strings.Contains(strings.Join(w.g.View(1).Journal, " "), "сапог") {
		t.Fatal("boot disclosed before consent")
	}
	w.run("0showSlit")
	if !strings.Contains(w.g.View(1).Thought, "сапог") {
		t.Fatal("did not hear about boot")
	}
	w.millReject(0, "showSlit")
	w.run("1stop 0bridge")
	w.millReject(1, "slit", "showSlit", "tilt1")
	w.millReject(0, "watchLight", "lamp1")
}

func TestMillFieldDrive(t *testing.T) {
	w := workAt(t, "DG", "M01")
	w.g.Story.Answers["gY"] = [2]string{"L", "L"}
	w.run(millToLock + " brelay @ 1lever 0stop 1bridge")
	if w.g.W["score.lead"] != 1 || w.g.W["upper"] != 1 {
		t.Fatal("guest's loop did not exchange hands")
	}
	w.millReject(1, "ride", "drive", "gate1")
	w.millReject(0, "gate1", "grip")
	w.run("0drive 0gate1 btradePosts")
	if w.g.W["tide"] != 0 || w.g.W["upper"] != 0 {
		t.Fatal("old gate left open during exchange")
	}
	w.millReject(0, "ride")
	w.run("1drive 0wheel 0ride 1gate1")
	w.millReject(1, "tradePosts", "cast", "ghost")
	w.millReject(0, "tradePosts", "cast", "gate2")
	w.millProbe(0, "ghost")
	w.millProbe(0, "floatChip")
	if _, ok := w.g.View(0).World["tide"]; ok {
		t.Fatal("passenger has pilot's gauge")
	}
	if w.g.View(0).World["fieldFloat"] != 2 || w.g.View(0).Water != "still" || w.g.View(1).World["fieldGauge"] != 2 {
		t.Fatal("single-click flow with wheel braked")
	}
	w.run("1gate2")
	if w.g.View(0).World["fieldFloat"] != 0 || w.g.View(0).Water != "ripple" {
		t.Fatal("surge did not flush the old chip")
	}
	w.millProbe(0, "floatChip")
	if w.g.View(0).World["fieldFloat"] != 3 {
		t.Fatal("surge did not carry the chip to the net")
	}
	w.run("1gate0 0grip 0cast")
	if w.g.W["grip"] != 1 || w.g.W["millNet"] != 0 || w.g.W["raft"] != 5 {
		t.Fatal("drift in closed sluice")
	}
	w.run("0unhook 0stepOff @ 0ride 0grip 1gate2")
	old := w.g.View(0).Actions[0].Target
	coins, hp := w.g.Coins, w.g.HP
	w.run("0cast @")
	if w.g.W["millNet"] != 1 || w.g.W["raft"] != 7 || w.g.W["bridge"] != 1 || w.g.Coins != coins || w.g.HP != hp {
		t.Fatal("net failed to catch a passenger without cost")
	}
	w.millReject(0, "ride", "cast", "windBack")
	w.millReject(1, "gate1", "tradePosts")
	w.run("1windBack 0ride 0grip 1gate1")
	w.reject(0, "cast", old)
	w.run("0cast @")
	if w.g.Node != "M05" || w.g.W["grip"] != 0 || w.g.W["splash"] != 1 || w.g.W["land"] != 1 {
		t.Fatal("landing carried a grip into the forge or erased the splash")
	}
}

func TestMillFieldTim(t *testing.T) {
	w := workAt(t, "YI", "M01")
	w.run(millToBank)
	coins := w.g.Coins
	w.millReject(1, "look", "stay", "tellChild", "tellReturn")
	w.millProbe(1, "skim")
	w.run("0isolate 0cage")
	w.millProbe(1, "look")
	if w.g.Offer != "cage" || w.g.View(1).Water != "tim" || w.g.View(0).Water != "still" {
		t.Fatal("personal look affected shared work")
	}
	w.run("1cage @ 0isolate")
	if w.g.Coins != coins+3 || w.g.View(1).World["fieldReflection"] != 0 {
		t.Fatal("cage or interruption")
	}
	w.millReject(1, "cage", "stay", "tellReturn")
	w.run("0wheel")
	w.millProbe(1, "stay")
	w.restore()
	if w.g.View(1).Water != "return" || w.g.View(0).World["fieldReflection"] != 0 {
		t.Fatal("private second sight")
	}
	w.run("1tellChild")
	if !strings.Contains(w.g.View(0).Thought, "ребёнка") || strings.Contains(strings.Join(w.g.View(0).Journal, " "), "снова шагнул") {
		t.Fatal("partial disclosure revealed the return")
	}
	w.millReject(1, "tellChild")
	w.millReject(0, "stay", "tellReturn", "tellChild")
	w.run("1tellReturn")
	w.millReject(0, "stay", "tellReturn")
	w.millProbe(0, "look")
	w.g.enter("R12")
	w.g.W["quiet"] = 1
	w.millProbe(0, "stay")
	w.restore()
	if w.g.View(0).Water != "return" || w.g.View(1).Water != "return" {
		t.Fatal("later glance did not continue at the right moment")
	}
}
