package party

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"seventhbell/internal/game"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func action(t *testing.T, v game.View, key, id string) command {
	t.Helper()
	for _, a := range v.Actions {
		if a.ID == key && a.Disabled == "" {
			return command{Type: "act", ID: id, Action: key, Target: a.Target}
		}
	}
	t.Fatalf("%s: missing %s for seat %d", v.Node, key, v.Seat)
	return command{}
}

func snapshot(t *testing.T, v any) []byte {
	t.Helper()
	result, err := json.Marshal(v)
	check(t, err)
	return result
}

func TestInterruptedPaymentAndReplay(t *testing.T) {
	db := filepath.Join(t.TempDir(), "ночь 1.sqlite")
	s, err := openStore(db, "demo", true, false)
	check(t, err)
	if _, err = openStore(db, "demo", true, false); err == nil {
		t.Fatal("replaced existing save")
	}
	for i, item := range []string{"0skip", "1skip", "0heroY", "0choose", "1heroI", "1choose", "0skip", "1skip", "0wood"} {
		seat := int(item[0] - '0')
		check(t, s.apply(seat, action(t, s.state.View(seat), item[1:], fmt.Sprint(i))))
	}
	last := action(t, s.state.View(1), "wood", "at-fire")
	before := snapshot(t, s.state)
	coins := s.state.Coins
	_, err = s.db.Exec("CREATE TRIGGER interrupt BEFORE INSERT ON receipt BEGIN SELECT RAISE(ABORT, 'full'); END")
	check(t, err)
	if err = s.apply(1, last); !errors.Is(err, errDisk) || !bytes.Equal(before, snapshot(t, s.state)) {
		t.Fatal("early mutation on failed transaction")
	}
	check(t, s.db.Close())
	check(t, VerifyReplay(db))
	if _, err = openStore(db, "night", true, true); err == nil {
		t.Fatal("incompatible mode")
	}
	s, err = openStore(db, "demo", true, true)
	check(t, err)
	_, err = s.db.Exec("DROP TRIGGER interrupt")
	check(t, err)
	check(t, s.apply(1, last))
	check(t, s.db.Close())
	s, err = openStore(db, "demo", true, true)
	check(t, err)
	check(t, s.apply(1, last))
	if s.state.Coins != coins+2 {
		t.Fatal("incorrect payment after lost ack")
	}
	forged := last
	forged.Action = "porch"
	if !errors.Is(s.apply(1, forged), errConflict) {
		t.Fatal("ticket reused with different payload")
	}
	check(t, s.db.Close())
	check(t, VerifyReplay(db))
}

type message struct {
	Type    string
	ID      string
	Message string
	Both    bool
	View    game.View
}

func dial(t *testing.T, info Info, key string, seat, v int) *websocket.Conn {
	t.Helper()
	c, _, err := websocket.DefaultDialer.Dial(fmt.Sprintf("ws://127.0.0.1:%d/bell", info.Port), nil)
	check(t, err)
	t.Cleanup(func() { c.Close() })
	check(t, c.WriteJSON(command{Type: "hello", Version: v, Seat: &seat, Key: key}))
	return c
}
func expect(t *testing.T, c *websocket.Conn, kind string) message {
	t.Helper()
	check(t, c.SetReadDeadline(time.Now().Add(4*time.Second)))
	var m message
	check(t, c.ReadJSON(&m))
	if m.Type != kind {
		t.Fatalf("got %s, want %s", m.Type, kind)
	}
	return m
}

