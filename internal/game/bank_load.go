package game

// U05. The raft cannot be moved again. Yar's original measurement selects
// the failing edge. Iva has her own load or reach test, and her own right
// to decline a signature. Moving a support invalidates the previous test.
func (s *screen) riverLoad() {
	g, w, i := s.g, s.g.W, s.Seat
	shore := g.Facts["bank"] == "shoal"
	weight := either(w["delivered"] == 0, "два ведра", "мешок с мукой")
	if shore {
		s.railTest(weight)
	} else {
		s.gateTest(weight)
	}

	k := "order" + num(i)
	if w[k] == 1 {
		s.add("order", "Примерить заказ", g.Story.Order(i)+" Можно будет закрепить второй конец без сходней.", cell(6, 5), func() {
			w[k] = 3
			w["loadOrder"] = 1
			g.say(either(shore, "Под кольцом нашлось место второй петле. Теперь можно опустить конец для малышей.", "Нашлось место для распорки. С ней створка не потянет мосток вниз."))
		})
	}
	if g.Step < 2 {
		return
	}
	// What passed is the test the other player actually carried out.
	// A mere movement of the anchor never signs for the other hand.
	safe := w["loadPass"] == 1
	if s.Hero == "Y" && w["adjust"] == 0 {
		s.add("shift", either(shore, "Сместить поручень на одну зарубку", "Перенести опору ко вторым воротам"), "Только один перенос. Прежний результат больше не годится.", cell(6, 4), func() {
			w["adjust"] = 1
			g.repeatLoad(either(shore, "Новая высота. Нюра уже на другой стороне, там, где ниже дно.", "Расстояние до дальнего двора изменилось. Поднимайте снова."))
		})
	}
	if !safe && w["loadOrder"] == 1 {
		s.add("secure", either(shore, "Вывести вторую петлю", "Подставить распорку"), "Испытайте обе стороны ещё раз.", cell(7, 4), func() {
			w["loadOrder"] = 2
			g.repeatLoad("Теперь держат оба конца. Попробуйте там, где сорвалось.")
		})
	}
	if s.Hero == "I" && !safe && w["witness"] == 1 && w["loadHelp"] == 0 {
		s.add("pace", either(shore, "Стать у младших", "Развести груз по дворам"), "Прошка привёл родных. Пока они здесь, пройдём по очереди.", cell(3, 7), func() {
			w["loadHelp"] = 1
			g.repeatLoad("Отец Прошки снял с лавки рукавицы. «Ну-ка, ещё раз».")
		})
	}
	label := either(safe, "Принять работу", "Попросить Ульяну о сходнях")
	s.both("sign", label, either(safe, "Этот путь выдержал пробу.", "Первый проход будет со сходнями. Ульяне придётся здесь остаться."), cell(9, 5), func() {
		g.Facts["riverLoad"] = either(safe, "sound", "ramp")
		g.Facts["riverPlace"] = either(shore, "shoal", "hearth")
		g.say(either(safe, either(shore, "На поручне два мокрых следа от ладоней. Дальше Нюра ведёт сама.", "След колеса прошёл через оба двора. У первых ворот дети мелом дорисовали ось."), "Ульяна кивнула гребцам. Вместо обратного рейса будет подавать сходни до света."))
		g.enter("U06")
	})
}

func (g *Game) repeatLoad(msg string) {
	g.Step = 1
	g.W["loadPass"] = 0
	g.say(msg)
}

