package story

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The two worlds differ by exactly one original decision. The witness must
// have a distinct observation *and* two playable, priced consequences in each.
func TestTwentyDecisionsToDawn(t *testing.T) {
	for _, pair := range []string{"YI", "DG"} {
		for _, reverse := range []bool{false, true} {
			for _, end := range []string{"split", "song", "word", "loss"} {
				for n := 1; n <= 10; n++ {
					key := "d" + strconv.Itoa(n)
					l := playPair(t, pair, reverse, end, map[string]string{key: "L"}, nil)
					r := playPair(t, pair, reverse, end, map[string]string{key: "R"}, nil)
					i := 1 - l.s.owner(n)
					a, b := l.s.trace(i, n, l.f), r.s.trace(i, n, r.f)
					if a.Seen == b.Seen && a.After == b.After || a.Gestures == b.Gestures {
						t.Errorf("%s %s %s: indistinct return %q / %q", pair, key, end, a.Object, b.Object)
					}
					for _, run := range []riverRun{l, r} {
						s, f := run.s, run.f
						token := "look." + strconv.Itoa(n)
						if len(s.Tokens(i)) != 5 || s.trace(1-i, n, f) != (Trace{}) || s.ActToken(1-i, token, f) == nil || s.ActToken(i, "seal", f) == nil {
							t.Fatal("wrong owner or premature seal", pair, key)
						}
						if err := s.ActToken(i, token, f); err != nil {
							t.Fatal(err)
						}
						item := s.trace(i, n, f)
						verifyObject(t, pair, key, end, item)
						for _, a := range item.Gestures {
							copy := s
							before := copy.TokenPage(1-i, f)
							other := copy.Journal(1 - i)
							for _, cmd := range []string{"try." + a.ID, "seal"} {
								if err := copy.ActToken(i, cmd, f); err != nil {
									t.Fatal(pair, key, end, cmd, err)
								}
							}
							if !reflect.DeepEqual(before, copy.TokenPage(1-i, f)) || !slices.Equal(other, copy.Journal(1-i)) || copy.ActToken(i, "seal", f) == nil || copy.ActToken(i, "leave", f) == nil {
								t.Fatal("double or public action", pair, key)
							}
							if copy.Keeps[i].Chosen != n || !strings.Contains(copy.epilogue(i, f), a.Result) || strings.Contains(copy.epilogue(1-i, f), a.Result) {
								t.Fatal("lost or leaked personal future", pair, key)
							}
						}
					}
				}
			}
		}
	}
}

func verifyObject(t *testing.T, pair, key, end string, m Trace) {
	t.Helper()
	a, b := m.Gestures[0], m.Gestures[1]
	if m.Object == "" || m.Seen == "" || m.After == "" || a.ID == b.ID || a.Label == b.Label || a.Result == b.Result {
		t.Fatalf("unwritten object %s %s %s %+v", pair, key, end, m)
	}
	for _, g := range m.Gestures {
		if g.ID == "" || len("keep.try."+g.ID) > 64 || g.Label == "" || g.Cost == "" || g.Result == "" {
			t.Fatal("unpriced gesture", pair, key, end, m.Object)
		}
	}
}

// Go through the actual invitation for each answer rather than injecting
// an inventory. Some uncommon permissions only exist on a particular route.
func TestAlternativeAnswersKeepTheirPrice(t *testing.T) {
	for pair, keys := range map[string][]string{
		"DG": {"G-fgTrade", "D-fgTrade", "G-fgTools", "D-fgTools", "G-fgDoor", "D-fgDoor", "G-fgDuty", "D-fgDuty", "G-fgGuide", "D-fgExit"},
		"YI": {"Y-rvTools", "I-rvTools", "I-rvShutter", "Y-rvOath", "Y-boot", "I-rvWindow", "Y-rvRope", "I-rvRelay", "Y-rvWork", "I-hook"},
	} {
		for _, end := range []string{"song", "loss"} {
			for _, side := range []string{"L", "R"} {
				plan := map[string]string{}
				for n := 1; n <= 10; n++ {
					plan["d"+strconv.Itoa(n)] = side
				}
				base := playPair(t, pair, false, end, plan, nil)
				for j, k := range keys {
					if k == "I-rvShutter" && side == "R" {
						k = "I-lesson"
					}
					actions := base.pages[k].Options
					if len(actions) < 2 {
						t.Fatalf("no response %s %s %s", k, side, end)
					}
					for _, a := range actions {
						plan[k] = strings.SplitN(a.ID, ".", 2)[1]
						run := playPair(t, pair, false, end, plan, nil)
						delete(plan, k)
						n := j + 1
						verifyObject(t, pair, k+"/"+a.ID, end, run.s.trace(1-run.s.owner(n), n, run.f))
					}
				}
			}
		}
	}
}

