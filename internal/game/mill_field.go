package game

// The two halves of the same mechanism must never be combined in one
// projection, even with the gallery cut away. Only motion, a deliberately
// passed token or an impact with the net is public.
const (
	millArrivalView = 1
	millTowAbove    = 2
	millTowBelow    = 3
	millLockAbove   = 4
	millLockBelow   = 5
	millOnBoard     = 6
	millAtGate      = 7
	millCove        = 8
)

func (s *screen) millArrival() {
	g, i := s.g, s.Seat
	s.inspect("testRod", "Потрогать железо под балкой", "", cell(5, 3), func() {
		g.note(i, "Засаленный кожух. За щелью блестит стержень, а ухватиться не за что.")
	})
	s.inspect("dryPull", "Взять за оплётку на галерее", "", high(4, 2), func() {
		g.note(i, "Гладкий канат мокрый снизу. На соседнем следы железных зубьев. Кожаный ремень подрагивает в ладони.")
	})
}

func (g *Game) takeMillPosts() {
	top := g.W["upper"]
	if top < 0 || g.W["lower"] == 0 {
		return
	}
	// The first volunteer could have walked off while the other looked
	// around. Both return to the work stations when the ropes take weight.
	g.Pos[top], g.Pos[1-top] = high(3, 2), cell(1, 4)
	g.W["ripples"] = 0
	g.enter("M02")
}

// Sluice and wheel are independent. A local ring can disturb a quiet pool;
// it can never calm a running channel. The bay can be cut off after landing.
func (g *Game) millCurrent() bool {
	return g.W["tide"] == 2 || g.W["tide"] == 1 && g.W["wheel"] == 0
}

func (s *screen) testSurface(p Point) {
	g, w, i := s.g, s.g.W, s.Seat
	k := "millRings" + num(i)
	moving := g.millCurrent()
	rings := w[k] != 0
	s.Water = either(moving || rings, "ripple", "still")
	s.World["fieldCircles"] = either(moving || rings, 1, 0)
	s.personal("ripples", either(rings, "Переждать круги", "Черкнуть древком по воде"), "", p, func() {
		w[k] = either(rings, 0, 1)
		switch {
		case moving:
			g.note(i, "Мои круги рассыпались. Поперёк них бегут другие, с верховья.")
		case rings:
			g.note(i, "Круги дошли до сетки. Между ними снова поднялся белый огонёк.")
		default:
			w["millFoam"+num(i)] = 1
			g.note(i, "Белое разошлось по кругам. Тёмная кромка даже не дрогнула.")
		}
	})
	if w["millFoam"+num(i)] == 1 {
		s.add("showFoam", "«Огонёк разошёлся. Железо осталось»", "Рассказать о пробе.", panel, func() {
			w["millFoam"+num(i)] = 2
			g.award("water")
			g.say("«Огонёк разошёлся. Железо осталось».")
		})
	}
}

func (s *screen) wheelBrake() {
	w := s.g.W
	s.add("wheel", either(w["wheel"] == 0, "Третья · затянуть ремень", "Третья · отпустить ремень"), "", high(5, 2), func() {
		w["wheel"] = 1 - w["wheel"]
		delete(w, "millDrift")
		delete(w, "millFloat"+num(w["upper"]))
		s.g.say(either(w["wheel"] == 1, "Лопасть встала на ребро. Последние капли бьют по доскам.", "Снова захлопали мокрые лопасти."))
	})
}

// One or two knots are an intentional message, never a computed hint.
func (s *screen) millSignal(upper bool) {
	g, w, i := s.g, s.g.W, s.Seat
	key := "millSign" + num(i)
	peer := w["millSign"+num(1-i)]
	s.World["fieldSignal"] = peer
	if peer != 0 {
		s.Hint = []string{"", "На нитке один узел. «Я бы двигал дальше».", "На нитке два узла. «Погоди, давай ещё проверим»."}[peer]
	}
	p := either(upper, high(2, 3), cell(1, 4))
	if g.Node == "M04" {
		p = either(upper, cell(5, 4), cell(4, 1))
	}
	for j, label := range []string{"Один узел · дальше", "Два узла · погоди"} {
		if w[key] == j+1 {
			continue
		}
		s.add("millSign"+num(j+1), label, "Передать на другую сторону.", p, func() {
			w[key] = j + 1
			g.Last[i] = either(j == 0, "На нитке оставляю один узел.", "Затягиваю второй узел.")
		})
	}
}

func (g *Game) clearMillSignals() {
	delete(g.W, "millSign0")
	delete(g.W, "millSign1")
}

