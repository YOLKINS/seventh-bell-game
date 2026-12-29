## Camera, input and staging of one public projection from Go.
## No game instance or second player's view is retained.
extends Control

signal intent(action: String, target: String)

const Field := preload("res://world/evidence.gd")
const MillClues := preload("res://world/evidence_mill.gd")
const SaltClues := preload("res://world/evidence_salt.gd")
const ChildClues := preload("res://world/evidence_children.gd")
const Sets := preload("res://world/sets.gd")
const Overlay := preload("res://world/overlay.gd")
const Morning := preload("res://world/morning.gd")
const Stride := preload("res://world/art/stride.png")
const Folk := preload("res://world/art/heroes.png")
const Streets := preload("res://world/art/villages.png")
const Spires := preload("res://world/art/chapels.png")
const River := preload("res://world/river.gdshader")
const Gallery := preload("res://world/gallery.gdshader")
const Timber := preload("res://world/wet.gdshader")
const HEROES := "YILSDMZG"
const NONE := Vector3i(-1,-1,-1)
const RISE := Sets.RISE
const ANGLE := Vector3(-32.,26.,0.)
const SPEED := 4.43

var view: Dictionary = {}
var scene := ""
var chapter := ""
var is_mill := false
var is_arena := false
var morning: Morning
var local := NONE
var deck: Dictionary = {}
var hints: Array[Dictionary] = []
var actors: Dictionary = {}
var lamps: Array[Vector3] = []
var viewport := SubViewport.new()
var stage := Node3D.new()
var props := Node3D.new()
var camera := Camera3D.new()
var hud := Overlay.new()
var water := ShaderMaterial.new()
var wood := ShaderMaterial.new()
var upper := ShaderMaterial.new()
var wheel: MeshInstance3D
var raft: MeshInstance3D
var anchor := Vector3.ZERO
var zoom := 1.
var pan := Vector2.ZERO
var elapsed := 0.
var dragging := false
var hovering := false
var focus_level := -1
var _signature := ""
# Bounded to the current approach and its upper deck. No projected evidence
# or actor is retained. Dropping a map on handoff drops these as well.
var _floor_key := []
var _floor: Sets
var _balcony: Sets
var _rotor_mesh: Mesh
var _ferry_mesh: Mesh
var _last_local := NONE
var feeling := ""
var _key_delay := 0.

func _ready() -> void:
	clip_contents = true
	mouse_filter = Control.MOUSE_FILTER_STOP
	var backdrop := ColorRect.new()
	water.shader = River
	water.set_shader_parameter("atlas",Streets)
	wood.shader = Timber
	upper.shader = Gallery
	backdrop.material = water
	var frame := SubViewportContainer.new()
	frame.stretch = true
	frame.mouse_target = false
	viewport.transparent_bg = true
	viewport.own_world_3d = true
	viewport.handle_input_locally = false
	viewport.render_target_update_mode = SubViewport.UPDATE_WHEN_VISIBLE
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	camera.rotation_degrees = ANGLE
	for control: Control in [backdrop,frame,hud]:
		add_child(control)
		control.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
		control.mouse_filter = Control.MOUSE_FILTER_IGNORE
	frame.add_child(viewport)
	viewport.add_child(stage)
	stage.add_child(props)
	stage.add_child(camera)
	camera.current = true
	resized.connect(_frame_camera)
	mouse_entered.connect(func() -> void: hovering=true)
	mouse_exited.connect(func() -> void: hovering=false)
	visibility_changed.connect(_reset_input)
	if not view.is_empty():
		set_view(view)
	_frame_camera()

func _reset_input() -> void:
	dragging=false
	hovering=false
	_key_delay=0.

static func cell(point: Dictionary) -> Vector3i:
	return Vector3i(point.x, point.y, point.z)

static func position_of(p: Vector3i) -> Vector3:
	return Vector3(p.x,p.z*RISE,p.y)

