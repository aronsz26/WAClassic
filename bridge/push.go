// WA Classic by aronsz26, https://github.com/aronsz26/WAClassic. GPLv3 with attribution terms, see bridge/LICENSE and NOTICE.

package main

// Classic Push: the phone's cpnsd (CPNs) keeps one connection on /api/push and shows our
// notifications while WA Classic isn't running (no VoIP socket, no app wake-ups).
// The app tells us its notification settings and its own texts (in its language) on /api/push/prefs,
// per Classic Push device, so the notifications look like the ones the app shows itself.

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/aronsz26/WA4S/bridge/cpns"
)

type pushPrefs struct {
	Messages   bool   `json:"messages"`
	Groups     bool   `json:"groups"`
	MsgSound   string `json:"msgSound"`   // file in the app, "default", or "" for none
	GroupSound string `json:"groupSound"` //
	CallSound  string `json:"callSound"`
	// kind -> label ("image": "Foto" ...), plus "message", "from" ("Message from %@"),
	// "call", "videoCall" ("%@: Incoming voice call"), "missed", "missedVideo"
	Labels map[string]string `json:"labels"`
	Video  bool              `json:"video"` // video calls turned on in the app
}

var defaultPushPrefs = pushPrefs{Messages: true, Groups: true, MsgSound: "default", GroupSound: "default", CallSound: "default",
	Labels: map[string]string{"image": "Photo", "video": "Video", "audio": "Audio", "sticker": "Sticker", "document": "Document",
		"location": "Location", "contact": "Contact", "message": "Message", "from": "Message from %@",
		"view-once-photo": "Photo, view once – only on your phone", "view-once-video": "Video, view once – only on your phone",
		"view-once-media": "Media, view once – only on your phone",
		"call":            "%@: Incoming voice call", "videoCall": "%@: Incoming video call", "missed": "%@: Missed voice call", "missedVideo": "%@: Missed video call"}}

type pushState struct {
	hub   *cpns.Hub
	path  string
	mu    sync.Mutex
	prefs map[string]pushPrefs // classic push device id -> settings
}

func (b *Bridge) setupPush(dataDir, token string) *pushState {
	ps := &pushState{path: filepath.Join(dataDir, "push-prefs.json"), prefs: map[string]pushPrefs{}}
	if data, err := os.ReadFile(ps.path); err == nil {
		json.Unmarshal(data, &ps.prefs)
	}
	ps.hub = cpns.NewHub(cpns.Options{
		Auth: func(r *http.Request) bool {
			ok := subtle.ConstantTimeCompare([]byte(r.Header.Get("X-WA4S-Token")), []byte(token)) == 1
			if !ok {
				time.Sleep(2 * time.Second) // slow down guessing, like the rest of the api
			}
			return ok
		},
	})
	go b.pushLoop(ps)
	return ps
}

func (ps *pushState) get(dev string) pushPrefs {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	p, ok := ps.prefs[dev]
	if !ok {
		return defaultPushPrefs
	}
	return p
}

func (p pushPrefs) label(key string) string {
	if s := p.Labels[key]; s != "" {
		return s
	}
	if s := defaultPushPrefs.Labels[key]; s != "" {
		return s
	}
	return p.label("message")
}

// "%@" from the app's strings
func fill(format, name string) string { return strings.Replace(format, "%@", name, 1) }

// same text as WANotificationText in the app
func (p pushPrefs) messageText(m Message) string {
	text := m.Text
	if m.Kind == "audio" {
		text = p.label("audio")
	} else if m.Kind != "text" {
		if text != "" {
			text = p.label(m.Kind) + ": " + text
		} else {
			text = p.label(m.Kind)
		}
	}
	if strings.HasSuffix(m.Chat, "@g.us") && m.Name != "" {
		return fmt.Sprintf("%s @ %s: %s", m.Name, m.ChatName, text)
	}
	return m.ChatName + ": " + text
}

