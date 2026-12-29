## Quayside work surfaces. Geometry is built once per projected change.
extends RefCounted

const INK := Color("242634")
const LIME := Color("dacba6")
const LIGHT := Color("fff0b1")
const COPPER := Color("cb773e")
const WAX := Color("bd4530")
const PATINA := Color("67c9bd")
const OAK := Color("884f37")
const MOSS := Color("476157")

static func marker(id:String, view:Dictionary) -> Variant:
	var w:Dictionary=view.world
	if w.get("fieldPorch"):
		match id:
			"tap0","turnBoard":return Vector3(3.,.73,1.8)
			"tap1":return Vector3(5.,.86,1.8)
			"tap2":return Vector3(7.,.79,1.8)
			"pin0","pin1":return Vector3(1.+2.*int(w.fieldBoard),.32,1.94)
			"gutter","settle","drip":return Vector3(5.56,.66,4.7)
			"look":return Vector3(7.85,.03,6.78)
			"crouch":return Vector3(4.39,.05,7.2)
			"ditch":return Vector3(7.74,.04,6.86)
	if w.get("fieldCord"):
		match id:
			"hold","freeHand","feed","letGo":return Vector3(3.,.77,5.)
			"white":return Vector3(7.,.18,3.16)
			"tar":return Vector3(8.8,.18,3.14)
			"draw","testReach":return _knot(w,int(w.fieldCordDraw))
			"behind":return Vector3(5.,.7,4.)
			"straight":return Vector3(5.,1.01,5.)
			"front":return Vector3(5.,.7,6.)
			"glove","reachGlove":return Vector3(6.22,.72,5.)
			"measure":return Vector3(3.64,.64,6.31)
			"tag":return Vector3(7.,.32,3.15)
	if w.get("fieldKids") and view.node=="R09":
		match id:
			"case","rub","flipSlip":return Vector3(5.3,.87,2.38)
			"peg0":return Vector3(4.85,.75,2.4)
			"peg1":return Vector3(5.77,.75,2.4)
			"copySign","ink1":return Vector3(6.45,.77,2.5)
	if w.get("fieldDoor"):
		match id:
			"braceDoor","door":return Vector3(3.,1.11,2.86)
			"giveGlove":return Vector3(4.64,.62,3.43)
	if view.node=="P04" and id=="inspect":return Vector3(7.83,1.07,3.32)
	return null

static func build(g,view:Dictionary) -> void:
	var w:Dictionary=view.world
	if w.get("fieldPorch"):_porch(g,w)
	if w.get("fieldCord"):_board(g,w)
	if w.get("fieldKids") and view.node=="R09" and w.has("fieldPaper"):_desk(g,w)
	if w.get("fieldDoor"):_door(g,w)
	if view.node=="P04":
		g.box(Vector3(7.83,.95,3.36),.66,.54,.03,LIME)
		g.box(Vector3(7.73,.95,3.4),.55,.43,.03,OAK)
		g.beam(Vector3(7.41,1.13,3.45),Vector3(7.64,.77,3.45),.063,INK)
		g.box(Vector3(8.1,1.08,3.42),.073,.083,.04,WAX)

