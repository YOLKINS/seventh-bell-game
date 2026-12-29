extends Control
const INK := Color("#09171d")
const DEEP := Color("#0c2027")
const PANEL := Color("#10292e")
const PAPER := Color("#f7ecd4")
const GOLD := Color("#edbc79")
const SEA := Color("#8fe2ce")
const MUTED := Color("#acc3be")
const LINE := Color("#355153")
const ALERT := Color("#ffa18c")
const IDS := "YILSDMZG"
const NAMES := ["Яр","Ива","Лада","Савва","Дарья","Мирон","Злата","Гордей"]
const JOBS := ["Следопыт","Вещунья","Мельничиха","Лодочник","Звонарка","Фонарщик","Травница","Кузнец"]
const PORTRAITS := preload("res://world/art/heroes.png")
var serif := SystemFont.new()
var sans := SystemFont.new()

func prepare_type() -> void:
    serif.font_names = PackedStringArray(["Georgia","Palatino","Times New Roman"])
    sans.font_names = PackedStringArray(["Avenir Next","Helvetica Neue","Arial"])
    var base := Theme.new()
    base.default_font=sans
    base.default_font_size=18
    theme = base

func person(code: String, fallback: String = "Путник") -> String:
    return NAMES[IDS.find(code)] if code.length()==1 and IDS.contains(code) else fallback

func fill(item: Control) -> Control:
    item.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
    return item

func wipe(parent: Node) -> void:
    for child in parent.get_children():
        parent.remove_child(child)
        child.queue_free()

func block(parent: Node, color: Color) -> ColorRect:
    var c:=ColorRect.new()
    parent.add_child(c)
    c.color=color
    c.mouse_filter=Control.MOUSE_FILTER_IGNORE
    return c

func stretch(node: Control) -> Control:
    node.size_flags_horizontal=Control.SIZE_EXPAND_FILL
    return node

func tall(node: Control) -> Control:
    node.size_flags_vertical=Control.SIZE_EXPAND_FILL
    return node

func box(parent: Node, sep:=10, horizontal:=false) -> BoxContainer:
    var v: BoxContainer = HBoxContainer.new() if horizontal else VBoxContainer.new()
    parent.add_child(v)
    v.add_theme_constant_override("separation",sep)
    return v

func inset(parent: Node, x: int, y: int) -> MarginContainer:
    var m:=MarginContainer.new()
    parent.add_child(m)
    for side in ["left","top","right","bottom"]:
        m.add_theme_constant_override("margin_"+side,x if side in ["left","right"] else y)
    return m

func gap(parent: Node, n:=0) -> Control:
    var c:=Control.new()
    c.mouse_filter=Control.MOUSE_FILTER_IGNORE
    parent.add_child(c)
    c.custom_minimum_size=Vector2(n,n)
    return c

func rule(parent: Node, c:=LINE) -> void:
    block(parent,c).custom_minimum_size.y=1

func txt(parent: Node, value: String, pixels:=20, color:=PAPER, display:=false, wrap:=true) -> Label:
    var l:=Label.new()
    parent.add_child(l)
    l.text=value
    l.add_theme_font_override("font",serif if display else sans)
    l.add_theme_font_size_override("font_size",pixels)
    l.add_theme_constant_override("line_spacing",maxi(1,pixels/6))
    l.add_theme_color_override("font_color",color)
    l.autowrap_mode=TextServer.AUTOWRAP_WORD_SMART if wrap else TextServer.AUTOWRAP_OFF
    l.vertical_alignment=VERTICAL_ALIGNMENT_CENTER
    l.mouse_filter=Control.MOUSE_FILTER_IGNORE
    return l

func caption(parent:Node, value:String, color:=GOLD) -> Label:
    var l:=txt(parent,value.to_upper(),14,color,false,false)
    var f:=FontVariation.new()
    f.base_font=sans
    f.spacing_glyph=2
    l.add_theme_font_override("font",f)
    return l

func surface(bg:Color, edge:Color, radius:=5, x:=16, y:=11) -> StyleBoxFlat:
    var style:=StyleBoxFlat.new()
    style.bg_color=bg
    style.border_color=edge
    style.set_border_width_all(1)
    style.set_corner_radius_all(radius)
    style.content_margin_left=x
    style.content_margin_right=x
    style.content_margin_top=y
    style.content_margin_bottom=y
    return style

