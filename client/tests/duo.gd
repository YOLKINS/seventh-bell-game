extends SceneTree
# Two full clients, two separate profiles and the actual Go executable.
var host
var guest
var directory: String
var frames := 0
var last := "boot"
var bad := false

func _initialize() -> void:
    play.call_deferred()

func _process(_delta:float) -> bool:
    frames+=1
    if frames>7000:
        fail("timeout after "+last)
        return true
    return false

func fail(reason:String) -> void:
    if bad:
        return
    bad=true
    printerr("DUO FAILED ",reason)
    quit(1)

func client(role:String):
    var app=load("res://main.tscn").instantiate()
    app.link.base_path=directory+role+"/"
    root.add_child(app)
    app.link.denied.connect(func(msg): fail(role+" "+msg))
    app.link.acknowledged.connect(func(msg):
        if msg!="":
            fail(last+" "+msg))
    app.change_option("volume",0)
    app.close_dialog()
    if not AudioServer.is_bus_mute(0):
        fail("audio")
    return app

func projection(tag:String,app) -> void:
    var path:=ProjectSettings.globalize_path("res://../build/screens/")
    DirAccess.make_dir_recursive_absolute(path)
    var file:=FileAccess.open(path+tag+".json",FileAccess.WRITE)
    file.store_string(JSON.stringify(app.view))
    file.close()

func send(app,action:String) -> void:
    last=action
    for a in app.view.actions:
        if a.id==action and a.disabled=="":
            if int(a.x)>=0 and app.view.node in ["O04","M02","M03","M04","T02","T04","R09","C02","D05"] and not app.view.world.get("keepsake"):
                var delivered:=false
                for marker in app.map.hints:
                    if marker.action.id!=a.id:
                        continue
                    if app.map.hit_action(marker.at).get("id","")!=a.id:
                        fail("overlapping map hints "+app.view.node+" "+a.id)
                        return
                    var click:=InputEventMouseButton.new()
                    click.pressed=true
                    click.button_index=MOUSE_BUTTON_LEFT
                    click.position=marker.at
                    app.map._gui_input(click)
                    delivered=true
                    break
                if not delivered:
                    fail("missing map marker "+app.view.node+" "+a.id)
                    return
            else:
                app.act(a.id,a.target)
            if not app.link.busy():
                fail("did not dispatch "+action)
                return
            while app.link.busy() and not bad:
                await process_frame
            await process_frame
            await process_frame
            return
    fail("unavailable "+action+" at "+app.view.node)

# Send the host's announcement through a real UDP socket. Keep the test
# local even when other copies of the game are on the same Wi-Fi network.
func find_host() -> String:
    var results:Array[String]=[]
    var remember:=func(addr:String): results.append(addr)
    guest.link.discovered.connect(remember)
    guest.link.search()
    if not guest.link._discovery:
        fail("discovery socket")
        return ""
    guest.link._next_scan=Time.get_ticks_msec()+10000
    var endpoint:=PacketPeerUDP.new()
    if endpoint.set_dest_address("127.0.0.1",guest.link._discovery.get_local_port())!=OK:
        fail("discovery destination")
        return ""
    var port:String=host.link.address.get_slice(":",1)
    for packet in ["seventh-bell/0 "+port,"seventh-bell/1 0","seventh-bell/1 65536","seventh-bell/1 "+port]:
        if endpoint.put_packet(packet.to_ascii_buffer())!=OK:
            fail("discovery send")
            return ""
    for i in 30:
        await process_frame
        if not results.is_empty():
            break
    endpoint.close()
    guest.link.discovered.disconnect(remember)
    guest.link.stop_search()
    if results!=[host.link.address]:
        fail("discovery reply")
        return ""
    return results[0]

