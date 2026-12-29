## Procedural mesh builder. One draw surface per independently moving assembly.
extends RefCounted

var _verts := PackedVector3Array()
var _tones := PackedColorArray()
var _indices := PackedInt32Array()
var rng := RandomNumberGenerator.new()
var lamps: Array[Vector3] = []
const IRON := Color("445146")
const TAR := Color("251f22")
const WOOD := Color("7e5242")
const BEAM := Color("614332")
const LIGHT := Color("fff6bf")
const BRASS := Color("e49642")
const ROPE := Color("eab775")
const SILVER := Color("b0c8cb")
const BOARD := Color("524547")
const PLANK := Color("655352")
const WET := Color("49505b")

func _init(seed_number := 116) -> void:
	rng.seed = seed_number

func _face(a: Vector3, b: Vector3, c: Vector3, d: Vector3, color: Color) -> void:
	var n := _verts.size()
	_verts.append(a)
	_verts.append(b)
	_verts.append(c)
	_verts.append(d)
	for i in 4:
		_tones.append(color)
	_indices.append(n)
	_indices.append(n+1)
	_indices.append(n+2)
	_indices.append(n)
	_indices.append(n+2)
	_indices.append(n+3)

func _block(p: Vector3, a: Vector3, b: Vector3, d: Vector3, c: Color) -> void:
	_face(p-a-b+d, p+a-b+d, p+a+b+d, p-a+b+d, c.darkened(.27))
	_face(p-a-b-d, p+a-b-d, p+a+b-d, p-a+b-d, c.darkened(.18))
	_face(p+a-b-d, p+a-b+d, p+a+b+d, p+a+b-d, c.darkened(.44))
	_face(p-a-b-d, p-a-b+d, p-a+b+d, p-a+b-d, c.darkened(.47))
	_face(p-a+b-d, p+a+b-d, p+a+b+d, p-a+b+d, c)
	_face(p-a-b-d, p+a-b-d, p+a-b+d, p-a-b+d, c.darkened(.65))

func box(p: Vector3, x: float, y: float, z: float, c: Color) -> void:
	_block(p, Vector3.RIGHT*x*.5, Vector3.UP*y*.5, Vector3.BACK*z*.5, c)

func beam(a: Vector3, b: Vector3, width: float, c: Color, depth := 0.) -> void:
	var dir := (b-a).normalized()
	var cross := Vector3.UP if absf(dir.y)<.95 else Vector3.RIGHT
	var side := dir.cross(cross).normalized()
	var normal := side.cross(dir)
	_block((a+b)*.5, (b-a)*.5, normal*width*.5, side*(depth if depth>0 else width)*.5, c)

func arc(a: Vector3, b: Vector3, slack: float, width: float, c: Color) -> void:
	var prev := a
	for k in range(1, 10):
		var t := float(k)/9.
		var cur := a.lerp(b,t) - Vector3.UP * slack * 4.*t*(1.-t)
		beam(prev, cur, width, c)
		prev = cur

func drum(p: Vector3, axis: Vector3, r1: float, r2: float, c: Color, n := 12, capped := true) -> void:
	var start := p-axis*.5
	var end := start+axis
	var dir := axis.normalized()
	var e1 := dir.cross(Vector3.RIGHT if absf(dir.x)<.9 else Vector3.UP).normalized()
	var e2 := e1.cross(dir)
	var a := e1
	for i in n:
		var phi := TAU*float(i+1)/n
		var b := e1*cos(phi) + e2*sin(phi)
		var tone := c.darkened(clampf(.28 - a.y*.26 - a.z*.12 + a.x*.10 + (i%2)*.075,0.,.65))
		_face(start+a*r1, start+b*r1, end+b*r2, end+a*r2, tone)
		if capped:
			_face(start, start+b*r1, start+a*r1, start, c.darkened(.5))
			_face(end, end+a*r2, end+b*r2, end, c.darkened(.06))
		a=b

