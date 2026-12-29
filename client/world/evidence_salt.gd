## The salt yard and the market share the balance, the stamped tag and the
## old runners. Only the server knows which side of a rubbing this seat saw.
extends RefCounted

const TAR := Color("302632")
const WOOD := Color("945e48")
const ASH := Color("d3a575")
const SUN := Color("ffbf59")
const TIN := Color("9cb8b7")
const CREAM := Color("f6dba1")
const CHALK := Color("ffedca")
const MOSS := Color("315858")
const RUST := Color("b63e25")
const WINE := Color("762e3f")
const WATER := Color("39606a")
const DAY := Color("95e0d5")
const STOVE := Vector3(3.18, .70, 3.10)
const COLD := Vector3(7.86, .73, 3.32)
const SLOT := Vector3(5.56, .78, 3.38)
const GATE := Vector3(5.97, .75, 4.02)
const SCALES := Vector3(2.28, .74, 2.43)
const SLIP := Vector3(4.12, 1.13, 2.12)
const RACK := Vector3(7.76, 1.04, 2.04)
const CUP := Vector3(9.54, .83, 2.46)
const PIPE := Vector3(6.79, .93, 5.58)
const SLOT_WET := Vector3(8.82, .07, 6.32)
const CASE := Vector3(6.42, .79, 3.12)
const CART := Vector3(8.73, .82, 3.61)
const PILLOW := Vector3(5.33, .62, 2.71)
const PINS := Vector3(3.12, .88, 1.85)

static func marker(id: String, view: Dictionary) -> Variant:
	var w: Dictionary = view.world
	match id:
		"saltLamp", "saltHeat": return STOVE + Vector3.UP*.28
		"saltBowl": return STOVE + Vector3(1.0,.15,.17)
		"saltEdge": return COLD
		"saltFlat": return COLD + Vector3(.21,.03,.29)
		"saltTurn": return COLD + Vector3(-.8,.03,.15)
		"saltJoin", "spoon": return SLOT
		"saltSplit": return SLOT + Vector3(.64,-.18,.72)
		"saltGate": return SLIP + Vector3(-.38,.19,0)
		"saltWeigh", "saltRest": return SCALES + Vector3.UP*.23
		"saltReadDoor", "saltPutDoor": return SLIP
		"saltReadCup", "saltPutCup": return CUP
		"saltShowDoor", "saltShowCup", "papers": return SCALES + Vector3(.78,-.33,.12)
		"pledge": return Vector3(1.38,.74,3.84)
		"saltShed", "saltMarks", "saltRotate": return RACK
		"saltParallel": return RACK - Vector3.RIGHT*.86
		"saltReverse": return RACK + Vector3.RIGHT*.86
		"saltCarry", "saltPutDown": return Vector3(9.59,.44,3.48)
		"saltBrace", "saltWedge": return GATE
		"saltDeliver", "saltHelp": return Vector3(3.42,.26,5.8)
		"saltPipe", "saltListen": return PIPE + Vector3(0,.39,0)
		"saltHandle": return PIPE + Vector3(.72,-.25,.07)
		"saltPull": return PIPE + Vector3(.59,.24,0)
		"saltTap": return PIPE + Vector3(1.02,.08,.45)
		"varaKnock": return PIPE + Vector3(-.23,-.47,.45)
		"saltHatch", "saltRipple": return SLOT_WET
		"saltPalm", "saltWithdraw": return SLOT_WET + Vector3(.48,0,-.89)
		"saltSlide", "saltHang", "saltAccept": return Vector3(7.2,.15,6.91)
		"saltDrag", "saltReplace": return Vector3(8.07,.15,7.16)
		"case", "snap", "saltBuyBack": return CASE if w.get("fieldSalt") == 4 else Vector3(8.53,.45,3.62)
		"saltStamp", "saltShow": return CASE + Vector3(-1.02,.03,0)
		"saltCart": return CART
		"saltPillow": return PILLOW
		"saltRide", "return": return PILLOW + Vector3(-.95,-.27,.38)
		"saltThrow", "saltAim": return PINS
		"saltReadBor", "saltBorReply": return Vector3(3.21,.88,3.35)
		"saltAskDay", "saltFriday": return Vector3(6.84,1.,2.74)
	return null

static func build(ground, view: Dictionary) -> void:
	var w: Dictionary = view.world
	match int(w.get("fieldSalt", 0)):
		1: _hearth(ground, w)
		2:
			_gate(ground, w)
			_scales(ground, w)
			_shed(ground, w)
			_rain(ground, w)
		3: _window(ground, w)
		4: _counter(ground, w)
		5: _wagon(ground, w)