// At the stoves the two gates share one support. A low latch lets the
// children open the gate but will not take a wagon without distributing it.
func (s *screen) gateTest(weight string) {
	g, w := s.g, s.g.W
	hinge := g.Facts["riverPlan"] == "hinge"
	s.describe("У печей · два двора", either(hinge, "Верхняя петля вбита намертво. До щеколды Нюре не достать.", "Щеколду опустили для младших. Под петлёй длинная трещина.")+" На телеге "+weight+". Ближний двор у печи, дальний упирается в школу.", "Сначала Яр ставит мосток. Ива выбирает, куда направить груз.")
	if g.Step == 0 {
		if s.Hero == "Y" {
			for j, label := range []string{"Настелить у печи", "Начать со школьного двора"} {
				s.add([]string{"frame", "school"}[j], label, either(j == 0, "Короткий пролёт, зато груз пройдёт под щеколдой.", "У школы нет щеколды, но пролёт длиннее."), cell(2+5*j, 3), func() {
					w["gateSide"] = j
					g.Step = 1
					g.say(either(j == 0, "Ближний край стоит на пороге печного двора.", "Бор нагнулся, чтобы войти под второй мосток."))
				})
			}
		} else {
			s.Hint = "У печей узко. Когда телега войдёт, второй створке некуда будет деваться."
		}
		return
	}
	first := w["gateSide"] == w["adjust"]
	s.World["nearGate"] = either(first, 1, 0)
	s.Text += either(first, " Мосток у печей.", " Мосток у школы.")
	s.Goal = "Ива испытывает мосток. До подписи можно попробовать и другой груз."
	if s.Hero == "I" {
		for j, label := range []string{"Покатить всю телегу", "Надавить на край по одному"} {
			if w["gateTrial"] == j+1 && g.Step == 2 {
				continue
			}
			s.add([]string{"roll", "edge"}[j], label, either(j == 0, "Проверка под полной тяжестью.", "Сила каждого колеса пойдёт по краю."), cell(8, 4+j*2), func() {
				w["gateTrial"] = j + 1
				// A single wheel calls for a wider seat than the whole
				// frame. The light latch cannot carry a full load alone.
				pass := (hinge && j == 0 && first) || (j == 1 && !first) || w["loadHelp"] == 1 || w["loadOrder"] == 2
				g.finishLoad(pass, either(first, "У щеколды створку повело. Когда подошёл второй, зазор стал ещё шире.", "Оба колеса разом гнут доску посередине. По одному край держит."), "Проехала. Меловая черта на косяке осталась цела.")
			})
		}
	}
	if s.Hero == "Y" && w["witness"] == 2 {
		s.Hint = "Прошка пометил косяк. Под печью нужна верхняя петля. У школы советует по одному колесу."
	}
}

// In the water a reach test is made from below. The upper and lower
// children have different grip heights, not different weights.
func (s *screen) railTest(weight string) {
	g, w := s.g, s.g.W
	nura := g.Facts["riverPlan"] == "palm"
	high := nura != (w["adjust"] == 1)
	s.World["highRail"] = either(high, 1, 0)
	s.describe("Отмель · ниже перил", either(high, "Рукоять на высоте ладони Нюры. Под ней ещё один отпечаток, совсем крохотный.", "Конец на зарубке младших. Чтобы дотянуться, Нюре придётся наклониться.")+" На якоре "+weight+".", "Яр крепит поручень. Ива проверяет его из воды.")
	if g.Step == 0 {
		if s.Hero == "Y" {
			s.add("float", "Натянуть по зарубке", "Проверить выбранную у мельницы высоту.", cell(8, 3), func() {
				g.Step = 1
				g.say("Яр подал конец над водой. Пальцы снизу не видны.")
			})
		}
		return
	}
	s.Goal = "Иве видно, где сорвётся рука. Яр может перенести крепление один раз."
	if s.Hero == "I" {
		for j, label := range []string{"Дотянуться снизу за младших", "Наклониться за Нюру"} {
			if g.Step == 2 && w["railTrial"] == j+1 {
				continue
			}
			s.add([]string{"reach", "lean"}[j], label, either(j == 0, "Упереться коленом в дно и поднять только ладонь.", "Ноги на твёрдом, обе руки навстречу младшим."), cell(3+j*2, 6), func() {
				w["railTrial"] = j + 1
				pass := (j == 0 && !high) || (j == 1 && high) || w["loadOrder"] == 2 || w["loadHelp"] == 1
				g.finishLoad(pass, either(high, "Кончики пальцев соскальзывают. Снизу до кольца ещё зарубка.", "Дальше можно только лечь на живот. Пока лягу, младший уже отпустит."), either(j == 0, "Даже снизу держусь всей ладонью.", "Достала до детской руки, не отпустив поручень."))
			})
		}
	}
	if s.Hero == "Y" && w["witness"] == 2 {
		s.Hint = "Прошка вырезал две ладони. Верхняя для Нюры, нижняя для тех, кого надо достать из воды."
	}
}
func (g *Game) finishLoad(pass bool, miss, hit string) {
	g.Step = 2
	g.W["loadPass"] = either(pass, 1, 0)
	g.say(either(pass, hit, miss))
}
