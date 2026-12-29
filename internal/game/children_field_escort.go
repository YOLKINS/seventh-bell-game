package game

// A lowered cradle gives a second line of sight, never an extra first
// attempt. A distant signal cannot mend boards or replace a required adult.
func (s *screen) cradleTurn() {
	g, w, i := s.g, s.g.W, s.Seat
	s.inspect("cradleSight", "Придержать люльку за обод", "Глянуть под балку с воды.", cell(4, 4), func() {
		w["kidLook"+num(i)] = 3
		w["kidCradle"+num(i)] = 1
		g.note(i, "На тёмной свае насечка указывает к белой лодке. На соседней доске под копотью знак скрещённых рыб.")
	})
	if w["children"] != 0 || w["kidTrace"] != 0 {
		return
	}
	if w["lost"] != 0 {
		s.Text += " Со ступенек коптильни в люльку летят щепки. «Эй! Вы нас отсюда видите?»"
	} else {
		s.Text += " С колен Бора тянется маленькая рука. Старшие ждут, пока за ними придут."
	}
	if w["kidCradle"+num(i)] == 0 {
		return
	}
	for j, id := range []string{"cradleHull", "cradleSmoke"} {
		s.add(id, []string{"С люльки · к белому носу", "С люльки · к огню"}[j], "Попросить спутника повторить движение у воды.", cell(4+3*j, 5), func() {
			w["marker"], w["kidAim"] = i+1, j+1
			g.say("Люлька качнулась. Нюра наклонилась к самой воде. «Мне отсюда всё вверх ногами!»")
		})
	}
}

func (g *Game) cradleReply(aim int) {
	if aim == smokeSide {
		g.say("«Да вижу я этих рыб!» Ладонь девочки заслонила стекло. Младшие не встают.")
		return
	}
	g.W["kidTrace"] = 1
	g.Facts["riverSecondLook"] = "yes"
	if g.W["lost"] == 1 {
		g.finishEscort("R12", "kids")
		return
	}
	g.say("Младший потянулся в сторону белого носа. Бор кивнул. «А теперь уж придите за ними».")
}

// A late correction leads to the choir but never erases the first journey.
// The same scene is reachable by staying here, or later from three doors.
func (s *screen) escort(back string) {
	g, w, i := s.g, s.g.W, s.Seat
	s.kidWorld(5)
	if w["broken"] == 1 && w["patch"] == 0 && w["bor"] == 1 {
		s.Area = "15"
		s.describe("Скобы Бора", "Бор поставил на край кружку с водой. «Пошевелится вода, когда встанете оба — перебьём».", "Нужны две руки.")
		s.both("patch", "Забить скобы", "На настиле останется шов.", cell(6, 5), func() {
			w["patch"] = 1
			g.say("В кружке ни одного круга. Можно идти.")
		})
		return
	}
	line := "Нюра прикрывает пальцами огонь. Примеряет его к высоте самых маленьких."
	handle := cell(4, 4)
	if w["lost"] == 1 {
		s.Area = "10"
		handle = cell(7, 4)
		line = "Под двумя вырезанными рыбами Нюра рассадила младших по росту. «Я дорогу знаю. Я думала, вам туда надо»."
	}
	s.describe("Последний поворот", line, "Кто доведёт младших?")
	if w["kidTrace"] != 0 {
		s.Text = "Младший до сих пор держит перекладину одной рукой. Другой рукой он показывает на белый нос. «Теперь и я вижу»."
		s.both("lead0", "Дать Нюре вести дальше", "Младший будет сверять дорогу со своей высоты.", cell(3, 4), func() { g.finishEscort(back, "kids") })
	} else if w["kidTrail"] == 0 {
		s.add("trail", "Снять дужку и приложить к скобе", "Дать Нюре проследить путь огня.", handle, func() {
			w["kidTrail"] = i + 1
			g.say("Дужка подошла. На столбе под ней два гвоздя. Нюра тронула свет за дужку. «Он же у нас на месте был. Откуда вы его принесли?»")
		})
	} else {
		if w["kidTrail"] == i+1 {
			s.Goal = "Я держу дужку. Снизу ещё ничего не показали."
			s.add("dropTrail", "Отпустить дужку", "Поменяться местами.", panel, func() { w["kidTrail"] = 0 })
		} else {
			s.Goal = "Нюра послала младшего к нижнему поручню. Встаньте у него за спиной."
			s.add("traceTurn", "Совместить зарубку и нос лодки", "Посмотреть вдоль досок.", cell(3, 6), func() {
				w["kidTrail"] = 0
				w["kidTrace"], w["kidMoved"] = 1, 1
				g.Facts["riverSecondLook"] = "yes"
				g.say("Вдоль досок из-под лодки блестит известь белой ограды. Нюра достала гвоздь. «Вот сюда. И больше ни за что не перевешивать».")
			})
			s.add("traceGlass", "Совместить зарубку и стекло", "Посмотреть вдоль досок.", cell(8, 6), func() {
				w["kidTrail"] = 0
				g.say("«А теперь?» Огни меняются местами, стоит дужке качнуться. Младший не решается спустить вторую ногу.")
			})
		}
	}
	s.both("lead1", "Повести самим", "У взрослого за руку. Нюра пойдёт со всеми.", cell(8, 5), func() { g.finishEscort(back, "adult") })
}

func (g *Game) finishEscort(back, leader string) {
	g.W["children"] = 1
	g.W["kidTrail"] = 0
	g.Facts["leader"] = leader
	if g.W["lost"] == 1 {
		g.say(either(leader == "kids", "Нюра опять первая. Теперь младший зовёт её по имени у каждого поворота.", "Одной рукой Нюра взяла младшего, другой вцепилась в наш рукав.") + " У коптильни на ступенях осталось семь мокрых следов.")
	} else {
		g.say(either(leader == "kids", "Нюра ведёт младших. «Кто сзади, вы мне скажите, когда последний сойдёт».", "Впереди взрослые. Нюра замыкает цепочку, держит за руки двоих."))
	}
	if g.Node != back {
		g.enter(back)
	}
}
