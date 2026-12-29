package game

import (
	"reflect"
	"strings"
	"testing"
)

// These commands are also exported into the full client and SQLite runs.
func (w *walkThrough) trays(route int) {
	w.t.Helper()
	for i := range 2 {
		v := w.g.View(i)
		tokens := w.g.Story.Tokens(i)
		if len(tokens) != 5 || !v.Private || v.Partner != "" || v.CanMove || len(v.Actors) != 1 || len(v.Actions) != 6 || v.World["keepsake"] == 0 {
			w.t.Fatalf("%s: expected a private tray, got %s", w.g.pair(), v.Title)
		}
		other := w.g.View(1 - i)
		for j, n := range tokens {
			if v.World["token"+num(j)] != n || v.Actions[j].ID != "keep.look."+num(n) || v.Actions[j].X < 0 {
				w.t.Fatal("bad tray marker")
			}
		}
		n := tokens[(route+i)%5]
		w.apply(i, "keep.look."+num(n))
		if !reflect.DeepEqual(other, w.g.View(1-i)) {
			w.t.Fatal("other reader saw focus")
		}
		if w.g.View(i).World["focusToken"] != n {
			w.t.Fatal("wrong impression")
		}
		choices := w.g.View(i).Actions
		if len(choices) != 3 || choices[0].Hint == "" || choices[1].Hint == "" {
			w.t.Fatal("missing cost")
		}
		w.apply(i, choices[0].ID)
		stale := w.g.View(i).Actions[0]
		w.restore()
		w.apply(i, "keep.amend")
		if w.g.Apply(i, "keep.seal", stale.Target) == nil {
			w.t.Fatal("a cancelled gesture was sealed")
		}
		if route == 3 && i == 0 {
			w.apply(i, "keep.back")
			w.apply(i, "keep.leave")
			n = 0
		} else {
			w.apply(i, choices[(route+i)%2].ID)
		}
		if !reflect.DeepEqual(other, w.g.View(1-i)) {
			w.t.Fatal("pending gesture leaked")
		}
		w.apply(i, "keep.seal")
		w.restore()
		if k := w.g.Story.Keeps[i]; k.Chosen != n || !k.Done || k.Result == "" {
			w.t.Fatal("lost morning")
		}
		if i == 0 {
			if !reflect.DeepEqual(other, w.g.View(1-i)) {
				w.t.Fatal("first seal leaked")
			}
			w.apply(i, "keep.look."+num(tokens[4]))
			v = w.g.View(i)
			if len(v.Actions) != 1 || v.Actions[0].ID != "keep.back" || v.World["markToken"] != n {
				w.t.Fatal("second deed allowed or mark moved")
			}
		}
	}
	for i := range 2 {
		v := w.g.View(i)
		if v.Private || v.World["keepsake"] != 0 || v.Actions[0].ID != "door" {
			w.t.Fatal("table did not return")
		}
	}
}

func TestSeparateLastDeedAndTrace(t *testing.T) {
	for _, pair := range []string{"YI", "DG"} {
		w := walkThrough{t: t, g: New("night")}
		w.night(0, pair[:1], pair[1:])
		for i := range 2 {
			v := w.g.View(i)
			other := w.g.View(1 - i)
			k := w.g.Story.Keeps[i]
			if !v.End || !strings.Contains(v.Text, k.Result) || v.World["markToken"] != k.Chosen {
				t.Fatal("missing private ending")
			}
			if !w.g.CanReadAlone(i, "story.share.read.deed") || w.g.CanReadAlone(i, "story.share.give.deed") {
				t.Fatal("incorrect solo permissions")
			}
			id := "trace" + num(k.Chosen)
			w.apply(i, "story.share.read."+id)
			w.restore()
			page := w.g.View(i)
			if strings.Contains(page.Text, k.Result) || !reflect.DeepEqual(w.g.View(1-i), other) || page.World["focusToken"] != k.Chosen {
				t.Fatal("preview leaked")
			}
			if w.g.Apply(i, "story.share.give.deed", page.Actions[0].Target) == nil {
				t.Fatal("wrong disclosure")
			}
			w.apply(i, "story.share.give."+id)
			letter := w.g.Story.Letter[1-i]
			if !strings.Contains(letter, page.Text) || strings.Contains(letter, k.Result) {
				t.Fatal("wrong excerpt")
			}
			w.apply(i, "story.share.read."+id)
			if w.g.Apply(i, "story.share.give."+id, w.g.View(i).Actions[0].Target) == nil {
				t.Fatal("repeat disclosure")
			}
			w.apply(i, "story.share.close")
			w.apply(i, "story.share.read.deed")
			if k.Label == "" || w.g.View(i).Text != k.Label+"\n"+k.Result {
				t.Fatal("result changed")
			}
			w.apply(i, "story.share.close")
		}
	}
}

