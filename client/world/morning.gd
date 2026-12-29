## Private close-up in the inn. No inventory, notebook or action list here.
## The outlines are carvings, so even the imprint of a lost object can return.
extends RefCounted

const SetBuilder := preload("res://world/sets.gd")
const Timber := preload("res://world/timber.gd")
const Relief := preload("res://world/keepsake.gd")
const CELLS := [Vector3i(2,4,0),Vector3i(4,4,0),Vector3i(6,4,0),Vector3i(8,4,0),Vector3i(5,6,0)]
const STOOL := Vector3(6.56,.52,7.46)
const INK := Color("14303b")
const CLOTH := Color("23535c")
const OCHRE := Color("dca967")
const BRICK := Color("834034")
const CREAM := Color("ffe7ba")
const DAWN := Color("9ee0da")

var trays := {}
var hero := ""
var focused := 0
var mark := 0
var set_down := false
var hand: MeshInstance3D
var phase := 1.

static func signature(view: Dictionary) -> Array:
	var w: Dictionary = view.get("world",{})
	if not w.get("keepsake"):
		return []
	var ids := [view.get("hero"),view.get("seat"),w.keepsake]
	for j in CELLS.size():
		ids.append(w.get("token"+str(j),0))
	return ids

static func place(slot: int) -> Vector3:
	var cell: Vector3i = CELLS[slot]
	# Draw the near tray just clear of the player's shoulder.
	return Vector3(cell.x,.873,cell.y)+(Vector3(.24,0,-.213) if slot==4 else Vector3.ZERO)

func build(ground: SetBuilder, props: Node3D, mat: Material, view: Dictionary) -> void:
	var w: Dictionary = view.world
	hero=str(view.get("hero",""))
	porch(ground)
	_table(ground)
	for i in CELLS.size():
		var n := int(w.get("token"+str(i),0))
		if n<1 or n>10:
			continue
		var base := place(i)
		ground.drum(base-Vector3.UP*.103,Vector3.UP*.09,.738,.738,INK,12)
		ground.drum(base-Vector3.UP*.055,Vector3.UP*.064,.713,.711,OCHRE.darkened(.48),12)
		ground.drum(base-Vector3.UP*.026,Vector3.UP*.042,.668,.668,INK,12)
		var relief := Relief.new()
		relief.carve(int(w.keepsake),n)
		var obj := relief.surface(mat)
		obj.position=base
		props.add_child(obj)
		trays[n]={"slot":i,"model":obj}
	var gesture := Relief.new()
	_memento(ground,gesture)
	hand=gesture.surface(mat)
	props.add_child(hand)
	show_item(w,true)

func show_item(w: Dictionary, first := false) -> void:
	mark=int(w.get("markToken",0))
	var focus := int(w.get("focusToken",0))
	var done := bool(w.get("doneToken",0))
	if not first and focused==focus and done==set_down:
		return
	focused=focus
	set_down=done
	# A restored choice is already on the table. Don't replay the gesture.
	phase=1. if first or focus==0 else .0
	for n: int in trays:
		var obj: MeshInstance3D = trays[n].model
		obj.position=place(trays[n].slot)
		obj.scale=Vector3.ONE
		obj.rotation=Vector3.ZERO
	_pose()

func advance(dt: float) -> void:
	if phase<1.:
		phase=minf(1.,phase+dt*1.35)
		_pose()

func _pose() -> void:
	var reach := smoothstep(0.,.82,phase)
	var lift := sin(phase*PI)
	if trays.has(focused):
		var tray: Dictionary = trays[focused]
		var obj: MeshInstance3D = tray.model
		obj.position.y=place(tray.slot).y+.059*reach+.126*lift
		obj.scale=Vector3.ONE*(1.+.124*reach)
		obj.rotation.y=-.13*lift
	var resting := 1. if set_down or focused else .0
	var motion := reach*resting
	hand.position=STOOL
	hand.rotation=Vector3.ZERO
	match hero:
		"Y": # A heel nudged back against the other boot.
			hand.position+=Vector3(.212,.0,.071+.214*(1.-motion))
			hand.rotation.y=.47*(1.-motion)
		"I": # A rag travels across the little pane.
			hand.position+=Vector3(-.345+.654*motion,.13,.095-.19*lift)
			hand.rotation.y=-.34+.77*motion
		"D": # A chipped rim turned outwards.
			hand.rotation.y=-1.62*motion
			hand.position.y+=.091*lift
		"G": # The short haft rolls towards the hand.
			hand.position+=Vector3(-.036,.145+.128*lift,.078-.081*motion)
			hand.rotation.y=.58-motion*1.04
			hand.rotation.z=-lift*.42