func play() -> void:
    directory=ProjectSettings.globalize_path("res://../build/duo-"+str(OS.get_process_id())+"/")
    var wire=preload("res://wire.gd")
    var cases=JSON.parse_string(FileAccess.get_file_as_string(ProjectSettings.globalize_path("res://../contracts/exchange.json")))
    if not wire.valid(cases.entry,"hello") or not wire.valid(cases.step,"act") or not wire.valid(cases.ok,"ack"):
        fail("protocol examples")
        return
    for payload in cases.refused:
        if wire.valid(payload,"hello"):
            fail("accepted invalid greeting")
            return
    host=client("first")
    guest=client("second")
    host.host("demo",false,"")
    while host.stage!="playing" and not bad:
        await process_frame
    if host.together or host.link.guest_code.length()!=6:
        fail("lobby")
        return
    var discovered:=await find_host()
    if bad:
        return
    guest.link.join(discovered,host.link.guest_code)
    while (not host.together or not guest.together) and not bad:
        await process_frame
    if host.view.seat!=0 or guest.view.seat!=1:
        fail("wrong seats")
    var original:String=JSON.stringify(guest.view)
    await send(host,"reply1")
    if original!=JSON.stringify(guest.view):
        fail("private response")
    for cmd in ["0skip","1skip","0heroY","0choose","1heroI","1choose"]:
        await send(host if cmd[0]=="0" else guest,cmd.substr(1))
    if host.view.node!="O04" or guest.view.node!="O04":
        fail("missing third door")
    await send(host,"gutter")
    original=JSON.stringify(guest.view)
    await send(host,"look")
    projection("porch",host)
    await send(host,"crouch")
    projection("porch_pin",host)
    if guest.view.thought==host.view.thought:
        fail("shared private clue")
    if original!=JSON.stringify(guest.view):
        fail("private footprint")
    await send(guest,"chalk")
    projection("porch_wall",guest)
    await send(guest,"tap0")
    await send(host,"prop")
    await send(guest,"pin0")
    await send(host,"turnBoard")
    await send(host,"ditch")
    projection("porch_door",host)
    await send(host,"inn")
    await send(host,"wood")
    var before:int=guest.view.coins
    await send(guest,"wood")
    if host.view.coins!=before+2 or guest.view.coins!=before+2:
        fail("bad receipt")
    host.journal()
    host.close_dialog()
    await send(host,"leave")
    await send(guest,"leave")
    await send(host,"winch")
    await send(guest,"pole")
    await send(host,"pull")
    projection("winch",host)
    projection("hook",guest)
    guest.link.socket.close()
    last="reconnect"
    while host.together and not bad:
        await process_frame
    while (not guest.together or not host.together) and not bad:
        await process_frame
    await send(guest,"hook1")
    await send(host,"strain")
    await send(guest,"feelTow")
    await send(host,"haul")
    if host.view.node!="M03" or guest.view.node!="M03":
        fail("wrong catch")
    var save:String=host.link.record
    guest.home()
    host.home()
    host.host("demo",false,save)
    while host.stage!="playing" and not bad:
        await process_frame
    guest.link.join(host.link.address,host.link.guest_code)
    while (not host.together or not guest.together) and not bad:
        await process_frame
    if host.view.node!="M03" or guest.view.node!="M03":
        fail("queued state lost")
    print("LAN OK  O01 -> O04 -> O05 -> M01 -> M03  disconnect + resume")
    guest.home()
    host.home()
    host.host("night",true,"")
    while host.stage!="playing" and not bad:
        await process_frame
    await send(host,"skip")
    host.pass_turn()
    await process_frame
    if host.stage!="curtain" or host.link.active or not host.view.is_empty() or host.map!=null:
        fail("curtain")
    host.take_turn(1)
    while host.stage!="playing" and not bad:
        await process_frame
    await send(host,"skip")
    await send(host,"heroI")
    await send(host,"choose")
    host.pass_turn()
    host.take_turn(0)
    while host.stage!="playing" and not bad:
        await process_frame
    await send(host,"heroY")
    await send(host,"choose")
    if host.view.node!="O03" or not host.view.private:
        fail("prologue")
    projection("yar",host)
    host.pass_turn()
    host.take_turn(1)
    while host.stage!="playing" and not bad:
        await process_frame
    projection("iva",host)
    print("LOCAL OK  two prologues, closed handoff")
    frames=0
    Engine.max_fps=140
    for label in OS.get_cmdline_user_args():
        await trace(label)
    for app in [host,guest]:
        app.link.shutdown()
        app.sound.stop_all()
    await create_timer(.25).timeout
    quit(1 if bad else 0)
