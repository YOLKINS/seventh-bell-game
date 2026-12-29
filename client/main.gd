extends "res://foyer.gd"

var map: Control
var map_holder: Control
var top: BoxContainer
var panel: BoxContainer
var scroll_area: ScrollContainer
var ribbon: Label
var foot: BoxContainer
var display_kind := ""
var decision_keys: Array = []
var last_content := []
var hint_timeout := 0
var notifications := ""
var has_focus := true
var more:Button


func _ready() -> void:
    get_tree().set_auto_accept_quit(false)
    setup()
    link.changed.connect(render)
    link.status.connect(disrupted)
    link.acknowledged.connect(ack)
    get_viewport().physics_object_picking=false

func _notification(what:int) -> void:
    if not is_node_ready():
        return
    if not is_instance_valid(sound):
        return
    if what==NOTIFICATION_WM_CLOSE_REQUEST:
        quit_game()
        return
    if what==NOTIFICATION_APPLICATION_FOCUS_OUT or what==NOTIFICATION_APPLICATION_FOCUS_IN:
        has_focus=what==NOTIFICATION_APPLICATION_FOCUS_IN
        Engine.max_fps=fps if has_focus else 12
        sound.background(not has_focus)

func _process(_delta:float) -> void:
    if _page_frames>0:
        _page_frames-=1
        queue_redraw()
    if stage=="playing" and is_instance_valid(more) and more.is_inside_tree():
        var bar:=scroll_area.get_v_scroll_bar()
        more.visible=bar.max_value>bar.page+1
        more.text="К началу   ↑" if scroll_area.scroll_vertical+bar.page+4>=bar.max_value else "Читать дальше   ↓"
    if stage=="playing" and notifications!="" and hint_timeout>0 and Time.get_ticks_msec()>=hint_timeout:
        notify("")

func change_option(key:String,n:int) -> void:
    super(key,n)
    if stage=="playing" and key=="large":
        last_content=[]
        render(view,together)

func layout() -> void:
    reset("playing")
    display_kind=""
    map=null
    last_content=[]
    fill(block(page,INK))
    var frame:=box(page,0)
    fill(frame)
    top=box(inset(frame,20,10),12,true)
    top.custom_minimum_size.y=50
    rule(frame)
    var row:=box(frame,0,true)
    tall(row)
    map_holder=gap(row)
    map_holder.clip_contents=true
    stretch(map_holder)
    block(row,LINE).custom_minimum_size.x=1
    var right:=plate(row,DEEP,DEEP,0)
    right.custom_minimum_size.x=461
    var col:=box(right,0)
    ribbon=txt(col,"",17,ALERT)
    ribbon.horizontal_alignment=HORIZONTAL_ALIGNMENT_CENTER
    ribbon.hide()
    scroll_area=scroll(col)
    tall(scroll_area)
    var margins:=inset(scroll_area,24,23)
    stretch(margins)
    panel=box(margins,12)
    rule(col)
    foot=box(inset(col,19,14),9)

func render(next:Dictionary,both:bool) -> void:
    if stage!="playing":
        layout()
    var was:=str(view.get("node",""))
    if together and both:
        sound.field(view,next)
    view=next
    together=both or (view.node=="D06" and view.end)
    if not together:
        notify("")
        if display_kind!="lobby":
            wipe(map_holder)
            map=null
            display_kind="lobby"
            landscape(map_holder)
        draw_top()
        lobby()
        last_content=[]
        return
    if hint_timeout==0:
        notify("")
    if was!=view.node:
        sound.scene(view.node)
    sound.keepsake(view)
    var kind:="cast" if view.node=="O02" else ("road" if view.node=="O01" else "map")
    if display_kind!=kind:
        wipe(map_holder)
        map=null
        display_kind=kind
        match kind:
            "road":
                landscape(map_holder)
                shade(map_holder,Color("#00000000"),Color("#071a24cd"),false)
            "map":
                if ResourceLoader.exists("res://world/world.gd"):
                    map=load("res://world/world.gd").new()
                    map_holder.add_child(map)
                    fill(map)
                    map.intent.connect(act)
                else:
                    landscape(map_holder)
    if map:
        map.set_view(view)
    var content:=[view.node,view.title,view.text,view.goal,view.thought,view.hint,view.hero,view.partner,view.hp,view.coins,view.waiting,view.ready,view.private,view.actions,view.end]
    if last_content==content:
        return
    var prior_scroll:=scroll_area.scroll_vertical
    var keep:=not last_content.is_empty() and last_content.slice(0,6)==content.slice(0,6)
    last_content=content
    if kind=="cast":
        cast()
    draw_top()
    draw_panel()
    scroll_area.set_deferred("scroll_vertical",prior_scroll if keep else 0)