static func _bench(g, p: Vector3, wide: float, depth: float) -> void:
	for dx in [-1.,1.]:
		for dz in [-1.,1.]:
			g.box(p + Vector3((wide*.5-.09)*dx,-p.y*.5,(depth*.5-.08)*dz),.11,p.y,.11,WOOD)
	g.box(p-Vector3.UP*.072,wide,.142,depth,ASH.darkened(.25))
	g.box(p+Vector3(0,-.08,depth*.5),wide,.03,.02,ASH)

static func _cup(g, p: Vector3) -> void:
	g.drum(p+Vector3.UP*.18,Vector3.UP*.36,.145,.19,TIN)
	g.drum(p+Vector3.UP*.364,Vector3.UP*.009,.156,.156,TAR)
	for h in [.085,.29]:
		g.box(p+Vector3(.22,h,0),.18,.048,.08,ASH)
	g.box(p+Vector3(.305,.185,0),.046,.23,.08,ASH)

static func _spoon(g, p: Vector3, d: float) -> void:
	g.drum(p,Vector3.UP*.055,.125,.16,TIN)
	g.drum(p+Vector3.UP*.03,Vector3.UP*.015,.122,.122,TAR.lightened(.23))
	g.beam(p+Vector3(.11*d,0,0),p+Vector3(.74*d,.045,0),.052,TIN,.085)
	g.drum(p+Vector3(.72*d,.045,0),Vector3.UP*.06,.085,.085,ASH)

# Two semicircles with a branch straddling the join. Only the face of
# the rubbing already visible to this player gets its incised lines.
static func _petal(g, p: Vector3, d: float, cut: bool) -> void:
	for line in range(-5,6):
		var edge := sqrt(.0784-pow(float(line)*.048,2.))
		g.box(p+Vector3(d*edge*.5,0,.048*line),edge,.051,.049,SUN if cut else ASH)
	if cut:
		for angle in [-1.,1.]:
			g.beam(p+Vector3(0,.035,angle*.04),p+Vector3(.18*d,.035,angle*.16),.016,WINE,.038)
		g.beam(p+Vector3(0,.034,0),p+Vector3(.25*d,.034,0),.015,RUST,.025)

static func _hearth(g, w: Dictionary) -> void:
	var flame := int(w.get("fieldSaltFlame", 0))
	var flip := int(w.get("fieldSaltFlip", 0))
	var part := int(w.get("fieldSaltPart", 0))
	var joined := bool(w.get("fieldSaltMated", 0))
	_bench(g, Vector3(5.78,.72,3.12),5.59,1.03)
	g.box(Vector3(4.19,.73,3.22),1.32,.03,.81,WINE)
	g.box(Vector3(7.52,.74,3.19),1.83,.04,.92,MOSS)
	g.drum(STOVE-Vector3.UP*.16,Vector3.UP*.83,.28,.39,TAR)
	g.drum(STOVE+Vector3.UP*.19,Vector3.UP*.18,.46,.41,RUST)
	for n in 7:
		var a := float(n)*.9
		var ember := STOVE+Vector3(.23*sin(a),.28,.24*cos(a))
		g.drum(ember+Vector3.UP*.06,Vector3.UP*.17,.118,.075,SUN,7)
		g.beam(ember,ember+Vector3(.034,.22+float(n%3)*.11,-.056),.066,CHALK if n%2 else SUN)
	g.lamps.append(STOVE+Vector3.UP*.65)
	if flame == 2 and not joined:
		_spoon(g,STOVE+Vector3.UP*.56,1.)
	else:
		_spoon(g,Vector3(3.87,.82,3.40),1.)
	_cup(g,COLD+Vector3(.22,.04,-.38))
	_spoon(g,Vector3(7.15,.82,2.94),1.)
	for d in [-1.,1.]:
		g.post(SLOT+Vector3(.5*d,-.78,-.37),1.62,.72,.103)
		g.box(SLOT+Vector3(.47*d,.33,-.36),.19,.66,.06,MOSS)
	g.box(SLOT+Vector3(0,.76,-.36),1.19,.19,.12,WOOD)
	g.arc(STOVE+Vector3(.0,.46,.38),SLOT+Vector3(-.13,.10,.24),.05,.024,TIN)
	g.arc(SLOT+Vector3(.16,.10,.22),COLD+Vector3(.39,.29,-.33),.08 if flame else .32,.024,SUN)
	if joined:
		_petal(g,SLOT,-1.,true)
		_petal(g,SLOT,1.,true)
		g.lamps.append(SLOT+Vector3.UP*.35)
	else:
		var coin := STOVE+Vector3.UP*.59 if flame == 1 else Vector3(4.53,.82,2.91)
		_petal(g,coin,-1.,part == 1 and flame == 1)
		_petal(g,SLOT+Vector3(.19,.025,0) if flip else COLD+Vector3(-.69,.07,.09),1.,part == 2 and flip == 1)
		if part == 2:
			g.box(COLD+Vector3(.12,.055,.08),.51,.024,.48,CREAM)
			g.arc(COLD+Vector3(-.08,.09,-.04),COLD+Vector3(.25,.12,.15),.022,.028,WOOD)
	g.drum(Vector3(4.78,.88,2.8),Vector3.UP*.28,.24,.17,WOOD)
	g.drum(Vector3(4.78,1.03,2.8),Vector3.UP*.076,.19,.19,TAR)
	g.drum(Vector3(4.78,1.081,2.8),Vector3.UP*.032,.092,.092,SUN)


