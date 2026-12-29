package party

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Use the same trace and action surface as the clients, stopping at the
// old bracket. Isolate rule/serialization costs from the Mac's fsync latency.
func BenchmarkInquiry(b *testing.B) {
	root := os.Getenv("SB_TRACES")
	if root == "" {
		b.Skip("generate YI0 with scripts/test.sh")
	}
	data, err := os.ReadFile(filepath.Join(root, "YI0.json"))
	if err != nil {
		b.Fatal(err)
	}
	var steps []struct {
		Seat         int
		Node, Action string
	}
	if err = json.Unmarshal(data, &steps); err != nil {
		b.Fatal(err)
	}
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	s := &store{db: db, mode: "night"}
	if err = s.create(); err != nil {
		b.Fatal(err)
	}
	issue := func(i int, id string, ticket int) {
		for _, a := range s.state.View(i).Actions {
			if a.ID == id && a.Disabled == "" {
				if e := s.apply(i, command{Type: "act", ID: fmt.Sprint(ticket), Action: id, Target: a.Target}); e != nil {
					b.Fatal(e)
				}
				return
			}
		}
		b.Fatal("unavailable", s.state.Node, id)
	}
	for n, x := range steps {
		if x.Node == "R09" && x.Action == "soot" {
			break
		}
		issue(x.Seat, x.Action, n)
	}
	if s.state.Node != "R09" {
		b.Fatal("bracket missing")
	}
	issue(0, "soot", len(steps))
	b.Run("TwoViews", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			for seat := range 2 {
				v := s.state.View(seat)
				if v.Node != "R09" {
					b.Fatal("view")
				}
			}
		}
	})
	n := len(steps) + 1
	b.Run("ObserveAndCommit", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			issue(0, "soot", n)
			n++
		}
	})
}