func draw_top() -> void:
    wipe(top)
    var place:="Игрок "+str(int(view.seat)+1)
    if together and view.hero!="":
        portrait(top,view.hero,Vector2(51,51),true)
        txt(top,person(view.hero),27,PAPER,true,false)
        if link.shared:
            txt(top,place,16,MUTED,false,false)
        if view.partner!="":
            txt(top,"  /  "+person(view.partner),20,MUTED,true,false)
    else:
        caption(top,place)
    stretch(gap(top))
    if together:
        if view.hero!="" and view.node!="O02":
            txt(top,"Силы   "+str(int(view.hp)),17,SEA,false,false)
            txt(top,"   Монеты   "+str(int(view.coins))+"   ",17,GOLD,false,false)
        button(top,"Записи",journal,0,17,true)
    if not link.shared and link.is_host:
        button(top,"Код входа",invitation,0,17,true)
    button(top,"Помощь",help,0,17,true)
    button(top,"Меню",options,0,17,true)

func lobby() -> void:
    wipe(panel)
    wipe(foot)
    decision_keys=[]
    caption(panel,"Дома у озера")
    txt(panel,"Ждём спутника",37,PAPER,true)
    if link.is_host:
        invite_card(panel)
    else:
        txt(panel,"Создатель ночи возвращается в игру. Если открыли сохранение заново, попросите новый адрес и код.",20,MUTED)
    button(foot,"Главное меню",home,0,17,true)

func invite_card(parent:Node) -> void:
    txt(parent,"На втором Mac выберите «Присоединиться». Если игра не нашлась, впишите адрес целиком.",19)
    var card:=box(plate(parent),8)
    caption(card,"Код входа",SEA)
    txt(card,link.guest_code,49,PAPER,true)
    rule(card)
    caption(card,"Адрес игры",SEA)
    txt(card,link.public_address,23)
    if link.public_address.begins_with("127."):
        txt(parent,"Сетевой адрес не найден. Подключитесь к домашней сети и снова откройте ночь.",18,ALERT)
    txt(parent,"Для двух Mac в одной доверенной сети. Разрешите доступ к локальной сети на обоих устройствах.",17,MUTED)

func invitation() -> void:
    invite_card(modal("invite","Приглашение"))

func cast() -> void:
    wipe(map_holder)
    shade(map_holder,Color("#163739"),INK,false)
    var margins:=inset(map_holder,32,26)
    fill(margins)
    var deck:=box(margins,16)
    deck.alignment=BoxContainer.ALIGNMENT_CENTER
    caption(deck,"На крыльце корчмы")
    var grid:=GridContainer.new()
    deck.add_child(grid)
    grid.columns=4
    grid.add_theme_constant_override("h_separation",13)
    grid.add_theme_constant_override("v_separation",13)
    for i in range(4 if link.mode=="demo" else 8):
        var code:=IDS.substr(i,1)
        var selected:bool=view.hero==code
        var card:=plate(grid,Color("#27413b") if selected else Color("#0b2128"),GOLD if selected else LINE,10)
        stretch(card)
        var column:=box(card,4)
        portrait(column,code,Vector2(0,223))
        var title:=txt(column,NAMES[i],26,GOLD if selected else PAPER,true)
        title.horizontal_alignment=HORIZONTAL_ALIGNMENT_CENTER
        var sub:=txt(column,JOBS[i],17,MUTED)
        sub.horizontal_alignment=HORIZONTAL_ALIGNMENT_CENTER
        gap(column,4)
        var click:=Button.new()
        card.add_child(click)
        click.flat=true
        click.mouse_default_cursor_shape=Control.CURSOR_POINTING_HAND
        click.add_theme_stylebox_override("hover",surface(Color("#e8bb7b16"),GOLD,5,0,0))
        click.add_theme_stylebox_override("pressed",surface(Color("#e8bb7b36"),GOLD,5,0,0))
        click.pressed.connect(pick.bind(code))

