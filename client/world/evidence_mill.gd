## Each projection adds only the half of the mill observed from this deck.
## The positions are hardware and water, not walkable points. Approaches and
## the result of each probe come from the Go view.
extends RefCounted

const T := preload("res://world/timber.gd")
const RED := Color("c84b32")
const FOAM := Color("8cd3d3")
const COOL := Color("508ca3")
const FLAX := Color("f5d6a3")
const PEG := Vector3(4.,.36,5.59)
const POST := Vector3(6.4,.34,5.18)
const FIRST := Vector3(4.12,-.24,6.38)
const SECOND := Vector3(6.5,-.24,6.25)
const WINCH := Vector3(3.,2.4,2.38)
const ROD := Vector3(5.29,.24,3.36)
const SLOT := Vector3(6.26,.58,3.92)
const LANTERN := Vector3(6.17,2.31,3.13)
const DIAL := Vector3(5.99,.72,1.29)
const LOOK := Vector3(7.66,-.26,5.28)

static func _tag(side: int) -> Vector3:
	match side:
		2: return Vector3(2.19,2.32,3.46)
		3: return Vector3(1.5,.76,5.78)
		6: return Vector3(4.45,.92,4.13)
	return Vector3(4.05,.75,1.33)

static func marker(id: String, view: Dictionary) -> Variant:
	var side := int(view.world.get("fieldMill",0))
	var rider := side == 6
	match id:
		"winch","pull","strain","haul","feelBrake": return WINCH
		"test","dryPull","lever","testBridge","bridge": return WINCH+Vector3.RIGHT
		"wheel": return WINCH+Vector3.RIGHT*2.
		"slack": return WINCH+Vector3(-.31,-.28,.67)
		"testRod","tryStop","stop": return ROD
		"hook0": return PEG-Vector3(.28,.09,0)
		"hook1": return PEG+Vector3(.29,-.07,.08)
		"tapIron": return PEG
		"feelTow": return PEG-Vector3(.54,.13,.13)
		"ghost": return SECOND if rider else FIRST
		"ripples": return (SECOND if rider else FIRST)-Vector3(.86,0,-.29)
		"chip": return Vector3(2.68,-.19,6.17)
		"millSign1","millSign2": return _tag(side)
		"lamp0","lamp1","lamp2": return LANTERN+Vector3.DOWN*.83*float(id.right(1))
		"watchLight","slit": return SLOT
		"tilt0": return SLOT+Vector3(-.44,.27,.12)
		"tilt1": return SLOT+Vector3(.43,.02,.12)
		"ride","cast": return Vector3(5.06,-.07,5.12)
		"grip","unhook": return POST
		"floatChip": return Vector3(7.4,-.26,5.78)
		"drive","windBack": return Vector3(5.29,.77,.88)
		"gate0","gate1","gate2": return DIAL+Vector3(.35*(float(id.right(1))-1.),.17,.08)
		"look","stay","skim": return LOOK
		"isolate": return Vector3(7.36,.38,4.21)
		"cage": return Vector3(9.99,.78,5.53)
		"hatch": return Vector3(5.03,.44,8.19)
	return null

