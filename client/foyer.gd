extends "res://skin.gd"
const COVER := preload("res://cover.png")
const BELL := preload("res://bell.svg")
var link = preload("res://link.gd").new()
var sound = preload("res://sound.gd").new()
var page := Control.new()
var pop := Control.new()
var view := {}
var settings := ConfigFile.new()
var stage := "home"
var dialog := ""
var together := false
var found: LineEdit
var fps := 30
var volume := 70
var large := false
var table := false
var route := "night"
var window_last := DisplayServer.WINDOW_MODE_WINDOWED
var _page_frames := 0

func setup() -> void:
    # A still menu has no animation to deliver. Input, the link and audio
    # keep processing. Animated maps already invalidate their overlay each tick.
    OS.low_processor_usage_mode=true
    prepare_type()
    DirAccess.make_dir_recursive_absolute(ProjectSettings.globalize_path(link.base_path))
    if FileAccess.file_exists(link.base_path+"player.cfg"):
        settings.load(link.base_path+"player.cfg")
    fps = int(settings.get_value("player","limit",30))
    volume = int(settings.get_value("player","volume",70))
    large = bool(settings.get_value("player","large",false))
    add_child(sound)
    add_child(link)
    add_child(page)
    fill(page)
    add_child(pop)
    fill(pop)
    pop.hide()
    link.discovered.connect(_on_found)
    link.denied.connect(connection_failed)
    update_options()
    home()

func update_options() -> void:
    Engine.max_fps = fps
    sound.loudness(volume)
    settings.set_value("player","limit",fps)
    settings.set_value("player","volume",volume)
    settings.set_value("player","large",large)
    settings.save(link.base_path+"player.cfg")

func reset(where:String) -> void:
    close_dialog()
    stage = where
    # Let Metal retire the previous page’s buffers before the new page idles.
    _page_frames = 5
    found = null
    wipe(page)
    link.stop_search()

func landscape(parent:Node) -> void:
    var art := TextureRect.new()
    parent.add_child(art)
    art.texture = COVER
    art.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
    art.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_COVERED
    art.mouse_filter = Control.MOUSE_FILTER_IGNORE
    fill(art)

func right_panel(where:String, title:String="") -> BoxContainer:
    reset(where)
    landscape(page)
    var tint := shade(page,Color("#00091400"),Color("#04131afa"))
    tint.anchor_left=0.38
    var band := block(page,Color("#06151bba"))
    band.anchor_left=0.66
    band.anchor_right=1
    band.anchor_bottom=1
    var mark := block(page,Color("#edbc7940"))
    mark.anchor_left=0.66
    mark.anchor_right=0.66
    mark.anchor_bottom=1
    mark.offset_right=1
    var frame:=box(page,0,true)
    fill(frame)
    stretch(gap(frame))
    var side:=inset(frame,49,35)
    side.custom_minimum_size.x=490
    var panel:=box(side,13)
    panel.alignment=BoxContainer.ALIGNMENT_CENTER
    var row:=box(panel,14,true)
    var bell:=TextureRect.new()
    row.add_child(bell)
    bell.texture=BELL
    bell.expand_mode=TextureRect.EXPAND_IGNORE_SIZE
    bell.custom_minimum_size=Vector2(42,42)
    caption(row,"Рябинов Дол")
    gap(panel,5)
    if title!="":
        txt(panel,title,40,PAPER,true)
        rule(panel)
        gap(panel,6)
    return panel

func home() -> void:
    link.shutdown()
    view={}
    together=false
    sound.scene("home")
    var main:=right_panel("home")
    var heading:=txt(main,"Седьмой\nзвон",83,PAPER,true)
    heading.add_theme_constant_override("line_spacing",-9)
    gap(main,9)
    button(main,"Начать ночь",start_options,1,22)
    button(main,"Присоединиться",join_options,2,22)
    if link.saves.get_sections().size()>0:
        button(main,"Продолжить игру",records,0,22)
    gap(main,4)
    var row:=box(main,10,true)
    stretch(button(row,"Настройки",options,0,18,true))
    stretch(button(row,"Выход",quit_game,0,18,true))

