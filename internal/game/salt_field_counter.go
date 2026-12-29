package game

// Until final weighing a sale can be unwound only with the actual coin.
// A drawing on the counter is no substitute for the original clasp at R09.
func (s *screen) saltCounter() {
	g, i := s.g, s.Seat
	w, k := g.W, num(i)
	if w["case"] == 0 {
		return
	}
	s.World["fieldSalt"] = 4
	s.World["fieldSaltCase"] = w["case"]
	s.World["fieldSaltOpen"] = w["caseRead"+k]
	s.World["fieldSaltStamp"] = w["saltStamp"+k]
	s.World["fieldSaltShow"] = w["saltShow"]
	switch w["case"] {
	case 1:
		s.inspect("snap", "Раскрыть футляр", "Посмотреть, что гремит внутри.", cell(6, 3), func() {
			w["caseRead"+k] = 1
			g.note(i, "В замке ржавая скобка. У одного зубца излом. На чистом бланке под локтем Еремея два прокола.")
		})
		if w["caseRead"+k] != 0 || w["saltShow"] != 0 {
			s.inspect("saltStamp", "Примерить к бланку", "Проверить расстояние, не отдавать жестянку.", cell(5, 3), func() {
				w["saltStamp"+k] = 1
				g.note(i, "Оба зубца встали в отверстия. Обломанный оставил на бумаге ржавый полумесяц. С таким крепежом я видел листы у дороги.")
			})
		}
		if w["saltStamp"+k] != 0 && w["saltShow"] == 0 {
			s.add("saltShow", "Показать проколы спутнику", "Раскрыть футляр на бланке. Решение о продаже останется за обоими.", cell(5, 3), func() {
				w["saltShow"] = 1
				g.say("Еремей постучал ногтем по полумесяцу. «Да это же застёжка для приказов. Только без неё и футляр не возьму».")
			})
		}
		s.both("sellcase", "Продать футляр · +1", "На дороге нечем будет сверить зубец. До расчёта можно выкупить обратно.", panel, func() {
			w["case"] = 2
			g.Coins++
			g.say("Еремей захлопнул футляр. «Как закончим считать, отнесу покупателю».")
		})
		if w["fire"] == 0 {
			s.both("barter", "Футляр за трут", "Насовсем, вместе со скобой. Трут отдадут тому, кто предложил.", panel, func() { w["case"] = 3; w["fire"] = g.Author + 1 })
		}
	case 2:
		if g.Coins > 0 {
			s.both("saltBuyBack", "Забрать футляр · 1", "Отдать лепесток. Снова можно выбрать обмен или оставить вещь у себя.", cell(6, 3), func() {
				g.Coins--
				w["case"] = 1
				g.say("Футляр щёлкнул. Зубец всё ещё в замке.")
			})
		} else {
			s.unable("saltBuyBack", "Забрать футляр · 1", "Нужна одна тихая монета. Можно вернуть одну из покупок.")
		}
	}
}

func (s *screen) saltStop() {
	g, i := s.g, s.Seat
	w, k := g.W, num(i)
	s.World["fieldSalt"] = 5
	s.World["fieldSaltBucket"] = w["saltBucket"]
	s.World["fieldSaltCart"] = w["saltCart"+k]
	if w["saltBucket"] == 3 {
		s.Text += " Пока несли ведро, тюки успели запечатать. Телега уже на стоянке."
		s.inspect("saltCart", "Заглянуть под телегу", "Пломбу оставим целой.", cell(9, 4), func() {
			w["saltCart"+k] = 1
			g.note(i, "Под телегой старый шнур с бирки. Края мокрые, в середине сухое пятно в форме листка. Медь убрали до дождя. На пломбе уже другая рука.")
		})
	} else {
		s.inspect("saltCart", "Присмотреться к открытым тюкам", "Скупщик ещё не поставил пломбу.", cell(9, 4), func() {
			w["saltCart"+k] = 1
			g.note(i, "В телеге войлочные рукавицы, в каждую зашит холодный лепесток. Еремей по одной убирает их на самое дно, подальше от жаровни.")
		})
		if w["saltCart"+k] != 0 && w["saltConfided"] == 0 {
			s.add("saltConfide", "«Еремей, чего ты боишься?»", "Задать вопрос при обоих.", cell(7, 4), func() {
				w["saltConfided"] = 1
				g.say("«А если завтра проснусь и они все замолчат? У меня же там целый год покойница песни поёт». Он сноровисто сшил последнюю варежку.")
			})
		}
	}
}