static func _gate(g, w: Dictionary) -> void:
	var open := int(w.get("fieldSaltBrace",0))
	var barred := bool(w.get("fieldSaltBar",0))
	for z in [1.65,3.46,4.66,6.38]:
		g.post(Vector3(5.98,0,z),1.91,.84,.22)
	for z in [1.72,4.74]:
		for n in 8:
			var p:=Vector3(6.,.52,z+.218*n)
			g.box(p,.14,1.02+.11*sin(n),.21,MOSS)
		g.box(Vector3(6.,1.,z+.74),.24,.15,1.83,WOOD)
	g.beam(Vector3(6.,1.91,3.21),Vector3(6.,1.91,4.93),.17,WOOD)
	g.lamp(Vector3(5.73,1.36,3.38))
	var end:=GATE+Vector3(-.93,.26,-.46) if open else GATE+Vector3(0.,0.,.62)
	g.beam(GATE+Vector3(.0,0.,-.59),end,.145,ASH)
	if barred:
		g.beam(GATE+Vector3(.11,.39,-.46),GATE+Vector3(.11,-.44,.46),.18,RUST)
	if open==3:
		g.box(GATE+Vector3(-.82,.08,-.46),.19,.24,.12,SUN)
	if open:
		# The dry threshold exists while there is support under the rail.
		g.box(GATE-Vector3.UP*.746,1.02,.051,.86,ASH)
	g.wall(Vector3(3.31,.0,1.38),4.76,1.75)
	g.window(Vector3(2.71,1.15,1.56))
	g.barrel(Vector3(1.14,.0,2.19))
	g.crate(Vector3(1.32,.0,3.86))
	g.drum(Vector3(1.32,.79,3.86),Vector3.UP*.064,.23,.23,SUN)
	g.post(Vector3(1.,0.,6.91),1.51)
	g.lamp(Vector3(1.,1.72,6.91))
	g.arc(Vector3(1.,1.41,6.91),Vector3(5.86,1.81,6.36),.48,.035,ASH)
	for j in 11:
		var x:=1.32+.391*j
		g.box(Vector3(x,.86-.28*sin(j*.29),6.92-.042*j),.073,.28,.036,CREAM if j%3 else WINE)
	var bucket:=int(w.get("fieldSaltBucket",0))
	var p:=Vector3(3.42,0.,5.8) if bucket==3 else Vector3(9.59,.24 if bucket else .0,3.53)
	g.drum(p+Vector3.UP*.23,Vector3.UP*.46,.23,.32,TIN)
	g.drum(p+Vector3.UP*.467,Vector3.UP*.015,.284,.284,WATER)
	g.arc(p+Vector3(-.28,.43,0),p+Vector3(.28,.43,0),-.29,.031,TAR)
	if bucket:
		g.box(p+Vector3(.19,.61,0.),.148,.194,.097,WINE)

static func _slip(g, at: Vector3, half: int, shown: bool) -> void:
	g.box(at,.44,.034,.52,CREAM)
	if shown:
		for k in 3:
			g.box(at+Vector3(.0,.024,.109*(k-1)),.325-.056*k,.015,.022,WOOD)
		g.beam(at+Vector3(-.18,.026,.193),at+Vector3(.148,.026,.122 if half==1 else .204),.017,WINE)

