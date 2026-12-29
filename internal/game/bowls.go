package game

import "seventhbell/internal/story"

// At the inn only objects placed in view, spoken names and overt invitations
// are public. We never announce why a player stayed. Either seat can offer.
const (
	bags = iota + 1
	spoons
	names
	bowls
	invitation
	leaving
)

func (g *Game) hasWork(i int) bool {
	return g.yi() && (g.Heroes[i] == "Y" && g.Facts["master"] == "Y" || g.Heroes[i] == "I" && g.Facts["shift"] == "I")
}

func (s *screen) lastTable() {
	g, w, i := s.g, s.g.W, s.Seat
	lost := g.Facts["ending"] == "loss"
	if lost && (g.Step <= names || w["named"+num(1-i)] != 1) {
		s.Partner = ""
	}
	if g.Step == 0 {
		if page := g.Story.TokenPage(i, g.Facts); !page.Done {
			s.impressions(page)
			return
		}
		s.threshold(either(g.yi(), bags, spoons))
		return
	}
	if g.Step == bags {
		s.cart()
		return
	}
	s.World["table"] = 1
	s.World["closeBowls"] = w["together"]
	s.World["taps"] = w["taps"]
	s.Text = "Хозяйка поставила две миски и, пока обе были горячими, вычла из счёта за остывшие."
	if !lost && g.Facts["ending"] != "word" && g.Facts["met"] != "" {
		s.Text += " Вот здесь, " + g.Facts["met"] + ", всё и началось."
	}
	if g.Facts["ending"] == "word" {
		s.Text += " Хозяйка огляделась. «А вы где в прошлый раз сидели?» Никак не вспомнить."
	}
	if lost {
		s.Text += " Напротив сидит незнакомый человек."
	}
	switch g.Step {
	case spoons:
		if w["spoonHand"] == 0 {
			s.Goal = "У края миски два старых скола."
			s.add("twoTaps", "Коснуться обоих сколов", "Два стука услышат за всем столом.", cell(4+2*i, 5), func() {
				w["spoonHand"], w["taps"] = i+1, 2
				g.say("Тук. Тук. Хозяйка перестала считать мелочь.")
			})
			return
		}
		if w["spoonHand"] == i+1 {
			s.Goal = "Ложка лежит у края. Подождём."
			return
		}
		s.Goal = "Осталось место для одного удара."
		for n, a := range []string{"oneTap", "cloth"} {
			s.add(a, []string{"Ответить одним стуком", "Положить ложку на скатерть"}[n], "", cell(4+2*i, 5), func() {
				w["taps"] = 3 - n
				g.say(either(n == 0, "Один короткий. Хозяйка прячет улыбку в полотенце.", "Ткань приняла ложку без звука. Хозяйка досчитала до семи."))
				g.Step = either(lost, names, bowls)
			})
		}
	case names:
		s.Private = true
		s.Goal = "«Ну, так на чьё имя?» Хозяйка подняла карандаш."
		s.chooseAtTable("named", "introduce", "Назвать себя вслух", "unspoken", "Придержать счёт молча", func() {
			g.Step = bowls
			for j := range 2 {
				line := "В соседней строке прочерк."
				if w["named"+num(1-j)] == 1 {
					line = "Напротив произнесли одно слово. «" + story.Name(g.Heroes[1-j]) + "»."
				}
				g.note(j, line)
			}
		})
	case bowls:
		s.Private = true
		s.Goal = "У окна свободная лавка. Как поставить вторую миску?"
		s.chooseAtTable("bowl", "inviteNear", "Освободить место рядом", "opposite", "Оставить напротив", func() {
			if w["bowl0"] != w["bowl1"] {
				g.Step = invitation
				g.say("По доске скользнула миска. «Простите. Здесь занято?»")
				return
			}
			g.finishTable(w["bowl0"] == 1)
		})
	case invitation:
		if w["bowl"+num(i)] == 1 {
			s.Goal = "Ты подвинулся на лавке. Решать другому."
			return
		}
		s.Goal = "Место рядом свободно. Можно оставить всё как есть."
		s.add("acceptSeat", "Пересесть", "", cell(5, 5), func() { g.finishTable(true) })
		s.add("declineSeat", "«Мне и здесь хорошо»", "", cell(7, 5), func() { g.finishTable(false) })
	case leaving:
		s.Goal = "Возница уже у дверей."
		s.depart("farewell", "Взять вещи", "Последняя страница у каждого своя.", "D06", cell(9, 5))
	}
}

