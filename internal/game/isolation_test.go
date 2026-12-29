package game

import (
	"encoding/json"
	"reflect"
	"testing"
)

// JSON cloning formerly provided isolation. Refuse any new shared mutable
// storage, even when a shallow clone would produce byte-identical JSON.
func checkIndependent(t *testing.T, a, b reflect.Value, path string) {
	t.Helper()
	switch a.Kind() {
	case reflect.Struct:
		for i := 0; i < a.NumField(); i++ {
			checkIndependent(t, a.Field(i), b.Field(i), path+"."+a.Type().Field(i).Name)
		}
	case reflect.Array:
		for i := 0; i < a.Len(); i++ {
			checkIndependent(t, a.Index(i), b.Index(i), path)
		}
	case reflect.Map, reflect.Slice:
		if !a.IsNil() && (a.Kind() == reflect.Map || a.Cap() != 0) && a.Pointer() == b.Pointer() {
			t.Fatal("shared mutable storage", path)
		}
		if a.Kind() == reflect.Slice {
			for i := 0; i < a.Len(); i++ {
				checkIndependent(t, a.Index(i), b.Index(i), path)
			}
		}
	case reflect.Int, reflect.Uint16, reflect.Uint64, reflect.Bool, reflect.String:
	default:
		t.Fatal("check newly added state type", path, a.Type())
	}
}

func TestGameCloneIsolated(t *testing.T) {
	w := workAt(t, "YI", "O04")
	for _, g := range []*Game{New("demo"), w.g} {
		original, err := json.Marshal(g)
		if err != nil {
			t.Fatal(err)
		}
		copy := g.Clone()
		checkIndependent(t, reflect.ValueOf(*g), reflect.ValueOf(*copy), "game")
		if !reflect.DeepEqual(g, copy) {
			t.Fatal("state changed on copy")
		}
		copy.W["raised"] = 1
		copy.Facts["ending"] = "loss"
		copy.note(0, "copy")
		copy.enter("O05")
		after, err := json.Marshal(g)
		if err != nil || string(original) != string(after) {
			t.Fatal("uncommitted mutation escaped")
		}
	}
	w = &walkThrough{t: t, g: New("night")}
	w.night(1, "G", "D")
	copy := w.g.Clone()
	checkIndependent(t, reflect.ValueOf(*w.g), reflect.ValueOf(*copy), "game")
	if !reflect.DeepEqual(w.g, copy) {
		t.Fatal("final memory changed")
	}
}

// The reference follows the public edge rule only, without screen caching.
func TestReachablePerObserver(t *testing.T) {
	for _, node := range []string{"O04", "M02", "T04", "R09", "C02"} {
		w := workAt(t, "YI", node)
		for mask := 0; mask < 8; mask++ {
			for k, key := range []string{"bridge", "gate", "land", "saltBrace", "broken", "patch"} {
				w.g.W[key] = mask >> (k % 3) & 1
			}
			deck := w.g.walk()
			for seat := range 2 {
				for _, start := range deck {
					w.g.Pos[seat] = start
					s := &screen{g: w.g, View: View{Seat: seat, Walk: deck}}
					ref := map[Point]bool{start: true}
					queue := []Point{start}
					for len(queue) != 0 {
						p := queue[0]
						queue = queue[1:]
						for _, other := range deck {
							if w.g.linked(p, other) && !ref[other] {
								ref[other] = true
								queue = append(queue, other)
							}
						}
					}
					for _, p := range deck {
						if s.reaches(p) != ref[p] {
							t.Fatalf("%s from %v to %v", node, start, p)
						}
					}
					if s.reaches(Point{-1, 5, 0}) || s.reaches(Point{10, 10, 1}) {
						t.Fatal("accepted out-of-range point")
					}
				}
			}
		}
	}
}
