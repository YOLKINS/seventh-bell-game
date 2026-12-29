package game

// The turn at the white hull and the lamp at the smokehouse are different
// bearings. Numbers denote physical objects, never a "correct choice" badge.
const (
	hullSide  = 1
	smokeSide = 2
)

// The lamp hangs beside the white hull before the fight. The smokehouse post
// is empty. The sign goes with the lamp only if attached to the handle.
func (s *screen) kidBeforeFight() {
	g, w, i := s.g, s.g.W, s.Seat
	s.kidWorld(1)
	s.inspect("childHeight", "Опустить голову до поручня", "Взглянуть с высоты Нюры.", cell(3, 6), func() {
		w["kidBefore"+num(i)] = 1
		g.note(i, "Башня пропала за коньком. Выше тростника торчат дымник и белый нос перевёрнутой лодки. Под ним горит фонарь. Нюра согнула ладонь лодочкой.")
	})
	if w["kidCarver"] == 0 {
		for j, shape := range []string{"лист", "рыбий хвост"} {
			s.add("carve"+num(j), "На плашке · "+shape, "Пока смотрим на берег, дети ждут.", cell(5+j, 6), func() {
				w["kidCarver"], w["kidShape"] = i+1, j+1
				g.say("Нюра срисовала на ладони " + shape + ". «А повыше нельзя?»")
			})
		}
		return
	}
	if w["kidCarver"] == i+1 {
		for j, place := range []string{"На дужку фонаря", "На нижний гвоздь сваи", "На нос белой лодки"} {
			if w["kidTag"] == j+1 {
				continue
			}
			s.add("hang"+num(j), place, "До ухода на гать можно перевесить.", []Point{cell(4, 4), cell(4, 5), cell(3, 4)}[j], func() {
				w["kidTag"] = j + 1
				g.say([]string{"Плашка качнулась вместе с огнём.", "Плашку закрыл первый же стебель.", "Плашка легла на белую краску."}[j])
			})
		}
	} else if w["kidTag"] > 0 && w["kidLesson"] == 0 {
		s.inspect("atRail", "Сесть рядом с Нюрой", "Что остаётся над камышом?", cell(8, 6), func() {
			w["kidBefore"+num(i)] = 2
			w["kidSeenTag"+num(i)] = w["kidTag"]
			g.note(i, []string{"", "Рядом с белым носом виден и свет, и знакомый рисунок.", "Рисунок скрыт. Огонь и белый нос видны.", "На носу виден рисунок. Фонарь висит чуть ниже."}[w["kidTag"]])
		})
		if w["kidSeenTag"+num(i)] == w["kidTag"] {
			s.add("teachBoat", "Сложить ладонь лодочкой", "Попросить Нюру самой найти поворот.", cell(8, 7), func() {
				w["kidLesson"] = 1
				g.say("Нюра, не глядя на плашку, показала на белый нос. «Ага. А под ним к белой ограде».")
			})
		}
	}
}

func (s *screen) kidWorld(stage int) {
	g, w, i := s.g, s.g.W, s.Seat
	s.World["fieldKids"] = stage
	for _, k := range []string{"Shape", "Tag", "Aim", "Reply", "Aid", "Lesson", "Trail", "Trace", "Wave"} {
		s.World["fieldKid"+k] = w["kid"+k]
	}
	s.World["fieldKidRail"] = either(w["passloop"] == 0 && w["looped"] == 0, 1, 0)
	s.World["fieldKidLook"] = w["kidLook"+num(i)]
	s.World["fieldKidEye"] = w["kidEye"+num(i)]
	s.World["fieldKidBefore"] = w["kidBefore"+num(i)]
	s.World["fieldKidReady"] = w["children"]
	s.World["fieldKidLost"] = w["lost"]
	s.World["fieldKidTagSide"] = w["kidTag"]
	s.World["fieldKidLamp"] = g.kidLamp(stage)
	if s.World["fieldKidLamp"] == smokeSide && w["kidTag"] == 1 {
		s.World["fieldKidTagSide"] = 4
	}
	if stage > 1 && w["soldRibbon"] == 1 {
		s.World["fieldKidRibbon"] = 1
	}
	if stage > 2 {
		s.World["fieldKidPath"] = map[string]int{"Bor": 1, "Ulyana": 2, "Nura": 3}[g.Facts["riverFirst"]]
	}
}

