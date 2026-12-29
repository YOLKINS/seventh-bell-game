## Compare a fresh mesh with the cached one, then sample the production
## shaders in both orders on the same Metal viewport at the same scale.
extends SceneTree

const World := preload("res://world/world.gd")
var inputs:=ProjectSettings.globalize_path("res://../build/screens/")

func _initialize() -> void:
    check.call_deferred()

func load_view(label:String) -> Dictionary:
    return JSON.parse_string(FileAccess.get_file_as_string(inputs+label+".json"))

func geometry(w) -> Array:
    var data:=[w.lamps.duplicate()]
    for node in w.props.get_children():
        if node is MeshInstance3D and node.mesh:
            data.append(node.mesh.surface_get_arrays(0))
    return data

func check() -> void:
    var dir:=DirAccess.open(inputs)
    if not dir:
        quit(2)
        return
    var w:=World.new()
    root.add_child(w)
    w.size=Vector2(990,812)
    w.set_process(false)
    var count:=0
    var max_bytes:=0
    for file in dir.get_files():
        if not file.ends_with(".json"):
            continue
        var v:=load_view(file.get_basename())
        w.set_view(v)
        var candidate:=geometry(w)
        var payload:=0
        for floor_set in [w._floor,w._balcony]:
            if floor_set:
                payload+=floor_set._verts.size()*12+floor_set._tones.size()*16+floor_set._indices.size()*4
        max_bytes=maxi(max_bytes,payload)
        w._floor_key=[]
        w._rotor_mesh=null
        w._ferry_mesh=null
        w._signature=""
        w.set_view(v)
        if candidate!=geometry(w):
            push_error("mesh or lighting mismatch "+file)
            quit(1)
            return
        count+=1
        await process_frame
    print("MESH ",count," projections, peak floor array payload bytes=",max_bytes)
    if count<40:
        quit(1)
        return
    if DisplayServer.get_name()=="headless":
        quit()
        return
    var viewport_id:=w.viewport.get_viewport_rid()
    RenderingServer.viewport_set_measure_render_time(viewport_id,true)
    for label in ["porch","hook","T04-pledge-a","rail","C02-letGo-a","tray-D"]:
        var v:=load_view(label)
        var samples:=[[],[]]
        for pass_id in [0,1,1,0]:
            w.wood.shader=[World.Gallery,World.Timber][pass_id]
            w.wood.set_shader_parameter("fade",1.)
            w.set_view(v)
            for j in 38:
                w._process(1./30.)
                await process_frame
                if j>=12:
                    samples[pass_id].append(RenderingServer.viewport_get_measured_render_time_gpu(viewport_id)*1000.)
        for group in samples:
            group.sort()
        print("VIEWPORT ",label," gpu_us_full=",roundi(samples[0][26])," gpu_us_opaque=",roundi(samples[1][26]))
    quit()