func pick(code:String) -> void:
    for a in view.actions:
        if a.id=="hero"+code:
            act(a.id,a.target)
            return

func draw_panel() -> void:
    wipe(panel)
    wipe(foot)
    decision_keys=[]
    var p:=23 if large else 20
    var intro:bool=view.node=="O02" or view.node=="O01"
    if view.private:
        caption(panel,"Только вам",SEA)
    else:
        caption(panel,"Рябинов Дол")
    txt(panel,view.title,34 if large else 31,PAPER,true)
    if view.text!="":
        txt(panel,view.text,p+1,PAPER,true)
    if view.thought!="" and view.thought!=view.text:
        var note:=box(plate(panel,Color("#143136"),LINE,13),6)
        caption(note,person(view.hero,"Заметка"),SEA)
        txt(note,view.thought,p-1,Color("#c7e9df"),true)
    if view.goal!="":
        rule(panel)
        txt(panel,view.goal,p-1,GOLD)
    if view.hint!="":
        txt(panel,view.hint,p-2,MUTED)
    more=button(foot,"Читать дальше   ↓",scroll_down,0,16,true)
    more.hide()
    var group:=""
    for a in view.actions:
        if a.id=="ready" and a.disabled=="":
            var commit:=button(foot,a.label,act.bind(a.id,a.target),2 if view.ready else 1,18,true)
            commit.tooltip_text=a.hint
            continue
        if view.node=="O02" and str(a.id).begins_with("hero"):
            continue
        if str(a.id).begins_with("story.share.read."):
            var key:=str(a.id).get_slice(".",3)
            var section:="Моя история"
            if key.begins_with("trace") or key=="deed":
                section="Пять оттисков"
            elif key.begins_with("memory"):
                section="Что я помню"
            elif key.begins_with("d"):
                section="Где решал я" if view.hero in ["Y","S","M","G"] else "Где решала я"
            elif key=="last":
                section="Утро"
            if section!=group:
                group=section
                rule(panel)
                caption(panel,group,SEA)
        decision_keys.append(a)
        var num:=decision_keys.size()
        var label_text:=(str(num)+"   " if num<10 else "")+str(a.label)
        var kind:=1 if a.id=="choose" else (2 if a.id in ["confirm","keep.seal"] else 0)
        var btn:=button(panel,label_text,act.bind(a.id,a.target),kind,p-1)
        if a.disabled!="":
            btn.disabled=true
            txt(panel,a.disabled,p-3,ALERT)
        elif a.hint!="":
            txt(panel,a.hint,p-3,MUTED)
    if link.shared:
        var priority:bool=view.waiting or view.ready or view.actions.is_empty()
        button(foot,"Передать игроку "+str(2-int(view.seat)),pass_turn,1 if priority else 2,18,true)
    elif view.waiting and not view.end:
        txt(foot,"Ждём спутника…",17,SEA)
    elif view.end:
        button(foot,"К главному меню",ask_leave,2,18,true)
    elif intro:
        txt(foot,"Ваши ответы останутся при вас.",16,MUTED)
    else:
        txt(foot,"J   Записи       Esc   Меню       1–9   Выбор",16,MUTED)

