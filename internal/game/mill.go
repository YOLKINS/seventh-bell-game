package game

import "seventhbell/internal/story"

func (s *screen) mill() {
	g := s.g
	i := s.Seat
	w := g.W
	top := w["upper"] == i
	switch s.Node {
	case "M01":
		s.World["fieldMill"] = millArrivalView
		s.describe("Мельница", "За стеной тесно висят рубахи. «Вы там хоть сперва пустую пустите!» Из-под настила торчит край борта.", "На галерее три ворота, у воды багор. На середине сменится рулевой.")
		if w["upper"] == i {
			s.Goal = "Ладонь на вороте. Внизу у колеса есть вторая работа."
			s.Waiting = true
		} else if w["lower"] == i+1 {
			s.Goal = "Петля у самой воды. Ждём рулевого наверху."
			s.Waiting = true
		}
		if w["upper"] < 0 {
			s.add("winch", "На верхнюю галерею", "Взять рукоять лебёдки.", high(3, 2), func() {
				if w["lower"] == i+1 {
					w["lower"] = 0
				}
				w["upper"] = i
				g.takeMillPosts()
			})
		}
		if w["lower"] == 0 {
			s.add("pole", "Взять багор внизу", "Проверить путь у воды.", cell(1, 4), func() {
				if top {
					w["upper"] = -1
				}
				w["lower"] = i + 1
				g.takeMillPosts()
			})
		}
		s.millArrival()
	case "M02":
		s.firstTow(top)
	case "M03":
		s.millLock(top)
	case "M04":
		s.ferryRun(top)
	case "M05":
		s.mooring()
	case "M06":
		s.hounds()
	case "M07":
		s.next("work", "К мастерским", "", "M08", cell(8, 4))
	case "M08":
		s.describe("Один спуск", "В баке вода на один спуск. Бор подгонит наручный тормоз, Ульяна — бросковый конец. Инструмент останется на той руке, к которой его примерят.", "Возьмите инструмент или сохраните люльку.")
		s.depart("up", "Вверх · тормоз", "Отбить один удар за встречу.", "M09", cell(3, 3))
		s.depart("down", "Вниз · конец", "Дотянуться до замка с соседней доски.", "M10", cell(8, 6))
		s.depart("foot", "Пешком", "Пустить пустую люльку вокруг опоры.", "M11", cell(5, 7))
	case "M09", "M10":
		name := either(s.Node == "M09", "brake", "line")
		s.describe(either(name == "brake", "Тормоз Бора", "Конец Ульяны"), "— Обе руки сюда. Нет, обе ваши. Я большой палец по глазам мерить не умею.", "Кому подогнать?")
		for k, h := range g.Heroes {
			s.both("wear"+num(k), story.Name(h), "Передать после примерки уже нельзя.", cell(3+4*k, 4), func() { w[name] = k + 1; g.toRoad() })
		}
	case "M11":
		s.describe("Тропа наверх", "Люлька ещё под сезонным навесом. Пустая, она могла бы обвести цепь вокруг опоры.", "Пустить люльку сейчас или оставить на потом?")
		s.both("wrap", "Обвести цепь", "Замах справа опоздает на ход. В заводь не спуститься.", cell(5, 6), func() { w["delay"] = 1; g.toRoad() })
		s.both("keep", "Оставить у берега", "Войти в заводь можно будет после освобождения зверя.", cell(7, 5), func() { w["reserve"] = 1; g.toRoad() })
	case "M12":
		s.describe("У лодочного сарая", "Свободен малый челнок. Хозяйка узнает узел, если отвязать его без спроса. По крыше дальше, зато видны ленты у дымника.", "Как пойдёте?")
		for n, l := range []string{"По крыше", "Попросить челнок", "Отвязать самим"} {
			s.both("route"+num(n), l, "", cell(3+2*n, 3+n), func() { w["skiff"] = n; g.enter("T01") })
		}
	}
}
func (g *Game) toRoad() { g.enter(either(g.Mode == "demo", "T03", "M12")) }

func (s *screen) mooring() {
	g := s.g
	i := s.Seat
	w := g.W
	s.World["fieldMill"] = millCove
	s.describe("За колесом", "Малая заводь успокаивается, когда от шлюза уходит пена. Под навесом застряла клеть с мукой. Бор обещал за неё три лепестка.", "До спуска можно помочь Бору или задержаться у воды.")
	if g.Mode != "demo" {
		if name, desc := g.Story.PairMove(); name != "" {
			s.both("rehearse", "Проба · "+name, desc+" У пустой рамы дар не расходуется.", cell(9, 5), func() { w["practice"] = 1; g.say(desc) })
		}
		s.cove()
	}
	if w["gate"] == 0 {
		s.add("hatch", "Отвести южный засов", "Откроется проход вдоль воды.", cell(6, 8), func() { w["gate"] = 1; g.say("Калитка отперта изнутри.") })
	}
	if w["cage"] == 0 {
		s.both("cage", "Снять клеть", "Один подводит стропу, другой сводит крюк. +3", cell(9, 6), func() {
			w["cage"] = 1
			g.Coins += 3
			g.award("cage")
			g.say("Клеть на месте. Три медных лепестка скользнули по нити.")
		})
	}
	if g.Pos[i].X <= 5 {
		s.Goal = "Лестница на востоке опущена. Выбирайте цель за водой."
	}
	s.depart("leave", "К шлюзовой камере", "Бор закроет заказ.", either(g.Mode == "demo", "M08", "M06"), cell(10, 6))
}
func (s *screen) tim() {
	g := s.g
	i := s.Seat
	k := "tim" + num(i)
	p := cell(9, 4)
	if !g.millDecks() {
		p = cell(6, 5)
	}
	switch g.W[k] {
	case 0:
		s.inspect("look", "Заглянуть в заводь", "Постоять тихо.", p, func() {
			g.W[k] = 1
			g.note(i, "На руках у Тима ребёнок. Тим ставит его на сухую доску. Кажется, всё.")
		})
	case 1:
		s.Water = "tim"
		s.inspect("stay", "Задержаться", "Дождаться, пока пройдут круги.", p, func() {
			g.W[k] = 2
			g.note(i, "Тим оглядывается. Теперь уходит обратно в воду. Один.")
		})
	case 2:
		s.Water = "return"
		s.Thought = "Тим вернулся в воду один. За кем?"
	}
}