func project(p: Vector3) -> Vector2:
	var half := size*.5
	var v := camera.basis.inverse() * (p-camera.position)
	return half + Vector2(v.x,-v.y) * pixels()

func pixels() -> float:
	return size.y / maxf(camera.size,.001)

func _frame_camera() -> void:
	if size.x<2. or size.y<2. or not is_node_ready():
		return
	var ratio := size.x/size.y
	var extent := Vector2(8.93,7.72) if is_arena else Vector2(14.18,10.86)
	if is_mill:
		extent=Vector2(14.58,11.85)
	if morning:
		extent=Vector2(9.92,7.38)
	camera.size = maxf(extent.y,extent.x/ratio)/zoom
	var basis := camera.basis
	var centre := Vector3(3,0,1.5) if is_arena else Vector3(5.5,.08,5.)
	if is_mill:
		centre=Vector3(5.37,.29,4.41)
	var framing := .092 if not is_mill else .052
	if morning:
		centre=Vector3(5.08,.664,4.67)
		framing=.033
	camera.position=centre+basis.z*23.+basis.y*(framing*camera.size+pan.y/pixels())-basis.x*(pan.x/pixels())
	water.set_shader_parameter("pixels",size*.77)
	water.set_shader_parameter("horizon",clampf(ratio*.222,.226,.42))
	var glints := PackedVector2Array()
	for source in lamps:
		glints.append(project(Vector3(source.x,-.62,source.z))/size)
	glints.resize(8)
	water.set_shader_parameter("glints",glints)
	water.set_shader_parameter("lamp_count",mini(lamps.size(),8))
	_place_hints()

func set_view(next: Dictionary) -> void:
	view=next
	if not is_node_ready():
		return
	var old := chapter
	var old_mill := is_mill
	var was_arena := is_arena
	scene=str(view.get("node",""))
	chapter=scene.left(1)
	is_mill=scene>="M01" and scene<="M05"
	is_arena=scene=="R03"
	var reliefs := Morning.signature(view)
	var change_shot := (morning!=null) != (not reliefs.is_empty())
	if morning and morning.hero!=view.get("hero"):
		change_shot=true
	var changed := old!=chapter or old_mill!=is_mill or was_arena!=is_arena or change_shot
	camera.rotation_degrees=ANGLE if reliefs.is_empty() else Vector3(-42.,26.,0.)
	if changed:
		zoom=1.
		pan=Vector2.ZERO
		focus_level=-1
	deck.clear()
	for c: Dictionary in view.get("walk",[]):
		deck[cell(c)]=true
	local=NONE
	var present := {}
	for actor: Dictionary in view.get("actors",[]):
		var id := str(actor.hero)
		if id.is_empty() or not HEROES.contains(id):
			continue
		var mine := int(actor.seat)==int(view.seat)
		present[id]=true
		if mine:
			local=cell(actor)
		_cast(id,cell(actor),mine,changed)
	for id: String in actors.keys():
		if not present.has(id):
			var node: Sprite3D = actors[id].sprite
			node.visible=false
			node.queue_free()
			actors.erase(id)
	var w: Dictionary = view.get("world",{})
	var state := [
		chapter, is_mill, is_arena, deck.hash(), view.get("water")=="tim",
		scene=="U02", scene=="P04", scene=="P06", scene in ["M06","R02","B03","B04"],
		w.get("echo"), w.get("left"), w.get("right"), w.get("bolt"), w.get("deck"),
		w.get("gate"), w.get("raft") if w.has("fieldMill") else null,
		w.get("wall"), w.get("broken"), w.get("patch"), w.get("cover"), w.get("bridge"), w.get("land"), w.get("cage"), w.get("lift"),
		w.get("lock0"), w.get("lock1"), w.get("iron"), w.get("pinAt"),
		w.get("grip"), w.get("dogs"), w.get("jack"), w.get("clay"),
		w.get("table"), w.get("closeBowls"), w.get("bags"),
		w.get("stage") if w.has("load") else null,
		w.get("load"), w.get("nearGate"), w.get("highRail"), scene=="D05", reliefs
	]
	# Only the observer's projected objects can change the geometry.
	var field_keys: Array = []
	for key: String in w:
		if key.begins_with("field"):
			field_keys.append(key)
	if not field_keys.is_empty():
		state.append_array([scene,view.seat])
		field_keys.sort()
		for key in field_keys:
			state.append_array([key,w[key]])
	var sig := str(state)
	if sig!=_signature:
		_signature=sig
		_rebuild(w)
	elif morning:
		morning.show_item(w)
	var bench := Vector2.ZERO
	if morning:
		bench=Vector2(4.28,.92)
	elif w.get("table") or w.get("bags"):
		bench=Vector2(1.8,.74)
	wood.set_shader_parameter("bench",bench)
	if is_instance_valid(raft):
		anchor=Vector3(w.get("raft",2),-.23,5.)
		if changed:
			raft.position=anchor
	water.set_shader_parameter("atlas",Spires if chapter in ["R","C","B"] else Streets)
	water.set_shader_parameter("strip",float({"M":1,"P":1,"T":2,"R":0,"C":1,"B":2}.get(chapter,0)))
	water.set_shader_parameter("current",.08 if view.get("water")=="still" else 1.)
	water.set_shader_parameter("quiet",1. if view.get("private",false) else 0.)
	for mat in [water,wood,upper]:
		mat.set_shader_parameter("dawn",1. if chapter=="D" else 0.)
	feeling=str(view.get("feeling",""))
	var shade: Vector3 = {
		"fear": Vector3(.78,.97,1.14),
		"anger": Vector3(1.19,.84,.73),
		"calm": Vector3(.96,1.105,1.08),
		"warm": Vector3(1.13,1.056,.911),
		"check": Vector3(.906,1.036,1.073)
	}.get(feeling,Vector3.ONE)
	for mat in [water,wood,upper]:
		mat.set_shader_parameter("attitude",shade)
	if changed or local.z!=_last_local.z:
		focus_level=-1
	_last_local=local
	_set_focus()
	_frame_camera()
	hud.queue_redraw()

