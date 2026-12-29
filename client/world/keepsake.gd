## Raised impressions on the innkeeper's trays. The numbers identify a motif,
## never ownership of a surviving item or the outcome of the original choice.
extends "res://world/timber.gd"

const CLOTH := Color("8c2930")
const INK := Color("163444")
const MINT := Color("84dfca")
const PAPER := Color("f7daa2")
const COPPER := Color("f18743")
const HIDE := Color("b86437")

func _loop(p: Vector3, radius: Vector2, thick: float, tone: Color, steps := 16) -> void:
	var prev := p+Vector3.RIGHT*radius.x
	for i in range(1,steps+1):
		var angle := TAU*i/steps
		var next := p+Vector3(radius.x*cos(angle),0,radius.y*sin(angle))
		beam(prev,next,thick,tone)
		prev=next

func _seal(p: Vector3) -> void:
	drum(p,Vector3.UP*.036,.103,.098,CLOTH,9)
	drum(p+Vector3.UP*.021,Vector3.UP*.014,.052,.035,BRASS,5)

func _page(ledger: bool) -> void:
	if ledger:
		box(Vector3(0,.054,0),.88,.12,.87,HIDE)
	box(Vector3(0,.116,0),.77,.061,.77,PAPER)
	if ledger:
		box(Vector3(0,.148,0),.038,.012,.78,COPPER)
		for x in [-.31,.086]:
			for i in 4:
				box(Vector3(x+.106,.15,-.24+.135*i),.217,.021,.037,INK)
		_seal(Vector3(.247,.164,.23))
	else:
		for z in [-.39,.39]:
			drum(Vector3(0,.16,z),Vector3.RIGHT*.82,.093,.093,PAPER)
			drum(Vector3(.41,.16,z),Vector3.RIGHT*.018,.046,.046,HIDE,8)
		box(Vector3(0,.156,0),.09,.029,.6,CLOTH)
		_seal(Vector3(0,.184,.041))

func _shaft(a: Vector3, b: Vector3, r: float, tone: Color) -> void:
	drum((a+b)*.5,b-a,r,r,tone,9)

func _knot(p: Vector3) -> void:
	drum(p,Vector3.UP*.09,.115,.095,BRASS,7)
	drum(p+Vector3.UP*.05,Vector3.UP*.073,.097,.065,PAPER,7)

func carve(pair: int, n: int) -> void:
	if pair==1:
		_mill(n)
	elif pair==2:
		_forge(n)

func _mill(n: int) -> void:
	match n:
		1: # Tenon and carpenter's chalk
			box(Vector3(-.08,.164,0),.86,.32,.47,HIDE)
			box(Vector3(.415,.183,0),.2,.153,.29,ROPE)
			for x in [-.29,-.17]:
				box(Vector3(x,.328,0),.044,.014,.47,PAPER)
				box(Vector3(x,.195,.235),.044,.26,.014,PAPER)
			beam(Vector3(.0,.34,.14),Vector3(.23,.34,-.15),.041,MINT)
		2: # Punched copper plate
			box(Vector3(0,.078,0),.96,.14,.73,COPPER)
			for x in [-.37,.37]:
				for z in [-.26,.26]:
					drum(Vector3(x,.167,z),Vector3.UP*.04,.066,.049,INK,8)
			_loop(Vector3(0,.166,0),Vector2(.184,.184),.044,LIGHT)
			_loop(Vector3(0,.167,0),Vector2(.266,.266),.029,HIDE)
		3: # Scale weight
			drum(Vector3(0,.19,0),Vector3.UP*.36,.42,.27,BRASS,8)
			drum(Vector3(0,.08,0),Vector3.UP*.079,.43,.4,HIDE,8)
			drum(Vector3(0,.4,0),Vector3.UP*.086,.18,.18,INK,8)
			for x in [-.112,.112]:
				box(Vector3(x,.524,0),.069,.221,.086,PAPER)
			box(Vector3(0,.64,0),.29,.08,.086,PAPER)
		4: # Oar
			beam(Vector3(-.49,.087,.38),Vector3(.52,.127,-.38),.084,ROPE)
			beam(Vector3(-.49,.105,.38),Vector3(-.09,.12,.064),.114,PAPER,.32)
			beam(Vector3(-.423,.17,.33),Vector3(-.32,.17,.25),.025,CLOTH,.324)
			beam(Vector3(.425,.134,-.501),Vector3(.611,.134,-.26),.109,HIDE)
		5: # Buckled leather strap
			box(Vector3(0,.076,0),1.04,.121,.29,HIDE)
			for x in [-.365,-.1]:
				box(Vector3(x,.16,0),.055,.061,.41,BRASS)
			for z in [-.18,.18]:
				box(Vector3(-.231,.16,z),.32,.061,.052,PAPER)
			box(Vector3(-.21,.175,0),.26,.06,.05,BRASS)
			for i in 3:
				drum(Vector3(.091+i*.145,.145,0),Vector3.UP*.023,.041,.041,TAR,7)
		6: # Flour sack
			drum(Vector3(0,.218,0),Vector3.UP*.42,.376,.266,ROPE,9)
			drum(Vector3(0,.468,0),Vector3.UP*.12,.26,.156,PAPER,9)
			drum(Vector3(0,.53,0),Vector3.UP*.05,.189,.189,CLOTH,9)
			drum(Vector3(0,.598,0),Vector3.UP*.09,.14,.246,ROPE,9)
			drum(Vector3(0,.644,0),Vector3.UP*.017,.186,.186,LIGHT,9)
			for i in 6:
				box(Vector3(.35-.102*i,.021,.39+.091*sin(i*3.7)),.076,.043,.06,PAPER)
		7: # Slotted tally
			box(Vector3(0,.083,0),.68,.144,.94,ROPE)
			_loop(Vector3(.029,.182,-.34),Vector2(.154,.202),.048,CLOTH)
			for i in 3:
				var dx := .11 if i==1 else .0
				box(Vector3(dx,.164,.075+i*.123),.49+dx,.034,.042,TAR)
		8: # Lantern
			for y in [.087,.525]:
				drum(Vector3(0,y,0),Vector3.UP*.118,.349,.342,COPPER,8)
			box(Vector3(0,.307,0),.4,.36,.4,LIGHT)
			for x in [-.214,.214]:
				for z in [-.214,.214]:
					box(Vector3(x,.315,z),.046,.392,.046,INK)
			drum(Vector3(0,.647,0),Vector3.UP*.15,.337,.141,BRASS,8)
			drum(Vector3(0,.749,0),Vector3.UP*.07,.099,.09,INK,8)
		9:
			_page(false)
		10: # Spliced eye
			_loop(Vector3(-.142,.1,0),Vector2(.322,.359),.091,ROPE)
			beam(Vector3(.16,.129,.16),Vector3(.54,.057,-.208),.086,ROPE)
			_knot(Vector3(.233,.124,.077))

