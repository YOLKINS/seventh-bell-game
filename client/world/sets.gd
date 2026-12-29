## Production sets, indexed by published scene and public prop states.
extends "res://world/timber.gd"

const RISE := 1.78
const COPPER := Color("a55c31")
const STONE := Color("535963")
const GREEN := Color("536436")
const RED := Color("ae3525")
const TEAL := Color("58ced4")

# A private working copy of one public floor. Keep a separate handle for each packed array.
# The ornament stream must start exactly where the floor generator stopped.
func working_copy():
	var copy := new()
	copy._verts = _verts.duplicate()
	copy._indices = _indices.duplicate()
	copy._tones = _tones.duplicate()
	copy.lamps = lamps.duplicate()
	copy.rng.state = rng.state
	return copy

static func at(x: float, y: float, z := 0.) -> Vector3:
	return Vector3(x,z*RISE,y)

func floorboards(deck: Array, level: int, scene: String) -> void:
	var stone := scene.left(1) in ["C","B"]
	var pines := scene.begins_with("R")
	var cells := {}
	for c: Dictionary in deck:
		if int(c.z)==level:
			cells[Vector2i(c.x,c.y)]=true
	for xy: Vector2i in cells:
		var p := at(xy.x,xy.y,level)
		if stone:
			var tone := STONE.lerp(WET,rng.randf()).darkened(rng.randf_range(-.15,.22))
			box(p-Vector3.UP*.23,.999,.4,.999,TAR)
			box(p-Vector3.UP*.07,.983,.13,.983,tone)
			box(p-Vector3(0,0,.47),.962,.01,.02,SILVER.darkened(.31))
			for i in 5:
				box(p+Vector3(rng.randf_range(-.38,.38),.0,rng.randf_range(-.44,.44)),rng.randf_range(.04,.16),.002,.024,tone.lightened(.10))
		else:
			var tone := PLANK.lerp(WET,rng.randf())
			if pines:
				tone = tone.lerp(GREEN,.27)
			tile(p, tone)
		for off in [Vector2i.RIGHT,Vector2i.DOWN,Vector2i.UP,Vector2i.LEFT]:
			if cells.has(xy+off):
				continue
			var edge := p + Vector3(off.x,0,off.y)*.46
			box(edge-Vector3.UP*.21,.146+absf(off.y)*.9,.25,.146+absf(off.x)*.9,STONE if stone else BEAM)
			if (xy.x+xy.y)%2==0:
				var pos := edge+Vector3(off.y,0,-off.x)*.42
				post(pos,.23 if not stone else .07,.72+p.y,.21)
				if level==1:
					beam(pos-Vector3.UP*.36,pos+Vector3(-off.x,-1.,-off.y),.14,BEAM)

func wall(p: Vector3, w: float, h: float) -> void:
	for i in int(h/.18):
		box(p+Vector3.UP*(.08+i*.18),w,.171,.23,BOARD.lerp(WOOD,rng.randf()))
		box(p+Vector3(0,.16+i*.18,.128),w,.019,.038,BEAM)
	for s in [-1,1]:
		post(p+Vector3(s*(w*.5-.09),0,.1),h+.11,.65,.22)
	box(p+Vector3.UP*h,w+.23,.15,.51,WET)

func window(p: Vector3) -> void:
	box(p,.81,.89,.23,TAR)
	box(p+Vector3.BACK*.125,.68,.73,.03,BRASS)
	for i in [-1,1]:
		box(p+Vector3(.107*i,0,.149),.045,.77,.049,BEAM)
		box(p+Vector3(0,.198*i,.15),.693,.042,.049,BEAM)
	box(p+Vector3(0,-.46,.09),1.,.094,.42,WOOD)

func lantern_post(p: Vector3, h := 1.72, col := LIGHT) -> void:
	post(p,h,.76,.15)
	beam(p+Vector3.UP*h,p+Vector3(.58,h,0),.077,WOOD)
	beam(p+Vector3.UP*(h-.35),p+Vector3(.33,h,0),.074,BEAM)
	lamp(p+Vector3(.5,h-.4,0),col)

func ladder(p: Vector3) -> void:
	for i in [-1,1]:
		beam(p+Vector3(i*.34,0,.45), p+Vector3(i*.34,RISE+.29,-.22),.08,WOOD)
	for i in 8:
		box(p+Vector3(0,.07+i*.25,.44-i*.082),.77,.084,.15,ROPE)