func (s *screen) chooseAtTable(key, yes, yesLabel, no, noLabel string, done func()) {
	w, i := s.g.W, s.Seat
	if w[key+num(i)] != 0 {
		s.Goal = "За окном возница пересчитывает узлы."
		return
	}
	for n, id := range []string{yes, no} {
		s.personal(id, []string{yesLabel, noLabel}[n], "Оба движения станут видны за столом.", panel, func() {
			w[key+num(i)] = n + 1
			if w[key+num(1-i)] != 0 {
				done()
			}
		})
	}
}

func (g *Game) finishTable(near bool) {
	g.Step = leaving
	g.W["together"] = either(near, 1, 0)
	g.say(either(near, "Рукава встретились у солонки. «Подвиньтесь капельку, а то я левой».", "Между двумя мисками хозяйка поставила хлеб. Каждый отломил со своего края."))
	for j := range 2 {
		line := either(near, "«В следующий раз сяду с этой стороны. Отсюда видно, когда подать хлеб».", "«Видно, как идёт пар от второй миски. Отсюда тоже видно».")
		if g.Facts["ending"] == "loss" {
			line = either(g.W["named"+num(1-j)] == 1, "«"+story.Name(g.Heroes[1-j])+". Надо повторить, пока помню».", "«Спрашивать имя во второй раз не буду».")
			line += either(near, " На краю лавки два свежих следа.", " Ложка так и осталась напротив.")
		}
		if g.yi() {
			line += " " + either(g.W["bag"+num(j)] == 1, "С телеги свесился мой ремень.", "Мой узел под лавкой.")
		}
		g.Facts["morning"+num(j)] = line
	}
}

func (s *screen) cart() {
	g, w, i := s.g, s.g.W, s.Seat
	s.Title = "Два места на телеге"
	s.Text = "«Беру узел — беру и седока. До завтра обратно не привезу». Возница подставил плечо."
	switch g.Facts["riverCall"] {
	case "before":
		s.Text += " Старик спрыгнул с лодки. «Подержи-ка». Теперь на плече у возницы ещё один узел."
	case "after":
		s.Text += " Лодка ещё за поворотом. Старик распустил узел, достал краюшку. «Завтра, так завтра»."
	}
	s.Goal = "Вынести свою вещь или оставить под лавкой. До отправки можно передумать."
	k := "bag" + num(i)
	if g.hasWork(i) {
		s.Text += either(s.Hero == "Y", " На дощечке моё имя. После обеда мне к ученикам.", " На дощечке моя смена. К сумеркам мне на воду.")
	} else if w[k] != 1 {
		s.add("pack", "Вынести узел", "Уехать в полдень.", cell(7, 4+i), func() { w[k] = 1 })
	}
	if w[k] != 2 {
		s.add("stay", "Оставить узел", "Остаться до завтра.", cell(3, 4+i), func() { w[k] = 2 })
	}
	s.World["bags"] = 1
	for j := range 2 {
		if w["bag"+num(j)] == 1 {
			s.World["bags"]++
			s.Text += " У колеса " + either(g.Heroes[j] == "I", "синий узел.", "красный узел.")
		}
	}
	if w["bag0"] > 0 && w["bag1"] > 0 {
		s.both("sendCart", "Отдать вещи", "До завтра телега не вернётся.", cell(6, 5), func() {
			g.Step = spoons
			switch w["bag0"] + w["bag1"] {
			case 2:
				g.say("Возница бросил на лавку один тулуп на двоих. Подобрал край от ветра.")
			case 3:
				g.say("На лавке один узел. Ему достанется вся дорога у окна.")
			case 4:
				g.say("Хозяйка сняла с крючка два ключа. «Вас к одному часу будить?»")
			}
		})
	}
}
