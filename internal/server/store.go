package server

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const maxNotes = 200

type note struct {
	ID      string `json:"id"`
	Text    string `json:"text"`
	Device  string `json:"device"`
	Updated int64  `json:"updated"`
}

type appState struct {
	Root      string         `json:"root"`
	Pin       string         `json:"pin"`
	Downloads map[string]int `json:"downloads"`
	Notes     []note         `json:"notes"`
}

// store 把下载次数和共享文本落在配置目录，重启后仍然保留。
type store struct {
	mu   sync.Mutex
	path string
	data appState
}

func openStore() *store {
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "ezshare")
	_ = os.MkdirAll(dir, 0o755)

	s := &store{path: filepath.Join(dir, "state.json")}
	s.data = appState{Downloads: map[string]int{}}
	if b, err := os.ReadFile(s.path); err == nil {
		_ = json.Unmarshal(b, &s.data)
	}
	if s.data.Downloads == nil {
		s.data.Downloads = map[string]int{}
	}
	return s
}

func (s *store) flush() {
	b, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, s.path)
}

func (s *store) getRoot() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data.Root
}

func (s *store) getPin() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data.Pin
}

func (s *store) setPin(pin string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Pin = pin
	s.flush()
}

func (s *store) setRoot(dir string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Root = dir
	s.flush()
}

func (s *store) bumpDownload(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Downloads[key]++
	s.flush()
}

func (s *store) downloadCount(key string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data.Downloads[key]
}

func (s *store) listNotes() []note {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]note, len(s.data.Notes))
	copy(out, s.data.Notes)
	return out
}

func (s *store) addNote(text, device string) note {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := note{ID: newID(), Text: text, Device: device, Updated: time.Now().UnixMilli()}
	s.data.Notes = append([]note{n}, s.data.Notes...)
	if len(s.data.Notes) > maxNotes {
		s.data.Notes = s.data.Notes[:maxNotes]
	}
	s.flush()
	return n
}

func (s *store) updateNote(id, text string) (note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.Notes {
		if s.data.Notes[i].ID == id {
			s.data.Notes[i].Text = text
			s.data.Notes[i].Updated = time.Now().UnixMilli()
			s.flush()
			return s.data.Notes[i], true
		}
	}
	return note{}, false
}

func (s *store) deleteNote(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, n := range s.data.Notes {
		if n.ID == id {
			s.data.Notes = append(s.data.Notes[:i], s.data.Notes[i+1:]...)
			s.flush()
			return true
		}
	}
	return false
}

func newID() string {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return strings.Repeat("0", 12)
	}
	return hex.EncodeToString(b[:])
}

func (s *server) handleNotesList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"items": s.store.listNotes()})
}

func (s *server) handleNotesAdd(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text   string `json:"text"`
		Device string `json:"device"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	text := strings.TrimSpace(req.Text)
	if text == "" {
		writeErr(w, 400, "内容不能为空")
		return
	}
	if len(text) > 256<<10 {
		writeErr(w, 400, "单条文本上限 256KB，超长请改用文件传输")
		return
	}
	if req.Device == "" {
		req.Device = "未知设备"
	}
	n := s.store.addNote(text, req.Device)
	s.hub.broadcast("notes")
	writeJSON(w, 200, n)
}

func (s *server) handleNotesUpdate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID   string `json:"id"`
		Text string `json:"text"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	text := strings.TrimSpace(req.Text)
	if text == "" {
		writeErr(w, 400, "内容不能为空")
		return
	}
	if len(text) > 256<<10 {
		writeErr(w, 400, "单条文本上限 256KB")
		return
	}
	n, ok := s.store.updateNote(req.ID, text)
	if !ok {
		writeErr(w, 404, "文本不存在")
		return
	}
	s.hub.broadcast("notes")
	writeJSON(w, 200, n)
}

func (s *server) handleNotesDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if !s.store.deleteNote(req.ID) {
		writeErr(w, 404, "文本不存在")
		return
	}
	s.hub.broadcast("notes")
	writeJSON(w, 200, map[string]any{"ok": true})
}