func TestTwelvePlayableMornings(t *testing.T) {
	scenes := map[string]bool{}
	for _, end := range []string{"split", "word", "song"} {
		for _, x := range []string{"L", "R"} {
			for _, y := range []string{"L", "R"} {
				results := map[string]bool{}
				for _, a := range []string{"L", "R"} {
					for _, b := range []string{"L", "R"} {
						plan := map[string]string{"Y-rvDay": a, "I-rvDay": b}
						world := map[string]string{}
						switch end {
						case "split":
							plan["d6"] = x
							plan["d8"] = pick(y, "R", "L")
						case "word":
							plan["name"] = "R"
							plan["d9"] = x
							plan["d10"] = y
						case "song":
							world["keys"] = pick(x, "two", "guard")
							world["leader"] = pick(y, "kids", "adult")
						}
						run := runRiver(t, a == "R", end, plan, world)
						if run.s.dawnKey(run.f) != x+y {
							t.Fatalf("%s %s%s: wrong morning", end, x, y)
						}
						scene := run.pages["Y-rvDay"]
						scenes[scene.Text] = true
						if len(scene.Options) != 2 || scene.Text != run.pages["I-rvDay"].Text || reflect.DeepEqual(scene.Options, run.pages["I-rvDay"].Options) {
							t.Fatal("missing second hand", end, x, y)
						}
						p, q := run.pages["Y-rvOutcome"].Text, run.pages["I-rvOutcome"].Text
						if p == "" || q == "" {
							t.Fatal("empty morning")
						}
						if end == "word" && x+y == "RR" {
							if p == q {
								t.Fatal("revealed meeting place")
							}
						} else if p != q {
							t.Fatal("different shared work")
						}
						results[p+"|"+q] = true
					}
				}
				if len(results) != 4 {
					t.Fatal("indistinct hand", end, x, y)
				}
			}
		}
	}
	if len(scenes) != 12 {
		t.Fatal("missing dawn", len(scenes))
	}
	lost := runRiver(t, true, "loss", nil, nil)
	if _, ok := lost.pages["Y-rvDay"]; ok {
		t.Fatal("victory work after loss")
	}
}

// Every arrangement of the ten decisions plays from the prologue through
// the actual morning steps. Rotate endings and incidental answer policies.
// This is not a claim to cover every combination of secondary actions.
func TestAllDecisionsReachBothTrays(t *testing.T) {
	for _, pair := range []string{"YI", "DG"} {
		t.Run(pair, func(t *testing.T) {
			t.Parallel()
			for mask := 0; mask < 1024; mask++ {
				h := [2]string{pair[:1], pair[1:]}
				if mask&16 != 0 {
					h[0], h[1] = h[1], h[0]
				}
				s, f := drive(t, h, mask, ((mask>>4)^mask^(mask>>8))%4, false)
				for i := range 2 {
					if len(s.Tokens(i)) != 5 {
						t.Fatal("incomplete hand", mask, i)
					}
					for _, n := range s.Tokens(i) {
						a := s.trace(i, n, f)
						verifyObject(t, pair, strconv.Itoa(mask)+"/d"+strconv.Itoa(n), f["ending"], a)
						if (s.Choice(n) == "R") != (mask&(1<<(n-1)) != 0) {
							t.Fatal("choice changed", mask, n)
						}
					}
				}
			}
		})
	}
}

func TestSketchMayBeKeptWithoutTestifying(t *testing.T) {
	for _, a := range []string{"sketch", "smear", "doubt"} {
		r := runRiver(t, false, "split", map[string]string{"d6": "R", "I-rvWindow": a}, map[string]string{"riverSketch": "given"})
		if optionOffered(r.pages["I-rvWindow"], "rvWindow.time") {
			t.Fatal("sketch treated as proof")
		}
		verifyObject(t, "YI", a, "split", r.s.trace(1, 6, r.f))
	}
}
