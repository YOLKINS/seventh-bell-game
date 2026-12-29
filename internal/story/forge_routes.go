package story

// Additional routes consume a particular object or a gift deliberately
// left for the other person. Losing that object must close the route.
func (s State) withTool(i int, p Page) Page {
	tool, other := s.Answers["fgTools"][i], s.Answers["fgTrace"][1-i]
	switch {
	case s.Heroes[i] == "G" && other == "stitch" && s.Choice(5) == "L":
		p.Options = append(p.Options, option("sling", "Провести петлю по подкладке", "Нащупаю ребро и перекину людей поверху. Жаль, придётся срезать кожаный привод."))
	case s.Heroes[i] == "G" && tool == "teach" && s.Choice(5) == "R":
		p.Options = append(p.Options, option("drum", "Вдвоём провернуть ворот", "Ученик подберёт слабину, я нырну с концом. Теперь и его увидят у входа."))
	case s.Heroes[i] == "D" && other == "rub" && s.Choice(6) == "R":
		p.Options = append(p.Options, option("print", "Подвести отпечаток под щель", "Тот, кто внутри, может пометить на нём, куда перенесли ручку. Упущу разговор с последним."))
	case s.Heroes[i] == "D" && tool == "thread" && s.Choice(6) == "L":
		p.Options = append(p.Options, option("tie", "Связать два конца волоса", "При движении стражника потянет и у тех, кто внутри. Придётся самой остаться в проходе."))
	}
	return p
}

func (s State) withEvidence(i int, p Page) Page {
	first, door := s.Answers["fgTrade"][i], s.Answers["fgDoor"][i]
	switch {
	case first == "die" && s.Choice(7) == "L":
		p.Options = append(p.Options, option("imprint", "Прижать оттиск к ведомости", "За списком примут и работу тайного склада. За оба заказа ответ держать мне."))
	case first == "section" && s.Choice(7) == "R":
		p.Options = append(p.Options, option("plan", "Отдать чертёж в счёт долга", "Рабочие снимут копию и откроют своё дело. Прав на этот способ кладки у меня больше нет."))
	case door == "print" && s.Choice(8) == "L":
		p.Options = append(p.Options, option("report", "Передать помеченный отпечаток", "Останусь за оградой. Стража узнает о сдвинутой ручке, не узнает, кто чертил."))
	case first == "count" && s.Choice(8) == "R":
		p.Options = append(p.Options, option("knots", "Подшить узелки в книгу осмотров", "Обязаться каждый год выслушивать ответы по одному. В книге останется число, без имён."))
	}
	return p
}

// The inspector's office, a witness and a tray of soup confer different
// rights at the gate. After the loss only a physical credential may be used.
func (s State) withOffice(i int, p Page) Page {
	public := s.Choice(10) == "L"
	switch s.Answers["fgDuty"][i] {
	case "apron":
		if public {
			p.Options = append(p.Options, option("bowl", "Протянуть похлёбку через ограду", "В обеих руках миски. Обнять никого не смогу. У караула задержат пустую посуду."))
		} else {
			p.Options = append(p.Options, option("pots", "Сдать пустые котлы по счёту", "Распишусь за каждую выданную миску. Стража узнает число едоков."))
		}
	case "appeal", "report":
		p.Options = append(p.Options, option("petition", "Приложить копию из-под замка", "Подпишу показания как отстранённая. Из рук их выпустят только на разборе."))
	case "alone":
		if public {
			p.Options = append(p.Options, option("gate", "Открыть самой все калитки", "Вывести людей в обход очереди. Держать открытыми до самого вечера."))
		} else {
			p.Options = append(p.Options, option("seal", "Запереть пустой ход и опечатать", "Сдать стражнику ключ до осмотра. Второй раз так никого не вывести."))
		}
	case "knots":
		p.Options = append(p.Options, option("book", "Показать страницу с шестью узлами", "Число останется в книге. У караула будут основания искать отставших."))
	case "mothers":
		if public {
			p.Options = append(p.Options, option("arch", "Встать с двух сторон у арки", "Пропустим всех между нами. На виду останемся обе."))
		}
	}
	return p
}

