package story

import (
	"slices"
	"strconv"
	"strings"
)

func ending(facts map[string]string) int {
	switch facts["ending"] {
	case "loss", "B07":
		return -1
	case "word", "B09":
		return 1
	case "song", "B10":
		return 2
	}
	return 0
}

func (s State) mill(i int) string {
	work := "Девочка сама поднимает затвор. Первый помол."
	switch {
	case s.Choice(1) != "L":
		work = "Вода ушла, зато девочка сама снимает оттиск."
	case s.Choice(2) != "R":
		work = "Каток под лодкой. Первый урок проходит у борта."
	case s.Choice(5) != "L":
		work = "Вал ушёл. Девочка вырезает паз на макете."
	case s.Choice(6) != "L":
		work = "Воду отвели в садки. Первый оборот девочка сделала вручную."
	case s.Choice(10) != "L":
		work = "Очередь продана. Девочка примет первую муку у пекарей."
	}
	proof := map[string]string{"LL": "Разбирательство будет. Точной цифры уже не назвать.", "LR": "У семьи слово отца и проба ручного хода.", "RL": "Четыре требования. Подъёмы считали как зерно, хозяйка помнит плату только за один.", "RR": "Отцу вернут доброе имя. Долг под его подписью останется."}
	personal := pick(s.Answers["privateMill"][i], "Лодка числится за долгом. Разговор с отцом ещё впереди.", "Писарь читает вслух «Прошу снять с отца». Сегодня решения не вынесут.")
	if s.Heroes[i] == "L" {
		personal = pick(s.Answers["privateMill"][i], "Замок щёлкнул. Девочка сама разложила ремни, по ширине.", "Девочка начертила на шкафу день, когда ты придёшь.")
	} else if s.Choice(7) == "L" {
		personal += " Свидетельница слышала приказ, но лица за стеной не видела."
	}
	return work + " " + pick(s.Choice(8), "Ночницы сами открыли привод.", "Ночницы ждут Ладу.") + "\n" + proof[s.Choice(1)+s.Choice(3)] + "\n" + personal
}

func (s State) branch() string {
	p := s.story()
	a, b := p.Branch[0], p.Branch[1]
	if s.Choice(a)+s.Choice(b) == p.Test {
		return p.Special
	}
	var lines []string
	for _, n := range []int{a, b} {
		x, y := split(p.Decisions[n-1][index(s.Choice(n))])
		if y == "" {
			y = x
		}
		lines = append(lines, strings.TrimSuffix(y, ".")+".")
	}
	return strings.Join(lines, " ")
}

func (s State) dawn(facts map[string]string) string {
	p := s.story()
	f := ending(facts)
	if f < 0 {
		return p.Lost
	}
	return strings.TrimSpace(p.Bells[f] + " " + p.Frames[s.dawnKey(facts)][f])
}

func (s State) dawnKey(facts map[string]string) string {
	f := ending(facts)
	key := s.Choice(9) + s.Choice(10)
	if s.pair() == "YI" {
		switch f {
		case 0:
			key = s.Choice(6) + pick(s.Choice(8), "R", "L")
		case 1:
			key = "R" + s.Choice(10)
			if facts["master"] == "Y" {
				key = "L" + s.Choice(10)
			}
		case 2:
			key = "L"
			if facts["keys"] == "guard" {
				key = "R"
			}
			if facts["leader"] == "kids" {
				key += "L"
			} else {
				key += "R"
			}
		}
	}
	return key
}

func (s State) epilogue(i int, facts map[string]string) string {
	text := s.lastWords(i, facts)
	if result := s.Keeps[i].Result; result != "" {
		text = result + "\n" + text
	}
	return text
}

func (s State) lastWords(i int, facts map[string]string) string {
	if end := s.script().end; end != nil {
		t := end(s, i, facts)
		if tail := facts["morning"+strconv.Itoa(i)]; tail != "" {
			t += "\n" + tail
		}
		return t
	}
	return s.baseEpilogue(i, facts)
}

func (s State) baseEpilogue(i int, facts map[string]string) string {
	h := s.Heroes[i]
	early := s.Answers["start"][i] == "L"
	if ending(facts) < 0 {
		return book.Heroes[h].Lost
	}
	if s.pair() == "YI" {
		if h == "Y" {
			if retired(facts) {
				if early {
					return "«Ловко мы с тобой. Только я бы мел оставил. Если можно»."
				}
				return "«Я-то про сапог тогда. А вышло про всю гать»."
			}
			if facts["master"] == "Y" {
				if early {
					return "«Надо будет Нюре первым делом показать, как подпереть. А то тоже привыкнет руками»."
				}
				return "«Знаешь, а ведь я бы тогда с крыльца не встал. Если бы меня одного спросили»."
			}
			if early {
				return "«Дважды за ночь без меня управился. В первый раз я рад был»."
			}
			return "«Хоть бы кто раз ещё крикнул. Ну хоть на минуту»."
		}
		if facts["shift"] == "I" {
			if early {
				return "«Надо два кружка на стекле протереть. Чтобы и сидя было видно, когда за мной пойдут»."
			}
			return "«В следующий раз сперва дослушаю, как меня зовут. А то вечно на первом же слоге бегу»."
		}
		if early {
			return "«Дунь. Дунюшка. Как ей это хорошо сказали. Я немножко позавидую, ладно?»"
		}
		return "«А тебе я сама скажу. Я здесь»."
	}
	v := s.story().Private[h]
	late := s.Choice(9 + s.order(i))
	n := 0
	if !early {
		n += 2
	}
	if late != v.Wish {
		n++
	}
	return "«" + v.Last[index(late)] + "»\n" + book.Heroes[h].Echo[n]
}