func (w *walkThrough) appealBeforeSeal(i, n, k int) {
	w.t.Helper()
	owner, other := w.g.View(i), w.g.View(1-i)
	if !other.Waiting || len(other.Actions) != 2 || len(owner.Actions) != 2 || owner.Actions[0].Hint == "" || owner.Actions[1].Hint == "" {
		w.t.Fatalf("%s decision %d: missing price or right to speak", w.g.pair(), n)
	}
	choice := owner.Actions[k]
	if w.g.Apply(1-i, choice.ID, other.Actions[0].Target) == nil {
		w.t.Fatal("witness cast decision")
	}
	w.apply(i, choice.ID)
	stale := w.g.View(i).Actions[0]
	if w.g.Story.Choice(n) != "" || !reflect.DeepEqual(other, w.g.View(1-i)) || !strings.HasPrefix(stale.ID, "story.commit.") {
		w.t.Fatal("owner's uncommitted decision was visible", w.g.pair(), n)
	}
	ask := other.Actions[n%2]
	w.apply(1-i, ask.ID)
	w.restore()
	if !strings.Contains(w.g.View(i).Text, ask.Label) || w.g.Apply(i, stale.ID, stale.Target) == nil ||
		w.g.Apply(1-i, ask.ID, ask.Target) == nil || w.g.Story.Choice(n) != "" {
		w.t.Fatal("the appeal was missed or the decision was sealed", n)
	}
	if n == 1 {
		w.apply(i, "story.withdraw")
		w.apply(i, choice.ID)
	}
}

// Full engine counterfactuals use the same commands, route adaptations and
// transport-facing projections as TestEveryPair. Change only one dN policy.
func TestCounterfactualNights(t *testing.T) {
	for _, code := range []string{"YI", "DG"} {
		for route := range 4 {
			t.Run(code+num(route), func(t *testing.T) {
				play := func(flip int) *walkThrough {
					w := &walkThrough{t: t, g: New("night"), alt: route%2 == 1, flipDecision: flip}
					w.night(route, string(code[route%2]), string(code[1-route%2]))
					return w
				}
				before := play(0)
				for n := 1; n <= 10; n++ {
					after := play(n)
					for j := 1; j <= 10; j++ {
						if (before.g.Story.Choice(j) != after.g.Story.Choice(j)) != (j == n) {
							t.Fatalf("d%d unexpectedly changed at d%d", n, j)
						}
					}
					id := "story.share.read.trace" + num(n)
					i := 0
					for _, v := range before.g.Story.Tokens(1) {
						if n == v {
							i = 1
						}
					}
					read := func(w *walkThrough) string {
						if w.g.Apply(1-i, id, w.g.View(1 - i).Actions[0].Target) == nil {
							t.Fatal("private return belongs to wrong seat")
						}
						w.apply(i, id)
						text := w.g.View(i).Text
						w.apply(i, "story.share.close")
						return text
					}
					if read(before) == read(after) {
						t.Fatal("unchanged partner view for decision", n)
					}
				}
			})
		}
	}
}

func TestSketchIsNotAnEyewitness(t *testing.T) {
	for _, pair := range []string{"YI", "IY"} {
		for _, mode := range []string{"silent", "sketch", "both"} {
			w := workAt(t, pair, "C03")
			y, i := w.g.side("Y"), w.g.side("I")
			before := w.g.View(i)
			for _, a := range []string{"still", "glass", "angle"} {
				w.apply(y, a)
			}
			if !reflect.DeepEqual(before, w.g.View(i)) {
				t.Fatal("private comparison escaped")
			}
			if mode != "silent" {
				w.apply(y, "showAngle")
			}
			if mode == "both" {
				for _, a := range []string{"still", "glass", "angle"} {
					w.apply(i, a)
				}
			}
			w.apply(i, "close")
			w.apply(y, "close")
			w.restore()
			v := w.g.View(i)
			expected := map[string]string{"silent": "doubt", "sketch": "sketch", "both": "time"}[mode]
			if v.Actions[0].ID != "story.rvWindow."+expected {
				t.Fatalf("%s %s: %v", pair, mode, v.Actions)
			}
			if mode != "both" && w.g.Apply(i, "story.rvWindow.time", v.Actions[0].Target) == nil {
				t.Fatal("accepted second-hand proof")
			}
		}
	}
}
