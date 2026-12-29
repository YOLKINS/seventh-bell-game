package story

import (
	"strconv"
	"strings"
)

// Trace is addressed to the witness, never to both clients. Seen is what this
// hand observed, After is the cost of its own answer. No hidden motive belongs
// in these strings, even when the owner later shares an excerpt.
type Trace struct {
	Object, Seen, After string
	Gestures            [2]Gesture
}

// Only one gesture across the five keepsakes can be performed by each hand.
type Gesture struct {
	ID, Label, Cost, Result string
}

type Keepsake struct {
	Focus, Chosen                  int
	Visited                        uint16
	Pending, Action, Label, Result string
	Done                           bool
}

// A token identifies a motif, not possession of the depicted object.
// A complete hand is required. A lost object still has a visible consequence.
func (s State) Tokens(i int) []int {
	if i < 0 || i > 1 || !s.featured() {
		return nil
	}
	var out []int
	for n := 1; n <= 10; n++ {
		if s.Choice(n) == "" {
			return nil
		}
		if s.owner(n) != i {
			out = append(out, n)
		}
	}
	return out
}

func (s State) trace(i, n int, f map[string]string) Trace {
	if i < 0 || i > 1 || n < 1 || n > 10 || s.Choice(n) == "" || s.owner(n) == i {
		return Trace{}
	}
	var t Trace
	switch s.pair() {
	case "YI":
		t = s.riverTrace(n, f)
	case "DG":
		t = s.forgeTrace(n, f)
	}
	t.After += s.requestEcho(n, f)
	return t
}

func (s State) FocusToken(i int) int {
	k := s.Keeps[i]
	if strings.HasPrefix(s.Preview[i], "trace") {
		n, _ := strconv.Atoi(strings.TrimPrefix(s.Preview[i], "trace"))
		return n
	}
	if k.Focus != 0 {
		return k.Focus
	}
	return k.Chosen
}

func (s State) TokenPage(i int, f map[string]string) Page {
	tokens := s.Tokens(i)
	if len(tokens) != 5 || s.Keeps[0].Done && s.Keeps[1].Done {
		return Page{Done: true}
	}
	k := s.Keeps[i]
	back := option("back", "К пяти оттискам", "Можно осмотреть остальные.")
	if k.Pending == "-" {
		return choices("Отдать чистую дощечку", "«Она у меня не пропадёт. Переверну и запишу, кто сколько хлеба взял».",
			option("seal", "Оставить все пять дел", "До отъезда вернуться к ним уже не получится."), back)
	}
	if k.Focus > 0 {
		t := s.trace(i, k.Focus, f)
		if k.Pending != "" {
			for _, a := range t.Gestures {
				if k.Pending == a.ID {
					return choices(t.Object, a.Label+"\n"+a.Cost,
						option("seal", "Поставить свою метку", "Это единственное поручение. Изменить его уже не получится."),
						option("amend", "Убрать руку", "Ещё можно передумать."))
				}
			}
			return Page{Done: true}
		}
		p := choices(t.Object, t.Seen+"\n"+t.After)
		if !k.Done {
			for _, a := range t.Gestures {
				p.Options = append(p.Options, option("try."+a.ID, a.Label, a.Cost))
			}
		} else if k.Chosen == k.Focus {
			p.Text += "\nВаша метка · " + k.Label
		}
		p.Options = append(p.Options, back)
		return p
	}
	p := choices("Пять оттисков", "Хозяйка вытерла ладони о передник. «Пока похлёбка доходит, по одному делу с каждого приму. За какое возьмёшься?»")
	if k.Done {
		p.Title = "У тёплой стены"
		p.Text = "Хозяйка унесла дощечку. В сенях ещё слышны шаги. Можно рассмотреть остальные оттиски."
		p.Waiting = true
	}
	for _, n := range tokens {
		label := s.trace(i, n, f).Object
		hint := ""
		if k.Visited&(1<<n) != 0 {
			label = "✓ " + label
		}
		if k.Chosen == n {
			hint = "Ваша метка"
		}
		p.Options = append(p.Options, option("look."+strconv.Itoa(n), label, hint))
	}
	if !k.Done {
		p.Options = append(p.Options, option("leave", "Ничего не поручать", "Можно уйти с пустыми руками."))
	}
	return p
}

func (s *State) ActToken(i int, id string, f map[string]string) error {
	for _, o := range s.TokenPage(i, f).Options {
		if o.ID != id {
			continue
		}
		k := &s.Keeps[i]
		switch {
		case strings.HasPrefix(id, "look."):
			k.Focus, _ = strconv.Atoi(strings.TrimPrefix(id, "look."))
			k.Visited |= 1 << k.Focus
		case id == "back":
			k.Focus, k.Pending = 0, ""
		case id == "leave":
			k.Pending = "-"
		case id == "amend":
			k.Pending = ""
		case strings.HasPrefix(id, "try."):
			k.Pending = strings.TrimPrefix(id, "try.")
		case id == "seal":
			if k.Pending == "-" {
				k.Label = "Оставить дощечку чистой"
				k.Result = map[string]string{
					"Y": "На чистой дощечке хозяйка вывела семь буханок. Ни одного моего обещания. Давно я такого за собой не помню.",
					"I": "Хозяйка взяла дощечку и не переспросила. Как же я ей за это благодарна.",
					"D": "Свою строку оставила пустой. Хозяйка подвела под ней черту. Хороший у неё почерк, уверенный.",
					"G": "Перевернул дощечку чистой стороной кверху. В первый раз за ночь руки свободны. Куда бы их теперь.",
				}[s.Heroes[i]]
			} else {
				for _, a := range s.trace(i, k.Focus, f).Gestures {
					if a.ID == k.Pending {
						k.Label, k.Result = a.Label, a.Result
					}
				}
				if k.Result == "" {
					return errUnavailable
				}
			}
			k.Done, k.Chosen, k.Action = true, k.Focus, k.Pending
			k.Pending, k.Focus = "", 0
			// A fast reader may still have a private object open when the
			// second hand seals. Never carry that cursor into the epilogue.
			if s.Keeps[1-i].Done {
				s.Keeps[1-i].Focus = 0
			}
		default:
			return errUnavailable
		}
		return nil
	}
	return errUnavailable
}