static func _scales(g,w: Dictionary) -> void:
	_bench(g,Vector3(2.94,.69,2.46),2.88,1.06)
	var weight:=int(w.get("fieldSaltKeys",0))
	var pivot:=SCALES+Vector3.UP*.92
	g.beam(SCALES,pivot,.092,TIN)
	g.drum(SCALES,Vector3.UP*.09,.26,.23,WOOD)
	var arm:=Vector3(.525,-.092 if weight else .09,0.)
	g.beam(pivot-arm,pivot+arm,.054,SUN)
	for d in [-1.,1.]:
		var at:Vector3=pivot+d*arm-Vector3.UP*.54
		for n in 3:
			var off:=Vector3(cos(TAU*n/3.),.0,sin(TAU*n/3.))*.22
			g.beam(at+Vector3.UP*.54,at+off,.018,ASH)
		g.drum(at,Vector3.UP*.103,.166,.251,SUN)
		if d<0.:
			g.drum(at+Vector3.UP*.153,Vector3.UP*.226,.16,.092,CREAM)
		elif weight==2:
			g.box(at+Vector3.UP*.112,.18,.2,.14,RUST)
	var keys:=pivot+arm-Vector3.UP*.46 if weight else SLIP+Vector3(.31,.1,-.04)
	for n in 3:
		var p:=keys+Vector3(.062*n,.038*n,0)
		g.drum(p,Vector3.BACK*.049,.081,.078,TIN)
		g.box(p+Vector3(.0,-.123,.0),.039,.188,.052,TIN)
		g.box(p+Vector3(.036,-.21,.0),.107,.062,.057,TIN)
	g.post(Vector3(SLIP.x,0,SLIP.z-.19),1.64,.73,.19)
	var read:=int(w.get("fieldSaltReading",0))
	g.box(SLIP+Vector3(0,.22,-.08),.72,.15,.17,WOOD)
	for j in 2:
		var shown:=bool(w.get("fieldSaltDoor" if j==0 else "fieldSaltCup",0))
		if shown:
			_slip(g,Vector3(3.18+j*.449,.714,2.71),j+1,true)
		elif j==0:
			if read==1:
				_slip(g,SLIP+Vector3(.0,.0,.14),1,true)
			else:
				g.box(SLIP,.416,.394,.04,CREAM)
	if w.get("fieldSaltBook"):
		g.drum(Vector3(3.42,.762,2.83),Vector3.UP*.068,.097,.097,RUST)

static func _runner(g,p: Vector3,dir: float,tone: Color) -> void:
	var tip:=Vector3.RIGHT*dir
	g.box(p,1.57,.143,.127,tone)
	g.box(p-Vector3.UP*.078,1.55,.033,.139,TIN)
	g.beam(p+.722*tip,p+.993*tip+Vector3.UP*.217,.124,tone)
	g.box(p+.137*tip,.097,.105,.154,TAR)
	g.beam(p-.55*tip+Vector3(0,-.05,.07),p-.43*tip+Vector3(0,.065,.07),.017,WOOD)

static func _shed(g,w: Dictionary) -> void:
	g.wall(Vector3(8.39,0.,1.32),4.16,1.78)
	for x in [6.53,10.31]:
		g.post(Vector3(x,.0,1.98),2.02)
	for n in 12:
		g.box(Vector3(6.53+n*.34,2.,1.48),.33,.094,1.41,WINE if n%2 else WINE.lightened(.15))
	g.lamp(Vector3(9.27,1.42,1.98))
	_bench(g,CUP,1.34,.98)
	var held:=int(w.get("fieldSaltReading",0))==2
	if not w.get("fieldSaltCup"):
		_slip(g,CUP+Vector3(.0,.024,.13),2,held)
	_cup(g,CUP+Vector3(0,.36 if held else .03,-.09))
	for i in 2:
		g.box(RACK+Vector3(-.61+1.16*i,.0,-.119),.079,1.29,.096,WOOD)
		for y in [.0,-.41]:
			g.box(RACK+Vector3(-.61+1.16*i,y-.106,.0),.085,.057,.43,TIN)
	var turn:=int(w.get("fieldSaltTurn",0))
	var track:=int(w.get("fieldSaltTrack",0))
	var hook:=bool(w.get("fieldSaltHook",0))
	for j in 2:
		if track==1 or (hook and j==1):
			_runner(g,Vector3(7.74,.176,6.87+.31*j),1.,ASH)
		else:
			_runner(g,RACK-Vector3.UP*.41*j,1.,ASH)
		if turn>0:
			_runner(g,RACK+Vector3(0,.53-.22*j,.073),-1. if turn==2 and j==1 else 1.,CREAM)
		if track>0 or (hook and j==1):
			g.beam(Vector3(8.07+.23*j,.036,6.6),Vector3(7.46+.26*j,.036,7.97),.075,WATER)
	if w.get("fieldSaltProof"):
		g.box(RACK+Vector3(.0,.215,.21),.26,.33,.035,CREAM)
	if w.get("fieldSaltCase"):
		g.box(Vector3(8.53,.16,3.62),.51,.31,.39,TIN)
		g.box(Vector3(8.53,.18,3.82),.115,.14,.052,SUN)

