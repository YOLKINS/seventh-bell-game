package game

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type command struct {
	Seat   int    `json:"seat"`
	Action string `json:"action"`
	Node   string `json:"node"`
}
type walkThrough struct {
	trace        []command
	t            *testing.T
	g            *Game
	alt          bool
	appeal       bool
	flipDecision int
	commands     int
}

func (w *walkThrough) apply(i int, id string) {
	w.t.Helper()
	v := w.g.View(i)
	var a Action
	choices := []string{}
	for _, x := range v.Actions {
		if x.ID == id {
			a = x
		}
		choices = append(choices, x.ID+either(x.Disabled == "", "", "!"))
	}
	if a.ID == "" || a.Disabled != "" {
		w.t.Fatalf("%s command %d: seat %d cannot use %s (%s), choices %v, position %v", v.Node, w.commands, i, id, a.Disabled, choices, w.g.Pos)
	}
	if err := w.g.Apply(i, id, a.Target); err != nil {
		w.t.Fatalf("%s command %d: seat %d %s: %v", v.Node, w.commands, i, id, err)
	}
	w.commands++
	w.trace = append(w.trace, command{i, id, v.Node})
}
func (w *walkThrough) story() {
	w.t.Helper()
	for n := 0; n < 50; n++ {
		advanced := false
		for i := range 2 {
			v := w.g.View(i)
			if v.End || v.Waiting || len(v.Actions) == 0 || !strings.HasPrefix(v.Actions[0].ID, "story.") {
				continue
			}
			if len(v.Actors) != 1 || !v.Private || v.CanMove {
				w.t.Fatalf("%s, unmasked personal scene", v.Node)
			}
			if v.Title == "" || v.Text == "" {
				w.t.Fatalf("%s, empty story page %s", v.Node, v.Actions[0].ID)
			}
			k := 0
			if w.alt && len(v.Actions) > 1 && !strings.HasPrefix(v.Actions[0].ID, "story.commit.") {
				k = 1
			}
			if w.flipDecision > 0 && w.flipDecision == w.g.Story.AtDecision(v.Node) && w.g.Story.Draft[i] == "" {
				k = 1 - k
			}
			if n := w.g.Story.AtDecision(v.Node); n != 0 && w.appeal && w.g.Story.Draft[i] == "" {
				w.appealBeforeSeal(i, n, k)
			} else {
				w.apply(i, v.Actions[k].ID)
			}
			advanced = true
			break
		}
		if !advanced {
			return
		}
	}
	w.t.Fatalf("story did not advance at %s", w.g.Node)
}
func (w *walkThrough) run(script string) {
	w.t.Helper()
	for _, step := range strings.Fields(script) {
		w.story()
		switch step[0] {
		case 'b':
			w.apply(0, step[1:])
			w.apply(1, step[1:])
		case '0', '1':
			w.apply(int(step[0]-'0'), step[1:])
		case '@':
			w.restore()
		default:
			w.t.Fatalf("bad script step %q", step)
		}
	}
}
func (w *walkThrough) restore() {
	w.t.Helper()
	data, err := json.Marshal(w.g)
	if err != nil {
		w.t.Fatal(err)
	}
	var restored Game
	if err = json.Unmarshal(data, &restored); err != nil {
		w.t.Fatal(err)
	}
	for i := range 2 {
		if !reflect.DeepEqual(w.g.View(i), restored.View(i)) {
			w.t.Fatalf("%s seat %d changed on restore", restored.Node, i)
		}
	}
	w.g = &restored
}
func (w *walkThrough) begin(a, b string) {
	w.t.Helper()
	w.run("0reply0 1reply1 0reply2 1reply0 0reply1 1skip 0hero" + a + " 1hero" + b + " 0choose 1choose")
	w.story()
	w.run("0gutter 0look 1chalk 1tap0 0prop 1pin0 0turnBoard 0ditch 1ditch 0inn bwood 0stove")
	if w.g.Mode == "night" {
		w.run("0call1 1answerCall0")
	}
	w.run("bleave")
}
func (w *walkThrough) mill() {
	w.t.Helper()
	w.run("0winch 1pole 0pull 1ripples 1hook1 0strain 1feelTow 0haul 0lever 1stop 0bridge 1drive 0ride 1gate1 0grip 0cast bcage bleave")
	if w.g.Mode != "demo" {
		w.run("0spool 1spool bready 0open 1open bready 0work")
	}
}
func TestDemo(t *testing.T) {
	w := walkThrough{t: t, g: New("demo")}
	w.begin("Y", "I")
	w.mill()
	w.run("bup bwear0 1buyvest @ 0buyvest bbuywax bleave")
	if w.g.Coins != 0 || w.g.W["vest"] != 2 {
		t.Fatal("bad receipt", w.g.W)
	}
	w.run("braft 0inspect 1hooks 0brace0 1save1 0ready @ 1ready 0brace0 1save1 bready 0look 0stay bfinish")
	if count(w.g.Cargo) != 2 || !w.g.View(0).End || !w.g.View(1).End {
		t.Fatal("bad demo end")
	}
	t.Logf("demo, %d commands", w.commands)
}
func (w *walkThrough) night(v int, a, b string) {
	w.t.Helper()
	w.appeal = v < 2
	w.begin(a, b)
	w.mill()
	if w.g.pair() == "DG" {
		d, h := num(w.g.side("D")), num(w.g.side("G"))
		w.run(d + "feel0 " + h + "grip1 " + d + "gentle " + h + "feel2 " + d + "grip1 " + h + "gentle")
	}
	switch v {
	case 0:
		w.run("bup bwear0")
	case 1:
		w.run("bdown bwear1")
	case 2:
		w.run("bfoot bwrap")
	case 3:
		w.run("bfoot bkeep")
	}
	w.run("broute" + num(v%3))
	if v%2 == 0 {
		w.run("0saltLamp 1saltEdge 0saltHeat 1saltTurn 0saltJoin bspoon 0vara 0case bpledge 1buyvest 0buyvest 0leave bclose")
	} else {
		w.run("bpass 0leave bclose")
	}
	w.story()
	w.run("0stair 1pier 0mark" + num(w.g.W["mark"]))
	if v == 1 {
		w.run("bcarry 0hooks 0brace0 1save1 bready 0brace0 1save1 bready")
	} else {
		if v%2 == 0 {
			w.run("0sled1")
		}
		w.run("braft 0inspect 0hooks 0brace0 1nail bready 0brace1 1nail bready")
	}
	w.run("bshore bkitchen")
	w.run("bmount 0probe bfight")
	if v == 2 {
		w.run("0stepC3 1stepD3 0chain 1other bready 0chain 1pin bready 0chain 1pin 1order bready")
	} else {
		w.run("0stepC3 1stepF3 0cover 1salt bready 0stepC2 1stepF2 0lock0 1lock1 bready 0lock0 1lock1 bready")
	}
	if v == 2 && w.g.Node != "R05" || v != 2 && w.g.Node != "R04" {
		w.t.Fatal("bad stag outcome", w.g.Node, w.g.Last)
	}
	w.run("0sluice")
	if !w.g.yi() {
		w.run(either(v%2 == 0, "bflood", "bdry"))
	}
	w.run("0sign")
	if w.g.pair() == "DG" {
		w.run(num(w.g.side("D")) + "tune 0sing 1carryTone 0inhale 0carryTone 1inhale")
	}
	w.run("0soot")
	if v == 0 {
		w.run("0case 0flipSlip 0peg1 @ 0rub 0ink1 0fold")
	}
	if v == 2 {
		w.run("0highmark 1kneel 1lowmark")
	}
	w.run("0wave bsignal" + num(v%3))
	if v == 0 {
		w.run("bford 0showProof")
	} else if v == 3 && w.g.W["children"] == 0 {
		w.run("bescort 0trail 1traceTurn blead0")
	} else {
		w.run("bbank 0chapel")
	}
	w.run("0rope 0hold 0measure 1glove 1white 1behind 0feed 1draw 0feed 1draw 0feed 1draw 1testReach 0rewind 1tar 1behind 0feed 1draw 0feed 1draw 1testReach 0letGo 1reachGlove 0tag 0stamp1 0think2 1tellMeasure bdrop 0close 1close 0call 1change")
	if w.g.pair() == "DG" {
		d, h := num(w.g.side("D")), num(w.g.side("G"))
		w.run("bsoundIron " + h + "pinAt" + either(w.alt, "2", "0") + " " + d + "damp" + either(w.alt, "0", "1") + " bstrikeIron " + either(v == 2, "bkeepPaper", "bslip"))
	}
	w.run("bstreet 0bolt 1stop0 bready 0plank 1clutch bready bout0")
	if v%2 == 0 {
		w.run("breturn")
	}
	w.run("bbanks")
	if !w.g.yi() {
		w.run("bsite" + num(v%2))
	}
	if w.g.yi() {
		y, i := num(w.g.side("Y")), num(w.g.side("I"))
		if w.g.Facts["bank"] == "hearth" {
			w.run(y + "frame " + i + "roll " + y + "shift " + i + "roll bsign")
		} else {
			w.run(y + "float " + i + "reach " + y + "shift " + i + "reach bsign")
		}
	} else {
		w.run("0place 1test 0shift bsign")
	}
	w.run("0shoes0 0grate 1ripple bfight")
	if v == 3 {
		for range 5 {
			w.run("0hide 1hide bready")
		}
		w.run("blose")
	} else {
		if v == 1 {
			w.run("0turn 1turn bready 0turn 1turn bready 0turn 1guard bready 0hide 1turn bready")
		} else {
			w.run("0work 1work bready 0work 1work bready 0switch 1switch bready")
		}
		if w.g.yi() {
			w.run("0ring")
		}
		if v == 2 {
			w.run("bchoir")
			if w.g.W["children"] == 0 {
				if w.g.W["bor"] == 1 && w.g.W["broken"] == 1 {
					w.run("bpatch")
				}
				w.run("0trail 1traceTurn blead0")
			}
			w.run("0verse0 1verse1 binvite bback bkeys0 bsong")
		} else {
			w.run(either(v == 0, "bsplit", "bword"))
		}
	}
	w.story()
	if w.g.Node != "D01" {
		w.run("0day")
	}
	w.run("0dawn")
	w.story()
	if w.g.yi() || w.g.pair() == "DG" {
		w.trays(v)
	}
	if v < 2 {
		w.run("0braceDoor 1giveGlove")
	}
	w.run("bdoor")
	if w.g.yi() || w.g.pair() == "DG" {
		if w.g.yi() {
			for j := range 2 {
				w.apply(j, either(w.g.hasWork(j) || v == 2, "stay", "pack"))
			}
			w.run("bsendCart")
		}
		w.run("0twoTaps 1" + either(v == 2, "cloth", "oneTap"))
		if v == 3 {
			w.run("0introduce 1unspoken")
		}
		w.run("0inviteNear 1opposite 1" + either(w.alt, "declineSeat", "acceptSeat"))
	} else {
		w.run("bsoup")
	}
	w.run("bfarewell")
	if w.g.Facts["ending"] != []string{"split", "word", "song", "loss"}[v] || !w.g.View(0).End || !w.g.View(1).End || w.g.Node != "D06" {
		w.t.Fatalf("invalid outcome %s", w.g.Node)
	}
	for n := 1; n <= 10; n++ {
		if w.g.Story.Choice(n) == "" {
			w.t.Fatalf("%s missing choice %d", w.g.pair(), n)
		}
	}
}
func TestEveryPair(t *testing.T) {
	traces := os.Getenv("SB_TRACES")
	if traces != "" {
		if !filepath.IsAbs(traces) {
			t.Fatal("SB_TRACES must be an absolute directory")
		}
		if err := os.MkdirAll(traces, 0700); err != nil {
			t.Fatal(err)
		}
	}
	seen := map[string]bool{}
	total, finished := 0, 0
	for i, a := range careers {
		for j, b := range careers {
			if j <= i {
				continue
			}
			for v := 0; v < 4; v++ {
				x, y := a.id, b.id
				if v%2 == 1 {
					x, y = y, x
				}
				t.Run(fmt.Sprintf("%s%s/%d", x, y, v), func(t *testing.T) {
					w := walkThrough{t: t, g: New("night"), alt: v%2 == 1}
					w.night(v, x, y)
					w.restore()
					for _, n := range w.g.History {
						seen[n] = true
					}
					total += w.commands
					finished++
					if traces != "" {
						data, err := json.Marshal(w.trace)
						if err != nil {
							t.Fatal(err)
						}
						path := filepath.Join(traces, w.g.pair()+num(v)+".json")
						if err = os.WriteFile(path, data, 0600); err != nil {
							t.Fatal(err)
						}
					}
				})
			}
		}
	}
	missing := []string{}
	for n := range area {
		if !seen[n] {
			missing = append(missing, n)
		}
	}
	if finished == 112 && (len(missing) != 0 || len(seen) != 73) {
		t.Fatalf("incomplete event tree: %v", missing)
	}
	t.Logf("%d reached nodes, %d commands; missing %v", len(seen), total, missing)
}
