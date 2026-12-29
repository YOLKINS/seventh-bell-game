package game

// M03. The brake and the slit in the shed are independent. The spare
// lantern can be positioned before or after lifting the counterweight.
// An unexamined glimpse never becomes a fact in someone's journal.
func (s *screen) millLock(top bool) {
	g, w, i := s.g, s.g.W, s.Seat
	s.Private = true
	s.World["fieldMill"] = either(top, millLockAbove, millLockBelow)
	s.World["fieldStage"] = g.Step
	s.Title = "Зазор в ладонь"
	if g.Story.Helped("Y") && g.Step == 0 && w["relay"] == 0 {
		s.both("relay", "Поменяться по петле Яра", "Обойти балку по очереди.", panel, func() {
			w["upper"] = 1 - w["upper"]
			w["lower"] = 2 - w["upper"]
			w["relay"] = 1
			g.Pos[w["upper"]], g.Pos[1-w["upper"]] = high(4, 2), cell(5, 3)
			g.clearMillSignals()
			g.award("lead")
		})
	}
	if top {
		s.Text = "Трос с двумя зубцами натянулся. Под ним спит сложенная лестница. На шнурке за перилами остался старый фонарь."
		s.Goal = "Уложите мостик. Пока он на весу, через щель можно заглянуть в старую гать."
		switch g.Step {
		case 0:
			s.add("lever", "Поднять второй груз", "", high(4, 2), func() {
				g.Step = 1
				g.note(i, "Рукоять встала. До верхней отметки целая ладонь.")
				g.note(1-i, "Край стержня прошёл под железом, показался в щели.")
			})
		case 1:
			s.Waiting = true
			s.Goal = "До упора ладонь. Что держит с той стороны?"
			s.add("testBridge", "Налечь на второй ворот", "", high(4, 2), func() {
				g.note(i, "Железо взвизгнуло. Груз осел до прежней черты.")
				g.note(1-i, "Древко встретило стержень. Задрожал самый край, у пальцев.")
			})
			s.add("lowerLever", "Опустить груз", "", high(4, 2), func() {
				g.Step = 0
				g.say("Стержень ушёл за кожух. Сверху снова шевелятся зубья.")
			})
		case 2:
			s.Text = "Ворот подался. За краем настила лязгает цепочка."
			s.add("bridge", "Довести груз до упора", "Лестница ляжет поперёк щели. К фонарю здесь уже не подойти.", high(4, 2), func() {
				w["bridge"] = 1
				g.clearMillSignals()
				g.enter("M04")
				g.award("bridge")
				g.say("Лестница легла на опору. Верхний ворот разгрузился.")
			})
		}
	} else {
		s.Text = "На тыльной стороне балки отпечатки трёх пальцев. Под ней — узкий просвет к старой гати. На воде качается петля."
		s.Goal = "У балки стержень и петля. Одно удерживает лестницу. За другое цепляется свет."
		switch g.Step {
		case 0:
			s.Waiting = true
			s.personal("tryStop", "Подвести багор под железо", "", cell(5, 3), func() {
				g.note(i, "Крюк царапает верх щели. Стержень сидит на два пальца глубже.")
			})
		case 1:
			s.add("stop", "Вывести стопор", "После полного оборота щель закроется.", cell(5, 3), func() {
				g.Step = 2
				g.say("Железо выпало в жёлоб. Вороту теперь есть куда идти.")
			})
		case 2:
			s.Waiting = true
			s.Goal = "Верхняя рука теперь может опустить лестницу."
		}
	}
	s.lanternSlit(top)
}