func _set_focus() -> void:
	upper.set_shader_parameter("fade",1. if level()==1 else .49)
	if is_mill:
		upper.set_shader_parameter("lower",position_of(local))

func level() -> int:
	return focus_level if focus_level>=0 else maxi(local.z,0)

func _prepare_floor(w: Dictionary) -> void:
	var key := [chapter,is_mill,deck.keys()]
	if is_mill:
		key.append_array([w.get("bridge"),w.get("land"),w.get("gate"),w.get("cage"),w.get("cover")])
	if _floor_key==key:
		return
	_floor_key=key
	_floor=Sets.new()
	_floor.floorboards(view.get("walk",[]),0,scene)
	if is_mill:
		_floor.mill(w)
		_balcony=Sets.new()
		_balcony.floorboards(view.walk,1,scene)
		_balcony.gallery(w)
	else:
		_balcony=null
		_rotor_mesh=null
		_ferry_mesh=null

func _mill_part(rotor: bool) -> MeshInstance3D:
	var cached := _rotor_mesh if rotor else _ferry_mesh
	if not cached:
		var builder:=Sets.new()
		if rotor:
			builder.wheel()
		else:
			builder.raft()
		var part:=builder.surface(wood)
		if rotor:
			_rotor_mesh=part.mesh
		else:
			_ferry_mesh=part.mesh
		return part
	var instance:=MeshInstance3D.new()
	instance.mesh=cached
	instance.material_override=wood
	instance.cast_shadow=GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	return instance