func crank(p: Vector3, n: int) -> void:
	for i in [-1,1]:
		box(p+Vector3(i*.19,.28,0),.107,.56,.28,BEAM)
		drum(p+Vector3(.23*i,.62,0),Vector3.RIGHT*.092,.263,.263,COPPER)
	drum(p+Vector3.UP*.62,Vector3.RIGHT*.437,.161,.161,ROPE)
	for i in 5:
		drum(p+Vector3(.055*i-.12,.62,0),Vector3.RIGHT*.018,.172,.172,BEAM,8,false)
	beam(p+Vector3(.32,.61,0),p+Vector3(.32,.79,.27),.041,IRON)
	box(p+Vector3(.365,.79,.27),.177,.077,.077,BRASS)
	for i in n:
		box(p+Vector3(.063*i-.03*(n-1),.09,.16),.026,.111,.061,LIGHT)

func gallery(w: Dictionary) -> void:
	for i in 3:
		crank(at(3+i,2.38,1),i+1)
	arc(at(5,2.44,1)+Vector3.UP*.62,Vector3(-.28,1.2,4.11),.13,.031,ROPE)
	arc(at(4,2.45,1)+Vector3.UP*.62,Vector3(5.,.4,3.85),.055,.029,ROPE)
	for x in [1,3,5,7,9]:
		post(at(x,.6,1),.68,2.52)
		if x<9:
			arc(at(x,.6,1)+Vector3.UP*.60,at(x+2,.6,1)+Vector3.UP*.6,.13,.055,ROPE)
	lantern_post(at(2.01,.78,1))
	if not w.get("bridge",0):
		for i in 5:
			box(Vector3(2.51+i*.074,RISE+i*.12,4),.124,.121,.95,WOOD)
	if not w.get("land",0):
		box(at(8,2,1)+Vector3.UP*.06,.91,.13,.72,BEAM)
		box(at(8,2,1)+Vector3.UP*.14,.11,.07,.72,IRON)

func mill(w: Dictionary) -> void:
	ladder(at(1,1))
	if w.get("bridge",0):
		ladder(at(5,4))
	if w.get("land",0):
		ladder(at(8,2))
	crank(at(5.25,.74),1)
	post(at(4.,5.59),.39,.59,.28)
	post(at(6.4,5.18),.32,.59,.26)
	box(at(4.,5.59)+Vector3.UP*.32,.323,.066,.323,SILVER)
	rope_coil(at(1,5.6))
	lantern_post(at(.72,6.79))
	lantern_post(at(9.76,3.68))
	barrel(at(1,7.55))
	barrel(at(10.11,1.12))
	wall(at(9.58,.34),2.3,1.65)
	window(Vector3(9.56,.97,.58))
	if not w.get("gate",0):
		wall(at(5,8),1.04,.83)
		box(Vector3(5.03,.44,8.19),.9,.092,.086,IRON)
	if not w.get("cage",0):
		crate(at(9.99,5.53),.86)
		beam(at(9.99,5.53),Vector3(9.99,1.64,5.53),.04,ROPE)
		post(at(10.51,5.53),1.72)
		box(Vector3(10.27,1.72,5.53),.84,.125,.145,BEAM)
	if not w.get("cover",0):
		box(Vector3(5.29,.23,3),.44,.44,.89,IRON)
	else:
		beam(Vector3(5.3,.15,2.5),Vector3(5.3,.44,3.55),.09,BRASS)
	box(Vector3(-.18,.98,4.10),.37,2.88,.27,BEAM)

func wheel() -> void:
	const R := 1.55
	drum(Vector3.ZERO,Vector3.BACK*1.15,.17,.17,IRON)
	drum(Vector3.BACK*.59,Vector3.BACK*.06,.113,.113,BRASS)
	for i in 24:
		var a := i*TAU/24.
		var b := (i+1)*TAU/24.
		var v := Vector3(cos(a),sin(a),0)
		var u := Vector3(cos(b),sin(b),0)
		for s in [-1.,1.]:
			var centre: Vector3 = Vector3.BACK*s*.26
			beam(centre+v*R,centre+u*R,.126,WOOD)
			if i%3==0:
				beam(centre,centre+v*R,.132,BEAM)
				box(centre+v*R+Vector3.BACK*.08,.063,.063,.043,SILVER)
		beam(v*(R-.16),v*(R+.125),.085,BOARD,.65)

func raft() -> void:
	for i in 6:
		board(Vector3(0,0,(i-2.5)*.191),1.53,.185,WOOD)
	for i in [-1,1]:
		box(Vector3(.64*i,-.16,0),.12,.27,1.23,IRON)
		box(Vector3(0,-.15,.548*i),1.57,.15,.08,BEAM)
		post(Vector3(.6*i,0,-.45),.168,.31,.11)
	rope_coil(Vector3(.34,.011,.14))