func trace(name:String) -> void:
    var path:=ProjectSettings.globalize_path("res://../build/traces/"+name+".json")
    var steps=JSON.parse_string(FileAccess.get_file_as_string(path))
    if not steps is Array or steps.size()<100:
        fail("trace empty")
        return
    host.home()
    guest.home()
    host.host("night",false,"")
    while host.stage!="playing" and not bad:
        await process_frame
    guest.link.join(host.link.address,host.link.guest_code)
    while (not host.together or not guest.together) and not bad:
        await process_frame
    var shown:={}
    var index:=0
    var drop:=false
    var released:=false
    for step in steps:
        if bad:
            return
        var who=host if step.seat==0 else guest
        if who.view.node!=step.node:
            fail(name+" step "+str(index)+" expected "+step.node+", saw "+who.view.node)
            return
        if step.node in ["M04","T03","P06","R03","C03","U02","B03","D05"] and not shown.has(step.node) and name=="YI0":
            projection(step.node,who)
        if step.node=="D05" and not shown.has("D05") and name in ["YI0","DG0"]:
            for app in [host,guest]:
                projection("tray-"+app.view.hero,app)
        if step.action=="story.ask.d1.R" and name in ["YI0","DG0"]:
            projection("ask-"+who.view.hero,who)
        var peer=guest if who==host else host
        var compare:bool=(str(step.action).begins_with("keep.") and step.action!="keep.seal") or (step.node=="C02" and step.action in ["measure","glove","tag","stamp1","think2"]) or (step.node=="R09" and step.action in ["soot","case","flipSlip","peg1","rub","ink1","fold","kneel"]) or (step.node=="O04" and step.action in ["look","chalk","ditch"]) or (step.node=="P04" and step.action=="inspect")
        if name=="YI0" and step.action in ["saltJoin","case","pledge","soot","ink1","showProof","letGo","giveGlove","mount"]:
            projection(step.node+"-"+step.action+"-a",host)
            projection(step.node+"-"+step.action+"-b",guest)
        if name=="YI2" and step.action=="lowmark":
            projection("lookout",host)
            projection("rail",guest)
        var before:String=JSON.stringify(peer.view) if compare else ""
        shown[step.node]=true
        await send(who,step.action)
        if compare and before!=JSON.stringify(peer.view):
            fail("private cursor crossed to the other projection")
            return
        if (step.node=="R03" and step.action=="ready" and not drop) or (step.node=="C02" and step.action=="letGo" and not released):
            if step.node=="R03":
                drop=true
            else:
                released=true
            last=step.node+" reconnect"
            var planned_host:String=JSON.stringify(host.view)
            var planned:String=JSON.stringify(guest.view)
            guest.link.socket.close()
            while host.together and not bad:
                await process_frame
            while (not guest.together or not host.together) and not bad:
                await process_frame
            if JSON.stringify(guest.view)!=planned or JSON.stringify(host.view)!=planned_host:
                fail("plan lost")
                return
        index+=1
    if not drop or not released or not host.view.end or not guest.view.end or host.view.node!="D06" or guest.view.node!="D06":
        fail("epilogues")
        return
    if name=="YI0":
        projection("D06",host)
    if name in ["YI0","DG0"]:
        await check_archive()
        if bad:
            return
    for app in [host,guest]:
        app.journal(true)
        await process_frame
        app.close_dialog()
    print("NIGHT OK ",name,"  commands=",index," scenes=",shown.size(),"  two endings")
    print("REPLAY ",directory+"first/nights/"+host.link.record+".sqlite")
    frames=0

func check_archive() -> void:
    last="private morning"
    var archived:String=JSON.stringify(guest.view)
    var chosen:="trace"+str(int(host.view.world.markToken))
    await send(host,"story.share.read."+chosen)
    if JSON.stringify(guest.view)!=archived or host.view.world.focusToken!=host.view.world.markToken:
        fail("archive preview leaked or wrong relief")
        return
    await send(host,"story.share.close")
    guest.home()
    while host.view.actions.size()>0 and not bad:
        await send(host,"story.share.read.deed")
        if host.view.actions.back().disabled!="":
            break
        await send(host,"story.share.close")
    if bad or not host.together or not host.view.end or host.view.actions.back().id!="story.share.give.deed":
        fail("cannot privately read after guest left")
        return
    await send(host,"story.share.close")
    await send(host,"story.share.read."+chosen)
    var part:String=host.view.text
    guest.link.join(host.link.address,host.link.guest_code)
    while (not guest.together or host.view.actions.back().disabled!="") and not bad:
        await process_frame
    if JSON.stringify(guest.view)!=archived:
        fail("guest saw preview on reconnect")
        return
    await send(host,"story.share.give."+chosen)
    await send(guest,"story.share.letter")
    if not str(guest.view.text).ends_with(part):
        fail("different text in the letter")
        return
    await send(guest,"story.share.close")
    print("ARCHIVE OK  silent preview + guest leaves + return + excerpt")