func start_options() -> void:
    var main:=right_panel("new","Новая игра")
    caption(main,"Как играем")
    var row:=box(main,8,true)
    stretch(button(row,"Два Mac",set_table.bind(false),2 if not table else 0,17,true))
    stretch(button(row,"Один экран",set_table.bind(true),2 if table else 0,17,true))
    txt(main,"Закончив ход, закройте свою страницу и передайте управление." if table else "Подключите оба Mac к одной домашней сети. Код для второго появится после старта.",17,MUTED)
    gap(main,8)
    caption(main,"Путь")
    button(main,"Вся ночь",set_route.bind("night"),2 if route=="night" else 0)
    button(main,"Короткая проба",set_route.bind("demo"),2 if route=="demo" else 0)
    txt(main,"Восемь героев. От первой поездки до утра за озером." if route=="night" else "Четыре героя. От возницы до переправы у мельницы. У пробы свой конец.",18,MUTED)
    gap(main,7)
    button(main,"Отправиться",host.bind(route,table,""),1,21)
    button(main,"Назад",home,0,17,true)

func set_route(path:String) -> void:
    route=path
    start_options()

func set_table(shared:bool) -> void:
    table=shared
    start_options()

func records() -> void:
    var main:=right_panel("records","Продолжить")
    var list:=scroll(main)
    list.custom_minimum_size.y=420
    var entries:=box(list,10)
    stretch(entries)
    var ids:PackedStringArray=link.saves.get_sections()
    ids.reverse()
    for id in ids:
        var path:=str(link.saves.get_value(id,"route","night"))
        var shared:=bool(link.saves.get_value(id,"table",false))
        var title:="Вся ночь" if path=="night" else "Проба"
        title+="   ·   Один экран" if shared else "   ·   Два Mac"
        title+="\n"+str(link.saves.get_value(id,"time",""))
        var heroes:=str(link.saves.get_value(id,"pair",""))
        if heroes.length()==2:
            title+="   ·   "+person(heroes[0])+" и "+person(heroes[1])
        button(entries,title,resume_game.bind(path,shared,id),0,18)
    txt(main,"Автосохранения хранятся на Mac создателя. При входе код сменится.",17,MUTED)
    button(main,"Назад",home,0,17,true)

func resume_game(path:String,shared:bool,id:String) -> void:
    if not shared:
        host(path,false,id)
        return
    var next:=int(link.saves.get_value(id,"seat",0))+1
    var base:=modal("resume","Игрок "+str(next))
    txt(base,"Откройте страницу, когда будете у экрана одни.",20,MUTED)
    button(base,"Продолжить за игрока "+str(next),host.bind(path,true,id),1)

func join_options() -> void:
    var main:=right_panel("join","Присоединиться")
    caption(main,"Адрес игры")
    found=field(main,"Например, 192.168.1.8:54321")
    txt(main,"Ищем игру в локальной сети. Адрес можно вписать вручную с первого экрана.",17,MUTED)
    gap(main,8)
    caption(main,"Шесть цифр приглашения")
    var code:=field(main,"Код входа")
    code.max_length=6
    var error:=txt(main,"",17,ALERT)
    var connect_now:=func():
        var address:=found.text.strip_edges()
        var host_ip:=address.get_slice(":",0)
        var port:=address.get_slice(":",1)
        var pin:=code.text.strip_edges()
        if not host_ip.is_valid_ip_address() or address.count(":")!=1 or not port.is_valid_int() or int(port)<1 or int(port)>65535:
            error.text="Нужен адрес с портом через двоеточие."
        elif not pin.is_valid_int() or pin.length()!=6:
            error.text="Введите все шесть цифр кода."
        else:
            loading()
            link.join(address,pin)
    code.text_submitted.connect(func(_s): connect_now.call())
    button(main,"Войти в игру",connect_now,1,21)
    button(main,"Назад",home,0,17,true)
    link.search()
    code.grab_focus()

func _on_found(address:String) -> void:
    if is_instance_valid(found) and found.text.is_empty() and not found.has_focus():
        found.text=address

func loading() -> void:
    var main:=right_panel("loading","Зажигаем фонарь…")
    button(main,"Отмена",home,0,17,true)

func host(path:String,shared:bool,id:String) -> void:
    loading()
    link.listen(path,shared,id)

func connection_failed(message:String) -> void:
    var owned:bool=link.is_host
    link.shutdown()
    view={}
    var main:=right_panel("error","Дорога закрыта")
    txt(main,message,20)
    if not owned:
        button(main,"Повторить вход",join_options,1)
    button(main,"Главное меню",home)

func quit_game() -> void:
    link.shutdown()
    sound.stop_all()
    await get_tree().create_timer(.23).timeout
    get_tree().quit()

