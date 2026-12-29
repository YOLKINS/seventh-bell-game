extends Node

signal changed(view: Dictionary, together: bool)
signal status(message: String)
signal denied(message: String)
signal acknowledged(message: String)
signal discovered(address: String)
signal opened

const Protocol := preload("res://wire.gd")
const WIRE := 1
const PORT := 47437
var base_path := "user://"
var socket: WebSocketPeer
var active := false
var joining := false
var is_host := false
var shared := false
var my_place := 0
var mode := ""
var address := ""
var public_address := ""
var guest_code := ""
var record := ""
var saves := ConfigFile.new()
var _key := ""
var _file := ""
var _pid := -1
var _starting := false
var _start_time := 0
var _retry_at := 0
var _last_in := 0
var _last_out := 0
var _pending := {}
var _discovery: PacketPeerUDP
var _auth := false
var _both := false
var _next_scan := 0
var _opening := false
var _last_hello := 0

func _ready() -> void:
    if FileAccess.file_exists(base_path+"nights.cfg"):
        saves.load(base_path+"nights.cfg")
    for folder in ["runs","nights"]:
        DirAccess.make_dir_recursive_absolute(ProjectSettings.globalize_path(base_path + folder))

func _id() -> String:
    return Crypto.new().generate_random_bytes(14).hex_encode()

func listen(route: String, table: bool, saved := "") -> void:
    shutdown()
    stop_search()
    mode = route
    shared = table
    is_host = true
    record = _id() if saved.is_empty() else saved
    my_place = int(saves.get_value(saved,"seat",0)) if table and saved!="" else 0
    _file = ProjectSettings.globalize_path(base_path+"runs/"+_id()+".json")
    var bin := OS.get_executable_path().get_base_dir().path_join("bell-core")
    if OS.has_feature("editor"):
        bin = ProjectSettings.globalize_path("res://../build/bell-core")
    var db := ProjectSettings.globalize_path(base_path+"nights/"+record+".sqlite")
    var args := PackedStringArray(["-db",db,"-mode",mode,"-ready",_file,"-owner",str(OS.get_process_id())])
    if table:
        args.append("-table")
    if saved!="":
        args.append("-resume")
    _pid = OS.create_process(bin,args)
    if _pid<=0:
        denied.emit("Не удалось открыть книгу ночи. Проверьте установку игры.")
        return
    _starting = true
    _opening = true
    _start_time = Time.get_ticks_msec()

func join(at: String, pin: String) -> void:
    shutdown()
    stop_search()
    is_host = false
    shared = false
    address = at.strip_edges()
    public_address = address
    my_place = 1
    _key = pin.strip_edges()
    guest_code = ""
    _opening = true
    _open_socket()

func _open_socket() -> void:
    _auth = false
    _last_hello = Time.get_ticks_msec()
    _last_in = _last_hello
    _last_out = _last_hello
    active = true
    joining = true
    socket = WebSocketPeer.new()
    socket.inbound_buffer_size = 1048576
    var err := socket.connect_to_url("ws://"+address+"/bell")
    if err!=OK:
        shutdown()
        denied.emit("Проверьте адрес второго Mac и номер порта.")