func stall(p: Vector3, col: Color) -> void:
	box(p+Vector3.UP*.56,2.29,.93,.741,WOOD)
	box(p+Vector3.UP*1.07,2.39,.1,.83,PLANK)
	for s in [-1,1]:
		post(p+Vector3(s*1.08,0,-.3),2.37,.7,.116)
	for i in 11:
		var top := p+Vector3((i-5)*.228,2.46,-.47)
		var edge := top+Vector3(0,-.4,1.09)
		var tone := col if i%2 else ROPE
		beam(top,edge,.052,tone,.231)
		box(edge-Vector3.UP*.07,.224,.179,.054,tone)
		box(p+Vector3((i-5)*.188,1.23,rng.randf_range(-.2,.2)),.165,.242,.198,RED.lerp(BRASS,rng.randf()))
	lamp(p+Vector3(.78,1.69,.3))

func belfry(p: Vector3) -> void:
	for i in [-1,1]:
		post(p+Vector3(i*1.28,0,0),3.43,.8,.28)
		beam(p+Vector3(i*1.28,2.4,0),p+Vector3(i*.48,3.2,0),.17,WOOD)
	box(p+Vector3.UP*3.2,3.24,.31,.37,WOOD)
	drum(p+Vector3.UP*2.27,Vector3.UP*1.44,.81,.52,COPPER,20)
	drum(p+Vector3.UP*1.62,Vector3.UP*.38,1.05,.74,BRASS,20)
	drum(p+Vector3.UP*1.45,Vector3.UP*.14,1.06,1.06,COPPER,20)
	drum(p+Vector3.UP*2.76,Vector3.UP*.06,.66,.64,BRASS,20)
	drum(p+Vector3.UP*1.36,Vector3.UP*.53,.16,.11,TAR)
	arc(p+Vector3.UP*1.18,p+Vector3(1.86,0,1.2),.33,.044,ROPE)

func marsh(p: Vector3) -> void:
	for i in 46:
		var at_base := p+Vector3(rng.randf_range(-.77,.69),-.36,rng.randf_range(-.42,.54))
		var top := at_base+Vector3(rng.randf_range(-.35,.45),rng.randf_range(.25,1.55),rng.randf_range(-.21,.33))
		beam(at_base,top,.023,GREEN.lerp(ROPE,rng.randf()*.68))
		if i%6==0:
			box(top,.06,.24,.06,WOOD)