static func porch(g: SetBuilder) -> void:
	# A windbreak, oven and kitchen window. Leave the lake visible behind them.
	g.wall(Vector3(7.74,0,1.42),4.73,1.89)
	for i in 3:
		var p := Vector3(6.15+1.15*i,1.13,1.59)
		g.box(p,.97,1.17,.14,INK)
		g.box(p+Vector3.BACK*.08,.836,1.03,.066,DAWN.lerp(CREAM,i*.256))
		g.box(p+Vector3.BACK*.13,.066,1.04,.056,g.WOOD)
		g.box(p+Vector3(0,.116,.13),.86,.061,.05,g.BEAM)
		g.box(p+Vector3(0,-.596,.185),1.19,.095,.395,g.WET)
	g.lamp(Vector3(9.61,1.118,1.84))
	g.post(Vector3(3.74,0,1.6),2.2,.562,.187)
	for i in 8:
		g.box(Vector3(3.948+.186*i,1.,1.55),.183,2.,.18,g.BEAM.lerp(g.WOOD,.12*i))
	for y in [.25,1.56]:
		g.box(Vector3(4.619,y,1.673),1.493,.125,.065,g.IRON)
		for x in [4.,5.223]:
			g.box(Vector3(x,y,1.711),.042,.047,.035,g.SILVER)
	for i in 4:
		g.box(Vector3(3.738,.735+i*.139,1.699),.098+.032*i,.027,.018,CREAM)
	g.drum(Vector3(4.156,.975,1.702),Vector3.BACK*.13,.091,.079,OCHRE)
	g.arc(Vector3(3.74,2.1,1.6),Vector3(5.51,1.88,1.51),.22,.034,g.ROPE)
	for i in 7:
		var p := Vector3(4.046+i*.178,1.85-.075*sin(i*.56),1.582)
		g.beam(p,p+Vector3(.055,-.367+.117*cos(i),0),.052,g.ROPE)
		g.drum(p+Vector3(.055,-.341+.117*cos(i),0),Vector3.UP*.23,.047,.102,BRICK.lerp(OCHRE,.19*i),6)
	var stove := Vector3(1.823,0,1.58)
	g.box(stove+Vector3.UP,2.263,2.,1.59,g.STONE)
	for i in 7:
		for j in 5:
			if i<5 and j in [1,2,3]:
				continue
			g.box(stove+Vector3((j-2)*.468,.14+i*.284,.815),.451,.266,.14,BRICK.lightened(.118*sin(i+j)))
	g.box(stove+Vector3(0,.825,.863),1.38,1.128,.082,g.TAR)
	g.box(stove+Vector3(0,2.013,0),2.583,.193,1.805,g.WET)
	for j in 7:
		var p := stove+Vector3(.158*(j-3),.33,.943)
		g.drum(p+Vector3.UP*.138,Vector3.UP*(.373+.207*sin(j*4.)),.117,.009,OCHRE if j%2 else CREAM,6)
	g.lamps.append(stove+Vector3(0,.571,1.074))
	for i in [-2,-1,0,1,2]:
		g.box(stove+Vector3(i*.246,.47,1.073),.03,.648,.039,g.IRON)
	g.box(stove+Vector3(0,.534,1.09),1.312,.044,.046,g.IRON)
	g.barrel(Vector3(9.772,0,3.654))
	# Leave the innkeeper's shawl and a stack of firewood in the same places
	# before and after opening the door.
	for i in 4:
		var log_base := Vector3(1.261,.155+i*.24,5.421+.112*(i%2))
		g.drum(log_base,Vector3.RIGHT*1.19,.151,.14,g.BEAM,8)
		g.drum(log_base+Vector3.RIGHT*.597,Vector3.RIGHT*.017,.122,.112,g.ROPE,8)
	for x in [1.246,2.696]:
		g.post(Vector3(x,0,6.777),.431,.24,.15)
	g.board(Vector3(1.971,.462,6.777),1.963,.553,g.BEAM,true)
	for i in 8:
		var p := Vector3(1.085+i*.109,.465,6.771)
		var tone := OCHRE if i in [1,6] else BRICK
		g.box(p,.11,.034,.614,tone)
		g.box(p+Vector3(0,-.15,.307),.11,.333,.045,tone)
		g.box(p+Vector3(0,-.34,.307),.051,.056,.035,OCHRE)