// A changed light invalidates alignment, not knowledge. The child and
// the door are two observations. Even grabbing the loop can prove neither
// who the child is nor when Tim returned. The witness owns their disclosure.
func (s *screen) lanternSlit(top bool) {
	g, w, i := s.g, s.g.W, s.Seat
	mine := "millGlimpse" + num(i)
	h := w["millGlow"]
	s.World["fieldGlow"] = h + 1
	s.World["fieldSlit"] = w["millTurned"]
	if top {
		for n, label := range []string{"Фонарь к перилам", "Фонарь к зарубке", "Фонарь к воде"} {
			if n == h {
				continue
			}
			s.add("lamp"+num(n), label, "Передвинуть по шнурку.", high(5, 2), func() {
				w["millGlow"] = n
				w["millTurned"] = 0
				w["millPoint"] = 0
				g.note(i, []string{"Крючок у перил. Внизу темно.", "Крючок лёг в зарубку у сучка.", "До самой воды шнура хватило в обрез."}[n])
				g.note(1-i, "По щели прошёл луч. На косяке запрыгала бахрома.")
			})
		}
		if sign := w["millPoint"]; sign != 0 {
			s.World["fieldFingers"] = sign
			s.Hint = either(sign == 1, "В щели два пальца. Опускаются.", "В щели два пальца. Тянутся вверх.")
		}
		if w["millTurned"] == 1 {
			s.personal("watchLight", "Заглянуть за край фонаря", "", high(5, 2), func() {
				w[mine] |= 1
				g.note(i, "В поперечной тени бахрома расходится надвое. Ниже, в просвете, крошечный сапог. Какой же он был маленький.")
			})
		}
	} else {
		s.personal("slit", "Посмотреть в просвет", "", cell(5, 4), func() {
			g.note(i, []string{"Свет упёрся в балку. Под ней с пальца на палец тянется тень.", "Щель светлая. Тонкую петлю видно ребром, а что за ней, не разобрать.", "Белое режет глаза. Отражение огня в самой щели."}[h])
		})
		for n, label := range []string{"Показать пальцами ниже", "Показать пальцами выше"} {
			if w["millPoint"] == n+1 {
				continue
			}
			s.add("fingers"+num(n), label, "Знак будет виден наверху.", panel, func() { w["millPoint"] = n + 1 })
		}
		for n, label := range []string{"Приподнять петлю", "Повернуть петлю боком"} {
			s.add("tilt"+num(n), label, "", cell(5, 4), func() {
				w["millTurned"] = 0
				switch {
				case h == 0:
					g.note(i, "На багор легла только тень балки.")
				case h == 2:
					g.note(i, "Вместо петли белый круг. Железо скользнуло мимо.")
				case n == 0:
					g.note(i, "Петля встала торцом, перекрыла всю щель.")
				default:
					w["millTurned"] = 1
					w[mine] |= 2
					g.note(i, "Петля легла боком. Тяжёлая дверь повернулась вдоль течения. За нею до утра не видно ни одного лица.")
				}
				g.note(1-i, either(w["millTurned"] == 1, "Сквозь полоску света что-то мелькнуло. Видно, пока держат петлю.", "По нижней кромке прошло железо."))
			})
		}
	}
	own := either(top, 1, 2)
	if w[mine]&own != 0 {
		s.World["fieldSeen"] = own
		if w["porchPin"+num(i)] == 1 {
			s.World["fieldMatched"] = w["millCompared"+num(i)]
			s.personal("matchPin", "Сверить с петлёй у крыльца", "Сравнить про себя.", panel, func() {
				w["millCompared"+num(i)] = 1
				g.note(i, either(top, "У крыльца тоже расходились два конца. Бахрома могла чертить полосу на стекле, пока дверь ещё двигалась.", "Петля со двора и эта ложатся одним поворотом. Вдоль течения дверь отступает от опоры."))
			})
		}
		told := "millTold" + num(i)
		if w[told]&own == 0 {
			line := either(top, "«У полоски два конца. Под ней сапог»", "«В просвете тяжёлая дверь. Она повернулась»")
			s.add("showSlit", line, "Сказать вслух только это.", panel, func() {
				w[told] |= own
				g.say(line + ".")
			})
		}
	}
}