static func build(ground, view: Dictionary) -> void:
	var w: Dictionary = view.world
	var side := int(w.get("fieldMill",0))
	# The safety net remains after the chain is released.
	var dip := .39 if w.get("fieldNet") else .12
	var a := Vector3(6.86,.15,6.94)
	var b := Vector3(8.62,.17,6.14)
	for end: Vector3 in [a,b]:
		ground.post(end,.24,.8,.13)
	for j in 4:
		var delta := Vector3(0,-.09*j,-.15*j)
		ground.arc(a+delta,b+delta,dip,.024,T.ROPE)
	for j in 8:
		var t := float(j)/8.
		var p := a.lerp(b,t)-Vector3.UP*dip*4.*t*(1.-t)
		ground.beam(p,p+Vector3(.16,-.26,-.5),.019,T.ROPE)
	if side in [1,3]:
		ground.beam(Vector3(1.18,.09,4.26),Vector3(.83,1.31,5.48),.057,T.WOOD)
		ground.beam(Vector3(.83,1.31,5.48),Vector3(.74,1.15,5.35),.061,T.SILVER)
	if side == 3:
		_tow_end(ground,w)
	if side in [4,5]:
		_slot(ground,w,side)
	if side == 6 and w.has("fieldCircles"):
		_below(ground,w,SECOND,POST,Vector3(5.28,.46,4.42))
		if w.get("fieldGrip"):
			ground.arc(Vector3(5.06,-.05,4.96),POST,.055,.06,FLAX)
			ground.beam(Vector3(5.,.57,4.44),POST,.071,T.WOOD)
		match int(w.get("fieldFloat",0)):
			1: _chip(ground,Vector3(5.67,-.19,5.53))
			2: _chip(ground,Vector3(8.44,-.19,5.19))
			3: _chip(ground,Vector3(7.36,-.15,6.44))
	if side == 7:
		_gauge(ground,w)
	if side == 8:
		_cove(ground,w)
	if side in [3,6,7] and w.has("fieldSignal"):
		_sign(ground,_tag(side),int(w.fieldSignal))

static func gallery(upper, view: Dictionary) -> void:
	var w: Dictionary = view.world
	var side := int(w.get("fieldMill",0))
	if side in [1,2,4,6,8]:
		# A flat brake belt, a toothed line and a twisted hauling cable.
		upper.beam(WINCH+Vector3(2.,.1,.08),Vector3(4.69,2.09,2.97),.05,RED,.168)
		for i in 5:
			upper.box(WINCH+Vector3(1.+i*.052,-i*.094,.21+i*.076),.17,.047,.071,T.SILVER)
		upper.arc(WINCH,Vector3(2.23,1.86,3.82),.12,.063,T.ROPE)
	if side == 2:
		_balance(upper,w)
		if w.has("fieldSignal"):
			_sign(upper,_tag(side),int(w.fieldSignal))
	if side == 4:
		var at := WINCH+Vector3(.65,.22,.89)
		upper.box(at,.52,1.13,.13,T.BEAM)
		for i in 3:
			upper.box(at+Vector3(.18,(i-1)*.39,.08),.16,.048,.03,FLAX)
		upper.box(at+Vector3(-.06,(int(w.fieldStage)-1)*.39,.13),.22,.28,.16,T.BRASS)

static func _sign(deck, p: Vector3, knots: int) -> void:
	deck.beam(p+Vector3.DOWN*.82,p+Vector3.UP*.08,.043,T.WOOD)
	deck.arc(p,p+Vector3(.57,.04,0),.09,.036,T.ROPE)
	for i in knots:
		var knot := p+Vector3(.18+i*.24,-.08,0)
		deck.drum(knot,Vector3.RIGHT*.117,.09,.09,FLAX,8)
		deck.beam(knot,knot+Vector3(-.04,-.21,.14),.085,RED)

static func _balance(deck,w: Dictionary) -> void:
	var p := WINCH+Vector3(.21,-.36,1.14)
	deck.beam(WINCH,p,.122,T.BEAM)
	deck.box(p,1.34,.96,.11,T.BEAM)
	for j in [-1.,1.]:
		deck.beam(p+Vector3(.08*j,.03,.071),p+Vector3(.57*j,-.41,.071),.043,T.SILVER)
	for i in 3:
		deck.box(p+Vector3(-.23-i*.11,-.1-i*.103,.084),.032,.116,.032,T.LIGHT)
	var bob := p+Vector3([0.,-.43,.43][int(w.get("fieldBob",0))],-.32,.147)
	deck.beam(p+Vector3(0,.46,.148),bob,.046,FLAX)
	deck.drum(bob,Vector3.UP*.185,.10,.03,T.BRASS,7)
	for j in 2:
		deck.box(p+Vector3(.47,.23+j*.12,.07),.32,.04,.028,T.SILVER)
	deck.arc(p+Vector3(.5,.24,.086),Vector3(3.81,.48,4.11),.03 if int(w.fieldStage)>=3 else .28,.053,T.ROPE)

