package game

// A date needs a piece recovered with BOTH nails, its fitting and a trace
// from the unmoved post. The handwriting sample has a separate provenance.
func (s *screen) orderInquiry() bool {
	g, w, i := s.g, s.g.W, s.Seat
	n := num(i)
	stage, face, peg := "rubbing"+n, "orderFace"+n, "orderPeg"+n
	sample := w["paper"+n] != 0 || w["sampleShared"] != 0
	if w["paper"+n] != 0 && w["sampleShared"] == 0 {
		s.add("copySign", "Оставить копию расписки", "Все увидят подпись с плота. Мои догадки останутся при мне.", cell(7, 3), func() {
			w["sampleShared"] = 1
			g.say("У края скамьи угольный рисунок. «Приняла Стана». Короткая игла вверх, длинная под строку. Подписано за стекло.")
		})
	}
	s.World["fieldPaper"] = either(w["nails"] == 2, 1, 0)
	s.World["fieldCase"] = either(w["case"] == 1, 1, 0)
	s.World["fieldSample"] = either(sample, 1, 0)
	if w[stage] == 0 {
		if w["case"] == 1 || w["nails"] == 2 || sample {
			s.inspect("case", "Разложить находки у скобы", "Заглянуть под навес.", cell(5, 3), func() { w[stage] = 1 })
		}
		return false
	}
	s.Private = true
	s.World["fieldProof"] = w[stage]
	s.World["fieldFace"] = w[face]
	s.World["fieldPeg"] = w[peg]
	s.World["fieldSoot"] = w["soot"+n]
	s.World["fieldDate"] = w["orderDate"+n]
	s.World["fieldMatch"] = w["orderProof"+n]
	s.describe("Сухая скамья", "На брусе два отверстия, одно с рваным краем. Никто не видит, что я примеряю.", "Можно вернуться к детям в любой момент.")
	s.inspect("fold", "Сложить находки", "Оттиск останется у меня.", cell(3, 3), func() { w[stage] = 0 })
	switch {
	case w["soot"+n] == 0:
		s.Text += " Воск пока чист. Под пустой скобой у белого борта крошится сажа."
	case w["case"] != 1:
		s.Text += " В копоти узкая выемка. Без зубца с футляра к ней нечего приложить. Нельзя сказать, когда здесь был лист."
	case w["nails"] != 2:
		s.Text += " На зубце футляра тот же скол. Лист остался у крюков. Когда он тут висел, по одному сколу не скажешь."
	case w["orderDate"+n] == 0:
		s.Text += " Узкое отверстие в листе тонет в копоти. Рядом вмятина от сломанного зубца. Что легло поверх чего?"
		s.inspect("flipSlip", "Перевернуть бумагу", "Поменять сторону оттиска.", cell(4, 3), func() {
			w[face] = 1 - w[face]
			g.note(i, either(w[face] == 1, "Выпуклая кромка на ощупь. Рваный край теперь справа.", "Рваный край слева, выпуклость уходит вниз."))
		})
		for j, label := range []string{"На левый гвоздь", "На правый гвоздь"} {
			s.inspect("peg"+num(j), label, "Надеть узкое отверстие.", cell(6+2*j, 3), func() {
				w[peg] = j + 1
				g.note(i, either(j == 0, "На левом шляпка с заусенцем. Бумага поднимается.", "Маленькое отверстие село плотно. Чему мешает второй край?"))
			})
		}
		if w[peg] != 0 {
			s.inspect("rub", "Протереть воском", "Снять след вокруг зубца.", cell(5, 2), func() {
				switch {
				case w[peg] != 2:
					g.note(i, "Шляпка шире отверстия. Воск остался на брусе. Не сходится даже первый прокол.")
				case w[face] != 1:
					g.note(i, "Первый гвоздь попал в дырку. Второй лёг на чистый край. След зубца вывернут наизнанку.")
				default:
					w["orderDate"+n] = 1
					g.note(i, "Оба отверстия совпали. В воске след сломанного зубца поверх края приказа. Когда мы дали знак, лист о переносе огня уже висел. Под росчерком нет имени.")
				}
			})
		}
	case w["orderProof"+n] != 0:
		s.Text += " На воске двойной росчерк. Под распиской за стекло ясно читается «Стана». До печей ещё можно успеть."
	case !sample:
		s.Text += " Росчерк расплылся. Нужен образец с нижней бумаги у плота. Время установлено, чья рука — нет."
	default:
		s.Text += " В слове «перевесить» длинный штрих под строкой. Над ним короткая игла. К расписке прилип уголь."
		for j, label := range []string{"Приложить нижней кромкой", "Наложить против света"} {
			s.inspect("ink"+num(j), label, "Проверить оба росчерка.", cell(5+2*j, 3), func() {
				if j == 0 {
					g.note(i, "Сходится только длинная черта. Если свести края, строки не совпадут.")
					return
				}
				w["orderProof"+n] = 1
				g.note(i, "Через оба листа вижу одну вилку. Похоже на руку Станы. Приказ перевесить огонь висел до нашего знака. О том, зачем она это сделала, в нём ни слова.")
			})
		}
	}
	return true
}
