package game

import (
	"reflect"
	"strings"
	"testing"
)

func saltAction(w *walkThrough, seat int, id string) Action {
	w.t.Helper()
	for _, a := range w.g.View(seat).Actions {
		if a.ID == id {
			return a
		}
	}
	return Action{}
}

func saltPrivate(w *walkThrough, seat int, commands ...string) {
	w.t.Helper()
	before := w.g.View(1 - seat)
	for _, id := range commands {
		w.apply(seat, id)
		if !reflect.DeepEqual(before, w.g.View(1-seat)) {
			w.t.Fatalf("%s leaked %q to seat %d", w.g.Node, id, 1-seat)
		}
	}
}

func TestSaltCoinsTwoHands(t *testing.T) {
	w := workAt(t, "YI", "T02")
	w.g.Coins = 5
	w.g.Facts["call"] = "whistle"
	if !strings.Contains(w.g.View(0).Text, "свист") || saltAction(w, 0, "spoon").ID != "" {
		t.Fatal("misplaced call or unearned discount")
	}
	w.run("0saltLamp 1saltEdge 0saltBowl 1saltTurn 0saltJoin @")
	if w.g.W["saltMated"] != 0 || w.g.View(0).World["fieldSaltFlip"] != 3 || w.g.View(1).World["fieldSaltFlame"] != 3 {
		t.Fatal("mismatch accepted or shutter exposed")
	}
	w.run("0saltHeat 1saltFlat 0saltJoin")
	if w.g.W["saltMated"] != 0 {
		t.Fatal("blank side matched")
	}
	old := saltAction(w, 0, "saltJoin")
	w.run("1saltSplit 0saltTrade 1saltLamp 0saltEdge")
	w.reject(0, old.ID, old.Target)
	w.run("1saltHeat 1saltHeat 0saltTurn @ 1saltJoin bspoon bbuyvest bbuymirror")
	if w.g.Coins != 0 || w.g.W["spoon"] != 1 || w.g.W["discount"] != 0 {
		t.Fatal("discount not used exactly once", w.g.W, w.g.Coins)
	}
}

func TestSaltPostponedCall(t *testing.T) {
	for _, restore := range []bool{false, true} {
		w := workAt(t, "GD", "T02")
		w.g.Facts["call"] = "laugh"
		w.run("bpass")
		if w.g.W["spoon"] != 0 || w.g.W["discount"] != 0 {
			t.Fatal("early payment")
		}
		w.g.enter("C01")
		if restore {
			w.run("1spoon")
		}
		w.run("0rope")
		if w.g.W["spoon"] != 1 || w.g.W["discount"] != 0 {
			t.Fatal("call was not returned", restore)
		}
	}
}

func TestSaltFomaRoutes(t *testing.T) {
	for _, c := range []struct {
		name, script, receipt string
		seen                  int
	}{
		{"pledge", "0case bpledge", "pledge", 1},
		{"papers", "0saltGate 0saltReadDoor 0saltShowDoor 1saltShed 1saltReadCup @ 1saltShowCup bpapers", "papers", 1},
		{"bluff", "0saltGate 0saltNote 0bluff 1saltShed 1saltMarks 1saltRotate 1saltReverse @ bsaltSealBor", "bluff", 1},
		{"tandem", "0saltPipe 0saltListen 0saltPull 1saltPipe 1saltTap @ bsaltAccept", "knock", 0},
		{"bothAtGate", "0saltShed 0saltCarry 1saltGate 1saltBrace 0saltDeliver @ bsaltHelp", "help", 1},
		{"wedge", "1saltShed 1saltCarry 1saltWedge 1saltDeliver bsaltHelp", "help", 1},
		{"water", "0saltGate 0saltWeigh 1saltHatch 1saltRipple 1saltSlide @ 1saltDrag bsteal", "stolen", 0},
		{"rattle", "1saltHatch 1divert @ 0divert 1saltRipple 1saltSlide 1saltDrag bsteal", "rattle", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := workAt(t, "DG", "T03")
			w.g.Coins = 3
			if c.receipt == "rattle" {
				w.g.W["rattle"] = 2
			}
			w.run("0vara")
			for _, id := range []string{"papers", "saltSealBor", "steal", "saltHelp", "saltAccept"} {
				w.reject(1, id, saltAction(w, 1, "saltGate").Target)
			}
			for _, step := range strings.Fields(c.script) {
				for i := range 2 {
					v := w.g.View(i)
					unique := map[string]bool{}
					for _, a := range v.Actions {
						if unique[a.ID] || a.Disabled != "" {
							t.Fatal("illegal action", step, i, a)
						}
						unique[a.ID] = true
					}
				}
				w.run(step)
			}
			if w.g.Node != "T03" || w.g.W["sled"] != 1 || w.g.W["seen"] != c.seen || w.g.Facts["receipt"] != c.receipt || saltAction(w, 0, "vara").ID != "" {
				t.Fatal("bad receipt", w.g.Node, w.g.W, w.g.Facts)
			}
			if c.name == "rattle" && w.g.W["rattle"] != -1 {
				t.Fatal("rattle restored")
			}
			if w.g.Coins != either(c.name == "pledge", 2, 3) {
				t.Fatal("cost", w.g.Coins)
			}
			w.g.enter("U04")
			saltPrivate(w, 0, "saltPillow")
			w.run("0return @")
			old := saltAction(w, 1, "return")
			w.apply(1, "return")
			w.reject(1, old.ID, old.Target)
			if w.g.W["pledge"] != 0 || w.g.Coins != 3 || w.g.W["sled"] != 2 {
				t.Fatal("bad refund", w.g.W, w.g.Coins)
			}
			if c.name == "papers" {
				w.run("0saltAskDay bsaltFriday")
			}
			if c.name == "bluff" {
				saltPrivate(w, 0, "saltReadBor")
				w.reject(1, "saltBorReply", saltAction(w, 1, "banks").Target)
				w.run("0saltBorReply")
			}
			w.run("1saltRide bbanks")
		})
	}
}