static func _porch(g,w:Dictionary) -> void:
	g.wall(Vector3(5.,0.,1.26),7.54,2.55)
	for j in 34:
		var p:=Vector3(1.45+j*.216,1.12,1.425)
		g.box(p,.204,2.2,.101,LIME.darkened(.21+.054*sin(j*1.7)))
		g.box(p-Vector3.UP*.91,.202,.34,.12,MOSS)
	g.window(Vector3(3.,1.84,1.57))
	for j in 3:
		var p:=Vector3(3.+2.*j,.68,1.55)
		var lifted:bool=j==0 and w.get("fieldRaised")
		if lifted:
			g.box(p,1.62,1.24,.075,INK)
			for k in 6:
				g.box(p+Vector3(-.59,.144*k-.4,.076),.22+.036*k,.032,.035,LIME if w.get("wall") else MOSS)
			p+=Vector3(-1.35,.03,.63)
		for k in 7:
			var v:=p+Vector3(-.65+.216*k,0,.07)
			g.box(v,.205,1.25,.151,[MOSS,OAK,g.WOOD][j].lightened(.021*k))
		for k in [-1,1]:
			g.box(p+Vector3(0,k*.43,.174),1.61,.12,.083,g.BEAM)
			for x in [-.62,.62]:
				g.box(p+Vector3(x,k*.43,.232),.057,.045,.045,g.SILVER)
		if w.get("fieldBoard")==j+1:
			g.box(p+Vector3(0.,.606,.185),1.53,.047,.045,LIGHT)
			if w.get("fieldBrace") and not lifted:
				g.beam(p+Vector3(0,-.16,.3),p+Vector3(.21,-.66,1.06),.118,COPPER)
		if j==2:
			var q:=p+Vector3(.4,.06,.29)
			if w.get("fieldHandle"):q=Vector3(7.44,.19,2.74)
			g.arc(q-Vector3.RIGHT*.24,q+Vector3.RIGHT*.24,.19,.063,COPPER)
		g.drum(p+Vector3(-.65,-.58,.28),Vector3.UP*.32,.053,.057,LIGHT if int(w.fieldView)==4 else g.IRON)
	g.lamp(Vector3(8.41,1.9,1.73))
	g.barrel(Vector3(9.5,0,2.1))
	g.crate(Vector3(1.,0.,3.6))
	g.beam(Vector3(5.48,2.69,1.48),Vector3(5.48,1.06,4.59),.167,g.WET)
	g.post(Vector3(5.42,0.,4.52),1.13)
	g.beam(Vector3(5.21,.69,4.39),Vector3(5.91,.74 if w.get("fieldGutter") else .17,4.91),.06,g.SILVER)
	g.lantern_post(Vector3(1.,0.,6.74))
	for j in 6:
		var p:=Vector3(8.02+.34*j,0.,7.8)
		g.post(p,.62+.09*sin(j*1.85))
	g.arc(Vector3(8.,.59,7.8),Vector3(9.65,.59,7.8),.16,.039,g.ROPE)

static func _knot(w:Dictionary,n:int) -> Vector3:
	return Vector3(w.get("fieldKnotX"+str(n),3),.803,w.get("fieldKnotY"+str(n),5))

static func _board(g,w:Dictionary) -> void:
	for j in 9:
		g.box(Vector3(5.,.33,3.68+j*.33),4.99,.653,.319,g.WOOD.lerp(g.BOARD,.09*j))
	for x in [3.,7.]:
		g.drum(Vector3(x,.68,5.),Vector3.UP*.28,.126,.097,g.BRASS)
		g.box(Vector3(x,.933,5.),.19,.026,.024,INK)
	g.box(Vector3(5.,.689,6.23),4.72,.041,.294,g.ROPE)
	for j in 7:
		var deep:bool=int(w.get("fieldMeasure",0))==1
		g.box(Vector3(3.+.66*j,.72,6.24),.046,.035,.284 if deep else .122,INK)
	for j in [4,6]:
		if w.get("fieldCordWhite" if j==6 else "fieldCordTar"):
			g.box(Vector3(3.+.66*j,.744,6.21),.082,.034,.38,LIGHT)
	var cup:=Vector3(5.,.671,5.)
	g.drum(cup,Vector3.UP*.05,.45,.43,INK)
	if int(w.fieldCordPath)==2:cup+=Vector3(0.,.16,-.36)
	g.drum(cup,Vector3.UP*.56,.297,.386,COPPER)
	g.drum(cup+Vector3.UP*.56,Vector3.UP*.021,.4,.394,LIME)
	g.drum(cup+Vector3.UP*.582,Vector3.UP*.007,.335,.335,INK)
	g.arc(cup+Vector3(-.29,.49,0),cup+Vector3(-.59,.44,0),.26,.071,COPPER)
	var glove:=Vector3(6.24,.71,4.86)
	g.box(glove,.44,.11,.58,MOSS)
	g.box(glove+Vector3(-.27,0.,.059),.14,.101,.181,MOSS)
	g.box(glove+Vector3(0,.025,.238),.46,.132,.092,WAX)
	if int(w.fieldMeasure)==2:
		g.beam(Vector3(4.,.695,4.12),Vector3(5.92,.695,4.12),.088,INK)
		g.beam(Vector3(5.92,.695,4.12),glove,.061,WAX)
	for j in 2:
		var base:=Vector3(7.+j*1.8,.111,3.14)
		var col:=LIGHT if j==0 else INK
		for k in (2 if int(w.fieldCordLine)==j+1 else 5):
			g.drum(base+Vector3.UP*k*.081,Vector3.UP*.073,.451,.453,col,15,false)
		g.box(base+Vector3(.4,.07,.347),.23,.064,.19,COPPER)
		if w.get("fieldTag"):
			g.beam(base+Vector3(.37,.111,.29),base+Vector3(.46,.112,.42),.035,INK)
	if w.get("fieldCordHeld") and not w.get("fieldCordLoose"):
		g.drum(Vector3(3.,.77,5.),Vector3.UP*.09,.256,.245,PATINA)
	if w.get("fieldCordLine"):
		var tint:=LIGHT if int(w.fieldCordLine)==1 else Color("251b21")
		for j in int(w.fieldCordDraw):
			g.beam(_knot(w,j),_knot(w,j+1),.096,tint)
		var at:=_knot(w,int(w.fieldCordDraw))
		g.box(at,.258,.181,.212,g.BRASS)
		if int(w.fieldCordPaid)>int(w.fieldCordDraw):
			g.arc(at+Vector3.UP*.165,at+Vector3(.38,.156,.24),.192,.065,tint)