func TestLANProjectionAndReconnect(t *testing.T) {
	s, inf, err := Listen(Options{Path: filepath.Join(t.TempDir(), "test.sqlite"), Mode: "night"})
	check(t, err)
	defer s.Close()
	for _, c := range []*websocket.Conn{dial(t, inf, "wrong", 1, 1), dial(t, inf, inf.Code, 0, 1), dial(t, inf, inf.Code, 1, 2)} {
		expect(t, c, "reject")
	}
	a := dial(t, inf, inf.Token, 0, 1)
	if expect(t, a, "view").Both {
		t.Fatal("started solo")
	}
	b := dial(t, inf, inf.Code, 1, 1)
	va, vb := expect(t, a, "view"), expect(t, b, "view")
	if !va.Both || !vb.Both || va.View.Seat != 0 || vb.View.Seat != 1 {
		t.Fatal("seat assignment")
	}
	expect(t, dial(t, inf, inf.Code, 1, 1), "reject")
	c := action(t, vb.View, "reply2", "q1")
	check(t, b.WriteJSON(c))
	second := expect(t, b, "view")
	if second.View.Text == vb.View.Text {
		t.Fatal("no change")
	}
	// Drop the socket before reading the receipt. A ping is an ordering barrier:
	// a private answer is observable neither as content nor as a view packet.
	check(t, a.WriteJSON(command{Type: "ping"}))
	expect(t, a, "pong")
	check(t, b.Close())
	if expect(t, a, "view").Both {
		t.Fatal("guest still connected")
	}
	check(t, a.WriteJSON(action(t, va.View, "reply0", "alone")))
	if expect(t, a, "ack").Message == "" {
		t.Fatal("committed without partner")
	}
	b = dial(t, inf, inf.Code, 1, 1)
	vb = expect(t, b, "view")
	if !bytes.Equal(snapshot(t, second.View), snapshot(t, vb.View)) {
		t.Fatal("wrong projection after reconnect")
	}
	expect(t, a, "view")
	check(t, b.WriteJSON(c))
	if m := expect(t, b, "ack"); m.ID != c.ID || m.Message != "" {
		t.Fatal("lost ack replay")
	}
	check(t, b.WriteJSON(map[string]any{"type": "act", "seat": 0, "action": "skip", "id": "forged"}))
	if expect(t, b, "ack").Message == "" {
		t.Fatal("seat reassignment")
	}
}

func TestLocalCurtain(t *testing.T) {
	s, inf, err := Listen(Options{Path: filepath.Join(t.TempDir(), "two.sqlite"), Mode: "demo", Shared: true})
	check(t, err)
	defer s.Close()
	expect(t, dial(t, inf, inf.Code, 1, 1), "reject")
	a := dial(t, inf, inf.Token, 0, 1)
	first := expect(t, a, "view")
	check(t, a.WriteJSON(action(t, first.View, "skip", "a")))
	expect(t, a, "view")
	expect(t, a, "ack")
	b := dial(t, inf, inf.Token, 1, 1)
	other := expect(t, b, "view")
	if !other.Both || other.View.Seat != 1 || other.View.Text != first.View.Text {
		t.Fatal("curtain")
	}
	a.SetReadDeadline(time.Now().Add(time.Second))
	if _, _, err := a.ReadMessage(); err == nil {
		t.Fatal("old seat stayed active")
	}
}
func TestWireExamples(t *testing.T) {
	data, err := os.ReadFile("../../contracts/exchange.json")
	check(t, err)
	var fixture struct {
		Entry   command
		Step    command
		Refused []map[string]any
		OK      message
	}
	check(t, json.Unmarshal(data, &fixture))
	s, inf, err := Listen(Options{Path: filepath.Join(t.TempDir(), "fixture.sqlite"), Mode: "demo", Shared: true})
	check(t, err)
	defer s.Close()
	for _, entry := range fixture.Refused {
		entry["key"] = inf.Token
		c, _, e := websocket.DefaultDialer.Dial(fmt.Sprintf("ws://127.0.0.1:%d/bell", inf.Port), nil)
		check(t, e)
		check(t, c.WriteJSON(entry))
		expect(t, c, "reject")
		c.Close()
	}
	a := dial(t, inf, inf.Token, *fixture.Entry.Seat, fixture.Entry.Version)
	v := expect(t, a, "view")
	if len(v.View.Actions) == 0 || v.View.Actions[0].Target != fixture.Step.Target {
		t.Fatal("fixture target outdated")
	}
	check(t, a.WriteJSON(fixture.Step))
	expect(t, a, "view")
	m := expect(t, a, "ack")
	if m.ID != fixture.OK.ID || m.Message != fixture.OK.Message || m.Type != fixture.OK.Type {
		t.Fatal("wrong ack")
	}
}

func TestTwoLaunchersNeverOverwrite(t *testing.T) {
	name := filepath.Join(t.TempDir(), "same.sqlite")
	a, err := openStore(name, "night", false, false)
	check(t, err)
	defer a.db.Close()
	b, err := openStore(name, "night", false, true)
	check(t, err)
	defer b.db.Close()
	check(t, a.apply(0, action(t, a.state.View(0), "reply1", "first")))
	if b.apply(1, action(t, b.state.View(1), "reply2", "stale")) == nil {
		t.Fatal("overwrote last choice")
	}
	check(t, VerifyReplay(name))
}