func _forge(n: int) -> void:
	match n:
		1: # Rivet
			_shaft(Vector3(-.48,.158,.127),Vector3(.267,.26,-.094),.109,SILVER)
			drum(Vector3(.286,.261,-.09),Vector3(.166,.041,-.049),.321,.29,COPPER,10)
			drum(Vector3(.418,.292,-.125),Vector3(.103,.025,-.029),.29,.131,BRASS,10)
		2: # Pipe with a bell mouth
			_shaft(Vector3(-.497,.144,-.176),Vector3(.26,.284,.09),.149,COPPER)
			var axis := Vector3(.264,.051,.093)
			drum(Vector3(.312,.291,.11),axis,.154,.328,BRASS,10)
			drum(Vector3(.45,.317,.16),axis*.08,.272,.272,INK,10)
			drum(Vector3(-.405,.165,-.141),axis*.4,.195,.195,PAPER,10)
		3: # Pass
			box(Vector3(0,.063,0),.57,.112,.879,PAPER)
			for i in 3:
				box(Vector3(-.015,.124,-.178+.088*i),.401-.077*i,.018,.031,INK)
			_seal(Vector3(0,.13,.213))
			for x in [-.282,.282]:
				box(Vector3(x,.123,0),.048,.042,.88,BRASS)
		4: # Iron clapper
			_shaft(Vector3(-.335,.12,-.252),Vector3(.269,.231,.194),.09,BRASS)
			drum(Vector3(.255,.164,.182),Vector3.UP*.3,.2,.258,SILVER,9)
			drum(Vector3(.255,.365,.182),Vector3.UP*.108,.26,.087,PAPER,9)
			_loop(Vector3(-.353,.112,-.268),Vector2(.131,.131),.064,COPPER)
		5: # Bellows
			for y in [.081,.174,.267,.36]:
				drum(Vector3(-.067,y,0),Vector3.UP*.11,.391,.301,CLOTH if y<.33 else HIDE,7)
			drum(Vector3(.366,.239,0),Vector3.RIGHT*.365,.163,.047,BRASS,8)
			for y in [.093,.36]:
				box(Vector3(-.405,y,0),.309,.083,.106,ROPE)
			drum(Vector3(-.067,.428,0),Vector3.UP*.027,.106,.106,INK,7)
		6: # Iron-shod wedge
			beam(Vector3(-.476,.377,0),Vector3(.503,.05,0),.094,PAPER,.492)
			for z in [-.234,.234]:
				_face(Vector3(-.48,.025,z),Vector3(.48,.025,z),Vector3(-.48,.38,z),Vector3(-.48,.025,z),HIDE)
			box(Vector3(-.47,.212,0),.1,.412,.531,SILVER)
			box(Vector3(.292,.086,0),.063,.154,.496,INK)
		7:
			_page(true)
		8: # Key
			_loop(Vector3(-.315,.104,0),Vector2(.17,.2),.093,BRASS,12)
			box(Vector3(.168,.102,0),.674,.095,.094,PAPER)
			for x in [.232,.434]:
				box(Vector3(x,.115,.113),.091,.104,.244,BRASS)
			box(Vector3(.023,.1,0),.064,.138,.22,COPPER)
		9: # Knotted line
			for i in 3:
				var p := Vector3(.312*(i-1),.103,.244-.244*i)
				_knot(p)
				beam(p+Vector3(-.16,0,.127),p+Vector3(.16,0,-.127),.066,MINT)
		10: # Rolled sleeve, brass stud
			drum(Vector3(-.042,.221,0),Vector3.RIGHT*.728,.295,.19,Color("427b84"),9)
			drum(Vector3(.345,.221,0),Vector3.RIGHT*.248,.221,.213,CLOTH,9)
			drum(Vector3(.431,.221,0),Vector3.RIGHT*.055,.228,.228,PAPER,9)
			drum(Vector3(.476,.221,0),Vector3.RIGHT*.023,.156,.156,TAR,9)
			drum(Vector3(.33,.455,0),Vector3.UP*.06,.059,.054,BRASS,7)
