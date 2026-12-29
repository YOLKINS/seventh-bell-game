package story

import (
	"encoding/json"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

var itinerary = []string{"O03", "O06", "M01", "M07", "T01", "T06", "P01", "P02", "P08", "R01", "R06", "R09", "C01", "C03", "C04", "U01", "U03", "U06", "B05", "D02", "D03", "D04"}

// These inputs go through Page/Act, not an alternate story simulator.
// The same script works with either seating order and after a reload.
func drive(t *testing.T, h [2]string, mask, route int, restore bool) (State, map[string]string) {
	t.Helper()
	s := New(h)
	facts := map[string]string{"preference0": "123", "preference1": "312"}
	for _, node := range itinerary {
		if node == "B05" && route == 3 {
			node = "B07"
			facts["ending"] = "loss"
		}
		if node == "D02" {
			facts["ending"] = []string{"split", "word", "song", "loss"}[route]
			facts["leader"] = pick(s.Choice(4), "adult", "kids")
			facts["keys"] = pick(s.Choice(7), "two", "guard")
		}
		for count := 0; !s.Done(node); count++ {
			if count >= 30 {
				t.Fatalf("stuck at %v %s %s", h, node, s.next(node))
			}
			i := count % 2
			p := s.Page(node, i, facts)
			if p.Waiting {
				i = 1 - i
				p = s.Page(node, i, facts)
			}
			key := s.next(node)
			if len(p.Options) == 0 || p.Title == "" || p.Text == "" || p.Waiting || p.Done {
				t.Fatalf("%s %s %s seat=%d invalid view %#v", s.pair(), node, key, i, p)
			}
			if utf8.RuneCountInString(p.Text) > 510 {
				t.Fatalf("%s %s too long %d", s.pair(), key, utf8.RuneCountInString(p.Text))
			}
			for _, v := range p.Options {
				if v.ID == "" || v.Label == "" || strings.ContainsAny(v.Label+v.Hint+p.Text, "*[]<>#") {
					t.Fatalf("invalid prose %s %s %#v", s.pair(), key, p)
				}
			}
			id := p.Options[0].ID
			if common(key) && s.VoteKey != "" {
				id = key + "." + s.Votes[1-i]
			} else if key[0] == 'd' && number(key) > 0 {
				if (mask>>(number(key)-1))&1 == 1 {
					id = key + ".R"
				}
			} else if len(p.Options) > 1 {
				id = p.Options[route%len(p.Options)].ID
			}
			if err := s.Act(node, i, id, facts); err != nil {
				t.Fatalf("choice %s %s: %v", node, id, err)
			}
			if err := s.Act(node, i, id, facts); err == nil {
				t.Fatalf("repeat: %s %s", node, id)
			}
			if restore && count == 0 {
				bytes, err := json.Marshal(s)
				if err != nil {
					t.Fatal(err)
				}
				var back State
				if err = json.Unmarshal(bytes, &back); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(back, s) {
					t.Fatalf("restore %s", node)
				}
				s = back
			}
		}
	}
	return s, facts
}

func TestFullNight(t *testing.T) {
	for a, x := range heroes {
		for _, y := range heroes[a+1:] {
			code := string(x) + string(y)
			t.Run(code, func(t *testing.T) {
				if Pair(string(y), string(x)) != code || Title(code) == "" {
					t.Fatal("bad key")
				}
				for _, h := range [][2]string{{string(x), string(y)}, {string(y), string(x)}} {
					for route, mask := range []int{0, 1023, 341, 682} {
						s, facts := drive(t, h, mask, route, route == 1)
						if name, desc := s.PairMove(); name == "" || desc == "" {
							t.Fatal("missing move")
						}
						if s.dawn(facts) == "" {
							t.Fatal("missing dawn")
						}
						if route == 3 && s.dawn(facts) != s.story().Lost {
							t.Fatal("victory mixed into loss")
						}
						count := [2]int{}
						for n := 1; n <= 10; n++ {
							expected := "L"
							if (mask>>(n-1))&1 == 1 {
								expected = "R"
							}
							if s.Choice(n) != expected {
								t.Fatalf("missing decision %d", n)
							}
							count[s.owner(n)]++
						}
						if count != [2]int{5, 5} {
							t.Fatalf("ownership %v", count)
						}
						for _, hero := range heroes {
							k := string(hero)
							if (s.Guest(k) == "") != strings.Contains(code, k) {
								t.Fatalf("guest %s", k)
							}
						}
						for c := 1; c <= 7; c++ {
							if s.Chapter(c) == "" {
								t.Fatalf("chapter %d", c)
							}
						}
						if code != "YI" && !s.complete("focus") {
							t.Fatal("missing pair cut-in")
						}
						for i := 0; i < 2; i++ {
							if s.Order(i) == "" || s.Feeling(i) == "" || s.epilogue(i, facts) == "" || len(s.Page("D06", i, facts).Options) < 5 {
								t.Fatal("personal ending")
							}
							if strings.Contains(strings.Join(s.Journal(i), " "), s.story().Private[h[1-i]].Secret) {
								t.Fatal("partner secret exposed")
							}
						}
					}
				}
			})
		}
	}
}

func TestPrivateUntilExplicitlyGiven(t *testing.T) {
	s, f := drive(t, [2]string{"I", "Y"}, 0, 0, false)
	records := s.Journal(0)
	first := s.Page("D06", 0, f)
	if err := s.Act("D06", 1, "share.give.secret", f); err == nil {
		t.Fatal("no preview")
	}
	if err := s.Act("D06", 1, "share.read.secret", f); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(s.Journal(0), records) || !reflect.DeepEqual(first, s.Page("D06", 0, f)) {
		t.Fatal("preview leak")
	}
	expected := s.story().Private["Y"].Secret
	if err := s.Act("D06", 1, "share.give.secret", f); err != nil {
		t.Fatal(err)
	}
	if err := s.Act("D06", 1, "share.give.secret", f); err == nil {
		t.Fatal("double publish")
	}
	after := s.Journal(0)
	if len(after) != len(records)+1 || !strings.Contains(after[len(records)], expected) {
		t.Fatal("wrong fragment")
	}
	if strings.Contains(strings.Join(after, " "), s.story().Private["Y"].Ask) {
		t.Fatal("other disclosure")
	}
	blob, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var restored State
	if err = json.Unmarshal(blob, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.Act("D06", 0, "share.letter", f) != nil || !strings.Contains(restored.Page("D06", 0, f).Text, expected) {
		t.Fatal("approved fragment lost on reload")
	}
	if restored.Act("D06", 0, "share.close", f) != nil || restored.Act("D06", 1, "share.letter", f) == nil {
		t.Fatal("letter addressed to the wrong player")
	}
}

func TestRightHandRequest(t *testing.T) {
	// In this booklet the right ending is printed before the left.
	s, f := drive(t, [2]string{"G", "D"}, 1<<8, 0, false)
	if !strings.Contains(s.Page("D06", 1, f).Text, "На последнем у меня голос сел.") {
		t.Fatal("wrong personal ending for DG.09 R")
	}
}

func TestDisagreement(t *testing.T) {
	s := New([2]string{"D", "M"})
	f := map[string]string{}
	for i, x := range []string{"L", "R"} {
		if err := s.Act("P02", i, "c4."+x, f); err != nil {
			t.Fatal(err)
		}
	}
	if s.Done("P02") || s.Chapter(4) != "" {
		t.Fatal("mismatched votes accepted")
	}
	if err := s.Act("P02", 0, "c4.R", f); err != nil {
		t.Fatal(err)
	}
	if s.Chapter(4) != "R" {
		t.Fatal("consensus missing")
	}
	if err := s.Act("R09", 1, "d5.L", f); err == nil || s.Choice(5) != "" {
		t.Fatal("wrong actor")
	}
}

func TestRejectUnknown(t *testing.T) {
	for _, s := range []State{{}, New([2]string{"Y", "Y"}), New([2]string{"", "S"})} {
		if !s.Done("O03") || !s.Page("D06", 0, nil).Done || s.Act("O03", 0, "start.L", nil) == nil {
			t.Fatal("no cast")
		}
	}
	s := New([2]string{"Y", "S"})
	for _, n := range []int{-1, 0, 11} {
		if s.Choice(n) != "" {
			t.Fatal("invalid decision " + strconv.Itoa(n))
		}
	}
	if !s.Done("R06") || !s.Done("ZZ") || s.Act("O03", -1, "start.L", nil) == nil {
		t.Fatal("unknown input")
	}
}

func TestPhysicalVariations(t *testing.T) {
	for id, p := range book.Pairs {
		for pass, group := range []map[string][]variation{market, waterside} {
			body := p.Context[1]
			if pass == 1 {
				body = p.Turn
			}
			for _, v := range group[id] {
				if v.literal(body) == "" || v.left == v.right || v.decision < 1 || v.decision > 4 {
					t.Errorf("%s missing condition %q … %q", id, v.from, v.through)
				}
			}
		}
	}
}

// Exhaust all ten binary decisions via the same validation as a live hand.
// Non-story nodes (combat, markets and transport) are intentionally absent.
func TestDecisionMatrix(t *testing.T) {
	if testing.Short() {
		t.Skip("28 x 1024 permutations")
	}
	for a, x := range heroes {
		for _, y := range heroes[a+1:] {
			h := [2]string{string(x), string(y)}
			code := h[0] + h[1]
			t.Run(code, func(t *testing.T) {
				outcomes := map[string]bool{}
				for mask := 0; mask < 1024; mask++ {
					s := New(h)
					facts := map[string]string{}
					nodes := []string{"M07", "T06", "R09", "C04", "B05"}
					if code == "YI" {
						nodes = []string{"M07", "T06", "P01", "R06", "C03", "C04", "U06", "D02"}
					}
					var made [2]int
					for _, node := range nodes {
						for actions := 0; !s.Done(node); actions++ {
							if actions > 10 {
								t.Fatalf("%s mask %d: no progress", node, mask)
							}
							k := s.next(node)
							i := s.controller(k)
							if i == -1 {
								i = actions % 2
							}
							if s.Answers[k][i] != "" {
								i = 1 - i
							}
							n := 0
							if k[0] == 'd' {
								n = number(k)
							}
							id := ""
							if n > 0 {
								made[i]++
								id = k + "." + []string{"L", "R"}[(mask>>(n-1))&1]
							} else {
								p := s.Page(node, i, facts)
								if len(p.Options) == 0 {
									t.Fatalf("%d %v %s: waiting", mask, h, k)
								}
								id = p.Options[0].ID
								if k == "name" {
									id = "name.R"
								}
							}
							if err := s.Act(node, i, id, facts); err != nil {
								t.Fatalf("mask=%d %v %s: %v", mask, h, id, err)
							}
						}
					}
					if made != [2]int{5, 5} {
						t.Fatalf("mask %d: %v", mask, made)
					}
					if code != "YI" {
						p := s.story()
						expected := s.Choice(p.Branch[0])+s.Choice(p.Branch[1]) == p.Test
						if (s.branch() == p.Special) != expected {
							t.Fatal("early condition", mask)
						}
					}
					for _, e := range []string{"split", "word", "song", "loss"} {
						facts["ending"] = e
						if s.Choice(4) == "R" {
							facts["leader"] = "kids"
						}
						if s.Choice(7) == "R" {
							facts["keys"] = "guard"
						}
						text := s.dawn(facts)
						if text == "" {
							t.Fatalf("empty frame %s %d", e, mask)
						}
						outcomes[text] = true
					}
				}
				if len(outcomes) != 13 {
					t.Fatalf("got %d distinct dawns, expected twelve victory frames and one loss", len(outcomes))
				}
			})
		}
	}
}