func _rebuild(w: Dictionary) -> void:
	var raft_pos := raft.position if is_instance_valid(raft) else Vector3(w.get("raft",2),-.23,5.)
	for obj: Node in props.get_children():
		props.remove_child(obj)
		obj.queue_free()
	wheel=null
	raft=null
	morning=null
	_guests.clear()
	_prepare_floor(w)
	var ground: Sets = _floor.working_copy()
	if w.get("keepsake"):
		morning=Morning.new()
		morning.build(ground,props,wood,view)
	else:
		_visitors()
	if is_mill:
		var gallery: Sets = _balcony.working_copy()
		if w.get("fieldMill"):
			MillClues.build(ground,view)
			MillClues.gallery(gallery,view)
		ground.lamps.append_array(gallery.lamps)
		props.add_child(gallery.surface(upper))
		wheel=_mill_part(true)
		props.add_child(wheel)
		wheel.position=Vector3(-.31,1.11,4.34)
		raft=_mill_part(false)
		props.add_child(raft)
		raft.position=raft_pos
	elif not morning and not scene.is_empty():
		if scene=="D05":
			Morning.porch(ground)
		if not w.get("fieldPorch") and int(w.get("fieldSalt",0))!=2:
			ground.village(scene,w)
		if w.get("fieldSalt"):
			SaltClues.build(ground,view)
		if w.get("fieldKids"):
			ChildClues.build(ground,view)
		Field.build(ground,view)
		ground.pair_work(w)
	props.add_child(ground.surface(wood))
	lamps=ground.lamps
	var sources := PackedVector3Array(lamps)
	sources.resize(8)
	for mat in [wood,upper]:
		mat.set_shader_parameter("light_count",mini(lamps.size(),8))
		mat.set_shader_parameter("lights",sources)

func _cast(id: String, dest: Vector3i, mine: bool, reset: bool) -> void:
	if not actors.has(id):
		var sprite := Sprite3D.new()
		var n := HEROES.find(id)
		sprite.texture=Folk
		sprite.region_enabled=true
		sprite.region_rect=Rect2((n%4)*384,floori(n/4.)*512,384,512)
		sprite.pixel_size=.00305
		sprite.texture_filter=BaseMaterial3D.TEXTURE_FILTER_LINEAR
		sprite.no_depth_test=true
		sprite.rotation_degrees=ANGLE
		sprite.render_priority=3 if mine else 2
		sprite.flip_h=dest.x>5
		stage.add_child(sprite)
		_contact(sprite,1.26,.722)
		actors[id]={"sprite":sprite,"point":position_of(dest),"dest":dest,"mine":mine,"trail":[],"phase":0.}
	var a: Dictionary = actors[id]
	if mine!=a.mine:
		a.mine=mine
		a.sprite.render_priority=3 if mine else 2
		reset=true
	if reset:
		a.trail=[]
		a.point=position_of(dest)
		a.sprite.flip_h=dest.x>5
	elif dest!=a.dest:
		a.trail=_blocking(a.dest,dest)
		if a.point.distance_to(position_of(a.dest))>.03:
			a.trail.push_front(position_of(a.dest))
	a.dest=dest
	_pose(a,0.)

## Blocking for a transition already accepted by Go. Only server-provided floor
## cells are used. This never authorises a move, action or interaction.
func _blocking(src: Vector3i, dest: Vector3i) -> Array:
	var q := [src]
	var prev := {src:NONE}
	var doors := [Vector2i(1,1)]
	if view.world.get("bridge"):
		doors.append(Vector2i(5,4))
	if view.world.get("land"):
		doors.append(Vector2i(8,2))
	while not q.is_empty():
		var p: Vector3i = q.pop_front()
		if p==dest:
			break
		for step: Vector3i in [Vector3i.RIGHT,Vector3i.DOWN,Vector3i.LEFT,Vector3i.UP,Vector3i.BACK,Vector3i.FORWARD]:
			var to := p+step
			if not deck.has(to) or prev.has(to):
				continue
			if step.z and not doors.has(Vector2i(p.x,p.y)):
				continue
			q.append(to)
			prev[to]=p
	var points: Array = []
	if not prev.has(dest):
		return [position_of(dest)]
	while dest!=src:
		points.push_front(position_of(dest))
		dest=prev[dest]
	return points

