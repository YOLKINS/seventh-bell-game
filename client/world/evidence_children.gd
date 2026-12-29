## Shore landmarks. World supplies the result of each observation for this
## seat only. Do not infer the bearing from the deck or the other actor.
extends RefCounted

const CHALK := Color("f4e4bd")
const SILT := Color("523d36")
const OXIDE := Color("aa472f")
const STRAW := Color("d89c62")
const COAL := Color("29232c")
const TIN := Color("a4bbbe")
const HULL := Vector3(3.64, 0., 3.67)
const SMOKE := Vector3(7.36, 0., 3.67)

static func _light(view:Dictionary) -> Vector3:
	match int(view.world.get("fieldKidLamp",2)):
		1: return HULL + Vector3(.45,.89,0)
		3: return Vector3(5.5,1.2,4.3)
	return SMOKE + Vector3(-.45,.89,0)

static func marker(id: String, view: Dictionary) -> Variant:
	match id:
		"soot","cradleSight": return HULL + Vector3(.19,1.16,.04)
		"liftLamp","putLampBack","catchLamp","trail": return _light(view)
		"smokeGlass": return SMOKE + Vector3(-.45,.89,0)
		"childHeight","kneel","traceTurn": return Vector3(2.86,.5,6.44)
		"atRail","stoop","traceGlass": return Vector3(8.32,.47,6.44)
		"ribbon": return HULL + Vector3(-.46,1.56,0)
		"fire": return HULL + Vector3(.78,.71,.1)
		"hang0": return HULL + Vector3(.45,.89,0)
		"hang1": return HULL + Vector3(.04,.26,.16)
		"hang2": return HULL + Vector3(-.36,.93,.28)
		"patch": return Vector3(6.34,.3,5.35)
	return null

static func build(ground, view: Dictionary) -> void:
	var w: Dictionary = view.world
	var stage := int(w.fieldKids)
	_boat(ground)
	_kiln(ground)
	_pier(ground, w)
	_bracket(ground, HULL, 1.)
	_bracket(ground, SMOKE, -1.)
	var lantern := _light(view)
	ground.lamp(lantern)
	if w.get("fieldKidRibbon", 0):
		_ribbon(ground, lantern + Vector3(-.08,.31,.05))
	match int(w.get("fieldKidAid", 0)):
		1: _ribbon(ground, HULL + Vector3(0,1.42,.05))
		2: ground.lamp(HULL + Vector3(.45,.89,0), Color("ffbd66"))
		3: ground.lamp(HULL + Vector3(.45,.89,0))
	var tag := int(w.get("fieldKidTagSide", 0))
	if w.get("fieldKidShape", 0):
		var places := [Vector3(5.38,.18,5.84), lantern + Vector3(.22,.21,.15),
			HULL + Vector3(.02,.32,.16), HULL + Vector3(-.36,.93,.28),
			lantern + Vector3(-.22,.21,.15)]
		_tag(ground, places[tag], int(w.fieldKidShape))
	var look := int(w.get("fieldKidLook", 0))
	if look in [1, 3] or w.get("fieldKidTrail", 0) or w.get("fieldKidTrace", 0):
		ground.box(HULL + Vector3(.03,.46,.11),.28,.055,.05,CHALK)
		for x in [-.05,.06]:
			ground.drum(HULL + Vector3(x,1.25,.13),Vector3.BACK*.09,.039,.05,TIN,7)
			ground.beam(HULL + Vector3(x,.81,.12),HULL + Vector3(x*.68,1.21,.12),.044,COAL)
	if look in [2, 3]:
		for side in [-1.,1.]:
			var p := SMOKE + Vector3(.42,1.12,.31)
			ground.beam(p+Vector3(-.22,-.15*side,0),p+Vector3(.22,.15*side,0),.054,CHALK)
			ground.box(p+Vector3(.23,.16*side,0),.068,.126,.038,CHALK)
		ground.box(SMOKE+Vector3(.33,.52,.32),.19,.15,.08,TIN)
		ground.box(SMOKE+Vector3(.33,.52,.37),.039,.072,.03,COAL)
	_signs(ground, w, stage)

static func _boat(g) -> void:
	# Strakes converge towards the white prow. The keel stays in place
	# even when both lanterns and the board have gone elsewhere.
	for i in 4:
		var y := .27+i*.133
		var colour := CHALK.darkened(.36-i*.09)
		for side in [-1.,1.]:
			g.beam(Vector3(1.68,y,3.68+side*(.35-.062*i)),Vector3(3.24,y+.22,3.68+side*.06),.135,colour,.071)
	g.beam(Vector3(1.61,.73,3.68),Vector3(3.38,1.02,3.68),.093,CHALK,.16)
	g.beam(Vector3(3.23,.46,3.68),Vector3(3.32,1.16,3.68),.129,CHALK,.165)
	for x in [2.05,2.68]:
		g.post(Vector3(x,0,3.68),.44,.36,.15)
		g.box(Vector3(x,.31,3.68),.134,.113,.87,SILT)

static func _kiln(g) -> void:
	var p := SMOKE+Vector3(.41,0,0)
	g.box(p+Vector3.UP*.78,.49,1.56,.5,COAL)
	g.box(p+Vector3(.12,1.32,.261),.19,.28,.026,CHALK)
	g.box(p+Vector3.UP*1.59,.64,.12,.59,SILT)
	for side in [-1.,1.]:
		g.beam(p+Vector3(side*.39,1.77,0),p+Vector3(0,1.98,0),.074,TIN.darkened(.45),.67)
		g.box(p+Vector3(side*.23,1.71,.1),.062,.25,.073,COAL)

