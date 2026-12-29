package game

// M04. The previous winch operator rides. The new operator can see the
// gauge at F2 but not what the passenger hooked. Neither action is timed.
func (s *screen) ferryRun(rider bool) {
	g, w, i := s.g, s.g.W, s.Seat
	s.Private = true
	s.World["fieldMill"] = either(rider, millOnBoard, millAtGate)
	s.World["fieldDrive"] = w["millDrive"]
	s.World["fieldNet"] = w["millNet"]
	s.Water = either(g.millCurrent(), "ripple", "still")
	s.Title = either(rider, "Под настилом", "Ручной привод")
	if rider {
		delete(s.World, "tide")
	}
	if w["millNet"] != 0 {
		if rider {
			s.Text = "Сетка держит. С края доски течёт за ворот. У восточного схода никто не может дотянуться до борта."
			s.Goal = "Барабан остался у привода."
			s.Waiting = true
		} else {
			s.Text = "Шнур возврата размотался до самого узла. У края сетки видна мокрая рука."
			s.Goal = "Верните люльку в карман."
			s.add("windBack", "Смотать обратный конец", "Мостик останется на месте.", cell(5, 1), func() {
				w["raft"] = 5
				w["ride"], w["millNet"] = 0, 0
				g.clearMillSignals()
				g.say("У средней сваи лязгнуло. Доски ещё мокрые. Мостик держит.")
			})
		}
		return
	}
	if w["ride"] == 0 {
		s.both("tradePosts", "Поменяться местами", "До отхода можно поменяться ещё раз. Створка закроется.", panel, func() {
			w["upper"] = 1 - w["upper"]
			w["lower"] = 2 - w["upper"]
			w["millDrive"], w["tide"] = 0, 0
			g.Pos[w["upper"]], g.Pos[1-w["upper"]] = high(4, 2), cell(5, 3)
			g.clearMillSignals()
			g.say("Цепочка перешла в другие руки. Вода остановилась.")
		})
	}
	if rider {
		s.Text = "У края мостика висит второй багор. Сквозь щель видны две тёмные точки. Белое дерево между ними."
		if w["ride"] == 0 {
			if w["millDrive"] != 0 {
				s.add("ride", "Ступить на борт", "", cell(5, 4), func() {
					w["ride"] = 1
					delete(w, "millGhost"+num(i))
					delete(w, "millFloat"+num(i))
					delete(w, "millRings"+num(i))
					g.say("Под ногой прогнулась доска. В заводи от неё пошёл круг.")
				})
				s.Goal = "Люлька под мостиком."
			} else {
				s.Goal = "Мостик ещё на зажиме. Снизу торчит конец цепочки."
				s.Waiting = true
			}
			s.wheelBrake()
			s.add("feelBrake", "Проверить верхний зажим", "", high(3, 2), func() {
				g.note(i, "Рукоять пустая. В кольце болтается конец цепочки, второй у воды.")
			})
			return
		}
		s.testSurface(cell(5, 4))
		s.Text = either(s.Water == "still", "На тёмном месте высокая свая с петлёй. Рядом только чёрная точка.", "Из воды торчит короткая шляпка. Дальше тёмное пятно разошлось надвое.")
		s.Goal = "Сход напротив. Между шляпкой и краем доски можно провести багор."
		if w["grip"] == 0 {
			s.personal("ghost", "Подхватить дальнюю петлю", "", cell(5, 4), func() {
				w["millGhost"+num(i)] = 1
				g.note(i, "Багор описал полукруг. В нём только вода. А внизу, у самой рукояти, что-то стукнуло в дерево.")
			})
			s.World["fieldPole"] = w["millGhost"+num(i)]
			s.add("grip", "Подхватить ближнюю кромку", "", cell(5, 4), func() {
				w["grip"] = 1
				g.note(i, "Короткое кольцо ударило в загиб. Не выскользнет.")
				g.note(1-i, "В цепочке стукнуло. В окошке дрожит стрелка.")
			})
			s.add("stepOff", "Вернуться на мостик", "", cell(5, 4), func() {
				w["ride"] = 0
				g.clearMillSignals()
				g.say("Пустая площадка снова прижалась к лестнице.")
			})
		} else {
			s.World["fieldGrip"] = 1
			s.add("cast", "Оттолкнуться", "Сетка натянута между берегом и колесом.", cell(5, 4), g.castMill)
			s.add("unhook", "Отдать кольцо", "", cell(5, 4), func() {
				w["grip"] = 0
				g.clearMillSignals()
				g.say("Цепочка повисла свободно.")
			})
		}
		s.personal("floatChip", "Пустить щепку с борта", "", cell(5, 4), func() {
			w["millFloat"+num(i)] = w["tide"] + 1
			g.note(i, []string{"Щепка осталась у носа.", "Щепку подхватило и прижало к доске под сходом.", "Щепка пролетела мимо схода. Её держит сетка."}[w["tide"]])
		})
		s.World["fieldFloat"] = w["millFloat"+num(i)]
	} else {
		s.Text = "Ручка у воды и три деления под латунной стрелкой. Поперёк шкалы медная полоска, как на доске у схода."
		s.Goal = "У вас цепочка от привода. Багор уже у другого."
		if w["millDrive"] == 0 {
			s.add("drive", "Надеть цепочку на привод", "", cell(5, 1), func() {
				w["millDrive"] = 1
				g.say("Зажим отпустил. Древко второго багра стукнуло по доскам.")
			})
			return
		}
		s.Goal = "Пока рукоять на зубце, её можно отпустить. Впуск сохранится."
		s.World["fieldGauge"] = w["tide"] + 1
		for n, l := range []string{"Закрыть створку", "Один щелчок", "Два щелчка"} {
			if w["tide"] == n {
				continue
			}
			s.add("gate"+num(n), l, "", cell(5, 1), func() {
				w["tide"] = n
				delete(w, "millFloat"+num(1-i))
				g.clearMillSignals()
				g.note(i, []string{"Стрелка легла на нижний гвоздь.", "Стрелка совпала с медной полоской.", "Стрелка на палец выше медной полоски."}[n])
				g.note(1-i, []string{"Вода под бортом встала.", "Потянуло к восточному берегу.", "Борт качнуло и развернуло по течению."}[n])
			})
		}
		s.Waiting = w["tide"] != 0
	}
	if w["ride"] != 0 {
		s.millSignal(rider)
	}
}

