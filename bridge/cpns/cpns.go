// Copy of CPNs/go/cpns.go (github.com/aronsz26/CPNs), kept here so the bridge builds on its own.
// Change it there first, then copy it over.

// Package cpns is the bridge side of CPNs (Classic Push) (see docs/PROTOCOL.md):
// it takes over GET /api/push on the bridge's own HTTP/HTTPS port and keeps one line-based
// connection per phone, so cpnsd can show notifications without the app running.
//
//	hub := cpns.NewHub(cpns.Options{Auth: func(r *http.Request) bool { return r.Header.Get("X-WA4S-Token") == token }})
//	mux.Handle("/api/push", hub)
//	hub.Notify(cpns.Event{Alert: "Anna: hi", AlertPrivate: "Message from Anna", Sound: "Tri-tone.caf", Badge: &n, Data: map[string]any{"chat": jid}})
package cpns

import (
	"bufio"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	Version     = 1
	upgradeName = "cpns/1"
	// the name before the rename, phones with an older daemon still send it
	upgradeOld = "classicpush/1"
	maxLine    = 8 << 10
)

// Event is one notification. Alert is shown when the phone allows previews, AlertPrivate otherwise.
type Event struct {
	Alert        string
	AlertPrivate string
	Sound        string
	Badge        *int
	Data         map[string]any
	// Launch wakes the app in the background so it can take over itself (an incoming call rings in the app).
	// The banner is then only the fallback for when the app can't be started.
	Launch bool
}

// Target is the phone an event is built for, so the bridge can use that phone's language and settings
type Target struct {
	Dev     string
	Preview bool
}

// one notification, built per phone when it goes out (also when it's resent later)
type entry struct {
	id    uint64
	at    time.Time
	build func(Target) *Event
}

type Options struct {
	// Auth decides whether the request may connect (same token as the rest of the bridge's API)
	Auth func(r *http.Request) bool
	// Ping is the interval suggested to phones (default 30 min)
	Ping time.Duration
	// Keep is how many recent events are kept for phones that were away (default 100)
	Keep int
	// MaxAge: older events are not resent after a reconnect (default 1 h)
	MaxAge time.Duration
	// Idle: a connection silent this long is closed (default 2 h 5 min, phones ping at most hourly)
	Idle time.Duration
	Logf func(format string, args ...any)
}

type Hub struct {
	opt    Options
	epoch  uint32
	mu     sync.Mutex
	nextID uint64
	recent []entry
	badge  *int
	conns  map[*phone]bool
}

type DeviceInfo struct {
	Dev       string
	Remote    string
	Since     time.Time
	LastSeen  time.Time
	Preview   bool
	LastAcked uint64
}

type phone struct {
	hub     *Hub
	c       net.Conn
	w       *bufio.Writer
	wmu     sync.Mutex
	dev     string
	preview bool
	since   time.Time
	seen    time.Time
	acked   uint64
	sent    uint64
}

func NewHub(o Options) *Hub {
	if o.Ping == 0 {
		o.Ping = 30 * time.Minute
	}
	if o.Keep == 0 {
		o.Keep = 100
	}
	if o.MaxAge == 0 {
		o.MaxAge = time.Hour
	}
	if o.Idle == 0 {
		o.Idle = 2*time.Hour + 5*time.Minute
	}
	if o.Logf == nil {
		o.Logf = log.Printf
	}
	var b [4]byte
	rand.Read(b[:])
	ep := binary.BigEndian.Uint32(b[:])
	if ep == 0 {
		ep = 1
	}
	return &Hub{opt: o, epoch: ep, conns: map[*phone]bool{}}
}

// Epoch is random per hub, phones use it to notice a bridge restart
func (h *Hub) Epoch() uint32 { return h.epoch }

// Notify sends e to every connected phone and keeps it for phones that reconnect within MaxAge
func (h *Hub) Notify(e Event) {
	if e.Badge != nil {
		b := *e.Badge
		h.mu.Lock()
		h.badge = &b
		h.mu.Unlock()
	}
	h.NotifyEach(func(Target) *Event { return &e })
}

// NotifyEach builds the notification per phone (language, settings); nil leaves that phone out
func (h *Hub) NotifyEach(build func(Target) *Event) {
	h.mu.Lock()
	h.nextID++
	e := entry{id: h.nextID, at: time.Now(), build: build}
	h.recent = append(h.recent, e)
	if len(h.recent) > h.opt.Keep {
		h.recent = h.recent[len(h.recent)-h.opt.Keep:]
	}
	list := h.phonesLocked()
	h.mu.Unlock()
	for _, p := range list {
		p.sendEvent(e)
	}
}

// Badge only changes the icon number, e.g. after reading on another device
func (h *Hub) Badge(n int) {
	h.mu.Lock()
	h.badge = &n
	list := h.phonesLocked()
	h.mu.Unlock()
	for _, p := range list {
		p.send(map[string]any{"t": "badge", "badge": n})
	}
}

func (h *Hub) Devices() []DeviceInfo {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []DeviceInfo
	for p := range h.conns {
		out = append(out, DeviceInfo{Dev: p.dev, Remote: p.c.RemoteAddr().String(), Since: p.since, LastSeen: p.seen,
			Preview: p.preview, LastAcked: p.acked})
	}
	return out
}

func (h *Hub) phonesLocked() []*phone {
	list := make([]*phone, 0, len(h.conns))
	for p := range h.conns {
		if p.dev != "" {
			list = append(list, p)
		}
	}
	return list
}

