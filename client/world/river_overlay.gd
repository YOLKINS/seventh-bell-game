## Silent cues from one projection of the night. Everything passed here is
## already visible to this observer. No action or damage rules live here.
extends RefCounted

const GOLD := Color("ffd184")
const COLD := Color("9df3df")
const INK := Color("091d23")
const HEAT := Color("ff9266")

static func draw(o) -> void:
	var state: Dictionary = o.w.view.world
	if state.has("window"):
		_at_window(o, int(state.window))
	elif state.has("upperMark"):
		_across(o, state)
	elif state.has("load"):
		_support(o, state)
	elif state.has("gratePoint"):
		_latch(o, state)

static func _stroke(o, a: Vector2, b: Vector2, c: Color, width := 2.) -> void:
	o.draw_line(a,b,INK,width+2.,true)
	o.draw_line(a,b,c,width,true)

static func _pool(o, p: Vector2, r: float) -> void:
	o.draw_set_transform(p,0.,Vector2(1.,.42))
	o.draw_circle(Vector2.ZERO,r,Color("072a30dd"),true,-1.,true)
	o.draw_arc(Vector2.ZERO,r,0.,TAU,42,Color(COLD,.58),1.7,true)
	o.draw_set_transform(Vector2.ZERO)

static func _at_window(o, phase: int) -> void:
	var p: Vector2 = o.at(5.52,5.1)
	var r: float = o.scale_px
	if phase<0:
		for side in [-1.,1.]:
			var q: Vector2=p+Vector2(side*r*.81,0)
			_pool(o,q,.72*r)
			o._ripples(q,.69,COLD)
		return
	_pool(o,p,1.62*r)
	if phase==1:
		o._ripples(p,1.58,COLD)
	if phase<3:
		return
	# The buckle is already on the belt when the signal starts moving.
	var buckle:=p+Vector2(-.48,.05)*r
	_stroke(o,buckle-Vector2(r*.71,0),buckle+Vector2(r*.52,0),Color("9c5843"),r*.105)
	o.draw_rect(Rect2(buckle-r*Vector2(.18,.13),r*Vector2(.36,.26)),GOLD,false,2.6,true)
	_stroke(o,buckle,buckle+Vector2(.19*r,0),GOLD)
	if phase==5:
		var t:=fposmod(float(o.t),3.8)
		var origin:=p+Vector2(.38,-.45)*r
		var swing:=0. if t<1.35 else sin((t-1.35)*TAU/2.45)*.63
		var end:=origin+Vector2(swing,.54-absf(swing)*.16)*r
		_stroke(o,origin,end,GOLD)
		for offset in [-.07,0.,.07]:
			_stroke(o,end,end+Vector2(swing*.17+offset,.168)*r,HEAT)

static func _across(o, state: Dictionary) -> void:
	var top: Vector2 = o.at(3.,3.,1.32)
	var low: Vector2 = o.at(8.,6.,.24)
	var stake: Vector2 = o.at(5.,4.,1.08)
	var base: Vector2 = o.at(5.,4.)
	_stroke(o,base,stake,Color("815c46"),5.)
	if state.get("oldPost"):
		o.draw_circle(stake,6.,INK)
		o.draw_arc(stake,6.,1.,5.8,13,GOLD,1.5,true)
	if state.get("turned"):
		_stroke(o,stake,low,COLD)
		o._glimmer(stake,GOLD,.92)
		o._ripples(low,.45,COLD)
	elif state.get("upperMark"):
		_stroke(o,top,stake,GOLD)
		o._ring(low,o.scale_px*.37,COLD,.84)
		var a:=float(o.t)*.9
		o.draw_circle(top.lerp(stake,fposmod(a,1.)),3.,GOLD)

static func _support(o, state: Dictionary) -> void:
	var phase:=int(state.get("stage",0))
	if phase==0:
		return
	var p: Vector2
	if state.get("load")==1:
		p=o.at(3.5 if state.get("nearGate") else 7.,4.2,.22)
	else:
		p=o.at(5.,5.,1.12 if state.get("highRail") else .53)
	var tone:=GOLD
	if phase==2:
		tone=COLD if state.get("loadPass") else HEAT
		if not state.get("loadPass"):
			p.y+=sin(float(o.t)*4.)*.044*o.scale_px
	o._ring(p,.5*o.scale_px,tone,.82)
	_stroke(o,p-Vector2(0,.31*o.scale_px),p,tone)

static func _latch(o, state: Dictionary) -> void:
	var left: Vector2=o.at(3.,3.38,.65)
	var right: Vector2=o.at(7.,3.38,.65)
	if state.get("probeLeft") or state.get("gratePoint"):
		o._ring(left,o.scale_px*.39,GOLD,.91)
	if state.get("probeRight"):
		o._ripples(right,.45,COLD)
	if state.get("heel") or state.get("pawl"):
		var catch: Vector2=o.at(4.,4.,.19) if state.get("heel") else o.at(6.,4.,.28)
		var tongue: Vector2=o.at(5.64,3.1,1.71)
		_stroke(o,catch,tongue,COLD)
		o.draw_circle(catch,4.,GOLD)
		o._ring(tongue,o.scale_px*.38,COLD,.9)