static func _bracket(g, p: Vector3, sign_x: float) -> void:
	g.post(p,1.46,.55,.19)
	g.box(p+Vector3(.26*sign_x,1.29,0),.62,.073,.11,TIN.darkened(.42))
	g.beam(p+Vector3(0,.98,0),p+Vector3(.32*sign_x,1.28,0),.062,SILT)

static func _tag(g, p: Vector3, shape: int) -> void:
	g.box(p,.35,.29,.046,STRAW)
	g.beam(p+Vector3(-.03,.11,0),p+Vector3(0,.19,-.12),.025,TIN)
	if shape == 1:
		g.beam(p+Vector3(-.093,-.094,.035),p+Vector3(.084,.087,.035),.074,COAL)
		g.box(p+Vector3(0,0,.037),.14,.075,.018,COAL)
	else:
		for side in [-1.,1.]:
			g.beam(p+Vector3(-.08,.11*side,.04),p+Vector3(.09,-.063*side,.04),.048,COAL)
		g.box(p+Vector3(-.085,0,.038),.043,.18,.027,COAL)

static func _ribbon(g, p: Vector3) -> void:
	g.box(p,.23,.091,.2,OXIDE)
	for side in [-1.,1.]:
		g.beam(p+Vector3(0,0,.1),p+Vector3(.22*side,-.31,.18),.082,OXIDE)

static func _pier(g, w: Dictionary) -> void:
	var a := Vector3(2.52,.53,6.44)
	var b := Vector3(8.5,.53,6.44)
	for p: Vector3 in [a,b]:
		g.post(p-Vector3.UP*.53,.64,.54,.132)
		g.box(p+Vector3(0,-.19,.092),.106,.035,.027,CHALK)
	if w.get("fieldKidRail", 0):
		g.arc(a,b,.19,.041,STRAW)
	else:
		g.arc(a,a+Vector3(.18,-.33,.037),.04,.041,STRAW)
	for x in [2.48,3.56,5.42,7.47,8.47]:
		for k in 8:
			var p := Vector3(x+.049*k-.22,-.09,5.38+.06*(k%3))
			var tip := p+Vector3(.05*(k-3),.55+.11*(k%4),.04)
			g.beam(p,tip,.029,Color("997639"))
			if k%3==0:
				g.box(tip,.06,.17,.055,SILT)
	if w.get("broken", 0):
		for x in [5.58,6.42]:
			g.box(Vector3(x,.043,5.99),.066,.073,.94,SILT)
			if w.get("patch", 0):
				for z in [5.68,6.31]:
					g.box(Vector3(x,.095,z),.32,.075,.105,TIN)
			else:
				g.beam(Vector3(x,.09,5.6),Vector3(x+.1,.19,5.86),.065,STRAW)
		if int(w.fieldKids)==5:
			g.drum(Vector3(6.35,.148,5.35),Vector3.UP*.28,.125,.16,TIN,9)
			g.drum(Vector3(6.35,.294,5.35),Vector3.UP*.015,.14,.14,Color("6cacb8"),9)

static func _signs(g, w: Dictionary, stage: int) -> void:
	var aim := int(w.get("fieldKidAim",0))
	var eye := int(w.get("fieldKidEye",0))
	if stage == 1 and w.get("fieldKidBefore",0):
		var x := 3. if int(w.fieldKidBefore) == 1 else 8.
		_sight(g,Vector3(x,.51,6.),Vector3(3.33,1.,3.75))
	if aim:
		var hand := Vector3(4.31 if aim == 1 else 6.69,1.64,4.84)
		g.beam(hand-Vector3(.2,.4,.03),hand,.105,OXIDE)
		g.box(hand,.177,.21,.115,STRAW)
		for k in 4:
			g.box(hand+Vector3(.044*k-.066,.12,0),.037,.12-.01*absf(k-1),.056,CHALK)
		if eye:
			_sight(g, Vector3(3. if eye == 1 else 8.,.5,6.), hand)
	var reply := int(w.get("fieldKidReply",0))
	if reply or w.get("fieldKidLesson", 0):
		var x := 7.62 if reply == 2 else 3.34
		g.arc(Vector3(x-.27,.46,6.45),Vector3(x+.27,.46,6.45),.19,.059,OXIDE)
	if w.get("fieldKidTrail", 0):
		g.arc(HULL+Vector3(.18,1.27,.14),HULL+Vector3(.57,1.27,.14),.29,.048,TIN)
	if w.get("fieldKidTrace", 0):
		_sight(g, Vector3(3.,.5,6.), HULL+Vector3(0,.45,.12))
	if stage < 3:
		return
	var path := int(w.get("fieldKidPath",0))
	if path == 1:
		g.rope_coil(Vector3(8.73,0,5.12))
	elif path == 2:
		g.beam(Vector3(2.69,.046,6.22),Vector3(1.36,.093,4.91),.07,STRAW)
		g.beam(Vector3(1.91,.08,5.46),Vector3(1.36,.093,4.91),.091,STRAW,.24)
	elif path == 3:
		var end := Vector3(7.52,.016,4.25) if w.get("fieldKidLost",0) else Vector3(3.23,.016,4.26)
		for k in 7:
			var mark := Vector3(5.28,.016,6.03).lerp(end,float(k+1)/7.)
			g.box(mark+Vector3(.15*(k%2),.012,0),.093,.021,.18,COAL)

static func _sight(g, a: Vector3, b: Vector3) -> void:
	for i in 12:
		g.beam(a.lerp(b,i/12.),a.lerp(b,(i+.52)/12.),.029,CHALK)
