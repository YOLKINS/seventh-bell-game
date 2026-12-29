package party

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const protocol = 1

type Options struct {
	Path   string
	Mode   string
	Shared bool // two places physically share one display
	Resume bool
	Port   int
}
type Info struct {
	Port  int    `json:"port"`
	Host  string `json:"host"`
	Code  string `json:"code"`
	Token string `json:"token"`
}

type command struct {
	Type    string `json:"type"`
	Version int    `json:"v,omitempty"`
	Seat    *int   `json:"seat,omitempty"`
	Key     string `json:"key,omitempty"`
	ID      string `json:"id,omitempty"`
	Action  string `json:"action,omitempty"`
	Target  string `json:"target,omitempty"`
}

type client struct {
	c    *websocket.Conn
	out  chan []byte
	last []byte
}
type Server struct {
	mu        sync.Mutex
	s         *store
	players   [2]*client
	info      Info
	http      *http.Server
	listener  net.Listener
	discovery net.PacketConn
	closed    bool
}

func Listen(o Options) (*Server, Info, error) {
	address := "0.0.0.0"
	if o.Shared {
		address = "127.0.0.1"
	}
	l, err := net.Listen("tcp4", net.JoinHostPort(address, strconv.Itoa(o.Port)))
	if err != nil {
		return nil, Info{}, err
	}
	db, err := openStore(o.Path, o.Mode, o.Shared, o.Resume)
	if err != nil {
		l.Close()
		return nil, Info{}, err
	}
	var key [24]byte
	rand.Read(key[:])
	number, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		l.Close()
		db.db.Close()
		return nil, Info{}, err
	}
	info := Info{l.Addr().(*net.TCPAddr).Port, "127.0.0.1", fmt.Sprintf("%06d", number.Int64()), hex.EncodeToString(key[:])}
	if !o.Shared {
		info.Host = homeIP()
	}
	s := &Server{s: db, listener: l, info: info}
	mux := http.NewServeMux()
	mux.HandleFunc("/bell", s.connect)
	s.http = &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	if !o.Shared {
		d, err := net.ListenPacket("udp4", ":47437")
		if err == nil {
			s.discovery = d
			go announce(d, info.Port)
		}
	}
	go s.http.Serve(l)
	return s, info, nil
}
func homeIP() string {
	out := "127.0.0.1"
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		a, _ := i.Addrs()
		for _, raw := range a {
			n, ok := raw.(*net.IPNet)
			if !ok || n.IP.To4() == nil || !n.IP.IsPrivate() {
				continue
			}
			if i.Name == "en0" || i.Name == "en1" {
				return n.IP.String()
			}
			if out == "127.0.0.1" {
				out = n.IP.String()
			}
		}
	}
	return out
}
func announce(c net.PacketConn, port int) {
	b := make([]byte, 64)
	for {
		n, addr, e := c.ReadFrom(b)
		if e != nil {
			return
		}
		if string(b[:n]) == "seventh-bell/1?" {
			c.WriteTo([]byte(fmt.Sprintf("seventh-bell/1 %d", port)), addr)
		}
	}
}
func (s *Server) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	for _, p := range s.players {
		if p != nil {
			p.c.Close()
		}
	}
	s.mu.Unlock()
	if s.discovery != nil {
		s.discovery.Close()
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	s.http.Shutdown(ctx)
	s.s.db.Close()
}

var upgrader = websocket.Upgrader{HandshakeTimeout: 5 * time.Second, CheckOrigin: func(r *http.Request) bool { return r.Header.Get("Origin") == "" }}

