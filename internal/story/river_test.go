package story

import (
	"encoding/json"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Each run picks only actions actually offered to the indicated hero.
// No answer is inserted into State to force the desired consequence.
type riverRun struct {
	s     State
	f     map[string]string
	pages map[string]Page
}

func runRiver(t *testing.T, reverse bool, ending string, plan, world map[string]string) riverRun {
	t.Helper()
	return playPair(t, "YI", reverse, ending, plan, world)
}

func playPair(t *testing.T, code string, reverse bool, ending string, plan, world map[string]string) riverRun {
	t.Helper()
	h := [2]string{code[:1], code[1:]}
	if reverse {
		h[0], h[1] = h[1], h[0]
	}
	r := riverRun{New(h), map[string]string{}, map[string]Page{}}
	s, f := &r.s, r.f
	for k, v := range world {
		f[k] = v
	}
	for _, node := range itinerary {
		if node == "B05" && ending == "loss" {
			node = "B07"
			f["ending"] = ending
		}
		if node == "D02" {
			f["ending"] = ending
		}
		for n := 0; !s.Done(node); n++ {
			if n >= 24 {
				t.Fatalf("%s did not end", node)
			}
			k := s.next(node)
			i := s.controller(k)
			if i < 0 {
				i = n % 2
				if s.Page(node, i, f).Waiting {
					i = 1 - i
				}
			}
			p := s.Page(node, i, f)
			key := h[i] + "-" + k
			if len(p.Options) == 0 || p.Waiting || p.Text == "" || len([]rune(p.Text)) > 510 {
				t.Fatalf("%s %s broken screen %+v", node, key, p)
			}
			r.pages[key] = p
			id := p.Options[0].ID
			if a := plan[k]; a != "" {
				id = k + "." + a
			}
			if a := plan[key]; a != "" {
				id = k + "." + a
			}
			if common(k) && s.VoteKey == k {
				id = k + "." + s.Votes[1-i]
			}
			if s.controller(k) == i {
				if other := s.Page(node, 1-i, f); len(other.Options) != 0 || !other.Waiting {
					t.Fatal("invalid participant", k)
				}
				if s.Act(node, 1-i, id, f) == nil {
					t.Fatal("wrong seat accepted", id)
				}
			}
			if s.Act(node, i, id, f) != nil {
				t.Fatalf("%s cannot play %s: %v", key, id, p.Options)
			}
			if s.Act(node, i, id, f) == nil {
				t.Fatalf("%s accepts replay", id)
			}
			if k == "lesson" && f["lesson"] != "" {
				t.Fatal("staying does not complete the lesson")
			}
		}
	}
	for k := range plan {
		if _, ok := r.pages[k]; !ok {
			if _, a := r.pages[h[0]+"-"+k]; !a {
				if _, b := r.pages[h[1]+"-"+k]; !b {
					t.Fatal("unused choice", k)
				}
			}
		}
	}
	return r
}

func optionOffered(p Page, id string) bool {
	return slices.ContainsFunc(p.Options, func(o Option) bool { return o.ID == id })
}

// An alternative with a different label on the same commands is insufficient.
// Require a new command, unavailable on the opposite path, for the OTHER hero.
func TestRiverEveryDecisionGivesPartnerAPersonalAction(t *testing.T) {
	scenes := [10][2]string{
		{"Y-rvTools", "Y-rvTools"}, {"I-rvTools", "I-rvTools"},
		{"I-rvShutter", "I-lesson"}, {"Y-rvOath", "Y-rvOath"},
		{"Y-boot", "Y-boot"}, {"I-rvWindow", "I-rvWindow"},
		{"Y-rvRope", "Y-rvRope"}, {"I-rvRelay", "I-rvRelay"},
		{"Y-rvWork", "Y-rvWork"}, {"I-hook", "I-hook"},
	}
	verifyPartnerActions(t, "YI", scenes)
}

func TestForgeEveryDecisionGivesPartnerAPersonalAction(t *testing.T) {
	var scenes [10][2]string
	for j, k := range []string{"G-fgTrade", "D-fgTrade", "G-fgTools", "D-fgTools", "G-fgDoor", "D-fgDoor", "G-fgDuty", "D-fgDuty", "G-fgGuide", "D-fgExit"} {
		scenes[j] = [2]string{k, k}
	}
	verifyPartnerActions(t, "DG", scenes)
}

func verifyPartnerActions(t *testing.T, code string, scenes [10][2]string) {
	t.Helper()
	for _, rev := range []bool{false, true} {
		for _, end := range []string{"split", "song", "word", "loss"} {
			for j, pages := range scenes {
				key := "d" + strconv.Itoa(j+1)
				left := playPair(t, code, rev, end, map[string]string{key: "L"}, nil)
				right := playPair(t, code, rev, end, map[string]string{key: "R"}, nil)
				if left.s.Heroes[left.s.owner(j+1)] == pages[0][:1] {
					t.Fatal("actor is own witness", key)
				}
				a, b := left.pages[pages[0]], right.pages[pages[1]]
				different := func(x, y Page) bool {
					for _, o := range x.Options {
						if !optionOffered(y, o.ID) {
							return true
						}
					}
					return false
				}
				if a.Text == b.Text || !different(a, b) || !different(b, a) {
					t.Fatalf("%s %s: no exchange of opportunities %+v %+v", key, end, a, b)
				}
			}
		}
	}
}

func TestRiverNoShortcutToEvidence(t *testing.T) {
	for _, tc := range []struct {
		p                   map[string]string
		learned, identified bool
	}{
		{map[string]string{}, false, false},
		{map[string]string{"d3": "R", "lesson": "R", "d5": "R", "boot": "hint"}, false, false},
		{map[string]string{"d3": "R", "rvListen": "breath", "d5": "R", "boot": "ask", "heel": "R"}, false, false},
		{map[string]string{"d3": "R", "rvListen": "chair", "d5": "R", "boot": "ask", "heel": "L", "clue": "R"}, true, true},
	} {
		r := runRiver(t, true, "song", tc.p, nil)
		if (r.f["lesson"] == "1") != tc.learned || r.s.identified() != tc.identified {
			t.Fatal(tc)
		}
		if optionOffered(r.pages["Y-rvList"], "rvList.close") != tc.identified {
			t.Fatal("independent identification required")
		}
		if strings.Contains(strings.Join(r.s.Journal(0), " "), "прокола на пятке") {
			t.Fatal("private identification leaked")
		}
	}
	for _, tc := range []struct{ gate, observation, answer string }{
		{"L", "seen", "unknown"}, {"R", "", "doubt"}, {"R", "seen", "time"},
	} {
		r := runRiver(t, false, "word", map[string]string{"d6": tc.gate}, map[string]string{"riverWindow": tc.observation})
		if r.s.iva("rvWindow") != tc.answer {
			t.Fatal("wrong source of certainty", tc)
		}
	}
}

func TestRiverTellDoesNotForceTrust(t *testing.T) {
	for _, tc := range []struct{ tell, mark, check string }{
		{"own", "named", "count"}, {"take", "pledge", "bond"}, {"quiet", "all", "shed"},
	} {
		for _, sig := range []string{"L", "R"} {
			r := runRiver(t, false, "word", map[string]string{"tell": tc.tell, "name": "R", "d9": sig}, nil)
			if r.s.iva("rvMark") != tc.mark || r.s.yar("rvCheck") != tc.check || !strings.Contains(r.pages["I-d9"].Text, r.s.orderTrace()) {
				t.Fatal(tc)
			}
			if (r.f["master"] == "Y") != (sig == "L") {
				t.Fatal("trust was decided for the player")
			}
			if tc.tell != "own" && strings.Contains(r.pages["I-rvHold"].Text, "отрезал") {
				t.Fatal("unoffered confession")
			}
		}
	}
	a := runRiver(t, false, "split", map[string]string{"d7": "R", "rvAside": "ruta"}, nil)
	b := runRiver(t, false, "split", map[string]string{"d7": "R", "rvAside": "unspoken"}, nil)
	if !reflect.DeepEqual(a.s.Journal(0), b.s.Journal(0)) || !reflect.DeepEqual(a.s.Page("D06", 0, a.f), b.s.Page("D06", 0, b.f)) {
		t.Fatal("overheard Ruta and Iva")
	}
}

func TestRiverLastHandAndLoss(t *testing.T) {
	for _, tc := range []struct{ light, hook, hand, retry, effect string }{
		{"L", "help", "lift", "", "смоле"},
		{"R", "cast", "haul", "", "шерстинку"},
		{"L", "help", "refuse", "reach", "царапина"},
		{"R", "cast", "refuse", "rest", "Ушёл"},
		{"L", "pull", "", "", "одном багре"},
		{"R", "sink", "", "", "под балкой"},
	} {
		plan := map[string]string{"d10": tc.light, "hook": tc.hook}
		// The hand is offered only if Iva asks. A second solo attempt
		// is possible only after Yar actually declined to help.
		if tc.hand != "" {
			plan["rvHand"] = tc.hand
		}
		if tc.retry != "" {
			plan["rvAlone"] = tc.retry
		}
		r := runRiver(t, true, "loss", plan, map[string]string{"met": "за печью"})
		if r.s.yar("rvHand") != tc.hand || r.s.iva("rvAlone") != tc.retry {
			t.Fatal(tc)
		}
		for i := range 2 {
			page := r.s.Page("D06", i, r.f)
			if !strings.Contains(strings.ToLower(page.Text), strings.ToLower(tc.effect)) || strings.Contains(page.Text, "за печью") {
				t.Fatalf("%+v: %s", tc, page.Text)
			}
		}
	}
}

func TestRiverOrderAndMorningAfterReload(t *testing.T) {
	for _, name := range []string{"L", "R"} {
		for _, sig := range []string{"L", "R"} {
			for _, call := range []string{"L", "R"} {
				for _, shift := range []string{"L", "R"} {
					r := runRiver(t, true, "word", map[string]string{"name": name, "d9": sig, "d8": call, "shift": shift}, map[string]string{"met": "за печью"})
					if (r.f["master"] == "Y") != (name == "R" && sig == "L") || (r.f["shift"] == "I") != (shift == "L") {
						t.Fatal(name, sig, call, shift)
					}
					data, err := json.Marshal(r.s)
					if err != nil {
						t.Fatal(err)
					}
					var back State
					if err = json.Unmarshal(data, &back); err != nil {
						t.Fatal(err)
					}
					for i := range 2 {
						p := back.Page("D06", i, r.f)
						if !reflect.DeepEqual(p, r.s.Page("D06", i, r.f)) || strings.Contains(p.Text, "за печью") {
							t.Fatal("word or reload changed", p.Text)
						}
					}
				}
			}
		}
	}
}