func (s *screen) firstTow(top bool) {
	g, w, i := s.g, s.g.W, s.Seat
	s.Private = true
	s.World["fieldMill"] = either(top, millTowAbove, millTowBelow)
	s.World["fieldStage"] = g.Step
	s.Title = either(top, "Над кожухом", "По ту сторону балки")
	if top {
		// From D3 neither the hook nor the direction of the wrap is visible.
		s.Water = ""
		s.Text = "На стойке две полосы оловянной краски. Под первой прибит обломок весла. Балка отрезает всё, что ниже борта."
		s.Goal = "Доведите пустую люльку до средней сваи. Трос останется на зубце и без руки."
		switch g.Step {
		case 0:
			s.add("pull", "Первая · выбрать один зубец", "", high(3, 2), func() {
				w["raft"] = 3
				g.Step = 1
				g.note(i, "Борт показался у первой полосы. Свободного каната осталось на палец.")
				g.note(1-i, "Люлька стукнула донышком о выступ. Из-под доски выпала петля.")
			})
		case 1:
			s.Text = "Ворот на первой полосе. Отвес под ним висит ровно, с той стороны балки свободно шуршит петля."
			s.Waiting = true
		case 2:
			s.Text = "На первом зубце верёвка чуть дрогнула. Свободный конец за балкой больше не шуршит."
			s.add("strain", "Прижать зубец ладонью", "Без полного оборота.", high(3, 2), func() {
				g.Step = 3
				g.note(i, "Слабины на палец. Рядом с отвесом две царапины. Одна уходит за лопасти, другая кончается у моста.")
				g.note(1-i, "Канат выпрямился, но узел всё ещё на месте. Куда потянет под рукой?")
			})
		case 3:
			s.Text = "По ту сторону что-то скребёт. Конец отвеса ещё между царапинами."
			s.Waiting = true
		case 4:
			s.World["fieldBob"] = 1 + w["outside"]
			s.Text = either(w["outside"] == 0, "Отвес пересёк царапину с тремя зарубками. Если смотреть вдоль неё, под самым носом лопасть.", "Отвес ушёл на гладкую сторону. Царапина здесь прямая, как край доски на середине.")
			s.Goal = "Полный ход потянет борт за петлёй. У колеса осталась только старая сетка."
			s.add("haul", "Дотянуть до второй полосы", "", high(3, 2), func() {
				g.clearMillSignals()
				if w["outside"] == 1 {
					w["raft"] = 5
					g.enter("M03")
					g.say("Борт миновал лопасти. У средней сваи лязгнула защёлка.")
					return
				}
				w["cover"] = 1
				g.Step = 1
				g.note(i, "Борт ударился о колесо. В сетке ловко, как в кулаке, уместились и борт, и остатки кожуха.")
				g.note(1-i, "Кожух слетел. Под ним белая борозда. Огибает обломок с дальней от колеса стороны. Сетка вернула борт к первой полосе.")
			})
		}
		if g.Step >= 2 {
			s.add("slack", "Сдать зубец", "Отпустить петлю без рывка.", high(3, 2), func() {
				g.Step = 1
				g.clearMillSignals()
				g.say("Петля легла на воду, на этот раз свободно.")
			})
		}
		s.personal("test", "Вторая · тронуть рукоять", "", high(4, 2), func() {
			g.note(i, "Два железных зубца прошлись по пустоте. На стене над грузом следы брызг высотой в ладонь.")
		})
		s.wheelBrake()
	} else {
		s.testSurface(cell(2, 5))
		s.Text = either(s.Water == "still", "Белый фонарь. К нему привязана тряпица, и под ветром она ни разу не шевельнулась. Ближе к борту чёрная шляпка.", "Вместо фонаря только белые полосы. На чёрной шляпке под водой блестит железо.")
		s.Goal = "Багор достаёт от края доски. Прежде чем навалиться, можно попробовать кончиком."
		switch g.Step {
		case 0:
			s.Waiting = true
			s.Text += " Борт ещё за концом багра."
		case 1:
			for n, label := range []string{"Обнести со стороны колеса", "Обнести со стороны заводи"} {
				s.add("hook"+num(n), label, "", cell(2, 5), func() {
					w["outside"] = n
					g.Step = 2
					g.clearMillSignals()
					g.note(i, either(n == 0, "Верёвка между обломком и колесом.", "Верёвка легла за обломок, к заводи."))
				})
			}
		case 2:
			s.Waiting = true
			s.Text += " Разгона пока нет. Нужна тяжесть с той стороны."
		case 3:
			s.add("feelTow", "Приподнять петлю на пальце", "Багор остаётся на месте.", cell(2, 5), func() {
				g.Step = 4
				g.note(i, either(w["outside"] == 0, "Узел пополз к колесу. Древко прижало к лопасти.", "Узел сдвинулся от колеса. В щель внизу набежала вода из заводи."))
			})
		case 4:
			s.Text += either(w["outside"] == 0, " Узел прижат к лопасти.", " Узел смотрит на среднюю сваю.")
			s.Goal = "У ворота решают, тянуть или дать слабину. Можно возразить."
			s.Waiting = true
		}
		if g.Step >= 2 {
			s.World["fieldWrap"] = w["outside"] + 1
		}
		if g.Step <= 1 {
			s.personal("ghost", "Багром к дальнему огню", "", cell(2, 5), func() {
				w["millFar"] = 1
				g.note(i, either(s.Water == "still", "Лезвие прошло и сквозь дерево, и сквозь белую тряпицу. На кончике багра пусто.", "До самого дна только мягкий ил. Даже когда присел борт, ничего твёрдого не задело."))
			})
			s.personal("tapIron", "Багром к ближней кромке", "", cell(2, 5), func() {
				w["millFar"] = 2
				g.note(i, "Твёрдое под рукой. Ноготь соскребает с обломка сразу две нитки.")
			})
			s.World["fieldPole"] = w["millFar"]
		}
		s.personal("chip", "Бросить щепку с настила", "", cell(2, 5), func() {
			w["millDrift"] = either(w["wheel"] == 0, 1, 2)
			g.note(i, either(w["wheel"] == 0, "Щепка прошла от колеса под древком. Дальше её видно по ту сторону обломка.", "Щепка встала у шляпки и мелко крутится на одном месте."))
		})
		s.World["fieldChip"] = w["millDrift"]
	}
	if g.Step >= 2 {
		s.millSignal(top)
	}
}
