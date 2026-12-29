## Four synthetic private projections only. None of the controls here can
## connect to a host or open a player's profile.
extends RefCounted

const World := preload("res://world/world.gd")
const Sound := preload("res://sound.gd")
const HANDS := {"Y":[1,4,5,7,9],"I":[2,3,6,8,10],"D":[2,4,6,8,10],"G":[1,3,5,7,9]}
const LABELS := {
	"Y":["Брусок от створки","Весло","Ремешок","Плашка","Свиток"],
	"I":["Медная пластина","Гиря в хлебных крошках","Мешок муки","Фонарь","Петля"],
	"D":["Труба","Клепало","Клин","Ключ","Рукав"],
	"G":["Клёпка","Пропуск","Мехи","Ведомость","Шнур с узлами"]
}

static func sample(h: String, seat: int, end: bool, walk: Array) -> Dictionary:
	var w := {"keepsake":1 if h in ["Y","I"] else 2,"focusToken":0,"markToken":0,"doneToken":0}
	var actions := []
	for i in 5:
		var n: int = HANDS[h][i]
		w["token"+str(i)]=n
		var p: Vector3i = [Vector3i(2,4,0),Vector3i(4,4,0),Vector3i(6,4,0),Vector3i(8,4,0),Vector3i(5,6,0)][i]
		actions.append({"id":("story.share.read.trace" if end else "keep.look.")+str(n),
			"target":"","x":p.x,"y":p.y,"z":0,"label":LABELS[h][i],"disabled":"","hint":"Прочесть про себя." if end else "Рассмотреть"})
	if end:
		w.doneToken=1
		w.focusToken=w.token3
		w.markToken=w.token3
	return {"hero":h,"seat":seat,"node":"D06" if end else "D05","world":w,"walk":walk,
		"actions":actions,"private":true,"can_move":false,"end":end,"feeling":{"Y":"check","I":"calm","G":"warm","D":"silent"}[h],
		"actors":[{"x":5,"y":7,"z":0,"hero":h,"seat":seat}],"partner":"","title":"Пять оттисков",
		"text":"Хозяйка вытерла ладони о передник. «Пока похлёбка доходит, по одному делу с каждого приму. За какое возьмёшься?»",
		"goal":"Рассмотрите оттиски. Метка у вас одна. Её увидите только вы.","thought":"","hint":"",
		"hp":6,"coins":3,"ready":false,"waiting":false,"journal":[],"inventory":[]}

static func run(tree: SceneTree, world: World, walk: Array, check: Callable, output: String) -> void:
	var sound := Sound.new()
	tree.root.add_child(sound)
	sound.loudness(0)
	var issued := []
	world.intent.connect(func(action: String,target: String) -> void: issued.append([action,target]))
	var press := InputEventMouseButton.new()
	press.button_index=MOUSE_BUTTON_LEFT
	press.pressed=true
	var variants := {}
	for h: String in HANDS:
		for end: bool in [false,true]:
			var view := sample(h, int(h in ["I","G"]) ^ int(end),end,walk)
			var public_view: Dictionary = view.duplicate(true)
			world.set_view(view)
			sound.keepsake(view)
			var desk := world.morning
			check.call(desk.hero==h and desk.trays.size()==5 and world.hints.size()==5,"five impressions "+h)
			check.call(world.actors.size()==1 and world.actors.has(h) and world.actors[h].mine,"private projection "+h)
			for n: int in desk.trays:
				var obj: MeshInstance3D = desk.trays[n].model
				check.call(obj.mesh!=null and obj.mesh.get_surface_count()==1,"one relief mesh")
				variants[hash(obj.mesh.surface_get_arrays(0))]=true
			for size: Vector2 in [Vector2(485,610),Vector2(819,640),Vector2(1139,802)]:
				world.size=size
				for i in 5:
					var item: Dictionary = world.hints[i]
					var xy: Vector2 = world.project(desk.trays[HANDS[h][i]].model.position)
					check.call(Rect2(Vector2.ZERO,size).grow(-17.).has_point(item.at),"marker visible "+h)
					for at: Vector2 in [xy,item.at]:
						issued.clear()
						press.position=at
						world._gui_input(press)
						check.call(issued==[[view.actions[i].id,""]],"click relief "+h+" "+str(i))
			if not output.is_empty() and DisplayServer.get_name()!="headless":
				await tree.process_frame
				await tree.process_frame
				await RenderingServer.frame_post_draw
				var frame := tree.root.get_texture().get_image()
				check.call(frame.save_png(output+view.node+"-"+h+".png")==OK,"morning capture")
			check.call(view==public_view,"renderer mutated Go projection")
			view.actions[1].disabled="Закрыто"
			world.set_view(view)
			issued.clear()
			press.position=world.hints[1].foot
			world._gui_input(press)
			check.call(issued.is_empty(),"disabled relief")
			view.actions=[]
			view.world.focusToken=view.world.token1
			sound.keepsake(view)
			world.set_view(view)
			world._gui_input(press)
			check.call(issued.is_empty() and world.hints.is_empty(),"panel only")
			world._process(.2)
			var elapsed := desk.phase
			var pose := desk.hand.transform
			world.set_view(view)
			check.call(desk==world.morning and desk.phase==elapsed and pose==desk.hand.transform,"no repeat on update")
			check.call(desk.mark==view.world.markToken and desk.focused==view.world.focusToken,"preview separate from seal")
			check.call(not sound.stems.knock.playing and desk.phase>0. and desk.phase<1.,"silent feedback")
			world._process(1.)
			check.call(desk.phase==1. and pose!=desk.hand.transform,"one gesture, then rest")
			world.pan=Vector2(100,40)
			world.zoom=2.
			view.world={"table":1}
			world.set_view(view)
			sound.keepsake(view)
			check.call(not world.morning and world.pan==Vector2.ZERO and world.zoom==1.,"remove private close-up")
			check.call(not desk.hand.is_inside_tree(),"no private props behind curtain")
			await tree.process_frame
	check.call(variants.size()==20,"twenty different carvings")
	sound.stop_all()
	sound.queue_free()
	await tree.create_timer(.16).timeout