func modal(which:String,title:String,w:=565) -> BoxContainer:
    close_dialog()
    dialog=which
    pop.show()
    fill(block(pop,Color("#020e14dd")))
    var center:=CenterContainer.new()
    pop.add_child(center)
    fill(center)
    var paper:=plate(center,DEEP,LINE,28)
    paper.custom_minimum_size.x=w
    var base:=box(paper,15)
    var row:=box(base,8,true)
    stretch(txt(row,title,33,PAPER,true))
    button(row,"Закрыть",close_dialog,0,16,true)
    rule(base)
    return base

func close_dialog() -> void:
    wipe(pop)
    pop.hide()
    dialog=""

func options() -> void:
    var panel:=modal("options","Настройки")
    caption(panel,"Громкость")
    var row:=box(panel,8,true)
    for i in [0,35,70,100]:
        stretch(button(row,"Выкл." if i==0 else str(i)+"%",change_option.bind("volume",i),2 if i==volume else 0,17,true))
    caption(panel,"Ограничение частоты кадров")
    row=box(panel,8,true)
    for i in [30,60]:
        stretch(button(row,str(i)+" кадров/с",change_option.bind("fps",i),2 if i==fps else 0,17,true))
    txt(panel,"На обоих Mac по умолчанию 30 кадров/с. Когда окно свёрнуто, игра снижает нагрузку.",17,MUTED)
    button(panel,"Крупный текст   ·   "+("да" if large else "нет"),change_option.bind("large",0))
    button(panel,"Переключить полный экран",toggle_fullscreen)
    button(panel,"Как играть",help)
    if stage=="playing":
        button(panel,"Выйти в главное меню",ask_leave,2)

func change_option(key:String,n:int) -> void:
    match key:
        "volume": volume=n
        "fps": fps=n
        "large": large=not large
    update_options()
    options()

func toggle_fullscreen() -> void:
    if DisplayServer.window_get_mode()==DisplayServer.WINDOW_MODE_FULLSCREEN:
        DisplayServer.window_set_mode(window_last)
    else:
        window_last=DisplayServer.window_get_mode()
        DisplayServer.window_set_mode(DisplayServer.WINDOW_MODE_FULLSCREEN)

func ask_leave() -> void:
    var panel:=modal("leave","Оставить ночь?")
    txt(panel,"Оба выйдут из партии. Сделанные ходы останутся на этом Mac." if link.is_host else "Ваш спутник дождётся вас на своём экране. Вернуться можно по коду.",19)
    button(panel,"Остаться",close_dialog,1)
    button(panel,"Выйти",home)
func help() -> void:
    var body:=modal("help","Как играть вдвоём",720)
    var sections:=scroll(body)
    sections.custom_minimum_size.y=533
    var list:=box(sections,12)
    stretch(list)
    for part in [
        ["Два взгляда","У каждого своё окно в Дол. Сверяйте то, что видите и слышите. Можно промолчать. Слова героя, личные записи и ответы вознице остаются на вашей странице."],
        ["Путь","Щёлкните по доскам или идите стрелками и WASD. Ромб обозначает действие. То же действие можно выбрать справа, герой подойдёт сам. На лестнице E меняет ярус, F на мельнице переключает обзор."],
        ["Камера","Колесо или два пальца на трекпаде меняют масштаб. Чтобы сдвинуть вид, тяните правой кнопкой. Средняя кнопка возвращает камеру."],
        ["Решения","Пометка «Вдвоём» означает предложение. Спутник может согласиться или предложить другое. Личный выбор может повлиять на вас обоих. У каждого есть право решать самостоятельно."],
        ["Встречи","В бою выберите по действию, проверьте прогноз и подтвердите ход вдвоём. Изменение плана снимает обе отметки. Можно не спешить."],
        ["Записки и управление","J открывает ваши записи и вещи. Клавиши 1–9 выбирают пронумерованные действия. Листайте текст колёсиком или Page Up и Page Down. Esc открывает меню. На одном экране передавайте ход пробелом или кнопкой внизу."],
        ["Возвращение","После каждого действия игра сохраняется у создателя. При обрыве связи оставьте окна открытыми. После выхода хозяин выбирает «Продолжить игру» и сообщает новый код."]
    ]:
        caption(list,part[0])
        txt(list,part[1],21 if large else 19,PAPER)
        rule(list)
