package game

func (s *screen) lift() {
	g := s.g
	w := g.W
	i := s.Seat
	height := w["lift"]
	level := w["deck"]
	side := w["pull"]
	name := [2]string{"левый", "правый"}
	if height == 4 {
		s.describe("Страховочная сеть", "Прошка с четвёртой отметки кричит «Сами-то хоть на обед съезжаете?» Выход сверху закрыт. Рядом боковая лестница.", "Ручной спуск.")
		s.both("manual", "Тормоз и пустая рама", "Один держит тормоз, второй уводит пустую раму.", panel, func() { w["exit"] = 4; g.enter("U03") })
		return
	}
	s.describe("Клеть · "+num(height)+"/4", "Прошка за решёткой. Выходы на 1 и 3. Тянет "+name[side]+" ворот, затем другой. У решётки вы на "+num(level)+". "+either(w["bolt"] == 1, "Засов открыт.", "Засов закрыт.")+either(w["washer"] == 1, " Шайба свободна.", " Первый подъём или упор освободит шайбу."), "")
	if g.Round == 1 && g.Story.Helped("I") {
		s.both("bypass", "Засов Ивы", "Освободить Прошку сразу. Верхнюю скобу он не увидит.", panel, func() { w["exit"] = 1; g.award("lift"); g.enter("U03") })
	}
	if i == w["grate"] {
		if w["bolt"] == 0 && (height == level || w["weight"] == i+1) {
			s.pick("bolt", "Сдвинуть засов", "Останется открытым при переезде.")
		}
		if w["bolt"] == 1 && height == level && w["washer"] != 0 {
			s.pick("plank", "Подать сходни", "До следующей тяги.")
		}
		s.pick("stairs", "На площадку "+num(4-level), "Переход по лестнице.")
		s.pick("knock", "Стукнуть в "+name[1-side], "Перенаправить тягу до её исполнения.")
	} else {
		for j, l := range name {
			s.pick("stop"+num(j), "Подпереть "+l, "Если угадали, клеть останется на месте.")
		}
		if w["hook"] == i+1 {
			s.pick("fork", "Подхватить раму", "Пустой ход.")
		}
		s.pick("clutch", "Ослабить муфту", "Работает, если шайба свободна.")
	}
	if w["rattle"] == i+1 {
		s.add("rattle", either(w["noise"] == 0, "Перевести трещоткой", "Убрать трещотку"), "Сработает один раз, не занимает руку.", panel, func() { w["noise"] = 1 - w["noise"]; g.Ready = [2]bool{} })
	}
	if g.Round == 1 {
		s.both("swap", "Сменить руки", "Поменяться у решётки до первого хода.", panel, func() { w["grate"] = 1 - w["grate"]; w["noise"] = 0; g.resetPlan() })
	}
	a, b := g.Hands[w["grate"]], g.Hands[1-w["grate"]]
	if (a == "knock") != (w["noise"] != 0) {
		side = 1 - side
	}
	held := b == "fork" || b == "stop"+num(side) || b == "clutch" && w["washer"] != 0
	next := height + either(held, 0, 1)
	if a != "" && b != "" {
		s.Text += "\n" + either(a == "plank", "Выйдет на "+num(height)+".", name[side]+" ворот → отметка "+num(next)+".")
	}
	s.resolve(func() {
		if w["noise"] == 1 {
			w["rattle"] = -1
			w["noise"] = 0
		}
		switch a {
		case "plank":
			w["exit"] = height
			g.award("lift")
			g.enter("U03")
			return
		case "bolt":
			w["bolt"] = 1
		case "stairs":
			w["deck"] = 4 - level
		}
		w["washer"] = 1
		w["lift"] = next
		w["pull"] = 1 - side
		g.Round++
	})
}
func (s *screen) returnSled() {
	g := s.g
	w := g.W
	i := s.Seat
	s.saltHome()
	k := "order" + num(i)
	if w[k] == 1 {
		s.add("order", "Примерить заказ к засову", g.Story.Order(i)+" Дальнейшая проба останется без него.", cell(6, 5), func() {
			w[k] = 2
			g.say("Боковой засов вышел. Прошка показал короткий путь до самой птицы.")
		})
	}
	s.both("banks", "К первому пролёту", "За залогом больше не вернуться.", cell(9, 5), func() {
		w["pledge"] = 0
		g.enter("U05")
	})
}
func (s *screen) loadTest() {
	g := s.g
	w := g.W
	i := s.Seat
	if g.yi() && g.Facts["bank"] != "" {
		s.riverLoad()
		return
	}
	if g.Facts["bank"] == "" {
		s.describe("Куда ляжет лес?", "У печей надо провести груз через два двора. На отмели проверить поручень рукой из воды.", "Выберите первую общую пробу.")
		for j, l := range []string{"Двор у печей", "Отмель"} {
			s.both("site"+num(j), l, "После первой пробы сменить берег нельзя.", cell(3+4*j, 5), func() { g.Facts["bank"] = either(j == 0, "hearth", "shoal") })
		}
		return
	}
	shore := g.Facts["bank"] == "shoal"
	s.describe(either(shore, "Ниже перил", "Два двора"), either(shore, "Течением выбило нижнюю доску. Снизу надо достать поручень.", "Ворота ещё не навешены. Вместо створки на петлях надо провести груз.")+either(w["delivered"] == 0, " Для веса два ведра.", " Для веса мешок с мукой."), "Укрепите опору и проверьте другим концом.")
	k := "order" + num(i)
	if w[k] == 1 {
		s.add("order", "Примерить заказ", g.Story.Order(i), cell(6, 5), func() {
			w[k] = 3
			g.note(i, "Проверяю второй край. Тот же зазор. Переставить опору можно на локоть ниже.")
		})
	}
	if g.Step == 0 {
		s.add("place", either(shore, "Натянуть поручень", "Поставить мосток"), "", cell(3, 4), func() { w["holder"] = i; g.Step = 1 })
	} else if g.Step == 1 {
		if i == w["holder"] {
			s.Waiting = true
			s.Goal = "Держите. Спутник проверит с другой стороны."
		} else {
			s.add("test", either(shore, "Подхватить снизу", "Надавить на край"), "", cell(8, 5), func() {
				g.Step = 2
				g.say(either(shore, "Кончики пальцев соскальзывают в воду.", "За вторыми воротами край сел на два пальца."))
			})
		}
	} else {
		if w["adjust"] == 0 {
			s.add("shift", "Перенести опору", "Одно перемещение до подписи.", cell(6, 4), func() { w["adjust"] = 1; g.say("Вторая проба. Обе стороны выдержали.") })
		}
		s.depart("sign", either(w["adjust"] == 0, "Позвать Ульяну со сходнями", "Принять работу"), "Пора оставить подпись.", "U06", cell(9, 5))
	}
}