func (s State) forgeWayOut(i int, facts map[string]string) Page {
	guide := s.Answers["fgGuide"][i]
	body := map[string]string{
		"wall":  "Зарубки доходят до самого поворота. Дальше голый камень. Под ногтями стружка.",
		"rail":  "У поручня теплеет самый конец. К нему прижались в четыре руки.",
		"chain": "Последние два рукава тянутся назад. Там ещё кто-то есть.",
		"first": "Начало верёвки здесь, возле огня. А конец потерялся.",
		"tally": "Последняя бумажная зарубка почернела. Сходится. И всё равно кто-то тянет изнутри.",
		"rear":  "На запястье красная полоса. Виток до сих пор тянет внутрь.",
	}[guide]
	if ending(facts) < 0 {
		body = "На дощечке чужой рукой выведено, как здесь пройти. " + body
	}
	var p Page
	if s.Choice(10) == "L" {
		if s.Choice(6) == "L" {
			p = choices("Под распоротым швом", body+" На площади оторванную створку положили поперёк канавы. Боком ещё можно пробиться назад.",
				option("back", "Вернуться под створку", "Выведу тех, кто испугался площади. Писарь срисует моё клеймо со шва."),
				option("brace", "Стать у створки на виду", "Перейдут сами. Держать дверь до смены мне."))
		} else {
			p = choices("Только снаружи", body+" Верхняя щель появилась опять. В неё просовывают обломок ручки. Больше с той стороны ничего не сделать.",
				option("break", "Отжать дверцу коротким концом", "Войти можно будет с улицы. Старую работу покажут на площади."),
				option("saw", "Вырезать ручку вместе с рамой", "Проход останется открытым. Кто сделал первый замок, по раме уже не узнают."))
		}
	} else if s.Choice(5) == "L" {
		p = choices("Сухой выход", body+" Внизу нет дороги. Через камыш поперёк течения идут мостки, ровно на одну ступню.",
			option("plank", "Перебрасывать за собой доски", "В камыше не останется следа. Обратно за другими не пройти."),
			option("posts", "Закрепить мостки колышками", "Второй раз пройдут без меня. След приведёт сюда и караул."))
	} else {
		p = choices("Ниже воды", body+" На выходе из камышей вода набегает поверх доски. Вдоль мастерской плывёт тёплый свет.",
			option("dive", "Проверить нырком последний пролёт", "Убедиться, что внизу никого. На воде останется след."),
			option("float", "Пустить по течению доску", "Провести тех, кто на воде. Под настил я уже не вернусь."))
	}
	switch guide {
	case "wall", "rail":
		p.Options = append(p.Options, option("bar", "Пустить скобу по зарубкам", "Свободной рукой протяну вдоль железа страховку. Придётся сорвать скобу с двери."))
	case "chain":
		p.Options = append(p.Options, option("sleeves", "Вывернуть рукав в рукав", "Доберусь до последнего по чужим локтям. Край пальто останется висеть у хода."))
	case "first", "tally":
		p.Options = append(p.Options, option("leader", "Вернуть верёвку проводнику", "Он пройдёт обратно. Снаружи одному держать мне."))
	case "rear":
		p.Options = append(p.Options, option("cut", "Разрезать виток на запястье", "Подтяну верёвку за свободный конец. Чтобы пройти снова, придётся наращивать."))
	}
	return p
}

func (s State) forgeOutside(i int) string {
	// At D03 only these visible objects cross the two projections. Nobody
	// learns the other's plea, their early kindness or a private correction.
	switch s.Answers["fgExit"][1-i] {
	case "gate", "arch":
		return "У арки разбирают очередь. "
	case "coat", "mittens", "hug", "seam", "loop":
		return "Мимо поста прошёл человек в вывернутом пальто. "
	case "bowl", "pots":
		return "У писаря на столе позванивает посуда. "
	case "account", "petition", "second", "book", "mud":
		return "Писарь засыпает песком свежие чернила. "
	case "blank", "seal", "wait":
		return "У караула смена. Всё ещё ждут. "
	case "back", "brace", "break", "saw", "bar":
		return "На площади показали дверную скобу. "
	case "sleeves":
		return "Из прохода свешивается чей-то рукав. "
	case "plank", "posts", "float", "dive":
		return "В камыше качается доска. "
	case "leader", "cut":
		return "В просвете снова натянулась верёвка. "
	}
	return ""
}