func _table(g: SetBuilder) -> void:
	for x in [1.36,4.3,5.86,8.64]:
		for z in [3.34,4.634]:
			g.post(Vector3(x,0,z),.69,.22,.178)
		g.box(Vector3(x,.546,4.),.218,.165,1.744,g.WOOD)
	for i in 6:
		g.board(Vector3(5.,.683,3.20+.32*i),8.523,.32,g.WOOD,true)
	g.box(Vector3(5.,.704,4.),8.493,.033,1.29,CLOTH)
	for z in [3.41,4.59]:
		g.box(Vector3(5.,.726,z),8.484,.013,.039,OCHRE)
	for x in [3.,5.,7.]:
		for i in [-1,0,1]:
			var p := Vector3(x,.728,4.+i*.213)
			g.beam(p,p+Vector3(.136,0,.119),.021,OCHRE,.042)
			g.beam(p,p+Vector3(-.136,0,.119),.021,OCHRE,.042)
	for x in [4.42,5.99]:
		g.post(Vector3(x,0,6.211),.611,.24,.145)
	for i in 5:
		g.board(Vector3(5.213,.677,5.128+.346*i),2.298,.346,g.BEAM,true)
	g.box(Vector3(5.23,.71,5.863),1.734,.045,1.569,CLOTH)
	for x in [4.43,6.03]:
		g.box(Vector3(x,.736,5.864),.028,.014,1.569,OCHRE)
	g.lamp(Vector3(9.086,.956,3.222))
	# The sole place setting closest to the player.
	g.post(Vector3(STOOL.x,0,STOOL.z),.41,.131,.3)
	g.drum(STOOL-Vector3.UP*.16,Vector3.UP*.182,.574,.725,g.WOOD,10)
	g.drum(STOOL-Vector3.UP*.041,Vector3.UP*.063,.734,.73,g.BEAM,10)
	g.box(STOOL-Vector3.UP*.005,.964,.014,.888,CLOTH)
	for i in [-1.,1.]:
		g.box(STOOL+Vector3(.416*i,.01,0),.026,.011,.882,OCHRE)
	for i in 7:
		g.box(STOOL+Vector3((i-3)*.137,-.037,.464),.062,.095,.037,OCHRE)

func _boot(g: Timber, p: Vector3) -> void:
	g.box(p+Vector3(0,.04,.093),.262,.079,.547,g.TAR)
	g.box(p+Vector3(0,.128,.093),.248,.141,.51,g.WOOD)
	g.drum(p+Vector3.UP*.34,Vector3.UP*.44,.135,.161,g.WOOD,9)
	g.drum(p+Vector3.UP*.572,Vector3.UP*.116,.179,.173,g.ROPE,9)
	g.drum(p+Vector3.UP*.637,Vector3.UP*.012,.138,.14,g.TAR,9)
	g.box(p+Vector3(.039,.238,.146),.196,.063,.044,g.BRASS)

func _memento(g: SetBuilder, prop: Relief) -> void:
	match hero:
		"Y":
			_boot(g,STOOL+Vector3(-.169,0,.071))
			_boot(prop,Vector3.ZERO)
		"I":
			g.box(STOOL+Vector3.UP*.046,.902,.074,.724,OCHRE)
			g.box(STOOL+Vector3.UP*.09,.776,.028,.588,DAWN)
			for i in 3:
				var p := STOOL+Vector3(-.352+i*.232,.106,.18)
				g.beam(p,p+Vector3(.191,0,-.287),.012,CREAM,.03)
			prop.box(Vector3.ZERO,.305,.069,.362,CREAM)
			prop.box(Vector3(-.141,.041,0),.055,.021,.373,BRICK)
		"D":
			prop.drum(Vector3.UP*.199,Vector3.UP*.35,.216,.36,BRICK)
			prop.drum(Vector3.UP*.367,Vector3.UP*.069,.361,.38,CREAM)
			prop.drum(Vector3.UP*.405,Vector3.UP*.02,.322,.322,INK)
			prop.box(Vector3(.029,.393,.346),.092,.074,.073,INK)
			prop.arc(Vector3(.33,.36,0),Vector3(.523,.33,0),.026,.061,OCHRE)
			prop.beam(Vector3(.523,.33,0),Vector3(.445,.18,0),.064,OCHRE)
			prop.beam(Vector3(.445,.18,0),Vector3(.241,.14,0),.063,OCHRE)
		"G":
			prop.box(Vector3.ZERO,.874,.105,.105,OCHRE)
			for i in 3:
				prop.box(Vector3(-.347+i*.092,0,0),.043,.124,.126,BRICK)
			prop.box(Vector3(.267,.0,0),.215,.264,.487,g.SILVER)
			prop.box(Vector3(.267,.0,.25),.239,.287,.092,INK)
			prop.box(Vector3(.267,.146,0),.066,.041,.091,OCHRE)