func board(p: Vector3, length: float, width: float, c: Color, dry := false) -> void:
	var tint := c.darkened(rng.randf_range(-.14,.09))
	var x0 := p.x-length*.5
	var z0 := p.z-width*.5
	box(p - Vector3.UP*.066, length-.014,.126,width-.012,tint)
	# The silver plane of rain on the upper edge, a split and nails.
	var edge := tint.lerp(SILVER, .09 if dry else .38)
	box(Vector3(p.x,p.y,z0+.016), length-.015,.007,.014,edge)
	for i in rng.randi_range(2,5):
		var span := length*rng.randf_range(.06,.47)
		var at := Vector3(x0+rng.randf_range(span*.5,length-span*.5),p.y+.001+i*.0008,z0+rng.randf_range(.035,width-.02))
		var grain := tint.darkened(.2) if i%3==1 else edge.darkened(.08)
		box(at,span,.004,rng.randf_range(.007,.028),grain)
	for sign_x in [-1.,1.]:
		if rng.randf()<.53:
			box(p+Vector3(sign_x*(length*.5-.068),.005,.017),.034,.01,.034,TAR)

func tile(p: Vector3, c: Color, dry := false) -> void:
	box(p-Vector3.UP*.17,1.,.13,1.,TAR)
	for i in 4:
		board(p+Vector3(0,0,(i-1.5)*.25),1.,.25,c,dry)
	if rng.randf()<.60:
		for i in rng.randi_range(1,4):
			var v := p + Vector3(rng.randf_range(-.43,.43),.016,rng.randf_range(-.42,.42))
			var autumn := BRASS.lerp(Color("d64718"),rng.randf())
			beam(v, v+Vector3(.075,0,rng.randf_range(-.06,.06)),.023,autumn,.05)

func post(p: Vector3, height := .46, base := .72, width := .19) -> void:
	var top := p+Vector3.UP*height
	box(p+Vector3.UP*((height-base)*.5),width,height+base,width,BEAM)
	box(top-Vector3.UP*.09,width+.03,.07,width+.03,IRON)
	box(top,width-.018,.01,width-.018,WOOD)
	box(top+Vector3.UP*.012,.032,.014,.032,SILVER)
	if height>.28:
		box(top-Vector3.UP*.21,width+.015,.014,width+.015,ROPE)

func lamp(p: Vector3, light := LIGHT) -> void:
	lamps.append(p)
	box(p, .18,.29,.18, light)
	for i in [-1,1]:
		box(p+Vector3.UP*.18*i,.25,.068,.25,BRASS)
		for j in [-1,1]:
			box(p+Vector3(i*.086,0,j*.086),.022,.32,.022,TAR)
	drum(p+Vector3.UP*.25,Vector3.UP*.1,.201,.078,IRON,8)
	box(p+Vector3.UP*.34,.027,.107,.027,ROPE)

func barrel(p: Vector3) -> void:
	drum(p+Vector3.UP*.21,Vector3.UP*.42,.32,.39,WOOD)
	drum(p+Vector3.UP*.63,Vector3.UP*.42,.39,.32,WOOD)
	for h in [.08,.385,.675,.81]:
		var r := .34+minf(h,.84-h)*.16
		drum(p+Vector3.UP*h,Vector3.UP*.05,r,r,IRON,12,false)
	box(p+Vector3(.1,.845,0),.088,.02,.08,TAR)

func crate(p: Vector3, w := .75) -> void:
	box(p+Vector3.UP*.45*w, w, w*.9, w, WOOD)
	for i in [-1,1]:
		box(p+Vector3(i*.43,.45,0)*w,.12*w,w,w*1.05,BEAM)
		box(p+Vector3(0,.45+i*.36,0)*w,1.06*w,.1*w,w*1.04,BEAM)
	beam(p+Vector3(-.38,.1,.52)*w,p+Vector3(.38,.83,.52)*w,.08,ROPE.darkened(.18))
	beam(p+Vector3(.51,.8,-.38)*w,p+Vector3(.51,.1,.38)*w,.09,BEAM)

func rope_coil(p: Vector3) -> void:
	for k in 3:
		var last := p
		for i in 19:
			var t := TAU*float(i)/18.
			var at := p + Vector3(cos(t)*(.25-k*.05),.025+k*.022,sin(t)*(.24-k*.05))
			if i>0:
				beam(last,at,.043,ROPE)
			last=at

func surface(material: Material) -> MeshInstance3D:
	var data := []
	data.resize(Mesh.ARRAY_MAX)
	data[Mesh.ARRAY_VERTEX]=_verts
	data[Mesh.ARRAY_COLOR]=_tones
	data[Mesh.ARRAY_INDEX]=_indices
	var out := MeshInstance3D.new()
	if not _verts.is_empty():
		var mesh := ArrayMesh.new()
		mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES,data)
		out.mesh=mesh
		out.material_override=material
		out.cast_shadow=GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	return out
