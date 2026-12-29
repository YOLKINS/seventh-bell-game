extends SceneTree
# Run explicitly against a cleanly unpacked .app. Nothing is loaded from
# the editor project or from the player's saved games.
var host
var guest
var failed := false
var stop := false
var folder := ""
var step := "start"

func _initialize() -> void:
    run.call_deferred()

func fail(msg:String) -> void:
    if not failed:
        failed=true
        printerr("PACKAGE FAIL ",step," ",msg)
        quit(1)

func make_client(name:String):
    var app=load("res://main.tscn").instantiate()
    app.link.base_path=folder+"/"+name+"/"
    root.add_child(app)
    app.sound.loudness(0)
    app.link.denied.connect(fail)
    app.link.acknowledged.connect(func(msg):
        if msg!="":
            fail(msg))
    return app

func run() -> void:
    create_timer(30).timeout.connect(func():
        if not stop:
            fail("timeout"))
    folder=OS.get_environment("TMPDIR").path_join("bell-"+str(OS.get_process_id()))
    if not folder.is_absolute_path() or FileAccess.file_exists("res://world/smoke.gd"):
        fail("release only")
        return
    host=make_client("a")
    guest=make_client("b")
    step="host"
    host.host("night",false,"")
    while host.stage!="playing" and not failed:
        await process_frame
    step="guest"
    guest.link.join(host.link.address,host.link.guest_code)
    while (not host.together or not guest.together) and not failed:
        await process_frame
    for item in ["0skip","1skip","0heroY","1heroI","0choose","1choose"]:
        step=item
        var app=host if item[0]=="0" else guest
        for cmd in app.view.actions:
            if cmd.id==item.substr(1):
                app.act(cmd.id,cmd.target)
                break
        while app.link.busy() and not failed:
            await process_frame
        await process_frame
        await process_frame
    if host.view.node!="O03" or guest.view.node!="O03" or host.view.text==guest.view.text:
        fail("projections")
        return
    print("PACKAGE OK  exported resources + LAN + 2 private prologues")
    stop=true
    guest.link.shutdown()
    guest.sound.stop_all()
    host.quit_game()
