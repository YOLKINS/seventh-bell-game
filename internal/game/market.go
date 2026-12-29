package game

import "seventhbell/internal/story"

type item struct {
	key, name, hint string
	price           int
}

var goods = []item{
	{"wax", "Воск", "Заглушить скрип подъёмника.", 2},
	{"mirror", "Складное зеркало", "Заглянуть за балку у развилки.", 3},
	{"vest", "Пробковый жилет", "Один раз смягчит цепь на 3 или прикроет мешок.", 3},
	{"fire", "Сухой трут", "Зажечь погасший фонарь на месте.", 2},
	{"ribbon", "Полотняная лента", "Сохранить метку даже при ряби.", 2},
	{"hook", "Багор с развилкой", "Подвинуть груз без потери руки.", 4},
	{"weight", "Латунный отвес", "Проверить путь крюка и глубину.", 3},
	{"rattle", "Складная трещотка", "Отвлечь сторожа либо перевести тягу клети.", 2},
}

func (s *screen) inventory() {
	g := s.g
	i := s.Seat
	w := g.W
	for _, x := range goods {
		if w[x.key] == i+1 {
			name := x.name
			if x.key == "vest" && (w["wet"] == 1 || ((g.Node == "R03" || g.Node == "B03") && g.Fight.VestWet == 1)) {
				name += " · намок"
			}
			s.Inventory = append(s.Inventory, name)
		}
	}
	if w["line"] == i+1 {
		s.Inventory = append(s.Inventory, "Бросковый конец")
	}
	if w["brake"] == i+1 {
		s.Inventory = append(s.Inventory, "Наручный тормоз")
	}
	if w["case"] == 1 {
		s.Inventory = append(s.Inventory, "Общий футляр")
	}
	if g.yi() && s.Hero == "I" && g.keptKnock() {
		s.Inventory = append(s.Inventory, "Отголосок · железное кольцо")
	}
	if w["sled"] == 1 {
		s.Inventory = append(s.Inventory, "Полозья Вари")
	}
	if w["order"+num(i)] == 1 {
		s.Inventory = append(s.Inventory, g.Story.Order(i))
	}
	if w["delivered"] > 0 {
		s.Inventory = append(s.Inventory, "На кухне · "+num(w["kitchen"]))
	}
}
func (s *screen) market() {
	g := s.g
	w := g.W
	switch s.Node {
	case "T01":
		s.describe("Рост ребёнка", "Нюра не достаёт до отметки на столбе даже в прыжке. «С моего места часовому в окне всегда по пояс воды. С вашего?»", "Оставьте для девочки один ориентир.")
		if w["skiff"] == 2 {
			s.Text += " Из-за корзин донеслось Ульянино «Узнаю свой узел. Вернёте, да?»"
		}
		for k, v := range []string{"Черту на стене", "Шнур с грузиком"} {
			s.add("mark"+num(k), v, "У пристани понадобится второй.", cell(3+4*k, 3), func() { w["mark"] = k; g.enter("T02") })
		}
	case "T02":
		s.saltSpoon()
	case "T03":
		s.describe("Тихий торг", "Общий кошелёк. Предложите покупку себе, второй подтверждает. У каждого товара один экземпляр.", "Покупки можно пропустить.")
		if w["discount"] != 0 {
			s.Text += " На первую вещь от трёх уступят лепесток."
		}
		if g.Mode != "demo" {
			if w["sled"] == 0 {
				s.add("vara", "В Соляной двор", "У ворот Варя с пустым футляром.", cell(8, 3), func() { w["saltVisited"] = 1; g.enter("T04") })
			}
			s.saltCounter()
		}
		for k, x := range goods {
			if g.Mode == "demo" && k >= 3 {
				break
			}
			p := cell(2+k%4*2, 4+k/4*2)
			switch w[x.key] {
			case -1:
				continue
			case 0:
				d := either(x.price >= 3, w["discount"], 0)
				price := x.price - d
				label := x.name + " · " + num(price)
				if price > g.Coins {
					s.unable("buy"+x.key, label, "Не хватает "+num(price-g.Coins)+". "+x.hint)
					continue
				}
				if g.Offer == "buy"+x.key {
					label += " · " + story.Name(g.Heroes[g.Author])
				}
				s.both("buy"+x.key, label, x.hint, p, func() {
					g.Coins -= price
					w["discount"] -= d
					w[x.key] = g.Author + 1
					g.say(story.Name(g.Heroes[g.Author]) + " берёт «" + x.name + "». В кошельке " + num(g.Coins) + ".")
				})
			default:
				price := either(x.key == "hook", 2, 1)
				s.both("sell"+x.key, "Вернуть · "+x.name+" · +"+num(price), "Товар заберёт другой покупатель.", p, func() {
					g.Coins += price
					w[x.key] = -1
					if x.key == "ribbon" {
						w["soldRibbon"] = 1
					}
				})
			}
		}
		if g.Mode == "demo" {
			s.depart("leave", "К причалу", "Проверить покупку на воде.", "P03", cell(10, 7))
		} else {
			for j, h := range g.Heroes {
				k := "order" + num(j)
				name := g.Story.Order(j)
				if w[k] == 0 && name != "" && g.Coins >= 3 {
					s.both(k, "Заказ · "+story.Name(h)+" · 3", name+" · Подойдёт к засову или для поздней пробы.", panel, func() {
						w[k] = 1
						g.Coins -= 3
						if g.pair() == "DG" {
							g.Facts[either(h == "D", "forgeClay", "forgeJack")] = "yes"
						}
					})
				}
			}
			s.next("leave", "Сверить счёт", "До подтверждения можно вернуться.", "T05", cell(10, 7))
		}
	case "T04":
		s.saltYard()
	case "T05":
		s.describe("Взвесить остаток", "На нити "+num(g.Coins)+" лепестков. "+either(w["sled"] == 1, "Пара полозьев у выхода.", "Полозья у Вари.")+" После расчёта лавка закроется. Чужой товар обратно не забрать.", "Уточните покупки со спутником.")
		s.saltStop()
		s.next("back", "Вернуться к прилавку", "", "T03", cell(3, 4))
		s.depart("close", "Закрыть общий счёт", "К лодочнице.", "T06", cell(8, 5))
	case "T06":
		s.next("cross", "К пристани", "", "P01", cell(8, 5))
	}
}