func village(scene: String, w: Dictionary) -> void:
	var chapter := scene.left(1)
	if scene=="R03":
		for x in [2,5]:
			post(at(x,-.44),1.26,.77,.22)
			arc(Vector3(x,1.21,-.44),Vector3(.0,1.,.8),.31,.058,IRON)
			var gone := int(w.get("lock0" if x==2 else "lock1",0))==2
			if not gone:
				box(Vector3(x,.67,-.29),.34,.37,.13,BRASS)
				box(Vector3(x,.71,-.19),.111,.126,.073,TAR)
		marsh(at(6.8,.32))
		marsh(at(-.75,2.71))
		return
	match chapter:
		"O","U":
			wall(at(5.41,1.27),6.49,1.97)
			window(Vector3(3.16,1.22,1.45))
			window(Vector3(7.17,1.22,1.45))
			for i in 7:
				box(Vector3(4.63+.16*i,.83,1.425),.152,1.65,.088,WOOD)
			box(Vector3(5.46,.74,1.49),.086,.083,.072,BRASS)
			box(Vector3(5.42,1.99,1.72),6.7,.144,.178,WET)
			box(Vector3(2.12,1.01,1.72),.104,2.12,.105,WET)
			lamp(Vector3(5.98,1.46,1.62))
			barrel(at(1,2.12))
			crate(at(1.,3.12))
			barrel(at(9.,2.))
			if scene=="U02":
				lift_cage(w)
			elif chapter=="U":
				crank(at(7.8,6.),2)
				if not w.get("lift",0):
					crate(at(9.,5.),1.12)
		"M":
			wall(at(4,1.31),3.35,1.65)
			window(Vector3(4.,.83,1.47))
			ladder(at(3.,1.62))
			crank(at(1,4),3)
			crate(at(10.,2.),1.22)
			barrel(at(9.05,2.32))
			rope_coil(at(7.,6.8))
			arc(Vector3(1.,.73,4.),Vector3(3.,1.7,1.62),.32,.042,ROPE)
		"T":
			stall(at(2.01,1.51),RED)
			stall(at(5.67,1.51),Color("2e6376"))
			stall(at(9.1,1.51),Color("63385b"))
			arc(Vector3(1.,2.5,1.1),Vector3(10.,2.5,1.1),.46,.024,ROPE)
			crate(at(9.9,5.1))
			barrel(at(9.8,7.8))
		"P":
			post(at(5.6,2.01),3.21)
			arc(Vector3(5.6,3.1,2.01),Vector3(.94,.2,7.94),.25,.042,ROPE)
			arc(Vector3(5.6,3.1,2.01),Vector3(10.12,.2,7.94),.25,.042,ROPE)
			rope_coil(at(3.,2.31))
			crate(at(7.9,3.))
			crate(at(9.07,3.1),1.19)
			crate(at(7.81,4.))
			if scene=="P06":
				cargo(w)
			else:
				for i in 5:
					drum(Vector3(1.21,.35,3.+.81*i),Vector3.UP*.72,.316,.272,ROPE)
		"R","D":
			if scene!="D05":
				for p in [at(1,1),at(5,1),at(8,1.1),at(10.91,4.),at(.13,6.24)]:
					marsh(p)
				rope_coil(at(1.31,7.52))
				if chapter=="D":
					stall(at(9.,1.04),RED)
		"C","B":
			belfry(at(6.,1.32))
			for x in [1.,3.,8.8,10.1]:
				var p := at(x,1.81)
				post(p,2.82,.8,.32)
				box(p+Vector3.UP*2.61,.59,.178,.59,STONE)
				lamp(p+Vector3(0,1.55,.34), TEAL if chapter=="B" else LIGHT)
			if chapter=="B":
				for x in [3.,7.]:
					crank(at(x,3.),2)
					var hand := Vector3(x,.65,3.38)
					var destination := Vector3(5.64,1.71,3.1)
					arc(hand,destination,.42,.049,RED if w.get("echo") else ROPE)
				for x in [1.,10.]:
					box(at(x,5.)+Vector3.UP*.024,.61,.033,6.71,RED.darkened(.46))
					box(at(x-.25,5.)+Vector3.UP*.044,.041,.011,6.71,BRASS)
	if chapter!="B":
		lantern_post(at(9.9,5.86))
		if scene!="D05":
			lantern_post(at(.79,6.69))
		lantern_post(at(5.44,8.47),1.23)
	for i in [1,3,7,9]:
		var p := at(i,8.46)
		post(p,.48)
		if i in [1,7]:
			arc(p+Vector3.UP*.43,p+Vector3(2,.43,0),.16,.048,ROPE)

func lift_cage(w: Dictionary) -> void:
	var p := at(5.37,3.4)
	var car := p+Vector3.UP*(.18+float(w.get("lift",0))*.52)
	for x in [-1.,1.]:
		post(p+Vector3(x*1.18,0,0),4.37,.39,.21)
		beam(car+Vector3(x*.91,1.43,0),p+Vector3(x*.91,4.27,0),.052,ROPE)
		body_marks(p+Vector3(x*1.19,0,.12),w)
		crank(p+Vector3(x*2.71,0,.11),1 if x<0. else 2)
		arc(p+Vector3(x*1.15,4.18,0),p+Vector3(x*2.73,.64,.11),.4,.038,ROPE)
	box(p+Vector3.UP*4.27,2.89,.25,.27,BEAM)
	for y in [.0,1.49]:
		box(car+Vector3.UP*y,2.03,.12,1.15,WOOD)
	for i in 9:
		var x := (i-4)*.24
		if w.get("bolt") and i>1 and i<7:
			continue
		box(car+Vector3(x,.75,.48),.052,1.48,.064,IRON)
	if not w.get("bolt"):
		box(car+Vector3(.16,.51,.53),.76,.11,.14,BRASS)
	box(car+Vector3.UP*.71,1.97,1.44,.14,TAR)
	lamp(car+Vector3(-.73,.95,.19))

func body_marks(p: Vector3, w: Dictionary) -> void:
	for i in 5:
		var c := LIGHT if i==int(w.get("deck",-1)) else WOOD
		box(p+Vector3.UP*(.18+i*.52),.25,.05,.06,c)