static func _rings(deck,p: Vector3,radius: float) -> void:
	for i in 19:
		if i in [2,8,9,15]:
			continue
		var a := TAU*i/19.
		var b := TAU*(i+1)/19.
		deck.beam(p+Vector3(cos(a),0,sin(a))*radius,p+Vector3(cos(b),0,sin(b))*radius,.024,FOAM)

static func _chip(deck,p: Vector3) -> void:
	deck.beam(p-Vector3(.15,0,.06),p+Vector3(.15,.015,.06),.054,FLAX,.122)
	deck.box(p,.074,.093,.154,RED)

static func _below(deck,w: Dictionary,reflection: Vector3,peg: Vector3,handle: Vector3) -> void:
	if w.get("fieldCircles"):
		_rings(deck,reflection,.44)
		_rings(deck,reflection,.78)
		for j in 4:
			deck.box(reflection+Vector3(.127*sin(j*4.),0,(j-1.5)*.12),.22,.024,.067,T.LIGHT)
	else:
		# The old post is a torn image on the surface. It casts no light.
		for j in range(8):
			deck.box(reflection+Vector3(.025*sin(j*2.),.0,(j-2)*.108),.18,.03,.087,COOL)
		deck.box(reflection+Vector3(.08,.04,.34),.37,.096,.36,T.LIGHT)
		deck.box(reflection+Vector3(.08,.02,.57),.44,.069,.076,FLAX)
		deck.beam(reflection+Vector3(.03,.083,.05),reflection+Vector3(.47,.081,-.17),.077,RED,.13)
		deck.box(reflection+Vector3(.48,.076,-.11),.122,.053,.246,FLAX)
	deck.drum(peg,Vector3.UP*.06,.187,.162,T.SILVER,10)
	deck.box(peg+Vector3(.021,.049,0),.046,.056,.274,T.TAR)
	if w.get("fieldPole") and not w.get("fieldGrip"):
		var end := reflection if int(w.fieldPole)==1 else peg
		deck.beam(handle,end,.063,T.WOOD)
		deck.beam(end,end+Vector3(.16,.16,-.09),.065,T.SILVER)

static func _tow_end(deck,w: Dictionary) -> void:
	_below(deck,w,FIRST,PEG,Vector3(2.28,.59,5.12))
	var wrap := int(w.get("fieldWrap",0))
	var slack := .19 if int(w.fieldStage)<3 else .046
	var nose := Vector3(float(w.get("raft",2))+.48,-.05,5.27)
	if wrap:
		var side := -1. if wrap == 1 else 1.
		var loop := PEG+Vector3(.245*side,-.12,.142)
		deck.arc(nose,loop,slack,.058,FLAX)
		deck.arc(loop,Vector3(4.43,.21,4.24),slack,.058,T.ROPE)
		deck.beam(Vector3(2.34,.52,5.1),loop,.063,T.WOOD)
		deck.box(loop,.119,.169,.187,RED)
	elif int(w.fieldStage) == 1:
		for dir in [-1.,1.]:
			deck.arc(nose+Vector3(dir*.16,0,0),nose+Vector3(0,-.04,.47),.043,.045,T.ROPE)
	if w.get("cover"):
		deck.arc(PEG+Vector3(.21,-.04,.23),PEG+Vector3(.23,-.04,-.3),.08,.046,T.LIGHT)
	match int(w.get("fieldChip",0)):
		1: _chip(deck,Vector3(4.72,-.14,5.79))
		2: _chip(deck,Vector3(3.76,-.14,5.93))