static func _rain(g,w: Dictionary) -> void:
	g.drum(PIPE-Vector3.UP*.033,Vector3.UP*2.23,.26,.19,TAR)
	for y in [-.58,.13,.81]:
		g.drum(PIPE+Vector3.UP*y,Vector3.UP*.077,.27,.25,TIN)
	var iron:=PIPE+Vector3(.12,.23,.0)
	g.beam(iron,iron+Vector3(.81,-.211 if w.get("fieldSaltTube") else .0,.0),.092,TIN)
	g.arc(PIPE+Vector3(.19,-.21,0.),PIPE+Vector3(.76,-.21,0.),.21,.055,SUN)
	if w.get("fieldSaltTrial"):
		for j in 2:
			g.box(iron+Vector3(.37+j*.15,0.,.064),.043,.24-.12*j,.035,CREAM)
	g.box(PIPE+Vector3(-.21 if w.get("fieldSaltBolt") else .08,-.48,.22),1.09,.112,.09,SUN)
	for j in 2:
		g.barrel(Vector3(9.88,.0,5.32+j*.79))
		g.beam(Vector3(8.63+.57*j,-.48,5.15),Vector3(8.63+.57*j,.23,6.78),.092,WOOD)
	for j in 6:
		g.box(Vector3(8.915,.191-.121*j,6.68-.25*j),.66,.069,.085,ASH)
	g.box(Vector3(8.98,-.22,5.51),.96,.059,1.94,WATER)
	if not w.get("fieldSaltRipple"):
		for j in 2:
			var p:=Vector3(8.64,-.157,5.39+.39*j)
			g.arc(p,p+Vector3.RIGHT*.29,.061,.036,TIN)
	else:
		for j in 3:
			g.drum(Vector3(8.95,-.116,5.55),Vector3.UP*.033,.17+.115*j,.17+.115*j,DAY,16,false)
		g.arc(SLOT_WET-Vector3.RIGHT*.21,SLOT_WET+Vector3.RIGHT*.21,-.174,.042,SUN)
		if w.get("fieldSaltPalm"):
			g.beam(Vector3(8.1,.06,6.34),Vector3(8.61,.12,6.05),.122,ASH)
	g.lantern_post(Vector3(9.94,.0,7.8))

static func _counter(g,w: Dictionary) -> void:
	_bench(g,CASE-Vector3.RIGHT*.56,2.26,1.13)
	var item:=int(w.get("fieldSaltCase",0))
	var show:=bool(w.get("fieldSaltShow",0))
	var opened:=bool(w.get("fieldSaltOpen",0)) or show
	var stamp:=bool(w.get("fieldSaltStamp",0)) or show
	var paper:=CASE-Vector3.RIGHT*1.03
	g.box(paper,.82,.058,.79,CREAM)
	for j in 2:
		var p:=paper+Vector3(-.16+j*.32,.051,.0)
		g.drum(p,Vector3.UP*.032,.048,.048,TAR)
		if j==1 and stamp:
			g.arc(p+Vector3(-.068,.032,.0),p+Vector3(.052,.032,.04),-.05,.038,RUST)
	if item==3:
		for j in 3:
			g.beam(CASE+Vector3(.258,.037,.33),CASE+Vector3(-.24,.062,-.026*j),.065,ASH)
		return
	g.box(CASE+Vector3.UP*.126,.772,.242,.51,TIN)
	g.box(CASE+Vector3.UP*.251,.66,.035,.391,TAR)
	if opened and item==1:
		g.box(CASE+Vector3(0,.456,-.224),.77,.42,.071,TIN)
		for j in 2:
			g.box(CASE+Vector3(.12-j*.24,.279,.046),.069,.052,.26-.119*j,RUST)
	else:
		g.box(CASE+Vector3.UP*.296,.78,.139,.516,MOSS)
		g.box(CASE+Vector3(0,.235,.268),.14,.139,.051,SUN)
		if item==2:
			g.drum(CASE+Vector3.UP*.419,Vector3.UP*.075,.17,.17,SUN)

