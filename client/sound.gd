extends Node
var stems := {}
var fade: Tween
var level := 70
var dimmed := false
var chapter := ""
var _table := ""
var _relief := Vector2i.ZERO

func _ready() -> void:
    for track in ["wash","crossing","pulse","knock","strike"]:
        var source:AudioStreamWAV=load("res://audio/"+track+".wav")
        var player:=AudioStreamPlayer.new()
        player.name=track
        player.stream=source
        add_child(player)
        player.volume_db=-60
        if track in ["wash","crossing","pulse"]:
            source.loop_mode=AudioStreamWAV.LOOP_FORWARD
            source.loop_begin=0
            source.loop_end=roundi(source.get_length()*source.mix_rate)
            player.play()
        stems[track]=player
    stems.knock.volume_db=-23
    stems.strike.volume_db=-18

func loudness(amount:int) -> void:
    level=amount
    AudioServer.set_bus_mute(0,level==0)
    AudioServer.set_bus_volume_db(0,linear_to_db(maxf(.001,level/100.0))-(11 if dimmed else 0))

func background(value:bool) -> void:
    dimmed=value
    loudness(level)

func scene(n:String) -> void:
    if not _table.is_empty():
        _table=""
        stems.knock.stop()
        stems.knock.pitch_scale=1.
    var tense:=n in ["B03","R03","P06","M06"]
    var quiet:=n in ["curtain","D06"]
    if fade:
        fade.kill()
    fade=create_tween().set_parallel(true)
    fade.tween_property(stems.wash,"volume_db",-26 if quiet else -17,1.7)
    fade.tween_property(stems.crossing,"volume_db",-56 if quiet else (-24 if tense else -15),1.5)
    fade.tween_property(stems.pulse,"volume_db",-19 if tense else -70,1.5)
    if n.length()==3 and n.left(1)!=chapter and chapter!="" and not quiet:
        stems.strike.play()
    if n!="curtain":
        chapter=n.left(1) if n.length()==3 else ""

func touch() -> void:
    if _table.is_empty() and level>0:
        stems.knock.pitch_scale=1.
        stems.knock.play()

# A dry or hollow tap only after a shared action. A private sight line,
# reconnect, repeated view or movement carries no sound to the other client.
func field(previous:Dictionary,current:Dictionary) -> void:
    if level==0 or previous.get("node")!=current.node or previous.get("seat")!=current.seat:
        return
    var before:Dictionary=previous.get("world",{})
    var now:Dictionary=current.get("world",{})
    var tone:=0.
    for key in ["fieldBoard","fieldRaised","fieldCordDraw","fieldCordLoose","fieldSaltMated","fieldGlove","fieldKidLamp","fieldDrive"]:
        if before.has(key) and now.get(key) and now[key]!=before[key]:
            tone=float({"fieldRaised":1.34,"fieldCordDraw":.76,"fieldCordLoose":.6,"fieldSaltMated":1.48,"fieldGlove":1.36,"fieldKidLamp":1.2,"fieldDrive":.69}.get(key,.91))
            if key=="fieldBoard":
                tone=[1.,.62,1.04,1.55][int(now[key])]
    if tone>0.:
        stems.knock.pitch_scale=tone
        stems.knock.play()

## Only a new impression acknowledged by the server makes a sound. Every
## carving makes the same tap, so the sound carries no hint as to its content.
func keepsake(view:Dictionary) -> void:
    var state:Dictionary=view.get("world",{})
    var key:="" if not state.get("keepsake") else str([view.node,view.seat,view.hero])
    var relief:=Vector2i(state.get("focusToken",0),state.get("doneToken",0))
    if key!=_table:
        if not _table.is_empty():
            stems.knock.stop()
            stems.knock.pitch_scale=1.
        _table=key
    elif not key.is_empty() and relief!=_relief and relief.x and level>0:
        stems.knock.pitch_scale=.78 if relief.y!=_relief.y else 1.28
        stems.knock.play()
    _relief=relief

func stop_all() -> void:
    if fade:
        fade.kill()
    for p in stems.values():
        p.stop()
