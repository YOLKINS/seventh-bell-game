package story

import (
	"strconv"
	"strings"
)

var first = map[string][2]string{
	"Y": {"Снять второй сапог. Бор сам найдёт рогатину.", "Выбежать к брусу. На плече останется белая полоса."},
	"I": {"Сказать «Это я». С улицы донесётся «Ивка?!»", "Ответить железом. «Спасибо, кто там!»"},
	"L": {"Оставить нож девочке. Пусть сама попробует.", "Перехватить рукоять. Срез будет прямой."},
	"S": {"Надеть шапку как есть. Вставка останется внутри.", "Отогнуть шов. Под пальцем зашуршит бумага."},
	"D": {"Засмеяться первой. У матери на губах останется мокрый круг.", "Подождать, пока выдохнет мать. Как в детстве."},
	"M": {"Прикрыть фонарь. Силуэты уйдут с окна.", "Дать больше света. Ладонь исчезнет."},
	"Z": {"Сесть первой. Пусть соседка подождёт.", "Пропустить соседку. У колена заноет."},
	"G": {"Попросить поставить кружку. Бор подвинет чертёж.", "Удержать левой. На чертеже останется пятно."},
}

func preference(facts map[string]string, i, n int) byte {
	if p := facts["preference"+strconv.Itoa(i)]; len(p) > n {
		return p[n]
	}
	return '0'
}

func feelings(title, scene string) Page {
	return choices(title, scene,
		option("calm", "Стало тихо внутри", "Сейчас можно подумать."),
		option("anger", "Я в ярости", "Не хочу, чтобы за нас опять решили."),
		option("fear", "Мне страшно", "Хочу успеть, пока целы."),
		option("silent", "К этому нет слов", "Оставить без ответа."))
}

func (s State) decision(n int, facts map[string]string) (string, [2]string) {
	if d := s.script().decision; d != nil {
		return d(s, n, facts)
	}
	if s.pair() == "YI" {
		return s.yiDecision(n, facts)
	}
	p := s.story()
	body := p.Context[(n-1)/2]
	if n == 3 || n == 4 {
		body = s.stage(body, market[s.pair()])
	}
	return body, p.Decisions[n-1]
}

func (s State) waitDecision(n int, facts map[string]string) Page {
	who := Name(s.Heroes[s.owner(n)])
	if cues, ok := witness[s.pair()]; ok {
		if s.pair() == "YI" && n == 9 && retired(facts) {
			return waitAtWork(who, "Заказ подписан Бором. Яру решать, кому отдать чертёж, если на доску пойдёт чистый лист.")
		}
		if s.pair() == "YI" && n == 10 && ending(facts) < 0 {
			return waitAtWork("Человек с фонарём", cues[n-1])
		}
		return waitAtWork(who, cues[n-1])
	}
	_, lines := s.decision(n, facts)
	return Page{Title: who + " решает", Text: "Оба пути пока открыты. Можно обсудить цену.\n" + lines[0] + "\n" + lines[1], Waiting: true}
}

