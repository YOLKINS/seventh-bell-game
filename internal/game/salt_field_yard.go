package game

// A camera may turn under the awning without telling the other player. Only
// moving a real object, calling to someone, or a proposed deal is public.
// Foma can see the gate, not under the deck. Keep what he witnessed apart
// from the actual carrier and from what the carrier chose to admit.
const (
	saltGate = iota + 1
	saltCanopy
	saltPipe
	saltTrap
)

func (s *screen) saltYard() {
	g, i := s.g, s.Seat
	w := g.W
	zone := "saltZone" + num(i)
	s.World["fieldSalt"] = 2
	s.World["fieldSaltFocus"] = w[zone]
	for _, k := range []string{"Keys", "Brace", "Bucket", "Bar", "Track", "Book", "Hook", "Friday", "Bolt", "Word", "Tube", "Proof"} {
		s.World["fieldSalt"+k] = w["salt"+k]
	}
	s.World["fieldSaltDoor"] = either(w["saltDoor"] != 0, 1, 0)
	s.World["fieldSaltCup"] = either(w["saltCup"] != 0, 1, 0)
	s.World["fieldSaltReading"] = w["saltReading"+num(i)]
	s.World["fieldSaltTurn"] = w["saltOrientation"+num(i)]
	s.World["fieldSaltTrial"] = w["saltTrial"+num(i)]
	s.describe("Два правых", "«Один полоз могу дать. Правый». Фома перебирает ключи по весу. «Второй? Второй тоже правый. Я уже за него ответил». Варя у стены снимает сухую варежку.", "У стены ждут сани. На пристани ими можно подпереть один мешок.")
	if s.saltHolding() {
		s.saltBusy()
		return
	}
	if w["case"] == 0 {
		s.add("case", "Принять у Вари футляр", "Можно открыть у прилавка.", cell(8, 4), func() {
			w["case"] = 1
			g.say("«Вытряхни, если там соль». Варя отдала жестяной футляр для отвеса.")
		})
	}
	if w["saltBar"] != 0 {
		s.Text = "Фома опустил брус. «Вот как теперь мне это в книге записать?» Ворота заперты, у водостока всё ещё стоит лестница."
		if w["saltCleared"] == 0 {
			s.add("saltSpeak", "«Я за себя отвечу»", "Фома отметит только ваше имя.", cell(4, 3), func() {
				w["saltCleared"] = i + 1
				g.say("Фома зачеркнул Варю и протянул мел. «Тогда сам пиши, при ком».")
			})
		}
	}
	if w["saltBook"] == 1 {
		s.both("papers", "Взять под запись", "Обе даты увидят при обходе. Варе теперь придётся спрашивать про пятницу при всех.", cell(4, 3), func() {
			g.say("Фома расписался за два вычета. Возле слова «пятница» Варя загнула уголок.")
			g.saltTake("papers", true)
		})
	}
	if w["saltWord"] > 0 && w["saltRecant"] == 0 {
		s.saltChallenge()
	}
	if w["saltBucket"] == 3 {
		s.both("saltHelp", "Принять пару от Вари", "Управится до обхода. Скупщик с тюками уже на стоянке.", cell(3, 6), func() {
			g.say("Варя сама переставила родную ручку. «В воду только железом вверх не ставьте».")
			g.saltTake("help", true)
		})
	}
	if w["rattle"] > 0 && (w[zone] == saltTrap || g.Offer == "divert") && w["saltBar"] == 0 && w["saltTrack"] != 1 && w["saltBolt"] != 1 {
		s.both("divert", "Завести трещотку у ворот", "Пружина лопнет. В клети трещоткой не воспользоваться.", cell(4, 6), func() {
			w["rattle"], w["saltKeys"], w["saltTube"] = -1, 2, 0
			g.say("Вместо связки на весы легла трещотка. Фома наклонился над пружиной.")
		})
	}
	if w["saltTrack"] == 1 {
		s.both("steal", "Унести со двора", "Фома найдёт пустые крюки. За выдачу спросят с Вари.", cell(4, 7), func() {
			g.say("На соли две мокрые полосы. Фома зовёт из-за угла. «Варь, ты опять?»")
			g.saltTake(either(w["saltDistract"] == 2, "rattle", "stolen"), false)
		})
		s.add("saltReplace", "Поднять полозья обратно", "Колея на соли останется.", cell(7, 7), func() {
			w["saltTrack"], w["saltHook"] = 2, 0
			g.say("Крючья опять заняты. Капли на пороге ещё не высохли.")
		})
	}
	if w["saltBolt"] == 1 {
		s.add("saltAnswer", "Назваться у двери", "Фома услышит, кто стоит у трубы.", cell(5, 5), func() {
			w["saltBolt"] = 2
			g.say("Засов вернулся в паз. «А я думал, сестра». Фома придержал калитку, чтобы вы могли договорить.")
		})
		s.both("saltAccept", "Принять из люка", "Фома отдаст пару, так и не увидев лица. Варе больше не откроют на стук.", cell(7, 7), func() {
			g.say("«Сходи к нему сперва». Полозья проскользнули в люк. Чуть погодя к двери подошла Варя с пустым ведром.")
			g.saltTake("knock", false)
		})
	}
	switch w[zone] {
	case saltGate:
		s.saltWatchman()
	case saltCanopy:
		s.saltShed()
	case saltPipe:
		s.saltChimney()
	case saltTrap:
		s.saltWaterway()
	default:
		for j, spot := range []struct {
			id, label, hint string
			p               Point
		}{
			{"saltGate", "Калитка и весы", "Фома перекладывает связку на другую руку.", cell(3, 4)},
			{"saltShed", "Под навес", "Чашка, железные крюки и одна варежка.", cell(8, 3)},
			{"saltPipe", "За печную трубу", "Из стены торчит рычаг.", cell(7, 5)},
			{"saltHatch", "Под мостки", "За бочками спускается лестница.", cell(8, 7)},
		} {
			s.inspect(spot.id, spot.label, spot.hint, spot.p, func() { w[zone] = j + 1 })
		}
	}
	if w[zone] != 0 {
		s.inspect("saltWide", "Оглядеть весь двор", "К другому месту можно перейти без объявления.", panel, func() { w[zone] = 0 })
	}
	if w["saltKeys"] != 0 && w[zone] != saltGate {
		s.Hint = "У весов скрипит коромысло. Вместо гирь на чаше связка ключей."
	}
	if g.Coins > 0 {
		s.both("pledge", "Внести залог · 1", "Монету вернут только при открытой сдаче. До конца торга её не получить.", cell(2, 4), func() {
			g.Coins--
			w["pledge"] = 1
			g.say("Фома пробил круглую бирку и насадил на гвоздь. «Ко мне вернёте — лично сниму».")
			g.saltTake("pledge", true)
		})
	}
	s.add("back", "Уйти без полозьев", "Снятое вернётся на крюк. До расчёта можно зайти ещё раз.", cell(1, 7), func() {
		if w["saltTrack"] == 1 {
			w["saltTrack"] = 2
		}
		g.saltLeave()
	})
}

