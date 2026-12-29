## Measure at native resolution using the two-client test's synthetic views.
## No sockets, real player profiles or screen contents are logged.
extends SceneTree

var app
var draws:=0
var cap:=30
var failed:=false
var root_dir:=ProjectSettings.globalize_path("res://../build/screens/")

func _initialize() -> void:
    # Keep samples at the stated cap even if another app takes focus.
    process_frame.connect(func(): Engine.max_fps=cap)
    RenderingServer.frame_post_draw.connect(count_draw)
    run.call_deferred()

func count_draw() -> void:
    draws+=1

func sample(label:String, frames:int) -> void:
    for j in 15:
        await process_frame
    var first:=draws
    var start:=Time.get_ticks_usec()
    for j in frames:
        await process_frame
    var delivered:=draws-first
    if label in ["menu","options","return"]:
        if delivered>frames/10. and not OS.get_cmdline_user_args().has("--reference"):
            push_error("idle redraws "+label)
            failed=true
    elif delivered!=frames:
        push_error("missed animated frames "+label)
        failed=true
    print("FRAME ",label," loops=",frames," draws=",draws-first," ms=",roundi((Time.get_ticks_usec()-start)/1000.))

func load_view(label:String) -> Dictionary:
    return JSON.parse_string(FileAccess.get_file_as_string(root_dir+label+".json"))

func geometry() -> int:
    var key:=[app.map.lamps]
    for node in app.map.props.get_children():
        if node is MeshInstance3D and node.mesh:
            var arrays:Array=node.mesh.surface_get_arrays(0)
            key.append([arrays[Mesh.ARRAY_VERTEX],arrays[Mesh.ARRAY_COLOR],arrays[Mesh.ARRAY_INDEX]])
    return hash(key)

func run() -> void:
    app=load("res://main.tscn").instantiate()
    app.link.base_path=ProjectSettings.globalize_path("res://../build/profile-"+str(OS.get_process_id())+"/")
    root.add_child(app)
    app.sound.loudness(0)
    Engine.max_fps=30
    await sample("menu",90)
    app.start_options()
    await sample("options",45)
    var first:=load_view("porch")
    app.render(first,true)
    await sample("water",90)
    app.render(load_view("hook"),true)
    await sample("mill",90)
    for pair in [["porch","porch_pin"],["hook","winch"],["R09-soot-a","R09-ink1-a"],["C02-letGo-a","C02-letGo-b"],["T04-pledge-a","T04-pledge-b"]]:
        var a:=load_view(pair[0])
        var b:=load_view(pair[1])
        app.render(a,true)
        await process_frame
        var fingerprints:=[]
        var times:=[]
        for i in 26:
            var v:Dictionary=b if i%2 else a
            var start:=Time.get_ticks_usec()
            app.map.set_view(v)
            var elapsed:=Time.get_ticks_usec()-start
            if i>=2:
                times.append(elapsed)
            if i in [2,3,24,25]:
                fingerprints.append(geometry())
            await process_frame
        times.sort()
        print("APPLY ",pair[0]," median_us=",times[12]," p95_us=",times[22]," geometry=",fingerprints)
        if fingerprints.slice(0,2)!=fingerprints.slice(2):
            push_error("unstable geometry "+str(pair))
            quit(1)
            return
    cap=60
    app.render(first,true)
    await sample("water60",120)
    app.render(load_view("winch"),true)
    await sample("mill60",120)
    cap=30
    app.home()
    await sample("return",45)
    app.sound.stop_all()
    app.queue_free()
    await create_timer(.3).timeout
    quit(1 if failed else 0)
