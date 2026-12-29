package game

// The hearth sees the line cut in the coin, the cool side sees the pair
// of bumps in the rubbing. The direction of the sound is observed only by
// the player moving the flame. Matching a pair never mints spendable money.
func (s *screen) saltSpoon() {
	g, i := s.g, s.Seat
	w := g.W
	hot, cold := w["saltLamp"], w["saltEdge"]
	s.World["fieldSalt"] = 1
	// The shutter hides the engraved side and the choice of object. From the
	// other station only movement of the thread and approaching edge are seen.
	s.World["fieldSaltFlame"] = either(hot == i+1 || w["saltHeat"] == 0, w["saltHeat"], 3)
	s.World["fieldSaltFlip"] = either(cold == i+1 || w["saltFlip"] == 0, w["saltFlip"], 3)
	s.World["fieldSaltMated"] = w["saltMated"]
	s.World["fieldSaltPart"] = 0
	s.describe("Оклик у Еремея", "Еремей греет ложку над углями. Вдруг из-за прилавка доносится "+g.marketCall()+". Точно так же было в корчме. «Из-за этой ложки, что ли?»", "Один край прилавка у огня. На другом стоит холодная кружка.")
	if w["skiff"] == 2 {
		s.Text += " Ульяна узнала свой узел. «Вернёте весло, да?»"
	}
	if w["saltMated"] != 0 {
		s.Text = "Две бороздки тянутся через стык без разрыва. Еремей подул на общую нить. «Вот я чудила. Сдачу вашу вместе с ложкой унёс». На жару с меди бежит знакомый " + g.marketCall() + "."
		s.Goal = "Еремей распускает узел на кошельке."
		s.both("spoon", "Забрать лепесток", "Личный оклик останется при вас. Еремей уступит один раз на товар от трёх монет.", cell(5, 3), func() {
			w["spoon"], w["discount"] = 1, 1
			g.say("Еремей продел в ручки обеих ложек по лепестку. Вытащил из-под фартука ценник и загнул уголок.")
			g.enter("T03")
		})
	} else {
		if hot == 0 {
			s.add("saltLamp", "Подойти к жаровне", "Взять щипцы у Еремея.", cell(3, 4), func() {
				w["saltLamp"] = i + 1
				if cold == i+1 {
					w["saltEdge"], w["saltFlip"] = 0, 0
				}
				g.note(i, "На ложке полоска сажи. Внутри кошелька два медных диска. Один гладкий, второй с косой веточкой у среза.")
			})
		}
		if cold == 0 {
			s.add("saltEdge", "У кружки · взять нашу медь", "Распустить нитку.", cell(8, 4), func() {
				w["saltEdge"] = i + 1
				if hot == i+1 {
					w["saltLamp"], w["saltHeat"] = 0, 0
				}
				g.note(i, "Нить врезалась в край. От двух царапин к ушку идёт тонкий стебель. Узор на одной стороне, оборот гладкий.")
			})
		}
		if hot == i+1 || cold == i+1 {
			s.saltBench(hot == i+1)
			s.add("saltTrade", "Уступить место", "Остынет медь, нитка распрямится. Можно поменяться.", panel, func() {
				w["saltHeat"], w["saltFlip"] = 0, 0
				if hot == i+1 {
					w["saltLamp"] = 0
				} else {
					w["saltEdge"] = 0
				}
				g.say("Еремей положил обе руки на край прилавка. «Если вы про ужин, это к сестре».")
			})
		}
	}
	s.depart("pass", "Оставить до часовни", "Еремей догонит вас. После торга цену уже не изменить.", "T03", cell(2, 7))
}

func (s *screen) saltBench(hot bool) {
	g, i := s.g, s.Seat
	w := g.W
	s.World["fieldSaltPart"] = either(hot, 1, 2)
	s.Goal = "Края сойдутся у окошка. Можно разнять их и попробовать иначе."
	if hot {
		s.Title = "Ладонь над огнём"
		s.Text = "Под щипцами ложка и лепесток из кошелька. На танцующем огне их тени сливаются."
		if w["saltHeat"] == 1 {
			s.Text = "В кошельке опять " + g.marketCall() + ". Ложка лежит на холодном сукне. На тёплой меди две косых черты расходятся от ушка."
		} else if w["saltHeat"] == 2 {
			s.Text = "С ложки капает воск. Еремей повернул её к уху. Между каплями хрустит песок под его сапогом."
		}
		s.add("saltHeat", "Греть медь в щипцах", "Сдвинуть ложку на сукно.", cell(3, 3), func() {
			w["saltHeat"] = 1
			g.note(i, "Сквозь звон кошелька узнали свой оклик. На холодном сукне ложка молчит.")
			g.note(1-i, "Нить натянулась. На пустой кружке дрожит край. Из-за ставни не видно, что сейчас на огне.")
		})
		s.add("saltBowl", "Греть ложку за черенок", "Закрыть кошелёк.", cell(3, 3), func() {
			w["saltHeat"] = 2
			g.note(i, "Горячая ложка пахнет воском. Больше ничего.")
			g.note(1-i, "Нить на ручке кружки провисла.")
		})
		if w["saltHeat"] != 0 && w["saltFlip"] != 0 {
			s.add("saltJoin", "Свести края в окошке", "Только проба. Еремей держит щипцы.", cell(5, 4), func() {
				switch {
				case w["saltHeat"] == 2:
					g.say("В ложке осталась вмятина от нити. По краю только копоть. Еремей стёр её подолом.")
				case w["saltFlip"] == 2:
					g.say("Половинки сошлись в полный круг. На середине обе косые чёрточки оборвались. Поперёк стыка гладкое место.")
				default:
					w["saltMated"] = 1
					g.say("Сквозь медь проступила целая рябиновая веточка. Обе полосы идут от одного ушка к другому.")
				}
			})
		}
	} else {
		s.Title = "Под холодной кружкой"
		s.Text = "На ложке отпечатался край нашей монеты. С тыльной стороны у неё ни одной царапины. По нити можно почувствовать, как дрожит металл за ставней."
		s.add("saltTurn", "Повернуть узором вверх", "Сдвинуть нить к окошку.", cell(7, 4), func() {
			w["saltFlip"] = 1
			g.note(i, "Косые чёрточки уходят под ставню врозь. Острый конец листка остаётся у меня.")
			g.note(1-i, "Над краем стойки блеснул полукруг меди.")
		})
		s.add("saltFlat", "Положить узором к столу", "Вывести край под ставней.", cell(7, 4), func() {
			w["saltFlip"] = 2
			g.note(i, "На большом пальце гладкая вмятина. В окошко ушёл край без рисунка.")
			g.note(1-i, "Над краем стойки блеснул полукруг меди.")
		})
	}
	if w["saltHeat"] != 0 && w["saltFlip"] != 0 {
		s.add("saltSplit", "Разнять края", "Снять всё с огня. Можно снова выбрать, что и как приложить.", cell(6, 5), func() {
			w["saltHeat"], w["saltFlip"] = 0, 0
			g.say("Щипцы вернулись в руку. Еремей подбросил угля.")
		})
	}
}
