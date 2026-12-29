package story

import "fmt"

type role struct {
	Opening, Moment, Plea, Lost string
	Echo                        [4]string
}
type guest struct {
	Title, Intro   string
	Tryit          map[string]string
	Answers, After [3]string
}
type voice struct {
	Why, Secret, Ask, Plea, Wish string
	Last                         [2]string
}
type encounter struct {
	Name, Scene string
	Acts        [2]string
}
type tale struct {
	Title, Question, Tech, Intro, Table, Focus, Move, Turn, Test, Special, Fallback, Lost string
	Chapter, Streetno                                                                     int
	Context                                                                               [5]string
	Orders                                                                                [2]string
	Decisions                                                                             [10][2]string
	Street                                                                                [2]string
	Joint                                                                                 encounter
	Branch                                                                                [2]int
	Bells                                                                                 [3]string
	Frames                                                                                map[string][3]string
	Private                                                                               map[string]voice
}
type catalogue struct {
	Pairs  map[string]*tale
	Heroes map[string]role
	Guests map[string]guest
}

var book = load()

func load() catalogue {
	var c catalogue
	if err := readCatalogue(&c); err != nil {
		panic(err)
	}
	original(c.Pairs["YI"])
	if len(c.Pairs) != 28 || len(c.Heroes) != 8 || len(c.Guests) != 8 {
		panic("incomplete story catalogue")
	}
	for id, p := range c.Pairs {
		if len(id) != 2 || Pair(id[:1], id[1:]) != id || p.Streetno < 1 || p.Streetno > 10 || p.Tech == "" || p.Joint.Scene == "" || len(p.Frames) != 4 {
			panic("incomplete story " + id)
		}
		for i, row := range p.Decisions {
			if row[0] == "" || row[1] == "" || row[0] == row[1] {
				panic(fmt.Sprintf("%s.%02d has missing alternatives", id, i+1))
			}
		}
	}
	return c
}

func Title(code string) string {
	if p := book.Pairs[code]; p != nil {
		return p.Title
	}
	return ""
}

func (s State) story() *tale { return book.Pairs[s.pair()] }
func (s State) PairMove() (string, string) {
	if p := s.story(); p != nil {
		return p.Tech, p.Move
	}
	return "", ""
}
func (s State) Order(seat int) string {
	if p := s.story(); p != nil && seat >= 0 && seat < 2 {
		return p.Orders[s.order(seat)]
	}
	return ""
}