// A player can enter the plan without inspecting anything, or ask the other
// player to try an angle before sending the children out. No timer elapses.
func (s *screen) crossing() {
	g, w, i := s.g, s.g.W, s.Seat
	s.kidWorld(2)
	if w["kidWave"] != 0 {
		s.kidPlan()
		return
	}
	if w["marker"] != 0 {
		s.kidAnswer()
		return
	}
	if w["kidGrip"] != 0 {
		s.carryLamp()
		return
	}
	s.describe("Отмашка", "«Я пальцы всем велела на верёвке держать. Как условились». У Нюры за спиной торчат ещё шесть кулаков. За камышом горит один знакомый огонь.", "Дети ждут. Можно примерить знак или сразу обсудить отмашку.")
	if s.orderInquiry() {
		return
	}
	s.inspect("soot", "Провести пальцем под скобой", "Со стороны белой лодки.", cell(4, 4), func() {
		w["kidLook"+num(i)] = hullSide
		w["soot"+num(i)] = 1
		g.note(i, "На пальце тёплая сажа. Под скобой два гвоздя. Внизу на брусе белая полоса, под ней кусочек такой же извести, как на ограде часовни.")
	})
	s.inspect("smokeGlass", "Рассмотреть клеймо", "Со стороны дымника.", cell(7, 4), func() {
		w["kidLook"+num(i)] = smokeSide
		line := "Исчез блик. Две рыбы на стекле, хвосты крест-накрест. За стеклом висит амбарный замок."
		if w["kidMoved"] != 0 {
			line = "Под дымником остался амбарный замок. На стекле у белого носа по-прежнему видны две рыбы, хвосты крест-накрест."
		}
		if w["soldRibbon"] == 1 {
			line += " У дужки косой срез нашей ленты."
		}
		if w["kidTag"] == 1 {
			line += " На дужке висит и наша плашка."
		}
		g.note(i, line)
	})
	if w["kidMoved"] == 0 && (w["mirror"] == i+1 || g.Story.Helped("M") || w["skiff"] == 0) {
		s.inspect("bothShores", either(w["mirror"] == i+1, "Повернуть зеркало к балке", "Посмотреть поверх крыши"), "Два берега сразу.", cell(2, 5), func() {
			w["kidLook"+num(i)] = 3
			g.note(i, "Известь на белом носу и на ограде легла одной полосой. Огонь качается в стороне, прямо под обеими рыбами. Тень дымника падает до самой скобы.")
		})
	}
	s.add("wave", "К отмашке", "Сначала обсудить, кто пойдёт первым.", cell(5, 7), func() { w["kidWave"] = 1 })
	for j, id := range []string{"highmark", "highlamp"} {
		s.add(id, []string{"Поднять руку у белого носа", "Поднять руку у дымника"}[j], "Попробовать знак с двух берегов.", cell(4+3*j, 5), func() {
			w["marker"] = i + 1
			w["kidAim"] = j + 1
			g.say("Над камышом поднялась рука. Нюра отпустила поручень одной рукой. Вторая ещё на месте.")
			g.note(i, []string{"Над пальцем верхушка часовни. На уровне плеча дымник скрывает весь поворот.", "Над пальцем дымник, прямо за ним верхушка часовни. Под рукой железная скоба."}[j])
		})
	}
	if w["kidMoved"] == 0 && w["broken"] == 0 && w["kidAid"] < 2 {
		s.add("liftLamp", "Снять фонарь под дымником", "Подать через настил. Если перевесить, Стану уже не догнать.", cell(7, 4), func() {
			w["kidGrip"] = i + 1
			g.say("Фонарь висит на вытянутой руке. Из-за камыша Нюра смотрит, куда его понесут.")
		})
	}
	if w["show"] == 0 && w["kidLesson"] == 0 && w["kidAid"] == 0 && w["kidMoved"] == 0 {
		if w["ribbon"] == i+1 {
			s.add("ribbon", "Обвязать сваю лентой", "Высоко, над тростником. Ленту здесь и оставим.", cell(3, 4), func() {
				w["ribbon"] = -1
				g.kidBeacon(1, "Нюра тянет конец нашей ленты. Узел на свае затянулся ещё туже.")
			})
		}
		if w["fire"] == i+1 {
			s.add("fire", "Зажечь огарок у скобы", "Трут сгорит целиком.", cell(5, 4), func() {
				w["fire"] = -1
				g.kidBeacon(2, "На пустой скобе затеплился второй огонёк. Нюра сосчитала оба слева направо.")
			})
		}
		s.both("light", "Принести огонь от часовни", "Стана успеет уйти. За детьми пока смотрит Бор.", cell(9, 7), func() {
			w["late"] = 1
			g.kidBeacon(3, "Принесли огонь за пазухой. Стана уже за печами. На повороте дети машут обоим огням.")
		})
	}
}

func (g *Game) kidBeacon(aid int, line string) {
	g.W["kidAid"] = aid
	g.W["show"] = 1
	g.W["kidReply"] = hullSide
	g.say(line)
}

func (g *Game) lowerHands() {
	for _, k := range []string{"marker", "kidAim", "kidEye0", "kidEye1"} {
		delete(g.W, k)
	}
}

