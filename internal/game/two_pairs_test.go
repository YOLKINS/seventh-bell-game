package game

import (
	"reflect"
	"seventhbell/internal/story"
	"strings"
	"testing"
)

func workAt(t *testing.T, key, node string) *walkThrough {
	g := New("night")
	g.Heroes = [2]string{key[:1], key[1:]}
	g.Story = story.New(g.Heroes)
	g.enter(node)
	return &walkThrough{g: g, t: t}
}

func TestForgeIronBothHands(t *testing.T) {
	w := workAt(t, "GD", "M07")
	w.run("1feel1 0grip1 1gentle")
	if w.g.W["feltRound"] != 0 {
		t.Fatal("miss did not leave room to recover")
	}
	w.run("1feel0 0grip1")
	if w.g.View(0).World["vibration"] != 0 || w.g.View(1).World["seam"] != 0 {
		t.Fatal("shared a private tremor")
	}
	w.restore()
	w.apply(1, "gentle")
	if w.g.View(0).World["seam"] != 0 || w.g.View(1).World["seam"] != 2 {
		t.Fatal("roles did not change")
	}
	w.run("0feel2 1grip1 0gentle")
	if w.g.W["feltRound"] != 2 || !w.g.View(0).Private {
		t.Fatal("never reached the personal scene")
	}
}

func TestBreathAndDogs(t *testing.T) {
	w := workAt(t, "DG", "R09")
	w.run("0tune 0sing 0inhale")
	if w.g.W["voice"] != 0 || w.g.W["changes"] != 0 {
		t.Fatal("lost tone was retained")
	}
	w.run("1sing 0carryTone 1inhale @ 1carryTone 0inhale")
	if w.g.W["breath"] != 2 {
		t.Fatal("breath exchange failed")
	}
	for _, useJack := range []bool{false, true} {
		w = workAt(t, "DG", "C04")
		w.g.Story.Answers["d5"] = [2]string{"L", ""}
		w.g.Story.Answers["d6"] = [2]string{"", "L"}
		if useJack {
			w.g.W["order1"] = 1
		}
		w.run("bsoundIron 1pinAt0 0damp1 0strikeIron 1pinAt2")
		if w.g.Offer != "" {
			t.Fatal("grip moved without withdrawing consent")
		}
		if useJack {
			w.apply(1, "fitTool")
		}
		w.run("bstrikeIron")
		if (w.g.Facts["forgeNoise"] == "dogs") == useJack {
			t.Fatal("wrong consequence for second blow")
		}
		w.restore()
		w.run("bslip")
		if w.g.Facts["forgeCount"] != "known" || w.g.W["order1"] > 0 {
			t.Fatal("paper or tool lost on restore")
		}
	}
}

func TestTablePrivacyAndRightToDecline(t *testing.T) {
	w := workAt(t, "IY", "D05")
	w.g.Facts["ending"] = "loss"
	w.g.Facts["master"] = "Y"
	w.run("bdoor 0pack 1stay 0sendCart 0stay")
	if w.g.Offer != "" {
		t.Fatal("old agreement should expire")
	}
	w.reject(1, "pack", w.g.View(1).Actions[0].Target)
	w.run("bsendCart 1twoTaps 0cloth")
	other := w.g.View(1)
	w.apply(0, "unspoken")
	if !reflect.DeepEqual(other, w.g.View(1)) {
		t.Fatal("revealed name choice early")
	}
	w.restore()
	w.run("1introduce 1opposite 0inviteNear")
	if w.g.View(1).Partner != "" || w.g.View(0).Partner != "Y" {
		t.Fatal("ignored a private name")
	}
	w.reject(0, "acceptSeat", w.g.View(1).Actions[0].Target)
	w.run("1declineSeat bfarewell")
	if w.g.W["together"] != 0 || !strings.Contains(w.g.View(1).Text, "Спрашивать имя") || !strings.Contains(w.g.View(0).Text, "Яр. Надо повторить") {
		t.Fatal("invitation or name forced")
	}
}

func TestGrateOnlyWhenPointedOut(t *testing.T) {
	w := workAt(t, "YI", "B02")
	before := w.g.View(0)
	w.run("1grate0 1grate1")
	if !reflect.DeepEqual(before, w.g.View(0)) {
		t.Fatal("private test shared without consent")
	}
	w.restore()
	w.apply(1, "pointGrate")
	if w.g.View(0).World["gratePoint"] != 1 {
		t.Fatal("public discovery absent")
	}
}

func TestForgePrivateReplyInArchive(t *testing.T) {
	w := walkThrough{t: t, g: New("night")}
	w.night(0, "D", "G")
	view := w.g.View(1)
	w.apply(0, "story.share.read.memory0")
	if !reflect.DeepEqual(view, w.g.View(1)) {
		t.Fatal("preview leak")
	}
	w.restore()
	w.apply(0, "story.share.give.memory0")
	if len(w.g.View(1).Journal) != len(view.Journal)+1 {
		t.Fatal("missing excerpt")
	}
	w.reject(0, "story.share.give.memory0", w.g.View(0).Actions[0].Target)
}
