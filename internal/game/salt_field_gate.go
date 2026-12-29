package game

func (s *screen) saltWatchman() {
	g, i := s.g, s.Seat
	w := g.W
	k := num(i)
	s.Title = "Ключи на пальце"
	s.Text = "Под дверной скобой клочок бумаги. На мизинце у Фомы две борозды. Сверху видна только одна лыжа. Вторая, если есть, должна быть за стеной."
	s.Goal = "Фома спрашивает про каждое слово. «При ком?»"
	s.saltSlip("Door", 1, cell(4, 3))
	if w["saltKeys"] == 0 {
		s.add("saltWeigh", "Попросить сверить мешок", "Фома займёт обе руки.", cell(2, 3), func() {
			w["saltKeys"] = 1
			g.say("Ключи на чаше весов. Фома подыскивает к ним гирю, спиной к люку.")
		})
	} else {
		s.add("saltRest", "Поставить мешок на чашу", "Фома вернётся к калитке.", cell(2, 3), func() {
			w["saltKeys"] = 0
			if w["saltTrack"] == 1 {
				g.say("У стены пусто. «Варь, ты опять?» Фома проводит по мокрой колее пальцем.")
			} else {
				g.say("Фома опять у калитки. Ключи висят у самой скобы.")
			}
		})
	}
	if w["saltBrace"] == 0 && w["saltBar"] == 0 && w["saltBucket"] > 0 && w["saltBucket"] < 3 && w["saltBucket"] != i+1 {
		s.add("saltBrace", "Подставить плечо под брус", "Через створку пройдёт человек с ведром.", cell(5, 4), func() {
			w["saltBrace"] = i + 1
			g.say("Фома глядит сквозь щель. «Варежку-то ему дали?»")
		})
	}
	if w["saltWord"] == 0 && w["saltTrack"] != 1 && w["saltBolt"] != 1 && w["saltBar"] == 0 {
		s.inspect("saltNote", "Развернуть записку Бора", "Прочесть про себя.", panel, func() {
			w["saltNote"+k] = 1
			g.note(i, "«У тех и у других трещина на правом. Сложи один задом наперёд, и поедут. В работу я их пока не принял».")
		})
		s.add("bluff", "«Бор уже взял их в работу»", "Сказать вслух. Фома вправе пойти к Бору. Отвечаете за свои слова.", cell(3, 5), func() {
			w["saltWord"] = i + 1
			g.say("«Бор взял, говоришь?» Фома протягивает уголёк через двор. «А тебя он тоже прислал? Черканёшь, где трещина?»")
			if w["saltNote"+k] == 1 {
				g.note(i, "В кармане шуршит бумажка. «Да что мне стоило тогда его спросить».")
			}
		})
	}
}

// Paper stays private until put on the scale. One person can read both
// pieces, but Foma needs a second hand holding the other half to witness it.
func (s *screen) saltSlip(part string, reading int, p Point) {
	g, i := s.g, s.Seat
	w := g.W
	key := "salt" + part
	other := either(part == "Door", "saltCup", "saltDoor")
	me := "salt" + part + "Read" + num(i)
	if w["saltBook"] != 0 {
		s.Text += " На обеих половинках стоит одна свежая черта."
		return
	}
	if w[key] == 0 {
		s.inspect("saltRead"+part, either(part == "Door", "Поднять край бумаги", "Приподнять кружку"), "Заглянуть со своего края.", p, func() {
			w[me] = 1
			w["saltReading"+num(i)] = reading
			g.note(i, either(part == "Door", "На двери мокрый обрывок. «№ 7. Удержано за одну правую. Среда». Строка разрезана у подписи.", "Под кружкой сухая полоска. «№ 7. За одну правую. Удержано вторично. Пятница». У самого края хвост подписи."))
		})
		if w[me] != 0 && w[other] != i+1 {
			s.add("saltShow"+part, "Расправить перед Фомой", "Обрывок увидят оба. Когда сойдутся две руки, запись попадёт в книгу.", cell(either(part == "Door", 4, 8), 5), func() {
				w[key] = i + 1
				w["saltReading"+num(i)] = 0
				g.say(either(part == "Door", "На весах обрывок с двери. «№ 7. Удержано за одну правую. Среда».", "На весах обрывок из-под кружки. «№ 7. За одну правую. Удержано вторично. Пятница»."))
				if w[other] != 0 && w[other] != i+1 {
					w["saltBook"] = 1
					g.say("Хвост подписи пришёлся к росчерку. Две даты, а номер один. «Так ведь за седьмую с меня дважды вычли». Фома открывает книгу.")
				}
			})
		}
	} else if w[key] == i+1 {
		s.add("saltPut"+part, "Вернуть на место", "Своё можно забрать до сверки. Сказанное при свидетеле останется.", p, func() {
			w[key] = 0
			g.say("Фома придержал пустую чашу. «Не выроните. А то третий раз вычтут».")
		})
	}
}

func (s *screen) saltChallenge() {
	g, i := s.g, s.Seat
	w := g.W
	if w["saltProof"] == 1 && w["saltTrack"] != 1 && w["saltBolt"] != 1 && w["saltBar"] == 0 {
		s.both("saltSealBor", "Взять под слово Бора", "Фома прикрепит бирку. При сверке он пойдёт к кузнецу.", cell(4, 6), func() { g.saltTake("bluff", true) })
	}
	if w["saltWord"] == i+1 {
		s.add("saltRecant", "«Погоди. Бор ещё не взял»", "Снять чужую бирку. Можно договориться иначе.", cell(3, 5), func() {
			w["saltRecant"] = 1
			g.say("Фома убрал мел. «А про среду мне тоже глядеть, в какую сторону он кивает?»")
		})
		return
	}
	if w["saltTrack"] == 1 || w["saltBolt"] == 1 || w["saltBar"] != 0 {
		return
	}
	if w["saltProof"] == 0 {
		for j, a := range []string{"saltParallel", "saltReverse"} {
			s.add(a, []string{"Черкнуть у двух носов", "Черкнуть у носа и пятки"}[j], "Фома воспримет показ как поручительство Бора.", cell(7+2*j, 3), func() {
				if j == 1 {
					w["saltProof"] = 1
					g.say("Пазы сошлись под мелом. На бирке одно короткое слово. «Бор».")
				} else {
					w["saltRecant"] = 1
					g.say("Полозья разъехались. Фома спрятал ключ. «Не было с ним такого разговора». Пару можно взять на других условиях.")
				}
			})
		}
	}
	s.add("saltDeny", "«Я только показываю. При разговоре меня не было»", "За спутника отвечать не придётся.", panel, func() {
		w["saltRecant"] = 1
		g.say("Фома вытер с бирки чужое имя. «Тогда при ком?»")
	})
}