func read(c *websocket.Conn) (command, error) {
	var cmd command
	kind, b, e := c.ReadMessage()
	if e != nil {
		return cmd, e
	}
	if kind != websocket.TextMessage {
		return cmd, errors.New("text only")
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if e = d.Decode(&cmd); e != nil {
		return cmd, e
	}
	if d.Decode(new(any)) != io.EOF {
		return cmd, errors.New("trailing data")
	}
	return cmd, nil
}
func (s *Server) connect(w http.ResponseWriter, r *http.Request) {
	remote, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(remote)
	if !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() {
		http.Error(w, "LAN only", http.StatusForbidden)
		return
	}
	c, e := upgrader.Upgrade(w, r, nil)
	if e != nil {
		return
	}
	defer c.Close()
	c.SetReadLimit(4096)
	c.SetReadDeadline(time.Now().Add(8 * time.Second))
	init, e := read(c)
	reject := func(msg string) { c.WriteJSON(map[string]string{"type": "reject", "message": msg}) }
	if e != nil || init.Type != "hello" || init.Version != protocol || init.Seat == nil || init.Action != "" || init.ID != "" || init.Target != "" {
		reject("На обоих Mac нужна одна версия игры")
		return
	}
	seat := *init.Seat
	host := init.Key == s.info.Token && ip.IsLoopback()
	if seat < 0 || seat > 1 || (!host && (s.s.shared || seat != 1 || init.Key != s.info.Code)) || (host && !s.s.shared && seat != 0) {
		reject("Проверьте код входа у создателя ночи")
		return
	}
	p := &client{c: c, out: make(chan []byte, 16)}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	if old := s.players[seat]; old != nil && !host {
		s.mu.Unlock()
		reject("Это место уже занято. Дождитесь закрытия прежнего соединения")
		return
	}
	if host {
		for i, old := range s.players {
			if old != nil && (s.s.shared || seat == i) {
				s.players[i] = nil
				old.c.Close()
			}
		}
	}
	s.players[seat] = p
	s.broadcast()
	s.mu.Unlock()
	go p.writeLoop()
	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.players[seat] == p {
			s.players[seat] = nil
			if !s.closed {
				s.broadcast()
			}
		}
		close(p.out)
	}()
	for {
		c.SetReadDeadline(time.Now().Add(32 * time.Second))
		cmd, e := read(c)
		if e != nil {
			return
		}
		s.mu.Lock()
		if s.closed || s.players[seat] != p {
			s.mu.Unlock()
			return
		}
		if cmd.Type == "ping" {
			p.send(map[string]string{"type": "pong"})
			s.mu.Unlock()
			continue
		}
		msg := ""
		switch {
		case cmd.Type != "act" || cmd.Seat != nil || cmd.Key != "" || cmd.Version != 0 || cmd.ID == "" || len(cmd.ID) > 100 || len(cmd.Target) > 1000 || len(cmd.Action) > 64 || cmd.Action == "":
			msg = "Неверная команда"
		case !s.both() && !s.s.state.CanReadAlone(seat, cmd.Action):
			msg = "Ждём возвращения спутника"
		default:
			if err := s.s.apply(seat, cmd); err != nil {
				msg = err.Error()
			} else {
				s.broadcast()
			}
		}
		p.send(map[string]string{"type": "ack", "id": cmd.ID, "message": msg})
		s.mu.Unlock()
	}
}
func (s *Server) both() bool { return s.s.shared || s.players[0] != nil && s.players[1] != nil }
func (s *Server) broadcast() {
	for i, p := range s.players {
		if p == nil {
			continue
		}
		v := s.s.state.View(i)
		if !s.both() && v.Node == "D06" {
			for j, a := range v.Actions {
				if !s.s.state.CanReadAlone(i, a.ID) {
					v.Actions[j].Disabled = "Показать отрывок можно, когда спутник вернётся."
				}
			}
		}
		data, _ := json.Marshal(map[string]any{"type": "view", "both": s.both(), "mode": s.s.mode, "view": v})
		if !bytes.Equal(data, p.last) {
			p.last = data
			p.enqueue(data)
		}
	}
}
func (p *client) send(obj any) { b, _ := json.Marshal(obj); p.enqueue(b) }
func (p *client) enqueue(b []byte) {
	select {
	case p.out <- b:
	default:
		p.c.Close()
	}
}
func (p *client) writeLoop() {
	for b := range p.out {
		p.c.SetWriteDeadline(time.Now().Add(8 * time.Second))
		if p.c.WriteMessage(websocket.TextMessage, b) != nil {
			p.c.Close()
			return
		}
	}
}