static func _wagon(g,w: Dictionary) -> void:
	var closed:=int(w.get("fieldSaltBucket",0))==3
	for z in [-.58,.58]:
		for x in [-.57,.57]:
			var p:=CART+Vector3(x,-.44,z)
			g.drum(p,Vector3.BACK*.17,.387,.387,WOOD,12,false)
			for j in 4:
				var off:=Vector3(.377*cos(PI*.25*j),.377*sin(PI*.25*j),0.)
				g.beam(p-off,p+off,.067,ASH)
			g.drum(p,Vector3.BACK*.194,.084,.084,TIN)
	g.box(CART-Vector3.UP*.27,1.92,.134,1.12,WOOD)
	for j in 3:
		var p:=CART+Vector3(-.573+.581*j,.0,0.)
		g.box(p,.55,.456,.874,MOSS if j==1 else WINE)
		g.box(p,.064,.464,.895,ASH)
		g.box(p,.562,.471,.067,CREAM)
		if closed:g.drum(p+Vector3.UP*.26,Vector3.UP*.082,.096,.096,RUST)
		elif w.get("fieldSaltCart"):
			g.box(p+Vector3.UP*.28,.26,.127,.437,CREAM)
			g.drum(p+Vector3.UP*.359,Vector3.UP*.024,.098,.098,SUN)
	if w.get("fieldSaltCart") and closed:
		g.arc(CART+Vector3(-.94,-.241,.581),CART+Vector3(-.291,-.241,.594),.19,.045,ASH)
		g.box(CART+Vector3(-.685,-.415,.619),.212,.145,.036,CREAM)

static func _window(g,w: Dictionary) -> void:
	var pos:=PILLOW+Vector3(.0,.0,-.42 if w.get("fieldSaltRide") else .19)
	_bench(g,pos-Vector3.UP*.176,1.81,.848)
	if w.get("fieldSaltPresent"):
		for j in 2:
			_runner(g,pos+Vector3(.0,-.482,-.334+.659*j),1. if j else -1.,ASH)
	g.box(pos,1.656,.258,.811,WINE)
	for d in [-1.,1.]:
		g.box(pos+Vector3(d*.578,.129,0.),.061,.054,.71,TAR)
	if w.get("fieldSaltPillow"):
		for d in [-1.,1.]:
			_spoon(g,pos+Vector3(0.,.21,d*.11),d)
	elif w.get("fieldSaltPresent"):
		g.drum(pos+Vector3.UP*.28,Vector3.RIGHT*.72,.145,.148,ASH)
	g.box(PINS-Vector3.UP*.09,1.47,.138,.71,WOOD)
	var game:=int(w.get("fieldSaltGame",0))
	for j in 5:
		var p:=PINS+Vector3(-.51+.249*j,.0,.109*sin(3.34*j))
		if game==0 or (j==2 and game==1):
			var h:=.51 if j==2 else .29
			g.drum(p+Vector3.UP*h*.5,Vector3.UP*h,.071,.079,CREAM)
		else:
			g.drum(p+Vector3(.0,-.79,.55+.823*float(j%2)),Vector3.BACK*.33,.071,.071,ASH)
	if w.get("fieldSaltTag"):
		g.drum(Vector3(4.207,1.034,1.762),Vector3.BACK*.09,.152,.154,SUN)
	if w.get("fieldSaltBucket"):
		g.arc(pos-Vector3.RIGHT*.78,pos+Vector3.RIGHT*.78,-.62,.057,ASH)
	if w.get("fieldSaltLoop"):
		g.arc(Vector3(6.13,1.33,1.941),Vector3(6.61,1.31,1.94),.51,.061,ASH)
	if w.get("fieldSaltBook"):
		var sign:=Vector3(6.84,1.,2.12)
		g.post(sign-Vector3.UP,1.32)
		g.box(sign,.69,.42,.052,DAY if w.get("fieldSaltFriday") else ASH)
		if w.get("fieldSaltAskDay"):
			g.box(sign+Vector3(.0,-.186,.037),.56,.046,.026,CREAM)
		if w.get("fieldSaltFriday"):
			for j in 2:
				g.box(sign+Vector3(-.113+.226*j,.0,.037),.054,.227,.035,TAR)