func _pose(a: Dictionary, dt: float) -> void:
	var sprite: Sprite3D = a.sprite
	var foot: Vector3 = a.point
	var moving: bool = not a.trail.is_empty()
	var w: Dictionary = view.get("world",{})
	var aboard: bool = scene=="M04" and w.get("ride",0)==1 and w.get("upper",-1)==(int(view.seat) if a.mine else 1-int(view.seat))
	if moving:
		var target: Vector3 = a.trail.front()
		var distance := (target-foot).dot(camera.basis.x)
		if absf(distance)>.01:
			sprite.flip_h=distance<0.
		var next := foot.move_toward(target,dt*(SPEED+minf(a.trail.size(),14)*.47))
		a.phase=fmod(a.phase+foot.distance_to(next)*3.4,TAU)
		foot=next
		if foot.distance_to(target)<.005:
			a.trail.pop_front()
	elif aboard and is_instance_valid(raft):
		foot=raft.position
	else:
		foot=position_of(a.dest)
	a.point=foot
	var extended := moving and absf(cos(a.phase))>.47
	var pose := Stride if extended else Folk
	if sprite.texture!=pose:
		sprite.texture=pose
	var pulse: float = {"anger":4.7,"calm":1.35,"fear":5.3}.get(feeling,2.4) if a.mine else 2.4
	var breath := sin(elapsed*pulse+(2. if a.mine else .0))*.011
	var bounce := absf(sin(a.phase))*.061 if moving else breath
	var lean := sin(a.phase)*.045 if moving else .0
	if extended:
		bounce-=.091
		sprite.pixel_size=.00322
	else:
		sprite.pixel_size=.00305
	sprite.position=foot+camera.basis.y*(.721+bounce)+camera.basis.x*lean
	sprite.rotation_degrees=camera.rotation_degrees
	if moving:
		sprite.rotate_object_local(Vector3.BACK,-lean*.7)
	elif a.mine and feeling in ["anger","fear"]:
		var sign_x := -1. if sprite.flip_h else 1.
		sprite.rotate_object_local(Vector3.BACK,sign_x*(-.046 if feeling=="anger" else .034))
	(sprite.get_child(0) as Sprite3D).position.y=-.72-bounce
	sprite.modulate.a=.68 if is_mill and a.dest.z!=level() and not a.mine else 1.

func _process(dt: float) -> void:
	if not is_visible_in_tree() or view.is_empty() or size.x<2.:
		return
	elapsed+=dt
	if morning:
		morning.advance(dt)
	_play_guests()
	if is_instance_valid(wheel) and not view.world.get("wheel"):
		wheel.rotate_z(-dt*.44)
	if is_instance_valid(raft):
		raft.position=raft.position.move_toward(anchor,dt*3.2)
		raft.position.y=anchor.y+sin(elapsed*2.7)*.031
		raft.rotation.z=sin(elapsed*1.6)*.029
	for a: Dictionary in actors.values():
		_pose(a,dt)
	if hovering:
		var m := get_local_mouse_position()
		mouse_default_cursor_shape=Control.CURSOR_POINTING_HAND if not hit_action(m).is_empty() else Control.CURSOR_ARROW
	_key_delay=maxf(0.,_key_delay-dt)
	hud.queue_redraw()

func _object_for(id: String) -> Variant:
	var w: Dictionary = view.world
	if w.get("fieldMill"):
		return MillClues.marker(id,view)
	if w.get("fieldSalt"):
		return SaltClues.marker(id,view)
	if w.get("fieldKids"):
		var obj = ChildClues.marker(id,view)
		if obj is Vector3:
			return obj
	return Field.marker(id,view)

