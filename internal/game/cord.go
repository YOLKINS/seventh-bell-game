package game

// The board is a scale reconstruction. Neither line is the loop spent
// on the ferry. Distances are measured along the route, not as the crow flies.
func cordPoint(path, n int) Point {
	if path == 2 {
		return cell(3+n, 5)
	}
	d := either(path == 1, 4, 6)
	return []Point{cell(3, 5), cell(4, 5), cell(4, d), cell(5, d), cell(6, d), cell(6, 5), cell(7, 5)}[n]
}

func (s *screen) cord() {
	g, w, i := s.g, s.g.W, s.Seat
	n := num(i)
	a, line, path, draw := w["cordHeld"], w["cordLine"], w["cordPath"], w["cordDraw"]
	for _, key := range []string{"Held", "Line", "Path", "Paid", "Draw", "Loose", "Shift", "White", "Tar", "Tried", "Caught"} {
		s.World["fieldCord"+key] = w["cord"+key]
	}
	s.World["fieldCord"] = 1
	if path != 0 {
		// The rendered line follows the authoritative walk, including the
		// unattached end sliding out of its notch. No hidden coil size.
		for j := 0; j <= draw; j++ {
			p := cordPoint(path, j+w["cordShift"])
			s.World["fieldKnotX"+num(j)] = p.X
			s.World["fieldKnotY"+num(j)] = p.Y
		}
	}
	s.World["fieldMeasure"] = w["measure"+n]
	s.World["fieldTag"] = w["tag"+n]
	s.describe("На доске Бора", "У окна мокрая рукавица, на доске две бухты. Бор ставит кружку в круглое пятно. «Вот тут была свая». Рута смотрит на его мизинец.", "Один держит у берега. Второй идёт за рукой Тима.")
	if a == 0 {
		s.add("hold", "Занять ближнюю петлю", "Прижать к первому пазу у берега.", cell(2, 5), func() {
			w["cordHeld"] = i + 1
			g.say("Рута положила ладонь рядом. «Я левой держала. Так, как сейчас».")
		})
		return
	}
	anchor := a == i+1
	if anchor {
		s.inspect("measure", "Смести стружку с мерки", "Разглядеть внутреннюю кромку.", cell(2, 4), func() {
			w["measure"+n] = 1
			g.note(i, "Шесть делений. Видны две лунки от дальнего кольца. По прямой между пазами всего четыре. На пятой зарубке красная шерсть.")
		})
	} else {
		s.inspect("glove", "Встать против света", "Посмотреть на доску со стороны окна.", cell(8, 4), func() {
			w["measure"+n] = 2
			g.note(i, "Смола на дальней стороне кружки. Бор ставит её на старый круг. За ней дорожка дважды поворачивает, к нитке у края рукавицы, потом к кольцу.")
		})
	}
	if w["cordWhite"] != 0 && w["cordTar"] != 0 {
		s.compareTags()
	}
	if w["cordCaught"] != 0 {
		s.describe("Под мизинцем", "Рута не сразу отняла руку. «Вот так она и ушла у меня из-под мизинца. А он дотянулся». За окном вода качает один пустой рукав.", "Что возьмёте с собой к окну?")
		if w["account"+n] == 0 {
			for j, thought := range []string{"Я тоже хочу отпустить", "Мне страшно отнять ладонь", "Не знаю, что было дальше"} {
				s.inspect("think"+num(j), thought, "Останется у меня.", panel, func() {
					w["account"+n] = j + 1
					g.note(i, []string{"Я разжимаю пальцы раньше Руты. Неужели мне так важно было её оправдать?", "Рука сама тянется к её запястью. Как будто, удержи я её, и вода встанет.", "Я знаю, где была рукавица. Не знаю, куда бы снесло Тима, останься петля на берегу."}[j])
				})
			}
		}
		if w["saidMeasure"+n] == 0 {
			s.add("tellMeasure", "Сказать при Боре, куда дошёл узел", "Бор отметит только расстояние. Мои мысли останутся при мне.", cell(8, 5), func() {
				w["saidMeasure"+n] = 1
				g.say("Бор провёл на доске две черты. «Четыре. До руки пять. А у целой шесть». За занавеской заскрипело перо.")
			})
		}
		s.both("drop", "Оставить петлю Руте", "Отойти от доски вместе.", cell(8, 6), func() { g.award("cord"); g.enter("C03") })
		return
	}
	if line == 0 {
		s.Goal = "У окна выбирают бухту."
		if anchor {
			s.add("freeHand", "Поменяться местами", "Отпустить паз.", cell(2, 5), func() { w["cordHeld"] = 0 })
		} else {
			for j, id := range []string{"white", "tar"} {
				s.add(id, []string{"Белая от рук", "Чёрная от смолы"}[j], "Снять бухту с крюка.", cell(7+2*j, 3), func() {
					w["cordLine"] = j + 1
					g.say(either(j == 0, "На стол сыплется меловая крошка. Сухие витки пружинят.", "Край пряжки под смолой. К ней прилипла тонкая детская нитка."))
				})
			}
		}
		return
	}
	s.add("rewind", "Смотать шнур", "Стереть пробу. Законченные замеры останутся на доске.", panel, func() {
		for _, key := range []string{"Line", "Paid", "Draw", "Path", "Tried", "Loose", "Shift"} {
			w["cord"+key] = 0
		}
		g.say("Кружка опять в кругу. Рута встряхивает кистью, но не уходит.")
	})
	if path == 0 {
		s.Goal = "Куда ляжет шнур с петли у берега?"
		if !anchor {
			for j, id := range []string{"behind", "straight", "front"} {
				s.add(id, []string{"За кружку", "Через круг", "Перед кружкой"}[j], "Уложить направляющее кольцо.", cell(8, 4+j), func() {
					w["cordPath"] = j + 1
					g.say([]string{"Край кружки звякнул о дальнее кольцо.", "Кружку приподняли. На доске остался круг.", "Мокрая дуга обошла кружку с ближнего края."}[j])
				})
			}
		}
		return
	}
	limit := either(line == 1, 6, 4)
	end := min(limit, either(path == 2, 4, 6))
	if w["cordTried"] != 0 {
		s.Goal = "Можно смотать шнур и попробовать иначе."
		if path == 1 && line == 2 {
			switch {
			case w["cordLoose"] == 0:
				s.Goal = "Ближний конец натянут. Что, если дать ему уйти?"
				if anchor {
					s.add("letGo", "Разжать пальцы", "Петля уйдёт из паза.", cell(2, 5), func() {
						w["cordLoose"] = 1
						g.say("Пальцы больше не держат. Дальнее кольцо замерло в воздухе.")
					})
				}
			case w["cordShift"] == 0:
				s.Goal = "У окна можно сделать ещё шаг."
				if !anchor {
					s.add("reachGlove", "Потянуться за рукавицей", "Ближняя петля соскользнёт.", cell(8, 5), func() {
						w["cordShift"] = 1
						if w["cordWhite"] == 1 {
							w["cordCaught"] = 1
						}
						g.say("Узел накрыл красную шерсть. Ближний паз пуст." + either(w["cordWhite"] == 0, " Рута кивнула на белую бухту.", ""))
					})
				}
			}
		}
		return
	}
	switch {
	case draw == end:
		s.Goal = "С берега дальше не подают. У окна можно натянуть шнур."
		if !anchor {
			s.add("testReach", "Натянуть до упора", "Посмотреть, где окажется пряжка.", cell(8, 5), func() {
				w["cordTried"] = 1
				switch {
				case path == 2:
					g.say("Кольцо легло в дальний паз. Рута опустила кружку. Она стоит на шнуре и качается. «А эту сваю куда бы я подевала?»")
				case path == 3:
					g.say("Кромка стёрла мел с ближней стороны. Смола на дальней цела. Рута переставила кружку в круг.")
				case line == 1:
					w["cordWhite"] = 1
					g.say("Пряжка в шестом пазу. На деление дальше шерстинки. На берегу всё ещё держат." + either(w["cordTar"] == 0, " Рута пододвинула чёрную бухту.", " Рута попросила ещё раз показать, куда ушла петля."))
				default:
					w["cordTar"] = 1
					g.say("Четвёртая зарубка. Конец у самой кружки, до шерсти на рукавице не хватает одного деления.")
				}
			})
		}
	case w["cordPaid"] == draw:
		s.Goal = "У берега можно выпустить виток."
		if anchor {
			s.add("feed", "Стравить один виток", "Оставить петлю прижатой.", cell(2, 5), func() {
				w["cordPaid"] = min(draw+2, end)
				g.say("На доску упал виток. Ближняя петля под пальцами.")
			})
		}
	default:
		s.Goal = "У окна можно выбрать слабину."
		if !anchor {
			next := w["cordPaid"]
			s.add("draw", "Выбрать слабину", "Перевести кольцо по доске.", cell(8, 5), func() {
				w["cordDraw"] = next
				g.note(i, either(next == end, "Дальняя петля больше не идёт.", "Кольцо идёт легко. Можно просить ещё."))
				g.note(1-i, "От ближней петли до пряжки делений — "+num(next)+".")
			})
		}
	}
}

func (s *screen) compareTags() {
	g, w, i := s.g, s.g.W, s.Seat
	k := "tag" + num(i)
	switch w[k] {
	case 0:
		s.inspect("tag", "Взять оттиск пряжки", "Приложить к воску.", cell(8, 3), func() {
			w[k] = 1
			g.note(i, "Правый зубец вилкой. Одна из двух ветвей короче.")
		})
	case 1:
		for j, label := range []string{"Совместить лицом", "Перевернуть оттиск"} {
			s.inspect("stamp"+num(j), label, "Сверить с плашкой второй бухты.", cell(9, 4+j), func() {
				if j == 0 {
					g.note(i, "Вилки смотрят врозь. На воске насечка уходит влево, на меди вправо.")
					return
				}
				w[k] = 2
				g.note(i, "После поворота вилки легли одна в другую. На обеих бухтах одинаковая плашка. Кто их поменял, по ней не видно.")
			})
		}
	}
}
