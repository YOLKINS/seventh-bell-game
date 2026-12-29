package story

import "strings"

// A pair may override specific stops while retaining the common itinerary.
// These functions are code, never part of a save or the public projection.
type pairScript struct {
	keys          map[string][]string
	owners        map[string]string
	skip          func(State, string) bool
	handles       func(string) bool
	page          func(State, string, int, map[string]string) Page
	decision      func(State, int, map[string]string) (string, [2]string)
	record        func(*State, string, int, string, Option, map[string]string)
	replaceRecord bool
	end           func(State, int, map[string]string) string
}

var scripts map[string]pairScript

func init() {
	scripts = map[string]pairScript{
		"YI": {
			keys: riverKeys, owners: riverOwners, skip: State.riverSkip,
			handles: func(k string) bool {
				switch k {
				case "lesson", "boot", "hook", "tell", "shift":
					return true
				}
				return strings.HasPrefix(k, "rv")
			},
			page: State.riverPage, record: (*State).riverRecord, end: State.riverEnd,
		},
		"DG": {
			keys: forgeKeys, owners: forgeOwners, skip: State.forgeSkip,
			handles: func(k string) bool {
				switch k {
				case "turn", "dawn", "branch":
					return true
				}
				return strings.HasPrefix(k, "fg")
			},
			page: State.forgePage, decision: State.forgeDecision, record: (*State).forgeRecord, replaceRecord: true, end: State.forgeEnd,
		},
	}
}

func (s State) script() pairScript { return scripts[s.pair()] }
func (s State) featured() bool     { return s.script().end != nil }

// Keep the actual view as it stood before the answer. Recomputing it from
// morning facts can retroactively put knowledge in the wrong person's hands.
type Recollection struct{ Label, Text string }

func (s *State) remember(i int, p Page, o Option) {
	if len(p.Options) < 2 {
		return
	}
	line := strings.TrimSpace(p.Text + "\n\n" + o.Label + "\n" + o.Hint)
	s.Recollections[i] = append(s.Recollections[i], Recollection{p.Title, line})
}