func _place_hints() -> void:
	hints.clear()
	for action: Dictionary in view.get("actions",[]):
		if int(action.x)<0:
			continue
		var c := cell(action)
		if morning and c in Morning.CELLS:
			var origin := Morning.place(Morning.CELLS.find(c))
			var at := project(origin+Vector3(.482,.015,.53))
			hints.append({"at":at,"foot":project(origin),"action":action,"level":c.z,"relief":true})
			continue
		var obj = _object_for(action.get("id",""))
		var start := project(obj if obj is Vector3 else position_of(c))
		var elevated := false
		for a: Dictionary in actors.values():
			if a.dest==c and not obj is Vector3:
				elevated=true
		var p := start-Vector2(0,pixels()*(1.68 if elevated else .60))
		p.y=maxf(24.,p.y)
		for i in 12:
			var conflict := false
			for item: Dictionary in hints:
				if p.distance_to(item.at)<34.:
					conflict=true
					break
			if not conflict:
				break
			p+=Vector2(-36. if p.x>size.x*.75 else 36.,13. if p.y<48. else -13.)
		hints.append({"at":p,"foot":start,"action":action,"level":c.z,"object":obj is Vector3})

func hit_action(pos: Vector2) -> Dictionary:
	for item: Dictionary in hints:
		if pos.distance_to(item.at)<=17.:
			return item.action
		if item.get("relief"):
			var within: Vector2 = (pos-item.foot)/pixels()
			if Vector2(within.x,(within.y+.157)*1.17).length()<=.72:
				return item.action
	# A prop with multiple gestures must be selected by its distinct markers.
	var found := {}
	for item: Dictionary in hints:
		if item.get("object") and pos.distance_to(item.foot)<pixels()*.36:
			if not found.is_empty():
				return {}
			found=item.action
	return found

func hit_cell(pos: Vector2) -> Vector3i:
	var approx := camera.position+camera.basis.x*((pos.x-size.x*.5)/pixels())-camera.basis.y*((pos.y-size.y*.5)/pixels())
	for z in ([level(),1-level()] if is_mill else [0]):
		var p := approx-camera.basis.z*((approx.y-float(z)*RISE)/camera.basis.z.y)
		var c := Vector3i(roundi(p.x),roundi(p.z),z)
		if deck.has(c):
			return c
	return NONE

func _walk(c: Vector3i) -> void:
	if c!=NONE and view.get("can_move",false) and deck.has(c):
		intent.emit("move","%d,%d,%d"%[c.x,c.y,c.z])

func _gui_input(event: InputEvent) -> void:
	if event is InputEventMouseButton:
		var e := event as InputEventMouseButton
		if e.button_index==MOUSE_BUTTON_RIGHT:
			dragging=e.pressed
		if not e.pressed:
			return
		match e.button_index:
			MOUSE_BUTTON_LEFT:
				var a := hit_action(e.position)
				if not a.is_empty():
					if str(a.get("disabled","")).is_empty():
						intent.emit(str(a.id),str(a.target))
				else:
					_walk(hit_cell(e.position))
			MOUSE_BUTTON_WHEEL_UP,MOUSE_BUTTON_WHEEL_DOWN:
				var old := zoom
				zoom=clampf(zoom*(1.10 if e.button_index==MOUSE_BUTTON_WHEEL_UP else 1./1.10),.79,2.34)
				pan+=(e.position-size*.5-pan)*(1.-zoom/old)
				_frame_camera()
			MOUSE_BUTTON_MIDDLE:
				zoom=1.
				pan=Vector2.ZERO
				_frame_camera()
		accept_event()
	elif event is InputEventMouseMotion and dragging:
		pan=(pan+event.relative).clamp(-size*.57,size*.57)
		_frame_camera()