// Replay the generated routes by submitting only the action identifiers
// available to the current player. Reopen at tactical boundaries and
// retransmit the last command as though its acknowledgement were lost.
func TestDurableRoutes(t *testing.T) {
	root := os.Getenv("SB_TRACES")
	if root == "" {
		t.Skip("run scripts/test.sh to generate traces first")
	}
	fieldCheckpoint := map[string]bool{"prop": true, "strain": true, "drive": true, "saltTurn": true, "rub": true, "kneel": true, "trail": true, "feed": true, "letGo": true, "giveGlove": true}
	paths, err := filepath.Glob(filepath.Join(root, "??[0-3].json"))
	check(t, err)
	if len(paths) != 112 {
		t.Fatalf("expected 112 traces, got %d", len(paths))
	}
	for _, file := range paths {
		t.Run(filepath.Base(file), func(t *testing.T) {
			var steps []struct {
				Seat         int
				Node, Action string
			}
			data, err := os.ReadFile(file)
			check(t, err)
			check(t, json.Unmarshal(data, &steps))
			name := filepath.Join(t.TempDir(), "session.sqlite")
			s, err := openStore(name, "night", false, false)
			check(t, err)
			defer func() {
				if s != nil {
					s.db.Close()
				}
			}()
			last := ""
			for k, step := range steps {
				v := s.state.View(step.Seat)
				if v.Node != step.Node {
					t.Fatalf("step %d expected %s at %s", k, step.Node, v.Node)
				}
				c := action(t, v, step.Action, fmt.Sprint(k))
				check(t, s.apply(step.Seat, c))
				if last != v.Node && (v.Node == "P06" || v.Node == "R03" || v.Node == "B03") ||
					fieldCheckpoint[c.Action] || strings.HasPrefix(c.Action, "keep.try.") || c.Action == "keep.seal" || strings.HasPrefix(c.Action, "story.ask.") {
					check(t, s.db.Close())
					s, err = openStore(name, "night", false, true)
					check(t, err)
					check(t, s.apply(step.Seat, c))
				}
				last = v.Node
			}
			for i := range 2 {
				if v := s.state.View(i); !v.End || !v.Private || v.Node != "D06" {
					t.Fatal("missing private ending")
				}
			}
			if filepath.Base(file) == "YI0.json" || filepath.Base(file) == "DG3.json" {
				check(t, s.db.Close())
				s = nil
				verifySoloArchive(t, name)
			}
			check(t, VerifyReplay(name))
		})
	}
}

func verifySoloArchive(t *testing.T, path string) {
	t.Helper()
	s, info, err := Listen(Options{Path: path, Mode: "night", Resume: true})
	check(t, err)
	defer s.Close()
	host := dial(t, info, info.Token, 0, 1)
	first := expect(t, host, "view")
	if first.Both || !first.View.End {
		t.Fatal("missing private archive")
	}
	cmd := action(t, first.View, "story.share.read.deed", "preview")
	check(t, host.WriteJSON(cmd))
	v := expect(t, host, "view").View
	if expect(t, host, "ack").Message != "" {
		t.Fatal("preview denied")
	}
	var forged command
	for _, a := range v.Actions {
		if a.ID == "story.share.give.deed" {
			if a.Disabled == "" {
				t.Fatal("disclose enabled alone")
			}
			forged = command{Type: "act", ID: "absent", Target: a.Target, Action: a.ID}
		}
	}
	if forged.ID == "" {
		t.Fatal("no preview")
	}
	check(t, host.WriteJSON(forged))
	if expect(t, host, "ack").Message == "" {
		t.Fatal("sent to an absent seat")
	}
	guest := dial(t, info, info.Code, 1, 1)
	back := expect(t, host, "view").View
	if back.Text != v.Text {
		t.Fatal("reconnect lost the preview")
	}
	for _, a := range expect(t, guest, "view").View.Actions {
		if a.ID == "story.share.letter" {
			t.Fatal("unconfirmed excerpt delivered")
		}
	}
}

func TestEarlierEditionPreserved(t *testing.T) {
	for _, version := range []string{"night-1", "night-2", "night-3"} {
		t.Run(version, func(t *testing.T) { checkEarlierEdition(t, version) })
	}
}

func checkEarlierEdition(t *testing.T, version string) {
	path := filepath.Join(t.TempDir(), "earlier.sqlite")
	s, err := openStore(path, "night", false, false)
	check(t, err)
	_, err = s.db.Exec("UPDATE night SET rules=?", version)
	check(t, err)
	check(t, s.db.Close())
	before, err := os.ReadFile(path)
	check(t, err)
	if old, err := openStore(path, "night", false, true); err == nil {
		old.db.Close()
		t.Fatal("opened the incompatible night")
	}
	after, err := os.ReadFile(path)
	check(t, err)
	if !bytes.Equal(before, after) {
		t.Fatal("earlier save was changed")
	}
}
