## Screen-space light, projected hit indicators, reflections and silent cues.
extends Control

const Ripples := preload("res://world/reflection.gd")
const RiverSigns := preload("res://world/river_overlay.gd")

const BRASS := Color("ffd184")
const SKY := Color("9df3df")
const DARK := Color(.019,.068,.094,.94)
const WARN := Color("ff9266")
const IVORY := Color("ffefc3")
var w: Control
var t := 0.
var scale_px := 0.
var glow := GradientTexture2D.new()
var font := ThemeDB.fallback_font

func _ready() -> void:
	w=get_parent()
	var gradient := Gradient.new()
	gradient.offsets=PackedFloat32Array([0.,.19,.51,1.])
	gradient.colors=PackedColorArray([Color(1.,.94,.71,.86),Color(1.,.73,.29,.35),Color(1.,.41,.02,.11),Color(1.,.42,.03,0.)])
	glow.gradient=gradient
	glow.width=128
	glow.height=128
	glow.fill=GradientTexture2D.FILL_RADIAL
	glow.fill_from=Vector2(.5,.5)
	glow.fill_to=Vector2(1.,.5)

func at(x: float, y: float, h := 0.) -> Vector2:
	return w.project(Vector3(x,h,y))

func _draw() -> void:
	if w.view.is_empty():
		return
	t=w.elapsed
	scale_px=w.pixels()
	for lamp: Vector3 in w.lamps:
		if lamp.y>2.1 and w.level()==0:
			continue
		var p: Vector2=w.project(lamp)
		var radius := scale_px*(.88+sin(t*2.3+p.y)*.044)
		draw_texture_rect(glow,Rect2(p-Vector2.ONE*radius,Vector2.ONE*radius*2.),false,Color(1.,1.,.9,.8))
		for j in 5:
			var a := fposmod(t*.48+j*.257+p.y,1.)
			var q := p+Vector2(sin(a*5.+j+t)*.21,-a*.79)*scale_px
			draw_rect(Rect2(q,Vector2(1.6,1.6)),Color(BRASS,1.-a))
	if w.morning:
		_impressions()
	elif w.is_mill:
		_mill()
	elif w.scene=="O04":
		_puddle()
	elif w.is_arena:
		_arena()
	elif w.view.get("water") in ["still","ripple"] and not w.view.world.has("window"):
		_ripples(at(6.,5.),.77,SKY)
	RiverSigns.draw(self)
	_pair_cues(w.view.world)
	_fall()
	for actor: Dictionary in w.actors.values():
		var p: Vector2 = w.project(actor.point)
		var tint := BRASS if actor.mine else SKY
		_ring(p,scale_px*.398,tint,.86)
		if actor.mine and not w.morning:
			var h := p-Vector2(0,scale_px*1.57+sin(t*2.)*2.)
			draw_polyline(PackedVector2Array([h+Vector2(-6,-4),h,h+Vector2(6,-4)]),DARK,5.,true)
			draw_polyline(PackedVector2Array([h+Vector2(-6,-4),h,h+Vector2(6,-4)]),IVORY,2.,true)
	_hints()

func _impressions() -> void:
	var desk = w.morning
	if desk.trays.has(desk.mark):
		var seal: Vector2=w.project(desk.place(desk.trays[desk.mark].slot)+Vector3(-.5,.06,.46))
		var diameter := maxf(8.,scale_px*.114)
		draw_circle(seal,diameter+1.5,DARK)
		draw_circle(seal,diameter,Color("b93626"))
		draw_circle(seal,diameter*.74,IVORY,false,1.3,true)
		draw_line(seal-Vector2(.255,.357)*diameter,seal+Vector2(.255,.357)*diameter,BRASS,2.,true)
	if not desk.trays.has(desk.focused):
		return
	var tray: Dictionary = desk.trays[desk.focused]
	var p: Vector2=w.project(desk.place(tray.slot))
	var radius := scale_px*.724
	var reach := 1.-float(desk.phase)
	var tint := SKY if desk.set_down else BRASS
	# Same readable cue with sound muted: raised relief, trace of the rim,
	# two short chalk marks and a separate wax seal for the chosen tray.
	draw_set_transform(p,0.,Vector2(1.,.67))
	draw_arc(Vector2.ZERO,radius,0.,TAU,49,tint,2.4,true)
	if desk.set_down:
		draw_arc(Vector2.ZERO,radius+4.,0.,TAU,49,IVORY,1.4,true)
	if reach>.001:
		draw_arc(Vector2.ZERO,radius*(1.48-.48*reach),0.,TAU,49,Color(tint,reach),2.,true)
	draw_set_transform(Vector2.ZERO)
	for side in [-1.,1.]:
		var tooth := Vector2(side*radius,0.)
		var delta := Vector2(0.,radius*.086)
		draw_colored_polygon(PackedVector2Array([p+tooth,p+tooth*1.18+delta,p+tooth*1.18-delta]),tint)

