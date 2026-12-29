package game

// Each ear locates the OTHER hand's target. The second blow is irreversible,
// and cannot be struck until both players agree after the last adjustment.
func (s *screen) wedge() {
	g, w := s.g, s.g.W
	i := s.Seat
	daria := s.Hero == "D"
	door := g.Story.Choice(6) == "L"
	low := g.Story.Choice(5) == "L"
	wantGrip := either(low, 1, 3)
	wantPress := either(door, 2, 4-wantGrip)
	grooves := [3]string{"у печи", "над порогом", "у окна"}
	order := "order" + num(i)
	key := either(daria, "damp", "pinAt")
	s.World["pinAt"] = w["pinAt"]
	s.World["damp"] = w["damp"]
	s.World["blow"] = w["blow"]
	s.World["dogs"] = w["hound"]
	s.World["clay"] = w["clay"]
	s.World["jack"] = w["jack"]
	if w["blow"] == 0 {
		s.describe("Две петли на пальце", "Стражник, не глядя на вас, шевелит большим пальцем. Из поддувала за конский волос тянут в ответ. «Понял я, что живой». На скамье знакомый лист. Теперь под ним вход.",
			"Первый удар покажет, где снять вес и где гасить звук. Если второй прозвенит, сюда прибегут ищейки.")
		s.both("soundIron", "Стукнуть по кромке", "Перед вторым ударом успеете переставить руки.", cell(5, 4), func() {
			w["blow"] = 1
			g.say("Вдоль шва пробежала рябь. Стражник намотал волос на палец ещё раз.")
		})
		return
	}
	if w["blow"] == 2 {
		s.describe("Записка в нижнем шве", either(w["hound"] == 1, "Под дверью когти царапают камень. Ещё немного, и от переклички останется одно показание.", "Молот поднялся без звона. Тот, кто внутри, протиснул в щёлку клочок подкладки."),
			"Можно пересчитать тех, кто ждёт, или сохранить лист для старосты.")
		s.both("slip", "Подсунуть записку", "Вместо домысла будет число, выведенное изнутри.", cell(3, 5), func() {
			w["secondBlow"] = 1
			g.Facts["forgeCount"] = "known"
			g.say("Стражник вытащил лист. Внизу прибавилась ещё одна черта. Последнюю рисовали уже другой рукой.")
		})
		s.both("keepPaper", "Оставить лист чистым", "Порядок выхода придётся выбирать на слух.", cell(7, 5), func() {
			w["secondBlow"] = 1
			g.Facts["forgeCount"] = "unknown"
			g.say("Бумага вернулась к старосте. Изнутри продолжают тянуть за волос.")
		})
		return
	}
	other := either(daria, wantGrip, wantPress)
	s.World["seam"] = other
	s.describe("Между ударами",
		either(daria, "Слышу, где давит балка. Клин нужен "+grooves[other-1]+". Куда мне поставить ладонь, отсюда не разобрать.", "Вижу в просвет, где головы. Дарье нужно прижать лист "+grooves[other-1]+". Откуда тянет балка, отсюда не видно."),
		"Обменяйтесь наблюдениями. Клин несёт вес, ладонь гасит дрожь.")
	if w[key] != 0 {
		s.Text += " Сейчас " + either(daria, "ладонь ", "клин ") + grooves[w[key]-1] + "."
	}
	if w[order] == 1 {
		s.add("fitTool", either(daria, "Насадить глиняную трубку", "Поставить домкрат"), either(daria, "Заглушит дрожь даже в стороне от входа.", "Примет вес, даже если клин соскочит.")+" Заказ останется в стене.", cell(8, 4), func() {
			w[order] = -1
			w[either(daria, "clay", "jack")] = 1
			g.say(either(daria, "Глина прилипла к металлу. За стеной стало глухо.", "Домкрат принял вес. Его придётся здесь оставить."))
		})
	}
	for n, l := range grooves {
		if w[key] == n+1 {
			continue
		}
		s.add(key+num(n), either(daria, "Положить ладонь ", "Переставить клин ")+l, "До удара можно переменить место.", rib(n, either(daria, 5, 3)), func() { w[key] = n + 1 })
	}
	if w["pinAt"] != 0 && w["damp"] != 0 {
		s.both("strikeIron", "Нанести второй удар", "Вернуть звук уже нельзя. Сверьте, где держите.", panel, func() {
			w["blow"] = 2
			if (w["pinAt"] != wantGrip && w["jack"] == 0) || (w["damp"] != wantPress && w["clay"] == 0) {
				w["hound"] = 1
				g.Facts["forgeNoise"] = "dogs"
				g.say(either(w["pinAt"] != wantGrip && w["jack"] == 0, "Клин вылетел, по листу хлестнула балка.", "Над входом дрогнул свободный край.") + " Второй звон. Снаружи потянули носом воздух.")
			} else {
				g.say("Удар пришёлся в ладонь. Нитка под пальцем стражника шевелится, а во дворе тихо.")
			}
		})
	}
}
