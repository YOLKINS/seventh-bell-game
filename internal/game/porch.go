package game

// The reflected window, the sound in the wood and the direction of the
// old pin are three separate observations. No answer is encoded in a target.
func (s *screen) holdsProp() bool {
	w, hand := s.g.W, s.Seat+1
	switch s.Node {
	case "O04":
		return w["raised"] == 0 && (w["board"] != 0 && w["gutter"] != hand || w["braceWall"] != 0)
	case "C02":
		return w["cordHeld"] == hand && w["cordLoose"] == 0 || w["cordHeld"] != hand && w["cordLine"] != 0 && w["cordCaught"] == 0
	case "D05":
		return s.g.Step == 0 && w["doorWeight"] == hand && w["doorGlove"] == 0
	}
	return false
}

func (s *screen) porch() {
	g, w, i := s.g, s.g.W, s.Seat
	edge := w["gutter"] == i+1
	local := "porchView" + num(i)
	s.World["fieldPorch"] = 1
	s.World["fieldGutter"] = w["gutter"]
	s.World["fieldHandle"] = w["looseHandle"]
	s.World["fieldBoard"] = w["board"]
	s.World["fieldBrace"] = w["braceWall"]
	s.World["fieldRaised"] = w["raised"]
	s.World["fieldView"] = w[local]
	s.Water = either(w["gutter"] == 0 || w["drop"] != 0, "ripple", "still")
	s.describe("Третья дверь", "У крыльца двое. В луже на миг появляется третий. Слышно, как хозяйка по ту сторону стены ставит на доски горячие миски.", "Водосток капает в самую середину лужи.")
	if w["raised"] != 0 {
		s.Goal = "Хозяйка уже у порога."
		s.Text = "За обшивкой пустое гнездо с двумя потёками ржавчины. С внутренней стороны доски что-то вырезано."
		if w["wall"] == 0 {
			s.add("turnBoard", "Повернуть доску к свету", "Край упирается в подоконник.", cell(3, 2), func() {
				w["wall"] = 1
				g.award("door")
				g.say("На обороте лесенка зарубок. Самая высокая прорезала свежую известь. «Белили-то после воды», — говорит хозяйка.")
			})
		} else {
			s.Text = "Зарубки тянутся от пола до подоконника. Хозяйка примерила верхнюю к своему локтю. «Неужто уже?»"
		}
		if w["porchPin"+num(i)] == 0 {
			s.inspect("ditch", "Присесть у канавы", "Отсюда видна другая сторона полотна.", cell(8, 6), func() {
				w["porchPin"+num(i)], w[local] = 1, 3
				g.note(i, "В воде рука бьёт молотком по штырю снизу. Двое кладут дверь плашмя на воду. У верхней петли разомкнутый крюк. Лица за полотном не видно.")
			})
		}
		s.next("inn", "Зайти в тепло", "До утра сушильню закроют.", "O05", cell(2, 3))
		return
	}
	if w["gutter"] == 0 {
		s.add("gutter", "Подставить ложку под жёлоб", "У водостока есть сухая ступень.", cell(5, 5), func() {
			w["gutter"] = i + 1
			g.say("Капли ушли в канаву. По ту сторону стены кто-то три раза стукнул и умолк.")
		})
		s.inspect("wall", "Приложить ухо к стене", "", cell(6, 2), func() {
			g.note(i, "Короткий стук на высоте колена. Приходится присесть.")
		})
	} else if edge {
		s.Goal = "Пока ручка ложки в щели, можно обойти лужу."
		s.Text = "В воде низкая дверь. Мальчишка бьёт в неё кулаком. Губы шевелятся, голоса нет."
		if w["braceWall"] != 0 {
			s.Goal = "Держу край на плече. За штырём следит спутник."
		} else if w["drop"] == 0 {
			s.inspect("look", "Встать сбоку от жёлоба", "Где у мальчишки вторая рука?", cell(7, 5), func() {
				w[local] = 1
				g.note(i, "В воде окно справа. Кулак бьёт в середину, а свободная рука показывает вниз, под окно.")
			})
			s.inspect("crouch", "Посмотреть из-под перил", "", cell(4, 6), func() {
				w[local] = 2
				g.note(i, "Штырь подскакивает от кольца к крыше. В воде крыша внизу.")
			})
			s.add("drip", "Выпустить одну каплю", "Отпустить край ложки.", cell(5, 5), func() {
				w["drop"], w[local] = 1, 0
				g.note(i, "По первому кругу рассыпалось окно. Доски у самой стены не дрогнули.")
			})
		} else {
			s.Text = "На воде расходятся круги. У стены по-прежнему три доски."
			s.add("settle", "Дожать ручку", "", cell(5, 5), func() { w["drop"] = 0 })
		}
		if w["board"] > 0 {
			if w["braceWall"] == 0 {
				s.add("prop", "Подпереть нижний край", "Оставить ложку в щели и принять вес доски.", cell(1+2*w["board"], 3), func() {
					w["braceWall"] = w["board"]
					g.say("Край лёг на плечо. Теперь штырь гуляет в гнезде.")
				})
			}
			s.add("dispute", "Постучать по другой доске", "Отложить пробу. У стены можно выбрать заново.", cell(5, 3), func() {
				w["board"], w["braceWall"] = 0, 0
				g.say("На стук из-за стены ответили двумя. Руки разжались.")
			})
		}
		s.add("switch", "Вынуть ложку", "Можно поменяться местами. Отпустить доску придётся обоим.", cell(4, 5), func() {
			w["gutter"], w["board"], w["braceWall"], w["drop"] = 0, 0, 0, 0
			w["porchView0"], w["porchView1"] = 0, 0
		})
	} else {
		s.Text = "Слева окно, посередине широкая заплата, справа ручка. Лужу за выступом не видно."
		s.Goal = "На какой доске оставить ладонь?"
		s.inspect("chalk", "Смести мел с нижней кромки", "", cell(4, 2), func() {
			w[local] = 4
			g.note(i, "На нижнем конце штыря плоская вмятина. Над ней свежая царапина. Сверху шляпка целая.")
		})
		for n, label := range []string{"Под окном", "Посередине", "Возле ручки"} {
			s.add("tap"+num(n), label, "Простучать и удержать доску.", cell(3+2*n, 2), func() {
				w["board"], w["braceWall"] = n+1, 0
				if n == 2 {
					w["looseHandle"] = 1
				}
				g.note(i, []string{"Сначала сухо. Потом под ладонью ещё раз отдалось, как внутри бочки.", "Звук короткий. За доской сразу брус.", "Ручка осталась в ладони. Под ней два слепых отверстия."}[n])
				g.note(1-i, "У стены придержали "+[]string{"левую", "среднюю", "правую"}[n]+" доску.")
			})
		}
		if w["braceWall"] > 0 {
			s.Goal = "Под обшивкой блеснул штырь."
			for n, label := range []string{"Ударить снизу", "Надавить сверху"} {
				s.add("pin"+num(n), label, "Коснуться штыря обухом.", cell(3+2*(w["board"]-1), 2), func() {
					if w["braceWall"] != 1 || n != 0 {
						g.say(either(w["braceWall"] == 1, "Шляпка села ещё плотнее. Пришлось опустить доску.", "Мел обсыпался. За ним шляпка гвоздя, вбитого в брус."))
						w["braceWall"], w["board"] = 0, 0
						w["porchMiss"]++
						return
					}
					w["raised"], w["drop"] = 1, 0
					w["porchView0"], w["porchView1"] = 0, 0
					g.say("Выпал штырь. Край обшивки повис на одной верхней петле.")
				})
			}
		}
	}
	s.depart("skip", "Оставить до утра", "Хозяйка позовёт с кухни.", "O05", panel)
}

func (s *screen) firstCall() {
	g, i := s.g, s.Seat
	if g.Mode == "demo" {
		return
	}
	if g.Facts["call"] == "" {
		for j, id := range []string{"knock", "whistle", "laugh"} {
			s.add("call"+num(j), []string{"Звякнуть ложкой", "Свистнуть", "Фыркнуть в кружку"}[j], "Окликнуть спутника.", cell(4+2*j, 4), func() {
				g.Facts["call"] = id
				g.W["voiceAtTable"] = i + 1
				g.say("Хозяйка зажала ладонью одну из ложек. Из-под руки донёсся " + g.marketCall() + ".")
			})
		}
	} else if g.W["voiceAtTable"] == 2-i && g.Facts["answer"] == "" {
		for j, line := range []string{"Ответить короче", "Протянуть последнюю ноту"} {
			s.add("answerCall"+num(j), line, "Одна ложка останется под полотенцем.", cell(6, 4), func() {
				g.Facts["answer"] = either(j == 0, "short", "long")
				g.say(either(j == 0, "Ответ оборвался раньше. Ложка под полотенцем докончила одна.", "Вы тянули звук, а под полотенцем уже замолкли."))
			})
		}
	}
}
