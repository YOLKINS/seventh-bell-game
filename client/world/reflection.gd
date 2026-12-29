## The water can repeat the old doorway, never the outcome downstream.
extends RefCounted

const BLACK := Color("102b35")
const PATINA := Color("82c5bd")
const OCHRE := Color("f5b674")
const MIST := Color("d2ece5")

static func draw(o) -> void:
	var state:Dictionary=o.w.view.world
	var p:Vector2=o.at(6.,6.43,.01)
	var radius:float=o.scale_px*1.48
	var t:float=o.t
	var mode:=int(state.get("fieldView",0))
	var clear:bool=o.w.view.get("water")=="still"
	var shore:=PackedVector2Array()
	for j in 42:
		var a:=TAU*j/42.
		var r:=radius*(1.+.039*sin(5.*a)+.019*cos(9.*a+t*.56))
		shore.append(p+Vector2(cos(a),.53*sin(a))*r)
	o.draw_colored_polygon(shore,Color("0a222be7"))
	shore.append(shore[0])
	o.draw_polyline(shore,Color(PATINA,.62),1.42,true)
	if clear and mode in [1,2,3]:
		# A separate reflection for each point of observation. Local units
		# at a constant scale let the hand and the pin survive a window resize.
		o.draw_set_transform(p+Vector2(0,sin(t*1.8)),0.,Vector2.ONE*radius/100.)
		match mode:
			1:_window(o,t)
			2:_pin(o,t)
			3:_door(o,t)
		o.draw_set_transform(Vector2.ZERO)
	for j in 11:
		var r:float=sin(j*4.2+.41*t)
		var v:=p+Vector2(r*.5,.072*(j-5))*radius
		o.draw_line(v,v+Vector2(radius*(.11+.05*r),0),Color(MIST,.19),1.,true)
	if not clear:
		o._ripples(p,.88,PATINA)
		var lip:Vector2=o.at(5.48,4.59,1.06)
		for j in 3:
			var f:=fposmod(t*1.13+j*.33,1.)
			o.draw_circle(lip.lerp(p,f*f),1.48,MIST)
	elif mode==4:
		for x in [3.,5.,7.]:
			o._glimmer(o.at(x-.65,1.83,.39),MIST,.13)

static func _window(o,t:float) -> void:
	for x in range(-66,70,7):
		var height:=sqrt(1.-x*x/10000.)*38.
		o.draw_line(Vector2(x,-height),Vector2(x,height),Color(PATINA,.2),5.)
	o.draw_rect(Rect2(29,-30,32,23),OCHRE)
	for x in [35,45,55]:
		o.draw_line(Vector2(x,-30),Vector2(x,-7),BLACK,2.)
	o.draw_line(Vector2(29,-18),Vector2(61,-18),BLACK,2.)
	o.draw_rect(Rect2(-26,-34,47,72),BLACK)
	o.draw_rect(Rect2(-26,-34,47,72),PATINA,false,2.)
	var head:=Vector2(-8.,-6.)
	o.draw_circle(head,10.,MIST)
	o.draw_arc(head,9.,PI,TAU,12,BLACK,5.)
	o.draw_colored_polygon(PackedVector2Array([Vector2(-15,4),Vector2(-1,4),Vector2(7,33),Vector2(-24,33)]),PATINA)
	var knuckle:=Vector2(6.,-15.+3.*sin(8.*t))
	o.draw_polyline(PackedVector2Array([Vector2(-14,7),Vector2(-22,-4),knuckle]),MIST,4.,true)
	o.draw_circle(knuckle,4.,OCHRE)
	o.draw_polyline(PackedVector2Array([Vector2(-1,9),Vector2(19,18),Vector2(39,20)]),MIST,4.,true)
	o.draw_line(Vector2(37,19),Vector2(46,23),OCHRE,3.,true)

static func _pin(o,t:float) -> void:
	var h:=fmod(t,3.)
	var y:=19.-floorf(minf(h,2.)*1.99)*12.
	o.draw_rect(Rect2(-57,-28,53,55),Color(PATINA,.48))
	o.draw_rect(Rect2(8,-31,44,59),Color(PATINA,.3))
	o.draw_line(Vector2(0,y-21),Vector2(0,y+19),OCHRE,6.,true)
	o.draw_line(Vector2(-6,y-20),Vector2(6,y-20),OCHRE,5.,true)
	for j in [-9,9]:
		o.draw_rect(Rect2(-24,j-4,47,9),MIST)
	o.draw_arc(Vector2(0,29),10.,0.,PI,12,OCHRE,3.)

static func _door(o,t:float) -> void:
	for j in 5:
		var p:=Vector2(-61.+j*5.,-11.+j*10.)
		o.draw_line(p,p+Vector2(103.,-18.),Color(PATINA,.72),9.)
	for x in [-45.,24.]:
		o.draw_line(Vector2(x,-13.-x*.17),Vector2(x+19.,27.-x*.17),BLACK,5.)
	o.draw_arc(Vector2(50.,-22.),9.,-.15,1.54*PI,18,OCHRE,3.)
	for j in [-1,1]:
		var q:=Vector2(j*58.,sin(t*1.8)*2.5)
		o.draw_line(q,q+Vector2(23*j,9),MIST,6.,true)
		o.draw_circle(q,5.,OCHRE)
