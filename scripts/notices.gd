extends SceneTree

func _initialize() -> void:
    var f:=FileAccess.open(OS.get_cmdline_user_args()[0],FileAccess.WRITE)
    if not f:
        quit(1)
        return
    f.store_line("Godot Engine")
    f.store_line(Engine.get_license_text())
    for section in Engine.get_copyright_info():
        f.store_line("\n"+section.name)
        for part in section.parts:
            for holder in part.copyright:
                f.store_line(holder)
            f.store_line(part.license)
    var licenses:=Engine.get_license_info()
    for name in licenses:
        f.store_line("\n"+name)
        f.store_line(licenses[name])
    f.close()
    quit()
