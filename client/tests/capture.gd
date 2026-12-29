extends SceneTree

var app
var path: String

func _initialize() -> void:
    run.call_deferred()

func shot(tag:String) -> void:
    for i in range(9):
        await process_frame
    # The menu normally stops drawing as soon as it settles.
    app.queue_redraw()
    await RenderingServer.frame_post_draw
    var img:=root.get_texture().get_image()
    print(tag," ",img.get_size())
    if img.save_png(path+"/"+tag+".png")!=OK:
        quit(1)

func run() -> void:
    path=ProjectSettings.globalize_path("res://../build/screens")
    DirAccess.make_dir_recursive_absolute(path)
    app=load("res://main.tscn").instantiate()
    app.link.base_path=path+"/test-"+str(OS.get_process_id())+"/"
    root.add_child(app)
    app.change_option("volume",0)
    app.close_dialog()
    await shot("menu")
    app.start_options()
    await shot("host")
    app.join_options()
    await shot("join")
    app.link.stop_search()
    var d:={
        "node":"O02","hero":"I","partner":"","seat":1,"title":"Кем войти в Дол?",
        "text":"Ива · Вернула вчерашний стук скобы. Могу повторить чужое движение. Прежний отголосок тогда умрёт.",
        "goal":"Примерьте ремесло и подтвердите выбор.","hint":"","thought":"",
        "private":true,"ready":false,"waiting":false,"end":false,"inventory":[],"journal":[],
        "coins":0,"hp":8,"actions":[{"id":"choose","label":"Я — Ива","hint":"Выбор закрепится, когда готовы оба.","target":"O02:0:0","disabled":"","x":-1,"y":-1,"z":0}]
    }
    app.link.mode="night"
    app.render(d,true)
    await shot("heroes")
    var dir:=DirAccess.open(path)
    for file in dir.get_files():
        if file.ends_with(".json"):
            var v=JSON.parse_string(FileAccess.get_file_as_string(path+"/"+file))
            app.render(v,true)
            await shot(file.get_basename())
    app.sound.stop_all()
    await create_timer(.3).timeout
    quit()