type fragment struct{ key, label, text string }

func (s State) fragments(i int, facts map[string]string) []fragment {
	h := s.Heroes[i]
	v := s.story().Private[h]
	r := book.Heroes[h]
	out := []fragment{{"first", "У порога", r.Plea + " " + first[h][index(s.Answers["start"][i])]}, {"why", "Зачем я здесь", v.Why}, {"secret", "У воды", v.Secret}, {"request", "Последняя просьба", v.Ask}}
	if k := s.Keeps[i]; k.Done {
		var impressions []fragment
		for _, n := range s.Tokens(i) {
			t := s.trace(i, n, facts)
			impressions = append(impressions, fragment{"trace" + strconv.Itoa(n), t.Object, t.Seen + "\n" + t.After})
		}
		impressions = append(impressions, fragment{"deed", "Моя дощечка", k.Label + "\n" + k.Result})
		out = append(impressions, out...)
	}
	for n := 1; n <= 10; n++ {
		if s.owner(n) != i || s.Choice(n) == "" {
			continue
		}
		t := s.DecisionText[n-1]
		if t == "" {
			_, lines := s.decision(n, facts)
			t = lines[index(s.Choice(n))]
		}
		brief, _ := split(t)
		out = append(out, fragment{"d" + strconv.Itoa(n), brief, t})
	}
	for j, m := range s.Recollections[i] {
		out = append(out, fragment{"memory" + strconv.Itoa(j), m.Label, m.Text})
	}
	return append(out, fragment{"last", "Последние слова", s.lastWords(i, facts)})
}

// A preview stays local. Publishing a fragment is a separate act. The other
// client sees just that text in its own journal, never an index into our log.
func (s State) sharePage(i int, facts map[string]string) Page {
	all := s.fragments(i, facts)
	k := s.Preview[i]
	if k == "letter" {
		return choices("Вам оставили", s.Letter[i], option("share.close", "Вернуться к себе", "Предыдущие отрывки сохраняются в дневнике."))
	}
	for _, f := range all {
		if f.key != k {
			continue
		}
		out := choices(f.label, f.text, option("share.close", "Оставить у себя", "Вернуться к последним словам."))
		if !slices.Contains(s.Reveal[i], k) {
			out.Options = append(out.Options, option("share.give."+k, "Показать только это", "Спутник прочтёт этот отрывок в своём дневнике."))
		}
		return out
	}
	p := choices(Name(s.Heroes[i])+" · когда стихли ложки", s.epilogue(i, facts)+"\nНиже — ваши воспоминания. Сначала их видите только вы. Можно закончить здесь.")
	if s.featured() && ending(facts) < 0 {
		p.Text = s.epilogue(i, facts) + "\nДальше — страницы для игрока. Они не вернут героям память. Показывать их необязательно."
	}
	if s.Letter[i] != "" {
		p.Options = append(p.Options, option("share.letter", "От спутника · прочесть", "Вам оставили воспоминание."))
	}
	for _, f := range all {
		hint := "Прочесть про себя."
		if slices.Contains(s.Reveal[i], f.key) {
			hint = "Уже показано спутнику."
		}
		p.Options = append(p.Options, option("share.read."+f.key, f.label, hint))
	}
	return p
}

func (s *State) reveal(i int, id string, facts map[string]string) error {
	if id == "share.letter" && s.Letter[i] != "" {
		s.Preview[i] = "letter"
		return nil
	}
	if id == "share.close" {
		s.Preview[i] = ""
		return nil
	}
	for _, f := range s.fragments(i, facts) {
		if id == "share.read."+f.key {
			s.Preview[i] = f.key
			return nil
		}
		if id == "share.give."+f.key && s.Preview[i] == f.key && !slices.Contains(s.Reveal[i], f.key) {
			s.Reveal[i] = append(s.Reveal[i], f.key)
			s.Letter[1-i] = "От " + map[string]string{"Y": "Яра", "I": "Ивы", "L": "Лады", "S": "Саввы", "D": "Дарьи", "M": "Мирона", "Z": "Златы", "G": "Гордея"}[s.Heroes[i]] + " · " + f.text
			s.both(s.Letter[1-i])
			s.Preview[i] = ""
			return nil
		}
	}
	return errUnavailable
}
