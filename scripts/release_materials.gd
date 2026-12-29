extends SceneTree
func _initialize() -> void:
    var base:="res://world/"
    var include:=FileAccess.get_file_as_string(base+"wet.gdshaderinc")
    var world:=FileAccess.get_file_as_string(base+"world.gd")
    for texture in ["wet","gallery","river"]:
        var text:=FileAccess.get_file_as_string(base+texture+".gdshader")
        text=text.replace("#include \"res://world/wet.gdshaderinc\"",include)
        var material:=Shader.new()
        material.code=text
        var dest:String=base+texture+".res"
        var err:=ResourceSaver.save(material,dest,ResourceSaver.FLAG_COMPRESS)
        if err!=OK or (load(dest) as Shader).code!=text:
            push_error("Material packaging failed")
            quit(1)
            return
        var path:String=base+texture+".gdshader"
        if not world.contains(path):
            quit(1)
            return
        world=world.replace(path,dest)
    var output:=FileAccess.open(base+"world.gd",FileAccess.WRITE)
    output.store_string(world)
    output.close()
    quit()