func _pair_cues(state: Dictionary) -> void:
	for key in ["seam","press","vibration","damp","grip","pinAt"]:
		var n := int(state.get(key,0))
		if n==0:
			continue
		var p := at(1.+n*2.,4.,.68)
		if key in ["seam","vibration"]:
			_ripples(p,.48,SKY)
		else:
			_ring(p,scale_px*.27,BRASS if key in ["grip","pinAt"] else IVORY,.96)
	if state.get("voice"):
		for side in [1,2]:
			if int(state.voice)!=side and not state.get("overlap"):
				continue
			var wave := PackedVector2Array()
			for j in 48:
				var x := float(j)/47.
				var phase := x*TAU*3.-t*4.
				var v := sin(phase)*sin(x*PI)*.103
				wave.append(at(3.+x*4.,4.,.8+v*(1. if side==1 else -1.)))
			draw_polyline(wave,SKY if side==1 else BRASS,2.1,true)
	if state.get("table"):
		for j in int(state.get("taps",0)):
			var p := at(4.54+.24*j,4.,1.17)
			draw_circle(p,4.,DARK)
			draw_circle(p,2.5,BRASS if j<2 else SKY)

func _fall() -> void:
	if w.chapter in ["B","C"]:
		return
	for i in 28:
		var progress := fposmod(t*.059+i*.37,1.)
		var p := Vector2(fposmod(i*.638+t*.014+.019*cos(i+t*1.8),1.),progress)*size
		if p.x>size.x*.18 and p.x<size.x*.84 and p.y>size.y*.21 and p.y<size.y*.88:
			continue
		draw_line(p,p+Vector2(4.*cos(i+t*2.8),2.),Color(BRASS if i%3 else WARN,.53),2.,true)

func _ring(p: Vector2, radius: float, c: Color, alpha: float) -> void:
	draw_set_transform(p,0.,Vector2(1.,.43))
	draw_arc(Vector2.ZERO,radius,0.,PI,21,Color(DARK,alpha),4.,true)
	draw_arc(Vector2.ZERO,radius,0.,PI,21,Color(c,alpha),2.,true)
	draw_set_transform(Vector2.ZERO)

func _ripples(p: Vector2, r: float, c: Color) -> void:
	for j in 4:
		var phase := fposmod(t*.47+j*.25,1.)
		draw_set_transform(p,0.,Vector2(1.,.39))
		draw_arc(Vector2.ZERO,scale_px*phase*r,j*.87,j*.87+4.62,29,Color(c,.85*(1.-phase)),1.64,true)
		draw_set_transform(Vector2.ZERO)

func _glimmer(p: Vector2, c: Color, length: float) -> void:
	for i in 21:
		var s := (i+1.)/21.
		var f := sin(i*78.3+t*3.3)+cos(t*.7+i*19.2)
		var q := p+Vector2(f*s*.145,s*length)*scale_px
		draw_line(q-Vector2((.065+f*.021)*scale_px,0),q+Vector2(.073*scale_px,0),Color(c,.81*(1.-s)),2.)

func _puddle() -> void:
	Ripples.draw(self)

func _mill() -> void:
	var p := at(4.,5.59,-.42)
	if w.level()==0 and not w.view.world.get("fieldMill"):
		if w.view.get("water")=="still":
			_glimmer(p+Vector2(0,7),IVORY,.63)
			var rag := p+Vector2(8.,15.)
			for j in 11:
				draw_rect(Rect2(rag+Vector2(1.8*j,2.3*j+sin(t+j*.71)*2.),Vector2(5,3)),Color("ce4843"))
		_ripples(p,.72,SKY)
	if is_instance_valid(w.raft):
		var q: Vector2=w.project(w.raft.position+Vector3(-.57,.19,-.37))
		var a := at(3,2.44,2.4)
		if w.level()==1 and not w.view.world.get("fieldMill"):
			draw_line(a,q,DARK,3.,true)
			draw_line(a,q,BRASS,1.3,true)
		_ripples(w.project(w.raft.position+Vector3(-.43,-.22,.58)),.57,SKY)
	if not w.view.world.get("wheel"):
		_ripples(at(-.41,4.86,-.38),.94,IVORY)
		for j in 24:
			var f := fposmod(t*1.37+j*.49,1.)
			var x := -.89-(j%6)*.102
			var q := at(x,4.73,1.89-f*f*2.26)
			draw_line(q,q+Vector2(.47,5.),Color(SKY,.51),1.3,true)