static func _slot(deck,w: Dictionary,side: int) -> void:
	var lamp := LANTERN+Vector3.DOWN*.83*(int(w.fieldGlow)-1)
	var hook := LANTERN+Vector3.UP*.56
	deck.beam(hook,Vector3(5.,2.69,2.36),.084,T.BEAM)
	deck.beam(hook,lamp+Vector3.UP*.31,.033,FLAX)
	deck.lamp(lamp)
	deck.box(SLOT,1.63,.77,.15,T.TAR)
	for i in [-1.,1.]:
		deck.box(SLOT+Vector3(0,.29*i,.13),1.68,.21,.23,T.WOOD)
		deck.box(SLOT+Vector3(.79*i,-.09,.08),.096,1.25,.21,T.BEAM)
	var gap := SLOT+Vector3(0,0,.105)
	var band := gap+Vector3(0,[.29,.0,-.29][int(w.fieldGlow)-1],.152)
	deck.box(band,1.39,.057,.03,FLAX)
	if side == 5:
		var bar := ROD+Vector3(.0,.0,[.0,.34,.59][int(w.fieldStage)])
		deck.drum(bar,Vector3.BACK*.42,.076,.076,T.BRASS)
		deck.drum(bar+Vector3.BACK*.2,Vector3.BACK*.08,.118,.118,T.SILVER)
		var span := .48 if w.get("fieldSlit") else .083
		deck.beam(gap+Vector3(-.44,.17,.21),gap+Vector3(-.44+span,-.17,.21),.062,T.SILVER)
		if int(w.get("fieldSeen",0)) == 2 and w.get("fieldSlit"):
			for i in 4:
				deck.box(gap+Vector3(.12+i*.127,.0,.16),.119,.33,.096,T.WET)
			deck.box(gap+Vector3(.32,.07,.225),.56,.069,.049,T.BRASS)
	else:
		if w.get("fieldFingers"):
			var up := 1. if int(w.fieldFingers)==2 else -1.
			for i in [-1.,1.]:
				deck.beam(gap+Vector3(.35+i*.069,-.159*up,.18),gap+Vector3(.29+i*.069,.131*up,.18),.077,FLAX)
		if w.get("fieldSlit"):
			for i in [-1.,1.]:
				deck.beam(gap+Vector3(0,.22,.19),gap+Vector3(.23*i,-.03,.21),.056,RED)
			if int(w.get("fieldSeen",0)) == 1:
				deck.box(gap+Vector3(0,.015,.26),.09,.17,.09,COOL)
				deck.box(gap+Vector3(.057,-.075,.26),.22,.085,.105,FOAM)
	if w.get("fieldMatched"):
		for i in 2:
			deck.box(gap+Vector3(-.58+i*.071,-.23,.19),.031,.125,.032,T.LIGHT)

static func _gauge(deck,w: Dictionary) -> void:
	deck.beam(DIAL+Vector3.DOWN*.94,DIAL,.14,T.BEAM)
	deck.drum(DIAL,Vector3.BACK*.11,.45,.43,T.BRASS,18)
	deck.drum(DIAL+Vector3.BACK*.07,Vector3.BACK*.11,.39,.38,T.TAR,18)
	for i in 3:
		var mark := DIAL+Vector3(.28*(i-1),.31-.16*absf(i-1.),.14)
		deck.box(mark,.096,.112,.043,T.BRASS if i==1 else T.SILVER)
		if i+1==int(w.get("fieldGauge",0)):
			deck.beam(DIAL+Vector3(0,-.19,.16),mark,.054,T.LIGHT)
	if w.get("fieldDrive"):
		deck.arc(DIAL+Vector3.DOWN*.34,Vector3(5.26,.75,.93),.18,.056,T.SILVER)

static func _cove(deck,w: Dictionary) -> void:
	# Bay shutter slides out of the channel. The wake turns before it fades.
	deck.box(Vector3(7.36,.19,4.21),.114,.82,.124,T.BEAM)
	var base := Vector3(7.37,-.07 if w.get("fieldBay") else .47,4.71)
	for i in 3:
		deck.box(base+Vector3.UP*(i-1)*.151,.113,.143,1.11,T.WET)
	deck.box(base+Vector3.UP*.208,.167,.067,1.18,T.BRASS)
	if w.get("fieldReflection"):
		for j in 3:
			deck.box(LOOK+Vector3(.53+.218*j,.106,-.086+.078*(j%2)),.129,.025,.073,FLAX)
	if int(w.get("fieldReflection",0)) == 2:
		for j in 3:
			_rings(deck,LOOK+Vector3(-.23*j,0,.29*j),.14+j*.112)