func (s State) show(k string, i int, facts map[string]string) Page {
	if sc := s.script(); sc.handles != nil && sc.handles(k) {
		return sc.page(s, k, i, facts)
	}
	h := s.Heroes[i]
	p := s.story()
	v := p.Private[h]
	r := book.Heroes[h]
	if k[0] == 'g' {
		return s.visit(k, i)
	}
	if valleyEpisode(k) {
		return s.episode(number(k))
	}
	if k[0] == 'd' && number(k) > 0 {
		n := number(k)
		t, lines := s.decision(n, facts)
		if n%2 == 0 && !s.featured() {
			_, prev := s.decision(n-1, facts)
			_, after := split(prev[index(s.Choice(n-1))])
			if after != "" {
				t = after + "\n" + t
			}
		}
		screen := fork(Name(h)+" · последнее слово", t, lines)
		if n >= 9 && v.Plea != "" {
			o := &screen.Options[index(v.Wish)]
			o.Hint = "«" + v.Plea + "» " + o.Hint
		}
		return screen
	}
	switch k {
	case "start":
		lead := map[byte]string{'1': "Сперва замечаю, что не сходится. ", '2': "Сразу ищу знакомые лица. ", '3': "Руки сами ищут работу. "}[preference(facts, i, 0)]
		return fork(Name(h)+" · у порога", lead+r.Opening+"\n"+r.Moment+"\n«"+r.Plea+"»", first[h])
	case "why":
		action := map[byte]string{'1': "Узнаю себя", '2': "Испытать дар", '3': "Мне есть с чем спорить"}[preference(facts, i, 1)]
		if action == "" {
			action = "Войти"
		}
		return look(p.Title, p.Intro+"\n"+v.Why, action)
	case "trial":
		q := trials[h]
		prompt := map[byte]string{'1': "А как бы я без всякого дара? ", '2': "Вот бы ещё разок, пока никто не смотрит. ", '3': "«Только не вздумай», — и уже рука тянется. "}[preference(facts, i, 1)]
		screen := fork(q.title, prompt+q.temptation, [2]string{q.work, q.trespass})
		screen.Options = append(screen.Options, option("pass", "Не вмешиваться", "Оставить как есть."))
		return screen
	case "table":
		return look(p.Title, p.Table, "Сесть поближе")
	case "focus":
		return look(p.Title, p.Focus, "Запомнить подробность")
	case "early":
		q := trials[h]
		response := q.consequence[index(s.Answers["trial"][i])]
		return s.temper(i, p.Tech, response+"\n"+p.Move+"\n"+p.Question+"\n"+pick(s.Answers["start"][i], "У двери вышло по-моему. А теперь?", "У двери хотелось иначе. А теперь?"))
	case "turn":
		a, _ := divide(s.turn())
		return look(p.Title, a, "Присмотреться")
	case "turn2":
		_, b := divide(s.turn())
		return look(p.Title, b, "Отойти от воды")
	case "spring":
		q := trials[h]
		n := 1
		if choice := preference(facts, i, 2); choice >= '1' && choice <= '3' {
			n = int(choice - '1')
		}
		return choices(Name(h)+" · "+[3]string{"та весна", "след на вещи", "голос с берега"}[n], q.path[n],
			option("L", q.probe[0], ""), option("R", q.probe[1], ""), option("pass", "Не возвращаться к этому", ""))
	case "middle":
		entry := ""
		if a := s.Answers["spring"][i]; a != "pass" {
			entry = trials[h].finding[index(a)]
		}
		return s.temper(i, Name(h)+" · за углом", strings.TrimSpace(entry+"\n"+v.Secret))
	case "murmur":
		if s.featured() {
			return s.consider(i)
		}
		q := trials[h]
		return choices(Name(h)+" · вполголоса", s.contrast(i)+"\n«"+q.reconsider+"»", option("yes", "Точно", ""), option("correct", "Нет, подожди…", q.answer), option("silent", "Идти молча", ""))
	case "privateMill":
		if h == "L" {
			return fork("У низкого шкафа", "Ключ от личного шкафа самый короткий. Девочка давно выросла выше замка, но по привычке встаёт на цыпочки. «Дай ей ключ. Да насовсем».", [2]string{"Отдать. Завтра она возьмёт первый самостоятельный заказ на ремни.", "Оставить. Назвать день, когда сможешь прийти."})
		}
		return fork("У пустой шапки", "Отец уже садился в корзину и отвечал про зерно. Ты ещё не спросил про него самого. «Положи расписку обратно в шапку. Я с ним ещё не поговорил».", [2]string{"Сберечь расписку. Судно останется за долгом.", "Подать жалобу. Требование о снятии долга прочтут вслух."})
	case "late":
		body := v.Ask
		if s.pair() == "YI" && h == "I" {
			body = "От заказа до первого рейса всего несколько часов. Если я соглашусь остаться, телега уйдёт без меня."
		}
		return s.temper(i, Name(h)+" · до рассвета", s.reflection(i)+"\n"+body)
	case "street":
		return look(p.Title, road[6].echo[index(s.Answers["c7"][0])]+"\n"+p.Street[index(s.Choice(p.Streetno))], "Выйти на улицу")
	case "visits1", "visits2":
		return look("Кого застали у воды", s.visitors(number(k[5:])-1), "Дальше по улице")
	case "joint":
		q := fork(p.Joint.Name, p.Joint.Scene, p.Joint.Acts)
		q.Options = append(q.Options, option("pass", "Дать им закончить вдвоём", ""))
		return q
	case "mill":
		return look(p.Title, s.mill(i), "Увидеть, как решилось дело")
	case "branch":
		return look(p.Title, s.branch(), "Услышать медь")
	case "dawn":
		if s.pair() == "YI" {
			return look("На обратной стороне заказа", s.dawn(facts), "Подойти к расписанию")
		}
		return look(p.Title, s.dawn(facts), "Вернуться к столу")
	case "name":
		return fork("В полдень уйдёт телега", v.Ask, [2]string{"Снять своё имя. Строить будет Бор. Ива решит, что делать с разметкой.", "Оставить имя. Если Ива поручится, после обеда ты начнёшь строить."})
	case "heel":
		return fork("Два прокола", "«На пятке дырочки две. Я однажды пришила сапог прямо к лавке, а потом так и ходила». Нюра глядит в сторону.", [2]string{"Сверить с пяткой. Приподнять край ткани.", "Оставить закрытым. Девочка уже ответила."})
	case "clue":
		return fork("Последний след", "Две дырочки. Точно на пятке. Сапог под гатью принадлежал Нюре. Она назвала примету до того, как увидела подошву.", [2]string{"Показать Иве. Рассказать, в каком порядке всё случилось.", "Поблагодарить Нюру. Ответ пока твой."})
	}
	return Page{Done: true}
}

func (s State) reflection(i int) string {
	if s.featured() {
		return s.recognise(i)
	}
	if s.Answers["murmur"][i] == "correct" {
		return trials[s.Heroes[i]].answer
	}
	if s.Answers["murmur"][i] == "silent" {
		return "Отсюда уже видно крышу корчмы."
	}
	a := s.Answers["early"][i]
	b := s.Answers["middle"][i]
	if b == "silent" || b == "" {
		return "Попробую ещё раз без слов."
	}
	if a != b {
		return map[string]string{"calm": "У воды вдруг стало тихо. В первый раз за всю дорогу.", "fear": "Только у воды дошло, как мне страшно.", "anger": "Как же поздно меня разобрала злость."}[b]
	}
	return map[string]string{"calm": "Спокойно мне. Вот и сейчас. А ладони обе в ссадинах.", "fear": "Всё ещё страшно. И всё-таки я здесь.", "anger": "Казалось, у воды пройдёт. До сих пор зубы сводит."}[b]
}
