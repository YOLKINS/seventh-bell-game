## Run with --headless --script res://world/smoke.gd. With Metal add
## -- /tmp/sequence- to also save screenshots with this prefix.
extends SceneTree

const World := preload("res://world/world.gd")
var issued: Array = []
var failures := 0

func _initialize() -> void:
	call_deferred("_run")

func check(ok: bool, context: String) -> void:
	if not ok:
		failures+=1
		push_error(context)

func _deck(scene: String) -> Array:
	var walk: Array = []
	if scene.begins_with("M0") and scene<"M06":
		var level := 0
		for rows in [[".xxxxx......",".xx..x..xxx.",".xx..x..x...",".xx..x..xxx.",".xx......xx.",".xx......xx.",".xx......xx.",".xxxx.xxxxx."],[".xxxxxxxxxx.",".xxxxxxxxxx.",".xx....xx...",".xx........."]]:
			for r in rows.size():
				for i in rows[r].length():
					if rows[r][i]=="x":
						walk.append({"x":i,"y":r+1,"z":level})
			level+=1
	else:
		for x in (range(7) if scene=="R03" else range(1,11)):
			for y in (range(4) if scene=="R03" else range(2,9)):
				if scene=="O04" and ((x==6 and y==5) or (x in [5,6,7] and y in [6,7])):
					continue
				walk.append({"x":x,"y":y,"z":0})
	return walk

func _run() -> void:
	var world := World.new()
	root.add_child(world)
	world.size=Vector2(990,812)
	world.intent.connect(func(id: String, target: String) -> void: issued.append([id,target]))
	var actors := [{"x":3,"y":5,"z":0,"hero":"Y","seat":0},{"x":7,"y":6,"z":0,"hero":"I","seat":1}]
	var view := {"node":"O04","walk":[],"world":{"upper":0,"raft":3},"actors":actors,"seat":0,"water":"still","actions":[],"can_move":true}
	var extra := {
		"M07":{"iron":1,"seam":2,"grip":2,"press":3,"vibration":3},
		"R09":{"iron":2,"voice":1,"overlap":1},
		"C04":{"iron":3,"pinAt":2,"seam":1,"damp":1,"dogs":1,"jack":1,"clay":1},
		"C03":{"window":5}, "B02":{"gratePoint":1,"probeRight":1},
		"U05":{"load":2,"highRail":1,"stage":2,"loadPass":1},
		"D05":{"table":1,"closeBowls":1,"taps":3}
	}
	var scenes := ["O04","M01","M02","M06","T03","P06","R03","C01","U02","B03","D01"] + extra.keys()
	for scene in scenes:
		view.world=extra.get(scene,{"upper":0,"raft":3})
		var mill: bool=scene in ["M01","M02"]
		actors[0].x=3
		actors[0].z=1 if mill else 0
		actors[0].y=2 if mill else 5
		actors[1].x=2 if mill else 7
		actors[1].y=5 if mill else 6
		view.seat=1 if scene=="M02" else 0
		if scene=="O04":
			actors[1].x=9
		if scene=="R03":
			actors[0].x=1
			actors[0].y=2
			actors[1].x=4
			actors[1].y=2
		view.node=scene
		view.walk=_deck(scene)
		view.actions=[{"x":4,"y":2,"z":1 if mill else 0,"id":"pull","label":"Проверить тягу","target":"45","disabled":""}]
		world.set_view(view)
		world.set_view(view)
		check(world.actors.size()==2,"shared actors")
		check(world.local==world.cell(actors[view.seat]),"view seat")
		check(world.actors[actors[view.seat].hero].mine, "actor ownership")
		var press := InputEventMouseButton.new()
		press.pressed=true
		press.button_index=MOUSE_BUTTON_LEFT
		press.position=world.hints[0].at
		issued.clear()
		world._gui_input(press)
		check(issued==[["pull","45"]],"click marker on "+scene)
		for a: Dictionary in world.actors.values():
			a.trail=[]
		await process_frame
		await process_frame
		if DisplayServer.get_name()!="headless" and OS.get_cmdline_user_args().size():
			await RenderingServer.frame_post_draw
			var out: String = OS.get_cmdline_user_args()[0]+scene+".png"
			check(root.get_texture().get_image().save_png(out)==OK,"capture")
	for stage in [{"node":"U05","world":{"load":1,"nearGate":1,"stage":2}},{"node":"D05","world":{"bags":3}},{"node":"R09","world":{"upperMark":1,"turned":1}}]:
		view.node=stage.node
		view.world=stage.world
		world.set_view(view)
		await process_frame
	view.actions=[]
	view.actors=[actors[0]]
	view.can_move=false
	world.set_view(view)
	check(world.actors.size()==1 and not world.actors.has("I"),"private projection")
	var pos := Vector3i(5,7,0)
	var click := InputEventMouseButton.new()
	click.pressed=true
	click.button_index=MOUSE_BUTTON_LEFT
	click.position=world.project(world.position_of(pos))
	issued.clear()
	world._gui_input(click)
	check(issued.is_empty(),"private movement")
	view.can_move=true
	world.set_view(view)
	world._gui_input(click)
	check(issued==[["move","5,7,0"]],"ground coordinates")
	actors[0].x=5
	actors[0].y=7
	view.feeling="anger"
	world.set_view(view)
	var character: Dictionary=world.actors.Y
	var step_seen := false
	for tick in 90:
		world._process(.02)
		if character.sprite.texture==World.Stride:
			step_seen=true
	check(step_seen and character.trail.is_empty(),"animated movement")
	check(world.feeling=="anger" and character.point==world.position_of(pos),"private mood and destination")
	var output := "" if OS.get_cmdline_user_args().is_empty() else OS.get_cmdline_user_args()[0]
	await preload("res://world/morning_smoke.gd").run(self,world,_deck("D05"),check,output)
	print("world smoke · ",scenes.size()," sets + 3 variants + 8 morning views · ",failures," failed")
	quit(0 if failures==0 else 1)