static func _desk(g,w:Dictionary) -> void:
	g.box(Vector3(5.6,.58,2.32),3.06,.14,1.3,g.WOOD)
	for x in [4.36,6.78]:g.post(Vector3(x,0,2.43),.56)
	if w.get("fieldCase"):
		g.box(Vector3(4.57,.72,2.04),.53,.149,.283,INK)
		g.box(Vector3(4.76,.755,2.21),.102,.129,.179,COPPER)
	if w.get("fieldPaper"):
		var p:=Vector3(5.28,.692,2.48)
		g.box(p,1.21,.038,.85,LIME)
		var sign_x:=1. if w.get("fieldFace") else -1.
		for j in 4:
			g.box(p+Vector3(0.,.028,.11*j-.114),.768+j*.063,.018,.024,INK)
		g.box(p+Vector3(.545*sign_x,.034,-.22),.14,.046,.109,INK)
	if w.get("fieldSample"):
		g.box(Vector3(6.43,.685,2.34),.754,.04,.89,LIGHT)
		g.beam(Vector3(6.18,.719,2.55),Vector3(6.67,.719,2.23),.038,INK)
		g.beam(Vector3(6.31,.719,2.23),Vector3(6.55,.719,2.51),.038,INK)
	for j in 2:
		var at:=Vector3(4.85+j*.92,.73,2.39)
		g.drum(at,Vector3.UP*.086,.063,.082,LIGHT if j+1==int(w.get("fieldPeg",0)) else g.IRON)
	if w.get("fieldDate"):
		g.drum(Vector3(5.2,.746,2.75),Vector3.UP*.129,.12,.13,WAX)

static func _door(g,w:Dictionary) -> void:
	for x in [2.24,3.71]:
		g.post(Vector3(x,0.,2.86),2.12)
		g.beam(Vector3(x,.92,2.86),Vector3(x,.035,3.78),.09,g.BEAM)
	var z:=3.18 if w.get("fieldGlove") else 2.92
	for j in 7:
		g.box(Vector3(2.38+.2*j,1.08,z),.192,1.89,.145,OAK.lightened(.035*j))
	for y in [.34,1.77]:
		g.box(Vector3(2.92,y,z+.079),1.47,.105,.086,g.IRON)
	g.drum(Vector3(4.64,.06,3.43),Vector3.UP*.534,.284,.358,g.WET)
	g.drum(Vector3(4.64,.593,3.43),Vector3.UP*.017,.32,.32,PATINA)
	var ring:=Vector3(2.36,.34,z+.18)
	if w.get("fieldGlove"):ring=Vector3(4.63,.69,3.35)
	g.drum(ring,Vector3.UP*.238,.055,.053,g.BRASS)
	g.box(Vector3(4.37 if not w.get("fieldSupport") or w.get("fieldAway") else 3.9,.66,3.65),.26,.09,.385,WAX)