func (s *screen) kidAnswer() {
	g, w, i := s.g, s.g.W, s.Seat
	s.Private = true
	aim := w["kidAim"]
	where := either(aim == hullSide, "у белого носа", "над дымником")
	if w["marker"] == i+1 {
		s.describe("Проба с берега", "Держу руку "+where+". Лица за тростником отсюда не видно.", "Младшие ещё не двинулись.")
		s.add("unmark", "Опустить руку", "Отменить эту пробу.", panel, func() {
			g.lowerHands()
			g.say("Рука опустилась. Девочка поправила варежку. «Давай ещё разок».")
		})
		s.Waiting = true
		return
	}
	s.describe("Что видно снизу", "Между стеблей мелькнул рукав. Нюра подвинулась, освобождая край мостков.", "Где повторить движение? Можно вернуть знак.")
	key := "kidEye" + num(i)
	if w[key] == 0 {
		s.World["fieldKidAim"] = 0
	}
	for j, id := range []string{"kneel", "stoop"} {
		s.inspect(id, []string{"Присесть у верёвки", "Пригнуться к зарубке"}[j], "С высоты Нюры.", cell(3+5*j, 6), func() {
			w[key] = j + 1
			line := [2][2]string{
				{"Пальцы ровно над белым носом. Ограды не видать. Всё, что ниже зарубки, уходит в тень.", "Над белым носом виден локоть. Пальцы сливаются с дымом."},
				{"Виден край ладони. Тростник режет запястье надвое.", "Пальцы над скобой под дымником. Белый нос скрыт за углом."},
			}[j][aim-1]
			g.note(i, line)
		})
	}
	if w[key] != 0 {
		for j, id := range []string{"lowmark", "lowlamp"} {
			s.add(id, []string{"Повторить к белому носу", "Повторить к дымнику"}[j], "Показать с нижней доски. Отмашки пока нет.", cell(4+3*j, 6), func() {
				eye := w[key]
				g.lowerHands()
				if eye != aim || j+1 != aim {
					g.say("Одна ладонь торчит из камыша, вторая в стороне. Нюра подняла обе. «Так за какой?»")
					return
				}
				if g.Node == "R12" {
					g.cradleReply(aim)
					return
				}
				w["kidReply"] = aim
				g.say("Нюра повторила обеими руками одно движение " + either(aim == hullSide, "к белому носу.", "к дымнику.") + " Подождала, пока и младшие повторят.")
			})
		}
	}
	s.add("challenge", "«Погоди, я покажу иначе»", "Поменяться местами или выбрать другой знак.", panel, func() {
		g.lowerHands()
		g.say("Снизу замахали обеими руками. Первая ладонь опустилась.")
	})
}

func (s *screen) kidPlan() {
	g, w := s.g, s.g.W
	who := "Нюра держит поручень. «Мне можно первой?»"
	switch {
	case g.Facts["boat"] == "kids":
		who = "За поворотом уже ждёт лодка Ульяны. Она поведёт детей независимо от отмашки."
	case w["broken"] == 1:
		who = "В настиле дыра. Бор усадил детей на скамью и достал скобы."
	case w["passloop"] != 0 || w["looped"] != 0:
		who = "Рука ищет поручень в воздухе. Бор пока держит младших у себя."
	}
	guide := "Нюра показывает на огонь."
	if w["kidLesson"] != 0 {
		guide = "Нюра сложила ладонь лодочкой. От плашки отвернулась."
	}
	if w["kidReply"] != 0 {
		guide = either(w["kidReply"] == hullSide, "Нюра повторяет знак к белому носу.", "Нюра показывает на дымник.")
	}
	if w["show"] != 0 && w["kidReply"] == 0 {
		guide = "На белом носу виден след пыльцы. Нюра тянется за ним."
	}
	price := either(g.HP >= 6 && w["late"] == 0, "Вброд ещё успеем вдвоём за 5 сил. Если останемся с детьми, Стана уйдёт.", "Брод уже не пройти. Остаются берег и путь с детьми.")
	s.describe("У самого поручня", who+" "+guide+" "+price, "После двух согласий за камышами уже не окликнуть.")
	s.both("signal0", "Велеть ждать взрослого", "Если лодки нет, дети останутся у Бора.", cell(3, 6), func() { g.signal(0) })
	s.both("signal1", "Махнуть с настила", "Если можно выйти, Нюра выберет знакомую примету сама.", cell(5, 6), func() { g.signal(1) })
	if w["show"] != 0 || w["kidReply"] != 0 || w["kidLesson"] != 0 {
		s.both("signal2", "Повторить условленный знак", "Последний знак — "+either(w["kidReply"] == smokeSide, "к дымнику.", "к белому носу."), cell(7, 6), func() { g.signal(2) })
	} else {
		s.unable("signal2", "Повторить условленный знак", "С другого берега пока не было ответа.")
	}
	s.add("unwave", "Убрать руку", "Вернуться к развилке. Дети ещё здесь.", panel, func() { w["kidWave"] = 0 })
}