func journal(field_only:=false) -> void:
    var base:=modal("journal","Личные записи",735)
    var tabs:=box(base,8,true)
    for j in 2:
        stretch(button(tabs,["Вся ночь","Следы на карте"][j],journal.bind(j==1),2 if field_only==(j==1) else 0,17,true))
    var sc:=scroll(base)
    sc.custom_minimum_size.y=minf(485.,get_viewport_rect().size.y-232.)
    var inside:=box(sc,13)
    stretch(inside)
    caption(inside,"При себе")
    txt(inside," · ".join(view.inventory) if not view.inventory.is_empty() else "Карманы пусты.",19,SEA)
    rule(inside)
    caption(inside,"По местам" if field_only else "На память")
    var by_place:={}
    for i in range(view.journal.size()-1,-1,-1):
        var line:String=view.journal[i]
        var place:=""
        if line.begins_with("⌖ "):
            place=line.trim_prefix("⌖ ").get_slice(" · ",0)
            line=line.trim_prefix("⌖ "+place+" · ")
        elif field_only:
            continue
        if not field_only:
            if not place.is_empty():
                txt(inside,place,16,SEA)
            txt(inside,line,23 if large else 21,PAPER,true)
            rule(inside)
        else:
            if not by_place.has(place):
                by_place[place]=[]
            by_place[place].append(line)
    if view.journal.is_empty() or (field_only and by_place.is_empty()):
        txt(inside,"Здесь останутся ваши воспоминания об этой ночи.",19,MUTED)
    for place in by_place:
        caption(inside,place)
        for line in by_place[place]:
            txt(inside,line,23 if large else 21,PAPER,true)
        rule(inside)
    txt(base,"Эта страница видна только вам.",17,MUTED)
func notify(value:String,temporary:=false) -> void:
    notifications=value
    hint_timeout=Time.get_ticks_msec()+4100 if temporary else 0
    if stage=="playing" and is_instance_valid(ribbon):
        ribbon.text=value
        ribbon.visible=not value.is_empty()

func disrupted(message:String) -> void:
    together=false
    notify(message)

func ack(message:String) -> void:
    if message!="":
        notify(message,true)

func act(action:String,target:String) -> void:
    if stage!="playing" or not together or link.busy() or pop.visible:
        return
    notify("")
    if action!="move":
        sound.touch()
    link.act(action,target)

func pass_turn() -> void:
    if not link.shared or stage!="playing" or not together:
        return
    if link.busy():
        notify("Сохраняем ход…",true)
        return
    var place:=1-int(view.seat)
    link.cover()
    view={}
    decision_keys=[]
    last_content=[]
    together=false
    map=null
    reset("curtain")
    sound.scene("curtain")
    fill(block(page,INK))
    var center:=CenterContainer.new()
    page.add_child(center)
    fill(center)
    var desk:=box(center,19)
    desk.custom_minimum_size.x=450
    caption(desk,"Страница закрыта")
    txt(desk,"Игрок "+str(place+1),46,PAPER,true)
    txt(desk,"Возьмите управление, когда предыдущий игрок отвёл взгляд.",21,MUTED)
    button(desk,"Открыть мою страницу",take_turn.bind(place),1)
    button(desk,"В главное меню",home,0,17,true)

func take_turn(place:int) -> void:
    reset("loading")
    link.take(place)

func _unhandled_key_input(e:InputEvent) -> void:
    if not e is InputEventKey or not e.pressed or e.echo:
        return
    var k:int=e.keycode
    if k==KEY_ESCAPE:
        if pop.visible:
            close_dialog()
        elif stage=="playing" or stage=="home":
            options()
        elif stage!="curtain":
            home()
    elif pop.visible:
        if dialog=="journal" and e.physical_keycode==KEY_J:
            close_dialog()
    elif stage=="playing" and together:
        if e.physical_keycode==KEY_J:
            journal()
        elif k==KEY_PAGEDOWN:
            scroll_down()
        elif k==KEY_PAGEUP:
            scroll_area.scroll_vertical-=int(scroll_area.size.y*.8)
        elif k==KEY_SPACE and link.shared:
            pass_turn()
        elif k>=KEY_1 and k<=KEY_9 and k-KEY_1<decision_keys.size():
            var a=decision_keys[k-KEY_1]
            if a.disabled=="":
                act(a.id,a.target)
    else:
        return
    get_viewport().set_input_as_handled()
func scroll_down() -> void:
    var bar:=scroll_area.get_v_scroll_bar()
    if scroll_area.scroll_vertical+bar.page+4>=bar.max_value:
        scroll_area.scroll_vertical=0
    else:
        scroll_area.scroll_vertical+=int(scroll_area.size.y*.8)