func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	upgrade := r.Header.Get("Upgrade")
	if !strings.EqualFold(upgrade, upgradeName) && !strings.EqualFold(upgrade, upgradeOld) {
		http.Error(w, "cpns/1 upgrade needed", http.StatusUpgradeRequired)
		return
	}
	if h.opt.Auth != nil && !h.opt.Auth(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "no hijack", http.StatusInternalServerError)
		return
	}
	c, rw, err := hj.Hijack()
	if err != nil {
		return
	}
	c.SetDeadline(time.Time{})
	rw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: " + upgrade + "\r\nConnection: Upgrade\r\n\r\n")
	if rw.Flush() != nil {
		c.Close()
		return
	}
	p := &phone{hub: h, c: c, w: rw.Writer, since: time.Now(), seen: time.Now()}
	h.mu.Lock()
	h.conns[p] = true
	h.mu.Unlock()
	p.run(rw.Reader)
}

type inMsg struct {
	T       string `json:"t"`
	V       int    `json:"v"`
	Dev     string `json:"dev"`
	Epoch   uint32 `json:"epoch"`
	Ack     uint64 `json:"ack"`
	Preview *bool  `json:"preview"`
	N       int    `json:"n"`
	ID      uint64 `json:"id"`
}

func (p *phone) run(r *bufio.Reader) {
	h := p.hub
	defer func() {
		h.mu.Lock()
		delete(h.conns, p)
		h.mu.Unlock()
		p.c.Close()
		if p.dev != "" {
			h.opt.Logf("cpns: %s gone after %s", p.dev, time.Since(p.since).Round(time.Second))
		}
	}()
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024), maxLine)
	for {
		p.c.SetReadDeadline(time.Now().Add(h.opt.Idle))
		if !sc.Scan() {
			return
		}
		var m inMsg
		if json.Unmarshal(sc.Bytes(), &m) != nil {
			continue
		}
		h.mu.Lock()
		p.seen = time.Now()
		h.mu.Unlock()
		switch m.T {
		case "hello":
			if p.dev != "" || m.Dev == "" {
				continue
			}
			p.hello(m)
		case "ping":
			p.send(map[string]any{"t": "pong", "n": m.N})
		case "ack":
			h.mu.Lock()
			if m.ID > p.acked && m.ID <= h.nextID {
				p.acked = m.ID
			}
			h.mu.Unlock()
		}
	}
}

func (p *phone) hello(m inMsg) {
	h := p.hub
	ack := m.Ack
	if m.Epoch != h.epoch {
		ack = 0 // bridge restarted, the phone's ids mean nothing here
	}
	h.mu.Lock()
	p.dev = m.Dev
	p.preview = m.Preview == nil || *m.Preview
	p.acked = ack
	// one connection per device: a reconnect replaces the old, half-dead one
	for q := range h.conns {
		if q != p && q.dev == p.dev {
			delete(h.conns, q)
			q.c.Close()
		}
	}
	var resend []entry
	cutoff := time.Now().Add(-h.opt.MaxAge)
	for _, e := range h.recent {
		if e.id > ack && e.at.After(cutoff) {
			resend = append(resend, e)
		}
	}
	badge := h.badge
	// welcome and the resent events go out before anything Notify sends meanwhile:
	// take the write lock before letting go of the hub, Notify waits for it and skips what was resent
	p.wmu.Lock()
	h.mu.Unlock()
	h.opt.Logf("cpns: %s connected from %s (ack %d, %d to resend)", p.dev, p.c.RemoteAddr(), ack, len(resend))
	err := p.sendLocked(map[string]any{"t": "welcome", "v": Version, "epoch": h.epoch, "ping": int(h.opt.Ping / time.Second)})
	for _, e := range resend {
		if err == nil {
			err = p.sendEventLocked(e)
		}
	}
	if err == nil && len(resend) == 0 && badge != nil {
		p.sendLocked(map[string]any{"t": "badge", "badge": *badge})
	}
	p.wmu.Unlock()
}

func (p *phone) sendEvent(e entry) {
	p.wmu.Lock()
	defer p.wmu.Unlock()
	p.sendEventLocked(e)
}

func (p *phone) sendEventLocked(en entry) error {
	if en.id <= p.sent {
		return nil
	}
	e := en.build(Target{Dev: p.dev, Preview: p.preview})
	if e == nil {
		p.sent = en.id // nothing for this phone, but it counts as handled
		return nil
	}
	alert := e.Alert
	if !p.preview && e.AlertPrivate != "" {
		alert = e.AlertPrivate
	}
	m := map[string]any{"t": "event", "id": en.id, "ts": en.at.Unix(), "alert": alert}
	if e.Sound != "" {
		m["sound"] = e.Sound
	}
	if e.Badge != nil {
		m["badge"] = *e.Badge
	}
	if len(e.Data) > 0 {
		m["data"] = e.Data
	}
	if e.Launch {
		m["launch"] = true
	}
	err := p.sendLocked(m)
	if err == nil {
		p.sent = en.id
	}
	return err
}

func (p *phone) send(m map[string]any) error {
	p.wmu.Lock()
	defer p.wmu.Unlock()
	return p.sendLocked(m)
}

func (p *phone) sendLocked(m map[string]any) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	p.c.SetWriteDeadline(time.Now().Add(30 * time.Second))
	p.w.Write(b)
	p.w.WriteByte('\n')
	err = p.w.Flush()
	if err != nil {
		p.c.Close()
	}
	return err
}