func (g *Game) castMill() {
	w := g.W
	switch w["tide"] {
	case 0:
		g.say("Люлька дрогнула и встала на месте. Между бортом и сваей провис канат.")
	case 2:
		w["tide"], w["grip"] = 0, 0
		w["millNet"], w["splash"] = 1, 1
		w["raft"] = 7
		delete(w, "millFloat"+num(w["upper"]))
		g.say("Мимо схода! Сетка поймала люльку. С рукавов течёт в сапоги.")
	case 1:
		w["raft"], w["land"] = 9, 1
		w["grip"], w["ride"], w["ripples"] = 0, 0, 0
		g.clearMillSignals()
		g.award("tide")
		g.award("cross")
		g.enter("M05")
		g.say("Восточный сход отпустил засов. До приводов теперь можно вернуться по лестнице.")
	}
}

// J5. The calm surface belongs to the bay. Two people looking at the
// same water can leave with different knowledge. A change of flow can
// interrupt the view but cannot erase a fact already observed.
func (s *screen) cove() {
	g, w, i := s.g, s.g.W, s.Seat
	k := "tim" + num(i)
	s.World["fieldBay"] = w["millBay"]
	s.add("isolate", either(w["millBay"] == 0, "Задвинуть щит", "Отодвинуть щит"), "Между заводью и руслом.", cell(8, 4), func() { w["millBay"] = 1 - w["millBay"] })
	s.wheelBrake()
	s.tellTim()
	if g.millCurrent() && w["millBay"] == 0 {
		s.Water = "ripple"
		s.inspect("skim", "Приглядеться к заводи", "", cell(9, 4), func() {
			g.note(i, "Размытый рукав. Новые круги идут от щита в такт лопастям.")
		})
		return
	}
	s.Water = "still"
	s.tim()
	s.World["fieldReflection"] = w[k]
}

// Telling someone about the rescue does not imply telling them about
// the return. Hearing either fact confers no personal sight of Tim.
func (s *screen) tellTim() {
	g, i := s.g, s.Seat
	told := "millToldTim" + num(i)
	for j, id := range []string{"tellChild", "tellReturn"} {
		if g.W["tim"+num(i)] <= j || g.W[told]&(1<<j) != 0 {
			continue
		}
		line := []string{"«Тим вынес ребёнка»", "«Тим снова шагнул в воду. Один»"}[j]
		s.add(id, line, "Сказать только об этом.", panel, func() {
			g.W[told] |= 1 << j
			g.say(line + ".")
		})
	}
}
