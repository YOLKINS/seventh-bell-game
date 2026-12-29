package game

import "seventhbell/internal/story"

var edges = [2]string{"левый", "правый"}

func cargoState(c [2]int) string {
	a := [3]string{"в гнезде", "на краю", "в воде"}
	return "Левый " + a[c[0]] + ", правый " + a[c[1]] + "."
}
func count(c [2]int) int { return either(c[0] == 2, 0, 1) + either(c[1] == 2, 0, 1) }

type cargoTurn struct {
	Echo, FalseTarget, Wedge int
	Bags                     [2]int
	Sled, Vest, Brake, Loop  int // sides 1, 2 or zero
	Rang                     bool
	Nails                    int
}

func (c cargoTurn) iron() int {
	if c.FalseTarget > 0 {
		return c.FalseTarget - 1
	}
	if c.Rang || c.Bags[0] == 1 && c.Bags[1] != 1 {
		return 0
	}
	return 1
}

// Targets are fixed before either hand acts. Use this exact operation for
// the live preview, resolution and the 72-plan enumeration.
func (c cargoTurn) run(top, low string) cargoTurn {
	iron := c.iron()
	echo, wedge := c.Echo, c.Wedge
	c.Echo = 0
	c.Wedge = 0
	c.FalseTarget = 0
	skipBone, shade, pollen := false, 0, 0
	for _, h := range []string{top, low} {
		if !isGift(h) {
			continue
		}
		side := 1
		if h[len(h)-1] == '1' {
			side = 2
		}
		switch h[4] {
		case 'Y':
			c.Loop = side
		case 'I':
			c.Echo = side
		case 'L':
			iron = 1 - iron
		case 'S':
			if count(c.Bags) == 2 {
				c.Bags[0], c.Bags[1] = c.Bags[1], c.Bags[0]
			}
		case 'D':
			skipBone = true
		case 'M':
			shade = side
			c.FalseTarget = side
		case 'Z':
			pollen = side
		case 'G':
			c.Wedge = side
		}
	}
	if echo != 0 && echo != pollen && c.Bags[echo-1] == 1 {
		c.Bags[echo-1] = 0
	}
	for j := range edges {
		if pollen != j+1 && low == "save"+num(j) && c.Bags[j] == 1 {
			c.Bags[j] = 0
		}
	}
	if low == "nail" && pollen != 2 {
		c.Nails++
	}
	guard := -1
	if top == "brace0" {
		guard = 0
	}
	if top == "brace1" {
		guard = 1
	}
	for h, j := range []int{0, iron} {
		if c.Bags[j] == 2 || pollen == j+1 || h == 0 && (top == "ring" || skipBone) {
			continue
		}
		switch {
		case shade == j+1:
			shade = 0
		case wedge == j+1:
			wedge = 0
		case guard == j:
			guard = -1
		case c.Brake == j+1:
			c.Brake = 0
		case c.Sled == j+1:
			c.Sled = 0
		case c.Vest == j+1:
			c.Vest = 0
		case c.Loop == j+1 && c.Bags[j] == 1:
			c.Loop = 0
		default:
			c.Bags[j]++
		}
	}
	c.Rang = top == "ring"
	return c
}
func (s *screen) cargo() {
	g := s.g
	w := g.W
	i := s.Seat
	switch s.Node {
	case "P01":
		s.describe("Под досками", "С лестницы виден канат на верхней площадке. Внизу под досками ремешок и след тонких пальцев. Через щели просыпается мука.", "Выберите, кто подаст груз снизу.")
		if w["stair"] == 0 {
			s.add("stair", "Придержать лестницу", "Второй спустится под доски и встанет справа.", cell(3, 3), func() { w["stair"] = i + 1 })
		} else if w["stair"] != i+1 {
			s.add("pier", "Принять снизу", "На пристани можно поменяться ролями.", cell(7, 5), func() { w["swap"] = 1 - i; g.enter("P02") })
		} else {
			s.Waiting = true
			s.Goal = "Спутник подхватит снизу."
			s.add("release", "Отпустить лестницу", "Поменяться.", cell(3, 3), func() { w["stair"] = 0 })
		}
	case "P02":
		s.describe("Второй знак", either(w["mark"] == 0, "Черта на стене стоит. Чего не хватает девочке?", "Шнур с грузиком ходит вместе с водой. Нужна точка отсчёта."), "Нужны одна подвижная и одна неподвижная отметки.")
		for k, v := range []string{"Ведро на воде", "Засечка на трубе"} {
			s.add("mark"+num(k), v, "", cell(4+3*k, 4), func() {
				if k == w["mark"] {
					w["reading"] = 1
					g.say("Ведро поднялось. По черте видно, сколько досок осталось до окна.")
					g.enter("P03")
				} else {
					g.note(i, "Обе метки ходят вместе. Сколько воды прибыло, так и не видать.")
				}
			})
		}
		s.next("skip", "Закрыть окно", "Кассир останется у двери.", "P03", cell(8, 6))
	case "P03":
		s.describe("Два мокрых мешка", "Плот перекошен вправо, зато виден второй лист. На носилках груз ляжет ровно, полозья придётся снять. Слева у кнехта "+story.Name(g.Heroes[w["swap"]])+". Справа под досками "+story.Name(g.Heroes[1-w["swap"]])+".", "Погрузка · две руки, два хода.")
		s.both("swap", "Поменяться местами", "Поменяются и задачи.", cell(5, 5), func() { w["swap"] = 1 - w["swap"]; w["shoulder"] = 0 })
		if w["sled"] == 1 {
			for k, v := range edges {
				s.add("sled"+num(k), either(w["runner"] == k+1, "✓ ", "")+"Подпереть "+v, "Удержит один рывок.", cell(3+4*k, 5), func() { w["runner"] = k + 1 })
			}
		}
		if w["vest"] == i+1 {
			s.add("vest", either(w["shoulder"] == 0, "Подставлю жилет", "Сберечь жилет"), "Только под крюк своего борта. Промокший уже не защитит.", panel, func() { w["shoulder"] = either(w["shoulder"] == 0, 1+(i^w["swap"]), 0) })
		}
		s.both("raft", "Отпустить плот", "Левый в гнезде, правый на краю.", cell(8, 4), func() { g.Cargo = [2]int{0, 1}; g.enter("P04") })
		s.both("carry", "Вынести носилки", "Оба в гнезде. Сани идут отдельно.", cell(3, 3), func() { w["runner"] = 0; g.Cargo = [2]int{}; g.enter("P05") })
	case "P04", "P05":
		s.describe(either(s.Node == "P04", "Уходящий берег", "Сухая тропа"), cargoState(g.Cargo)+" На верху два крюка. У воды кто-то прибил двумя гвоздями распоряжение.", "Крюки объявят, куда ударят. Меняйте планы до общего подтверждения.")
		if s.Node == "P04" && w["paper"+num(i)] == 0 {
			s.inspect("inspect", "Заглянуть за скобу", "В самом низу виден ещё один уголок.", cell(7, 3), func() {
				w["paper"+num(i)] = 1
				g.note(i, "На нижнем листе расписка за оконное стекло. «Приняла Стана». Обвожу пальцем подпись. Короткая игла смотрит вверх, длинная заходит под строку.")
			})
		}
		s.next("hooks", "На перехват", "", "P06", cell(5, 5))
	case "P06":
		s.hooks()
	case "P07":
		s.land()
	case "P08":
		s.next("rest", "На пристань", "", "R01", cell(4, 3))
	}
}
func (s *screen) hooks() {
	g := s.g
	w := g.W
	i := s.Seat
	k := w["swap"]
	c := cargoTurn{Echo: w["cargoEcho"], Wedge: w["cargoWedge"], FalseTarget: w["falseTarget"], Bags: g.Cargo, Sled: w["runner"], Vest: w["shoulder"], Brake: w["stopper"], Loop: w["loop"], Rang: w["rang"] == 1, Nails: w["nails"]}
	s.World["left"] = c.Bags[0]
	s.World["right"] = c.Bags[1]
	if g.Round == 2 && g.Story.Helped("L") && w["relief"] == 0 {
		s.both("relief", "Ремень Лады · сменить руки", "До второго рывка поменяться местами. Упоры надо выставить заново.", panel, func() {
			w["relief"] = 1
			w["swap"] = 1 - k
			w["stopper"] = 0
			w["loop"] = 0
			if w["shoulder"] > 0 {
				w["shoulder"] = 3 - w["shoulder"]
			}
			g.Pos[0], g.Pos[1] = g.Pos[1], g.Pos[0]
			g.resetPlan()
		})
	}
	if g.Round == 2 && g.Story.Helped("D") && w["rang"] != 0 {
		s.both("hush", "Снять звон Дарьи", "Железный снова посмотрит на положение мешков.", panel, func() { w["rang"] = 0; g.resetPlan() })
	}
	s.describe("Два крюка · "+num(g.Round)+"/2", cargoState(g.Cargo)+" Сначала руки, затем костяной слева, железный бьёт в "+edges[c.iron()]+". Гвозди "+num(c.Nails)+"/2. С края удар смоет груз.", "")
	if k == i {
		for j, b := range edges {
			s.pick("brace"+num(j), "Крепить "+b, "Отменить первый удар по этому борту.")
		}
		if w["bellused"] == 0 {
			s.pick("ring", "Ударить в скобу", "Костяной промахнётся. Следующий железный пойдёт влево.")
		}
	} else {
		for j, b := range edges {
			s.pick("save"+num(j), "Вернуть "+b, "Только с края в гнездо. Мишень крюка не изменится.")
		}
		s.pick("nail", "Вынуть гвоздь", "После двух достанется записка.")
	}
	toggle := func(id, txt, hint string, side int) {
		s.add(id, either(w[id] == 0, txt, "Убрать · "+txt), hint, panel, func() { w[id] = either(w[id] == 0, side, 0); g.Ready = [2]bool{} })
	}
	if w["brake"] == i+1 && w["braked"] == 0 {
		toggle("stopper", "Тормоз · "+edges[i^k], "Личный борт, один удар за переправу.", 1+(i^k))
	}
	if g.Mode == "night" {
		s.cargoGift()
		if s.Hero == "I" && g.keptKnock() {
			s.Hint = "За подъём мешка отдам стук кольца. Руте останется показать саму кружку."
		}
	}
	if s.Hero == "Y" && w["looped"] == 0 && g.Mode == "demo" {
		toggle("loop", "Петля · "+edges[i^k], "Удержит мешок на краю вместо поручня.", 1+(i^k))
	}
	if g.Hands[0] != "" && g.Hands[1] != "" {
		d := c.run(g.Hands[k], g.Hands[1-k])
		s.Text += "\nПосле хода. " + cargoState(d.Bags)
		if d.Vest != c.Vest {
			s.Text += " Жилет промокнет."
		}
		if d.Sled != c.Sled {
			s.Text += " Полоз выскочит."
		}
	}
	s.resolve(func() {
		d := c.run(g.Hands[k], g.Hands[1-k])
		g.Cargo = d.Bags
		for seat, h := range g.Hands {
			if isGift(h) {
				w["gift"+num(seat)] = 1
				if g.Heroes[seat] == "Y" {
					w["looped"] = 1
				}
			}
		}
		w["cargoEcho"] = d.Echo
		w["cargoWedge"] = d.Wedge
		w["falseTarget"] = d.FalseTarget
		w["runner"] = d.Sled
		w["shoulder"] = d.Vest
		w["stopper"] = 0
		w["loop"] = either(g.Mode == "night", d.Loop, 0)
		if d.Vest != c.Vest {
			w["wet"] = 1
		}
		if d.Loop != c.Loop {
			w["looped"] = 1
		}
		if d.Brake != c.Brake {
			w["braked"] = 1
		}
		w["rang"] = either(d.Rang, 1, 0)
		if d.Rang {
			w["bellused"] = 1
		}
		w["nails"] = d.Nails
		msg := cargoState(d.Bags)
		if d.Nails == 1 && g.Story.Helped("S") {
			msg += " Савва принял обрывок. «Как перевесите свет, первый…»"
		}
		if d.Nails == 2 {
			msg += " Записка промокла. «Снять свет до первого выхода». Внизу вместо подписи пятно."
			g.award("note")
		}
		g.say(msg)
		if g.Round == 2 {
			g.enter("P07")
		} else {
			g.Round++
		}
	})
}
func (s *screen) land() {
	g := s.g
	w := g.W
	n := count(g.Cargo)
	if g.Mode == "demo" {
		if w["finish"] == 1 {
			s.End = true
			s.describe("Другой берег", "У причала сушатся два рукава. Над водой раздаётся первый звон. Дальше будет Рогач. На этом короткая переправа закончена.", "Доставлено мешков · "+num(n)+" из 2. "+either(w["nails"] == 2, "Записку прочли.", "Записка осталась под настилом."))
			return
		}
		s.describe("В заводи", cargoState(g.Cargo)+" В воде, у самой кромки, видно движение. Можно задержаться.", "Завершите переправу, когда оба готовы.")
		s.tim()
		s.both("finish", "Пойти на звон", "Закончить пробу.", panel, func() { w["finish"] = 1 })
		return
	}
	if g.Step == 0 {
		s.describe("Последний швартов", cargoState(g.Cargo)+" У ворот слева "+story.Name(g.Heroes[w["swap"]])+". Тем же порядком вы выйдете к Рогачу.", "Высадка на своём борту бесплатна.")
		s.both("shore", "Высадиться здесь", "Сохранить весь оставшийся груз.", cell(5, 4), func() { g.Step++ })
		heel := g.Heroes[w["swap"]] == "Y" && (!g.yi() || g.Story.Choice(2) == "L")
		canHold := heel || w["brake"] == w["swap"]+1 && w["braked"] == 0
		useWax := !canHold && w["wax"] > 0
		s.both("reverse", "Поменять берега", either(canHold, "Удержать швартов.", either(useWax, "Израсходовать воск.", either(n > 0, "Один мешок уйдёт в воду.", "Отдать концы."))), cell(8, 4), func() {
			if useWax {
				w["wax"] = -1
			} else if canHold && !heel {
				w["braked"] = 1
			} else if !canHold && n > 0 {
				g.Cargo[either(g.Cargo[1] == 2, 0, 1)] = 2
			}
			w["swap"] = 1 - w["swap"]
			g.Step++
		})
		if g.yi() && !canHold && w["gift"+num(g.side("I"))] == 0 {
			s.both("echoSwap", "Поменяться под стук стопора", "Сохранить груз. Подтверждение Ивы потратит её отголосок.", cell(7, 3), func() {
				w["gift"+num(g.side("I"))] = 1
				w["swap"] = 1 - w["swap"]
				g.Step++
			})
		}
		return
	}
	s.describe("Кому отдать муку?", cargoState(g.Cargo)+" Ульяна везёт воду к притвору. Если освободить её от этого рейса, она заберёт детей.", "Доставлено · "+num(n))
	finish := func(boat int) {
		w["delivered"] = n
		w["kitchen"] = n - boat
		if n == 2 {
			g.award("cargo")
		}
		if !g.yi() {
			g.Facts["boat"] = either(boat > 0, "kids", "porch")
		}
		g.enter("P08")
	}
	if g.yi() {
		s.Text = cargoState(g.Cargo) + " Сигнал уже дан. Ульяна " + either(g.Facts["boat"] == "kids", "идёт за детьми.", "останется у притвора.")
	} else if n > 0 {
		s.both("boat", "Один мешок Ульяне", "Остальной груз на кухню.", cell(7, 4), func() { finish(1) })
	}
	s.both("kitchen", either(n > 0, "Всё на кухню", "С пустыми руками"), "Довести лодку до пристани.", cell(4, 5), func() { finish(0) })
}