func (g *Game) saltTake(method string, seen bool) {
	if method == "knock" {
		g.W["saltLoop"] = 1
	}
	g.W["sled"] = 1
	g.Facts["receipt"] = method
	g.W["seen"] = either(seen, 1, 0)
	g.saltLeave()
}

func (g *Game) saltLeave() {
	w := g.W
	for _, key := range []string{"saltZone0", "saltZone1", "saltBrace", "saltKeys", "saltHook", "saltTube"} {
		delete(w, key)
	}
	if w["saltBucket"] != 3 {
		w["saltBucket"] = 0
	}
	if w["saltBolt"] == 1 {
		w["saltBolt"] = 2
	}
	if w["saltWord"] != 0 && g.Facts["receipt"] != "bluff" {
		w["saltRecant"] = 1
	}
	if w["saltBook"] == 0 {
		w["saltDoor"], w["saltCup"] = 0, 0
	}
	g.enter("T03")
}

// Holding something fixes the body on that side of the gate. Even the
// shortcut to a distant interaction must not teleport the hand that holds it.
func (s *screen) saltHolding() bool {
	w, seat := s.g.W, s.Seat+1
	return s.Node == "T04" && (w["saltBrace"] == seat || w["saltBucket"] == seat || w["saltTube"] == seat)
}

func (s *screen) saltBusy() {
	g := s.g
	w := g.W
	switch {
	case w["saltBucket"] == s.Seat+1:
		s.saltCarrying()
	case w["saltBrace"] == s.Seat+1:
		s.describe("Под брусом", "За спиной дверь. Через щель в досках видно, как дрожит вода в ведре.", "Можно дождаться, пока пронесут ведро, или опустить брус.")
		s.add("saltRelease", "Дать створке закрыться", "Ведро можно поставить или подпереть калитку.", panel, func() {
			w["saltBrace"] = 0
			g.say("Край двери лёг в паз. С той стороны звякнула ручка ведра.")
		})
	case w["saltTube"] == s.Seat+1:
		s.describe("Натянутое железо", "Палец на длинной бороздке. До короткой мне второй рукой не дотянуться.", "Можно дождаться удара у ручки или отпустить.")
		s.add("saltLoose", "Отпустить железо", "Фома останется у двери.", panel, func() {
			w["saltTube"] = 0
			g.say("Тяга ушла обратно. Пустое ведро ударило о стену.")
		})
	}
}