func plate(parent:Node, color:=DEEP, line:=LINE, pad:=18) -> PanelContainer:
    var p:=PanelContainer.new()
    parent.add_child(p)
    p.add_theme_stylebox_override("panel",surface(color,line,6,pad,pad))
    return p

func button(parent: Node, title: String, cb: Callable, kind:=0, pixels:=19, compact:=false) -> Button:
    var b:=Button.new()
    parent.add_child(b)
    b.text=title
    b.alignment=HORIZONTAL_ALIGNMENT_CENTER if compact else HORIZONTAL_ALIGNMENT_LEFT
    b.autowrap_mode=TextServer.AUTOWRAP_OFF if compact else TextServer.AUTOWRAP_WORD_SMART
    b.mouse_default_cursor_shape=Control.CURSOR_POINTING_HAND
    b.add_theme_font_size_override("font_size",pixels)
    b.custom_minimum_size.y=38 if compact else 55
    var pale:=kind==1
    var fg:=INK if pale else (SEA if kind==2 else PAPER)
    var bg:=GOLD if pale else (Color("#153a3a") if kind==2 else PANEL)
    var edge:=GOLD if pale else (Color("#498279") if kind==2 else LINE)
    var x:=12 if compact else 17
    var y:=7 if compact else 11
    for st in ["normal","hover","pressed","disabled","focus"]:
        var fill_c:=bg
        var edge_c:=edge
        var text_c:=fg
        match st:
            "hover":
                fill_c=bg.lightened(0.15)
                edge_c=GOLD
            "pressed":
                fill_c=bg.darkened(0.14)
            "focus":
                fill_c=Color.TRANSPARENT
                edge_c=GOLD
            "disabled":
                fill_c=INK
                edge_c=LINE
                text_c=MUTED
        b.add_theme_stylebox_override(st,surface(fill_c,edge_c,5,x,y))
        b.add_theme_color_override("font_color" if st=="normal" else "font_"+st+"_color",text_c)
    b.pressed.connect(cb)
    return b

func field(parent: Node, hint: String) -> LineEdit:
    var e:=LineEdit.new()
    parent.add_child(e)
    e.placeholder_text=hint
    e.context_menu_enabled=false
    e.custom_minimum_size.y=52
    e.add_theme_color_override("font_color",PAPER)
    e.add_theme_color_override("font_placeholder_color",MUTED)
    e.add_theme_stylebox_override("normal",surface(INK,LINE))
    e.add_theme_stylebox_override("focus",surface(Color.TRANSPARENT,SEA))
    return e

func portrait(parent:Node, code:String, dim:Vector2, head:=false) -> TextureRect:
    var k:=IDS.find(code)
    var pic:=TextureRect.new()
    pic.mouse_filter=Control.MOUSE_FILTER_IGNORE
    var atlas:=AtlasTexture.new()
    atlas.atlas=PORTRAITS
    var pos:=Vector2((k%4)*384,(k/4)*512)
    atlas.region=Rect2(pos+Vector2(71,4),Vector2(240,240)) if head else Rect2(pos,Vector2(384,512))
    pic.texture=atlas
    pic.expand_mode=TextureRect.EXPAND_IGNORE_SIZE
    pic.stretch_mode=TextureRect.STRETCH_KEEP_ASPECT_CENTERED
    pic.custom_minimum_size=dim
    pic.texture_filter=CanvasItem.TEXTURE_FILTER_NEAREST
    parent.add_child(pic)
    return pic

func scroll(parent: Node) -> ScrollContainer:
    var sc:=ScrollContainer.new()
    parent.add_child(sc)
    sc.horizontal_scroll_mode=ScrollContainer.SCROLL_MODE_DISABLED
    sc.follow_focus=true
    sc.get_v_scroll_bar().custom_minimum_size.x=7
    return sc

func shade(parent:Node, start:Color, end:Color,horizontal:=true) -> TextureRect:
    var tex:=GradientTexture2D.new()
    var grad:=Gradient.new()
    grad.colors=PackedColorArray([start,end])
    tex.gradient=grad
    tex.fill_from=Vector2.ZERO
    tex.fill_to=Vector2.RIGHT if horizontal else Vector2.DOWN
    var t:=TextureRect.new()
    t.texture=tex
    t.expand_mode=TextureRect.EXPAND_IGNORE_SIZE
    t.mouse_filter=Control.MOUSE_FILTER_IGNORE
    parent.add_child(t)
    fill(t)
    return t