func TestSaltInvestigationsStayLocal(t *testing.T) {
	w := workAt(t, "IY", "T04")
	w.g.Coins = 2
	w.g.Facts["ivaRing"] = "keep"
	saltPrivate(w, 0, "saltShed", "saltReadCup", "saltMarks", "saltRotate", "saltRotate", "saltWide", "saltGate", "saltReadDoor", "saltNote", "saltWide", "saltHatch", "saltRipple", "saltPalm")
	w.apply(1, "pledge")
	saltPrivate(w, 0, "saltWithdraw", "saltWide", "saltPipe", "saltListen")
	w.restore()
	if w.g.Offer != "pledge" || !w.g.keptKnock() {
		t.Fatal("inspect broke a promise")
	}
	w.apply(1, "pledge")
	w.reject(1, "varaKnock", saltAction(w, 1, "saltGate").Target)
	w.run("0varaKnock @")
	if w.g.keptKnock() || w.g.W["gift0"] != 1 || w.g.W["sled"] != 0 || w.g.W["saltBolt"] != 1 {
		t.Fatal("spent gift or took runners too soon")
	}
	w.run("1saltAnswer 0back 1vara")
	saltPrivate(w, 0, "saltPipe", "saltListen")
	if saltAction(w, 0, "varaKnock").ID != "" {
		t.Fatal("reused gift")
	}
}

func TestSaltEvidenceAndFailures(t *testing.T) {
	w := workAt(t, "YI", "T04")
	w.g.Coins = 1
	w.run("0saltGate 0saltReadDoor 0saltShowDoor 0saltWide 0saltShed 0saltReadCup")
	w.reject(0, "saltShowCup", saltAction(w, 0, "saltWide").Target)
	w.run("0saltWide 0saltGate 0saltPutDoor 0bluff 1saltParallel")
	if w.g.W["saltRecant"] != 1 || w.g.W["sled"] != 0 {
		t.Fatal("wrong chalk marks accepted")
	}
	w.run("1saltHatch 1saltRipple 1saltSlide")
	if w.g.W["saltBar"] == 0 || w.g.W["saltCaught"] != 2 {
		t.Fatal("no reaction to open theft")
	}
	w.run("0back 1vara bpledge")
	w.g.enter("U04")
	if strings.Contains(w.g.View(0).Text, "тебя я видел") || !strings.Contains(w.g.View(1).Text, "тебя я видел") {
		t.Fatal("wrong witness")
	}
	w.run("1saltOwn bsecret bbanks")
	if w.g.Coins != 0 || w.g.W["saltCleared"] != 2 || w.g.W["pledge"] != 0 {
		t.Fatal("private handoff refunded pledge")
	}
}

func TestSaltGateAndClashingHands(t *testing.T) {
	w := workAt(t, "YI", "T04")
	w.run("0saltShed 0saltCarry 1saltGate")
	if w.g.present(0).reaches(cell(6, 4)) || !w.g.present(0).reaches(cell(6, 7)) {
		t.Fatal("gate or detour")
	}
	w.run("1saltBrace @")
	if !w.g.present(0).reaches(cell(6, 4)) || w.g.View(0).CanMove || w.g.View(1).CanMove {
		t.Fatal("gate does not bind both hands")
	}
	offer := saltAction(w, 0, "saltDeliver")
	w.run("1saltRelease")
	w.reject(0, offer.ID, offer.Target)
	w.run("1saltWide 1saltPipe 1saltListen 1varaKnock")
	if w.g.W["saltBar"] != 1 || w.g.W["saltBolt"] != 2 || w.g.W["gift1"] != 1 {
		t.Fatal("Varya was visible")
	}
	w.run("0saltPutDown 1back 0leave bclose")
}

func TestSaltLedgerTradeAndEvidence(t *testing.T) {
	w := workAt(t, "YI", "T03")
	w.g.Coins = 0
	w.run("1vara 0case 0back")
	saltPrivate(w, 1, "snap", "saltStamp")
	w.run("1saltShow bsellcase @")
	if w.g.Coins != 1 || w.g.W["case"] != 2 {
		t.Fatal("missing sale")
	}
	w.run("bsaltBuyBack 1barter 0barter 0leave")
	saltPrivate(w, 0, "saltCart")
	if w.g.Coins != 0 || w.g.W["fire"] != 2 || w.g.W["case"] != 3 {
		t.Fatal("case produced coin and fire")
	}
	w.run("0back")
	w.reject(1, "sellcase", saltAction(w, 1, "leave").Target)
}

func TestSaltWetTraceAndAnonymousReturn(t *testing.T) {
	w := workAt(t, "IY", "T04")
	w.run("0saltGate 0saltWeigh 1saltHatch 1saltRipple 1saltPalm 1saltSlide 1saltHang 1saltSlide 1saltDrag 1saltReplace")
	if w.g.W["saltTrack"] != 2 || w.g.W["saltHook"] != 0 {
		t.Fatal("replacing erased wet tracks")
	}
	w.run("1saltSlide 1saltDrag bsteal")
	w.g.enter("U04")
	if saltAction(w, 0, "saltAim").ID != "" || strings.Contains(w.g.View(0).Text, "тебя я видел") {
		t.Fatal("leaked private aim or claimed to see hidden theft")
	}
	w.run("1saltAim bsecret")
	if w.g.W["saltGame"] != 2 || w.g.W["saltCleared"] != 0 || w.g.W["seen"] != 0 {
		t.Fatal("invented witness")
	}
}
