package story

import "strings"

// At the next place each player handles the consequence of the other
// player's last instruction. Both hands work independently. Only the marks
// they deliberately leave at P08 can be seen by the other at C01.
var forgeKeys = map[string][]string{
	"T01": {"gD", "gM", "c3", "focus3", "fgTrade"},
	"P02": {"c4", "focus4", "fgTools"},
	"P08": {"turn", "spring", "middle", "murmur", "fgTrace"},
	"C01": {"c6", "focus6", "fgDoor"},
	"U03": {"street", "fgDuty", "visits1", "visits2", "joint"},
	"U06": {"privateMill", "fgLast", "late"},
	"B05": {"d9", "fgGuide", "d10"},
	"B07": {"d9", "fgGuide", "d10"},
	"D03": {"mill", "branch", "dawn", "fgExit", "fgHands"},
}

var forgeOwners = map[string]string{"fgGuide": "G"}

func (s State) forgeSkip(k string) bool { return false }

func (s State) forgeDecision(n int, facts map[string]string) (string, [2]string) {
	p := s.story()
	options := p.Decisions[n-1]
	var body string
	switch n {
	case 1:
		body = "Снизу ещё ждут, чтобы им сказали, как мерить маленьких. Гордей вынимает мерку с красной чертой. Ширина плеч его сына, когда тот был мал. Поисковик ждёт, куда ставить печать."
	case 2:
		body = "Труба от колеса тянется к поддувалу. В железе ещё дрожит голос Дарьи. Сверху к трубе уже приложились ухом. Край податливый, обожмёшь раз и обратно не выправишь."
	case 3:
		body = "У лаза шевельнулась чёрная точка. Рука в щели. «Для тяги», — слишком быстро говорит мастер. Подмастерье тоже видел. На казённый жетон дают либо один пропуск, либо ворот для всего хода."
		options[0] = "Обменять жетон на пропуск. Пройдёт один. Для общего выхода Гордею не достанется ворота."
		options[1] = "Купить молчание подмастерья. Он проведёт ворот мимо стражи. Долг останется на Гордее."
		if facts["forgeJack"] == "yes" {
			body += " Домкрат удержит один шов. Весь ход ему не поднять."
		}
	case 4:
		body = "Ударь в это клепало, и приют обязан открыть. Мальчишка замазал край глиной. «Я думал, оно у меня в стене молчать будет». Смотритель уже протягивает ладонь."
	case 5:
		body = "Пока держался свист, от берега до трубы стояла серебряная дорожка. Стоило перевести дух, в ней обозначились две двери. За нижней по горло воды. Над верхней вывеска Гордея. Караул пока видит только дым."
	case 6:
		body = "В отверстие высунули ладонь. Сначала показывают на старый шов, потом на крышу. Внутри нашли, чем подпереть одно из двух. Твой короткий молот как раз войдёт в щель."
	case 7:
		body = "Дарья примерила рукав на Руте. «Ты со спины совсем как он».\n«Спереди погляди». Рута так и стоит к ней лицом, пока Дарья медленно вдевает в рукав собственную руку. У двери староста раскрыл платёжную книгу."
		if facts["forgeNoise"] == "dogs" {
			body += " Под дверью скребутся ищейки. На листе хватит места только для одного показания."
		}
	case 8:
		body = "Старый замок ложится на печать, ручка — в ладонь. До сих пор здесь не было ни хозяина, ни опекуна. Теперь от этой подписи зависит, пустят ли Дарью к дверям хоть однажды."
	case 9:
		body = p.Context[4]
		if facts["forgeCount"] == "known" {
			body += " Разворачиваю записку из шва. Сколько раз стучать, я теперь знаю."
		} else {
			body += " Всякий раз, как я собьюсь, придётся ждать, пока из темноты постучат ещё."
		}
	case 10:
		body = pick(s.Choice(5), "Нижний ход залит. До камышей придётся рубить всухую.", "У мастерской огонь караула. В камыши можно пойти по воде.")
		body += pick(s.Choice(6), " Через распоротый шов на площадь могут выйти сами.", " Ширины щели хватит на ладонь. Со стороны площади открыть могу только я.")
		if s.forgeDogs(facts) {
			body += " У двери собаки. За беглецов потребуют залог."
		}
		if s.Answers["fgGuide"][s.seat("G")] == "rear" {
			body += " Сзади тянут за полу. Пора."
		}
	}
	return body, options
}

func (s State) forgeDogs(facts map[string]string) bool {
	return facts["forgeNoise"] == "dogs" || (s.Choice(5) == "R" && s.Choice(6) == "L")
}

func (s State) forgePage(k string, i int, facts map[string]string) Page {
	switch k {
	case "fgTrade":
		return s.forgeTrade(i)
	case "fgTools":
		return s.forgeTools(i, facts)
	case "turn":
		// With a pinched pipe nobody can hear the count. Only the sister
		// can recognise her brother's writing on the back of the order.
		body, _, _ := strings.Cut(s.story().Turn, "Из щели приходит")
		if s.Heroes[i] == "D" {
			body += pick(s.Choice(2), "«Держи». Больше из зажатой трубы ничего не разобрать.", "Из щели приходит ответ «на одного больше».")
			body += " На обороте приказа почерк брата. Он сам нанял поисковиков."
		} else {
			body += " Только теперь видно, что держала свая. Из убежища нельзя вынуть последний клин, пока кто-то снаружи не примет вес."
		}
		return look(s.story().Title, body, "Отойти от воды")
	case "fgTrace":
		return s.forgeMark(i)
	case "fgDoor":
		return s.withTool(i, s.forgeDoor(i))
	case "fgDuty":
		return s.withEvidence(i, s.forgeDuty(i, facts))
	case "fgLast":
		return s.forgeLast(i)
	case "fgGuide":
		return s.forgeGuide(i, facts)
	case "branch":
		return s.forgeBranch(facts)
	case "dawn":
		return look(s.story().Title, s.forgeMorning(facts), "Проверить, кто вышел")
	case "fgExit":
		if s.Heroes[i] == "G" {
			return s.forgeWayOut(i, facts)
		}
		return s.withOffice(i, s.forgeExit(i, facts))
	case "fgHands":
		p := s.forgeHands(i, facts)
		p.Text = s.forgeOutside(i) + p.Text
		return p
	}
	return Page{Done: true}
}

func (s *State) forgeRecord(k string, i int, a string, o Option, facts map[string]string) {
	switch k {
	case "turn", "branch", "dawn":
		s.note(i, s.forgePage(k, i, facts).Text)
	default:
		s.note(i, o.Label+". "+o.Hint)
	}
}