// POST /api/push/prefs {"dev": "<classic push device id>", "prefs": {...}}
func (b *Bridge) apiPushPrefs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Dev   string    `json:"dev"`
		Prefs pushPrefs `json:"prefs"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil || req.Dev == "" {
		http.Error(w, "dev and prefs needed", http.StatusBadRequest)
		return
	}
	ps := b.push
	ps.mu.Lock()
	ps.prefs[req.Dev] = req.Prefs
	data, _ := json.Marshal(ps.prefs)
	ps.mu.Unlock()
	if err := os.WriteFile(ps.path, data, 0o600); err != nil {
		httpErr(w, err, 500)
		return
	}
	var devices []map[string]any
	for _, d := range ps.hub.Devices() {
		devices = append(devices, map[string]any{"dev": d.Dev, "since": d.Since.Unix(), "lastSeen": d.LastSeen.Unix()})
	}
	writeJSON(w, map[string]any{"ok": true, "connected": devices})
}

// follows the store like the app's background socket did (only=incoming) and notifies the phones
func (b *Bridge) pushLoop(ps *pushState) {
	ctx := context.Background()
	since := b.store.upd.Load()
	badge := b.store.UnreadTotal()
	var ringID, missedID string
	for {
		ch := b.store.waitChan()
		cur := b.store.upd.Load()
		msgs, err := b.store.Updates(since, 200)
		if err != nil {
			log.Printf("cpns: %v", err)
			time.Sleep(10 * time.Second)
			continue
		}
		next := cur
		var fresh []Message
		for _, m := range msgs {
			if m.Upd > next {
				next = m.Upd
			}
			// created > since: reactions and status changes bump old messages
			if m.FromMe || m.Created <= since || m.Kind == "call" || m.TS < time.Now().Unix()-3600 || b.isMuted(ctx, m.Chat) {
				continue
			}
			fresh = append(fresh, m)
		}
		if len(msgs) == 200 {
			next = msgs[len(msgs)-1].Upd
		}
		call := b.calls.changedSince(since)
		since = next

		unread := b.store.UnreadTotal()
		fresh = b.withNames(ctx, fresh)
		for i, m := range fresh {
			if i >= 5 {
				break // like the app: no flood after a long time offline
			}
			m, n := m, unread
			group := strings.HasSuffix(m.Chat, "@g.us")
			ps.hub.NotifyEach(func(t cpns.Target) *cpns.Event {
				p := ps.get(t.Dev)
				if (group && !p.Groups) || (!group && !p.Messages) {
					return nil
				}
				sound := p.MsgSound
				if group {
					sound = p.GroupSound
				}
				name := m.ChatName
				if name == "" {
					name = "WhatsApp"
				}
				return &cpns.Event{Alert: p.messageText(m), AlertPrivate: fill(p.label("from"), name), Sound: sound,
					Badge: &n, Data: map[string]any{"chat": m.Chat}}
			})
		}
		if len(fresh) > 0 {
			badge = unread
		} else if unread != badge {
			badge = unread
			ps.hub.Badge(unread)
		}

		// calls: ringing, then missed if it ended without anyone answering here
		if call != nil && call.Incoming {
			c := *call
			name := c.Name
			if name == "" {
				name = "WhatsApp"
			}
			switch {
			case c.State == "ringing" && c.ID != ringID:
				ringID = c.ID
				ps.hub.NotifyEach(func(t cpns.Target) *cpns.Event {
					p := ps.get(t.Dev)
					key := "call"
					if p.Video && c.Video {
						key = "videoCall"
					}
					// the phone starts the app in the background and it rings like with its own socket;
					// the banner only shows if the app can't be started
					return &cpns.Event{Alert: fill(p.label(key), name), Sound: p.CallSound,
						Data: map[string]any{"call": c.ID, "chat": c.Peer}, Launch: true}
				})
			case c.State == "ended" && c.Since == 0 && c.Reason != "local" && c.ID != missedID:
				missedID = c.ID
				ps.hub.NotifyEach(func(t cpns.Target) *cpns.Event {
					p := ps.get(t.Dev)
					key := "missed"
					if p.Video && c.Video {
						key = "missedVideo"
					}
					return &cpns.Event{Alert: fill(p.label(key), name), Sound: p.MsgSound, Data: map[string]any{"chat": c.Peer}}
				})
			}
		}
		<-ch
	}
}