func cargo(w: Dictionary) -> void:
	for left in [true,false]:
		var state := int(w.get("left" if left else "right",0))
		var sign_x := -1. if left else 1.
		var p := at(5.5+sign_x*2.22,5.88)
		var moved := p+Vector3(sign_x*state*.77,0,state*1.93)
		box(p+Vector3.UP*.013,1.54,.023,1.24,TAR)
		for x in [-1.,1.]:
			box(p+Vector3(x*.77,.093,0),.088,.18,1.24,BRASS)
		if state<2:
			drum(moved+Vector3.UP*.53,Vector3.UP*1.01,.587,.35,ROPE)
			drum(moved+Vector3.UP*1.044,Vector3.UP*.064,.34,.37,BEAM)
			drum(moved+Vector3.UP*1.169,Vector3.UP*.19,.31,.48,ROPE)
			box(moved+Vector3.UP*.33,1.08,.21,1.071,RED if left else IRON)
		var hook := at(5.5+sign_x*3.96,7.4)+Vector3.UP*1.71
		var c := LIGHT if left else SILVER
		arc(Vector3(5.6,3.07,2.01),hook,.24,.076,IRON)
		beam(hook,hook-Vector3.UP*.72,.124,c)
		beam(hook-Vector3.UP*.72,hook+Vector3(-sign_x*.29,-.86,0),.12,c)
		beam(hook+Vector3(-sign_x*.29,-.86,0),hook+Vector3(-sign_x*.39,-.49,0),.093,c)

# Model only the objects in this projection. The server owns both reach and sound.
func pair_work(w: Dictionary) -> void:
	if w.get("iron") in [1,3]:
		for x in [3.,5.,7.]:
			for z in [3.71,4.29]:
				post(Vector3(x,0,z),.54,.32,.125)
			box(Vector3(x,.53,4.),1.98,.15,.94,WOOD)
			box(Vector3(x,.63,4.),1.91,.059,.89,COPPER)
			for dx in [-.73,.73]:
				drum(Vector3(x+dx,.67,4.),Vector3.UP*.045,.063,.052,BRASS,8)
		var pin := int(w.get("pinAt",w.get("grip",0)))
		if pin>0:
			var end := Vector3(1.+2.*pin,.72,4.)
			beam(end,end+Vector3(.14,.25,-.59),.15,IRON)
			box(end+Vector3(.14,.25,-.59),.22,.19,.14,BRASS)
		if w.get("jack"):
			drum(Vector3(7.6,0,4.),Vector3.UP*.44,.25,.12,IRON)
		if w.get("clay"):
			drum(Vector3(2.6,.68,4.),Vector3.UP*.38,.15,.23,RED)
	elif w.get("iron")==2:
		for x in [3.,7.]:
			drum(Vector3(x,0.,4.33),Vector3.UP*.95,.24,.21,COPPER)
			drum(Vector3(x,.96,4.33),Vector3.UP*.048,.16,.16,TAR)
		arc(Vector3(3.,.61,4.33),Vector3(7.,.61,4.33),.5,.09,IRON)
	if w.get("load")==1:
		for x in [3.5,7.]:
			for side in [-1.,1.]:
				post(Vector3(x+side,0.,4.2),1.41,.52,.2)
			beam(Vector3(x-1.,1.17,4.2),Vector3(x+1.,1.17,4.2),.14,BOARD)
			beam(Vector3(x-1.,.15,4.2),Vector3(x+.86,1.17,4.2),.1,WOOD)
			box(Vector3(x+.85,1.21,4.26),.27,.1,.21,BRASS)
	elif w.get("load")==2:
		for x in [3.,5.,7.]:
			post(Vector3(x,0.,5.),1.34,.7,.14)
			for y in [.56,1.14]:
				box(Vector3(x,y,5.),.163,.034,.161,ROPE)
		var height := 1.24 if w.get("highRail") else .66
		arc(Vector3(3.,height,5.),Vector3(7.,height,5.),.12,.058,ROPE)
	if w.get("table") or w.get("bags"):
		for x in [3.6,6.4]:
			for z in [3.51,4.49]:
				post(Vector3(x,0.,z),.61,.3,.17)
		for z in [3.46,3.82,4.18,4.54]:
			box(Vector3(5.,.63,z),3.47,.13,.35,BOARD)
		lamp(Vector3(5.,1.04,3.42))
		if w.get("table"):
			box(Vector3(5.,.713,4.02),3.391,.029,.951,Color("23535c"))
			for z in [3.59,4.45]:
				box(Vector3(5.,.736,z),3.4,.018,.024,ROPE)
			for x in [4.38,5.19 if w.get("closeBowls") else 6.06]:
				drum(Vector3(x,.83,4.22),Vector3.UP*.205,.176,.313,ROPE)
				drum(Vector3(x,.939,4.22),Vector3.UP*.018,.26,.26,COPPER)
				beam(Vector3(x,.958,4.22),Vector3(x+.38,1.048,4.46),.044,SILVER)
		else:
			for n in range(1,int(w.bags)):
				var p := Vector3(3.59+.95*n,.73,4.)
				drum(p,Vector3.UP*.62,.37,.21,WOOD)
				rope_coil(p+Vector3.UP*.62)
