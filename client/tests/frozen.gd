## Keep the camera, geometry, actors and shader clock identical. Compare
## actual RGBA buffers on the GPU, not screenshots from two live clocks.
extends SceneTree

const World := preload("res://world/world.gd")
const Light := preload("res://world/wet.gdshaderinc")
var inputs:=ProjectSettings.globalize_path("res://../build/screens/")

func _initialize() -> void:
    start.call_deferred()

func start() -> void:
    if DisplayServer.get_name()=="headless" or not DirAccess.dir_exists_absolute(inputs):
        quit(2)
        return
    var w:=World.new()
    root.add_child(w)
    w.size=Vector2(990,812)
    w.set_process(false)
    var shaders:Array[Shader]=[]
    for v in [World.Gallery,World.Timber]:
        var shader:=Shader.new()
        var frozen_code:="uniform float test_clock;\n"+Light.code.replace("TIME","test_clock")
        shader.code=v.code.replace("#include \"res://world/wet.gdshaderinc\"",frozen_code)
        shaders.append(shader)
    w.upper.shader=shaders[0]
    w.set_view(JSON.parse_string(FileAccess.get_file_as_string(inputs+"B03.json")))
    # Warm both pipelines before comparing. The first draw can use the
    # driver's fallback while compilation finishes.
    for sh in shaders:
        w.wood.shader=sh
        for i in 12:
            await process_frame
    var failures:=0
    var checked:=0
    for file in DirAccess.open(inputs).get_files():
        if not file.ends_with(".json"):
            continue
        var v:Dictionary=JSON.parse_string(FileAccess.get_file_as_string(inputs+file))
        w.set_view(v)
        w._process(.02)
        for clock in [.01,3.029,8.42]:
            var frames:Array[PackedByteArray]=[]
            w.upper.set_shader_parameter("test_clock",clock)
            for sh in shaders:
                w.wood.shader=sh
                w.wood.set_shader_parameter("test_clock",clock)
                await process_frame
                await RenderingServer.frame_post_draw
                var image:=w.viewport.get_texture().get_image()
                if image.is_empty() or image.get_used_rect().get_area()<1000:
                    push_error("blank 3D viewport "+file)
                    quit(1)
                    return
                frames.append(image.get_data())
            checked+=1
            if frames[0]!=frames[1]:
                failures+=1
                push_error("RGBA mismatch "+file+" at "+str(clock))
    print("RGBA ",checked," comparisons, ",failures," mismatches")
    quit(1 if failures>0 or checked<120 else 0)