func _unhandled_key_input(event: InputEvent) -> void:
	if not is_visible_in_tree() or not event.is_pressed() or local==NONE or not event is InputEventKey:
		return
	var key := event as InputEventKey
	if key.ctrl_pressed or key.meta_pressed or key.alt_pressed:
		return
	if key.physical_keycode==KEY_F and is_mill and not key.echo:
		focus_level=1-level()
		_set_focus()
		_place_hints()
		get_viewport().set_input_as_handled()
		return
	if _key_delay>0. or not view.get("can_move",false):
		return
	var dir := Vector3i.ZERO
	match key.physical_keycode:
		KEY_A,KEY_LEFT: dir=Vector3i.LEFT
		KEY_D,KEY_RIGHT: dir=Vector3i.RIGHT
		KEY_W,KEY_UP: dir=Vector3i.UP
		KEY_S,KEY_DOWN: dir=Vector3i.DOWN
		KEY_E: dir=Vector3i.BACK if local.z==0 else Vector3i.FORWARD
		_: return
	_key_delay=.106
	_walk(local+dir)
	get_viewport().set_input_as_handled()

const Guests := preload("res://world/art/visitors.png")
var _cast_shade: GradientTexture2D
var _guests: Array[Sprite3D] = []

func _contact(sprite: Sprite3D, width: float, depth: float) -> void:
	if not _cast_shade:
		_cast_shade=GradientTexture2D.new()
		_cast_shade.gradient=Gradient.new()
		_cast_shade.gradient.colors=PackedColorArray([Color(.01,.03,.08,.95),Color(.0,.0,.0,.0)])
		_cast_shade.fill=GradientTexture2D.FILL_RADIAL
		_cast_shade.fill_from=Vector2(.5,.5)
		_cast_shade.fill_to=Vector2(.99,.5)
		_cast_shade.width=64
		_cast_shade.height=64
	var shadow := Sprite3D.new()
	shadow.texture=_cast_shade
	shadow.no_depth_test=true
	shadow.pixel_size=width/64.
	shadow.scale.y=.42
	shadow.render_priority=-1
	shadow.position.y=-depth
	sprite.add_child(shadow)

func _visitor(index: int, foot: Vector3, height: float) -> void:
	var sprite := Sprite3D.new()
	sprite.texture=Guests
	var half := Guests.get_size()*.5
	sprite.region_enabled=true
	sprite.region_rect=Rect2((index%2)*half.x,int(index/2.)*half.y,half.x,half.y)
	sprite.pixel_size=height/half.y
	sprite.texture_filter=BaseMaterial3D.TEXTURE_FILTER_LINEAR
	sprite.no_depth_test=true
	sprite.rotation_degrees=ANGLE
	sprite.render_priority=1
	props.add_child(sprite)
	sprite.position=foot+camera.basis.y*(height*.463)
	_contact(sprite,height*.91,height*.42)
	if index==3:
		sprite.modulate.a=.61
		sprite.flip_v=true
	_guests.append(sprite)
	sprite.set_meta("origin",sprite.position)

func _visitors() -> void:
	if view.world.get("dogs"):
		_visitor(2,Vector3(8.25,0,2.7),1.67)
		_visitor(2,Vector3(9.2,0,4.1),1.62)
	match scene:
		"M06":
			_visitor(2,Vector3(6.85,0,3.1),1.91)
			_visitor(2,Vector3(8.2,0,6.5),1.91)
		"R02","R03":
			if is_arena:
				_visitor(0,Vector3(-.32,.04,1.12),2.67)
			else:
				_visitor(0,Vector3(5.9,.04,3.09),2.93)
		"B03","B04":
			_visitor(1,Vector3(5.64,.02,3.27),3.06)
	if view.get("water")=="tim":
		_visitor(3,Vector3(7.67,-1.89,5.21) if is_mill else Vector3(5.1,-.11,6.2),1.61)

func _play_guests() -> void:
	var i := 0
	for sprite: Sprite3D in _guests:
		var p: Vector3 = sprite.get_meta("origin")
		var breath := sin(elapsed*2.97+i*4.6)
		if scene=="M06":
			p.x+=breath*.41+(-2.45 if view.world.get("dog"+str(i),0) else .0)
			p.y+=absf(sin(elapsed*5.+i))*.083
		else:
			p.y+=breath*.033
			p.x+=.035*cos(elapsed*1.54)
		sprite.position=p
		i+=1