func _process(_delta: float) -> void:
    var now := Time.get_ticks_msec()
    if _discovery:
        if now >= _next_scan:
            _next_scan = now + 2000
            _discovery.set_dest_address("255.255.255.255", PORT)
            _discovery.put_packet("seventh-bell/1?".to_ascii_buffer())
        while _discovery and _discovery.get_available_packet_count()>0:
            var parts := _discovery.get_packet().get_string_from_ascii().split(" ")
            if parts.size()==2 and parts[0]=="seventh-bell/1" and parts[1].is_valid_int():
                var port := int(parts[1])
                if port>0 and port<=65535:
                    discovered.emit(_discovery.get_packet_ip()+":"+str(port))
    if _starting:
        if FileAccess.file_exists(_file):
            var obj = JSON.parse_string(FileAccess.get_file_as_string(_file))
            if not obj is Dictionary:
                return
            _starting = false
            if obj.has("error"):
                denied.emit(obj.error)
                return
            _key = obj.token
            guest_code = obj.code
            public_address = obj.host+":"+str(int(obj.port))
            address = "127.0.0.1:"+str(int(obj.port))
            _open_socket()
        elif now-_start_time > 15000 or (now-_start_time>2000 and not OS.is_process_running(_pid)):
            shutdown()
            denied.emit("Ночь не открылась. Проверьте путь к игре и разрешение локальной сети.")
        return
    if not active:
        return
    if not socket:
        if now>=_retry_at:
            _open_socket()
        return
    socket.poll()
    var state := socket.get_ready_state()
    if state==WebSocketPeer.STATE_OPEN:
        if joining:
            socket.send_text(JSON.stringify({"type":"hello","v":WIRE,"seat":my_place,"key":_key}))
            joining = false
        while socket and socket.get_available_packet_count()>0:
            _last_in = now
            var data = JSON.parse_string(socket.get_packet().get_string_from_utf8())
            var kind = data.get("type",null) if data is Dictionary else null
            if not kind is String or not kind in ["reject","view","ack","pong"] or not Protocol.valid(data,kind) or (kind=="view" and data.view.seat!=my_place):
                shutdown()
                denied.emit("Неверный формат ответа. Установите одинаковую версию на оба Mac.")
                return
            _receive(data)
        if socket and now-_last_out>5000:
            socket.send_text(JSON.stringify({"type":"ping"}))
            _last_out = now
    if not active:
        return
    if (state==WebSocketPeer.STATE_CLOSED or now-_last_in>16000 or (not _auth and now-_last_hello>9000)):
        if _opening:
            shutdown()
            denied.emit("Нет ответа. Выберите одну сеть Wi-Fi и проверьте адрес создателя.")
            return
        if socket:
            socket.close()
        socket = null
        _retry_at = now+1750
        _auth = false
        status.emit("Связь прервалась. Возвращаемся к вашей роли…")

func _receive(data: Dictionary) -> void:
    match data.get("type",""):
        "reject":
            if not _opening:
                socket.close()
                socket = null
                _retry_at = Time.get_ticks_msec()+1900
                status.emit("Ожидаем восстановления соединения…")
            else:
                shutdown()
                denied.emit(data.message)
        "view":
            var first := not _auth
            _auth = true
            _opening = false
            mode = data.mode
            if first:
                if is_host:
                    saves.set_value(record,"route",mode)
                    saves.set_value(record,"table",shared)
                    if not saves.has_section_key(record,"time"):
                        saves.set_value(record,"time",Time.get_datetime_string_from_system(false,true).left(16))
                    saves.set_value(record,"seat",my_place)
                    saves.save(base_path+"nights.cfg")
                opened.emit()
            if is_host and data.both and data.view.partner!="" and data.view.hero!="" and not saves.has_section_key(record,"pair"):
                var pair:String=data.view.hero+data.view.partner if my_place==0 else data.view.partner+data.view.hero
                saves.set_value(record,"pair",pair)
                saves.save(base_path+"nights.cfg")
            var available:bool=data.both or data.view.node=="D06"
            var retry:bool=available and (first or not _both)
            _both=available
            if retry and not _pending.is_empty():
                socket.send_text(JSON.stringify(_pending))
            changed.emit(data.view,data.both)
        "ack":
            if data.id == _pending.get("id",""):
                _pending.clear()
                acknowledged.emit(data.message)

func act(action: String, target: String) -> void:
    if not _auth or not socket or not _pending.is_empty():
        return
    _pending={"type":"act","action":action,"target":target,"id":_id()}
    socket.send_text(JSON.stringify(_pending))

func busy() -> bool:
    return not _pending.is_empty()

func cover() -> void:
    if socket:
        socket.close()
    socket = null
    active = false
    _auth = false

func take(place: int) -> void:
    my_place = place
    _opening = true
    _open_socket()

func search() -> void:
    stop_search()
    _discovery=PacketPeerUDP.new()
    if _discovery.bind(0,"0.0.0.0")!=OK:
        _discovery=null
        return
    _discovery.set_broadcast_enabled(true)
    _next_scan=0

func stop_search() -> void:
    if _discovery:
        _discovery.close()
        _discovery=null

func shutdown() -> void:
    cover()
    _pending.clear()
    _starting = false
    if _pid>0:
        var stop := FileAccess.open(_file+".stop",FileAccess.WRITE)
        if stop:
            stop.close()
        _pid=-1
    _key=""
    guest_code=""
    public_address=""

func _exit_tree() -> void:
    stop_search()
    shutdown()