func _arena() -> void:
	var state: Dictionary = w.view.world
	for i in 7:
		_text(at(i,3.65),String.chr(65+i),IVORY)
	for j in 4:
		_text(at(6.74,j),str(j+1),IVORY)
	for x in 7:
		for y in 4:
			if state.has("danger"+String.chr(65+x)+str(y+1)):
				_tile(Vector3i(x,y,0),WARN)
	var planned := at(state.get("plan_x",w.local.x),state.get("plan_y",w.local.y))
	draw_line(at(w.local.x,w.local.y),planned,BRASS,1.6,true)
	_ring(planned,.51*scale_px,BRASS,.7)
	for x in [2,5]:
		var lock := int(state.get("lock0" if x==2 else "lock1",0))
		_text(at(x,1.)+Vector2(0.,18.),str(lock)+"/2",SKY if lock==2 else BRASS)
	_text(at(2,2)+Vector2(0.,17.),str(int(state.get("chain",0)))+"/3",IVORY)
	_text(at(3,2)+Vector2(0.,17.),str(int(state.get("pin",0)))+"/2",IVORY)

func _text(p: Vector2, s: String, color: Color) -> void:
	draw_string_outline(font,p+Vector2(-36,4),s,HORIZONTAL_ALIGNMENT_CENTER,72,14,5,DARK)
	draw_string(font,p+Vector2(-36,4),s,HORIZONTAL_ALIGNMENT_CENTER,72,14,color)

func _tile(p: Vector3i, c := SKY) -> void:
	var corners := PackedVector2Array()
	var v: Vector3 = w.position_of(p)
	for d: Vector2 in [Vector2(-1,-1),Vector2(1,-1),Vector2(1,1),Vector2(-1,1)]:
		corners.append(w.project(v+Vector3(d.x,0,d.y)*.49))
	draw_colored_polygon(corners,Color(c,.16))
	corners.append(corners[0])
	draw_polyline(corners,c,1.2,true)

func _hints() -> void:
	var mouse := get_local_mouse_position()
	var action: Dictionary=w.hit_action(mouse) if w.hovering else {}
	var hovered := ""
	if action.is_empty() and w.hovering and w.view.get("can_move"):
		var c: Vector3i=w.hit_cell(mouse)
		if c!=w.NONE:
			_tile(c)
	for item: Dictionary in w.hints:
		var p: Vector2=item.at
		var a: Dictionary=item.action
		var enabled := str(a.get("disabled","")).is_empty()
		var col := (BRASS if item.level==w.level() else SKY) if enabled else Color("9b9e99")
		var lit := a==action
		if not item.get("relief"):
			draw_line(item.foot,p,Color(DARK,.94),3.,true)
			draw_line(item.foot,p,Color(col,.77),1.,true)
			draw_circle(item.foot,2.7,col)
		draw_circle(p,15.5 if lit else 13.5,DARK,true,-1.,true)
		draw_circle(p,14.5 if lit else 12.,col,false,2. if lit else 1.,true)
		if enabled:
			var size_d := 6.+sin(2.8*t)*.9
			var gem := PackedVector2Array([p-Vector2(0,size_d),p+Vector2(size_d*.71,0),p+Vector2(0,size_d),p-Vector2(size_d*.71,0)])
			draw_colored_polygon(gem,col)
		else:
			draw_line(p-Vector2(4.,0.),p+Vector2(4.,0.),col,2.)
		if lit:
			hovered=str(a.label) if enabled else str(a.disabled)
	if not hovered.is_empty():
		var len_x := minf(font.get_string_size(hovered,HORIZONTAL_ALIGNMENT_LEFT,-1,16).x+22.,size.x-12.)
		var pos := Vector2(clampf(mouse.x-len_x*.5,6.,size.x-len_x-6.),mouse.y-56. if mouse.y>66. else mouse.y+26.)
		draw_rect(Rect2(pos,Vector2(len_x,31.)),DARK)
		draw_rect(Rect2(pos,Vector2(len_x,31.)),Color(BRASS,.8),false,1.)
		draw_string(font,pos+Vector2(11.,21.),hovered,HORIZONTAL_ALIGNMENT_LEFT,len_x-22.,16,IVORY)
