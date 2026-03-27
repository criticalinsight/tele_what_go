package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
	"embed"

	"github.com/coder/websocket"
)

//go:embed web/index.html
var webAssets embed.FS

type Event struct {
	Type      string      `json:"type"`
	Timestamp string      `json:"timestamp"`
	Payload   interface{} `json:"payload"`
}

type connState struct {
	conn *websocket.Conn
	mu   sync.Mutex
}

type Server struct {
	conns   map[*connState]struct{}
	lock    sync.RWMutex
	OnEvent func(typ string, payload string)
	cache   map[string]string
	httpSrv *http.Server
	Addr    string
}

func New() *Server {
	return &Server{
		conns: make(map[*connState]struct{}),
		cache: make(map[string]string),
	}
}

func (s *Server) Start(ctx context.Context) error {
	mux := http.NewServeMux()
	
	// Serve embedded web assets
	mux.Handle("/", http.FileServer(http.FS(webAssets)))
	
	mux.Handle("/media/", http.StripPrefix("/media/", http.FileServer(http.Dir("./tmp"))))
	mux.HandleFunc("/ws", s.handleWS)

	s.httpSrv = &http.Server{
		Addr:    s.Addr,
		Handler: mux,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		s.httpSrv.Shutdown(shutdownCtx)
	}()

	go func() {
		fmt.Printf("UI Server started on http://%s\n", s.Addr)
		if err := s.httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("Server exited: %v", err)
		}
	}()
	return nil
}

func (s *Server) Stop() {
	if s.httpSrv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.httpSrv.Shutdown(ctx)
	}
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		return
	}
	defer c.Close(websocket.StatusInternalError, "server closing")

	state := &connState{conn: c}

	s.lock.Lock()
	s.conns[state] = struct{}{}
	for k, v := range s.cache {
		evt := Event{Type: k, Timestamp: time.Now().Format("15:04:05"), Payload: v}
		msg, _ := json.Marshal(evt)
		state.conn.Write(r.Context(), websocket.MessageText, msg)
	}
	s.lock.Unlock()

	defer func() {
		s.lock.Lock()
		delete(s.conns, state)
		s.lock.Unlock()
	}()

	for {
		typ, msg, err := c.Read(r.Context())
		if err != nil {
			break
		}
		if typ == websocket.MessageText {
			var evt struct {
				Type    string `json:"type"`
				Payload string `json:"payload"`
			}
			if err := json.Unmarshal(msg, &evt); err == nil && s.OnEvent != nil {
				s.OnEvent(evt.Type, evt.Payload)
			}
		}
	}
}

func (s *Server) Broadcast(typ string, payload interface{}) {
	evt := Event{Type: typ, Timestamp: time.Now().Format("15:04:05"), Payload: payload}
	msg, _ := json.Marshal(evt)

	s.lock.Lock()
	if typ == "qr" || typ == "wa_pair_code" || typ == "tg_prompt" {
		if sStr, ok := payload.(string); ok {
			s.cache[typ] = sStr
		}
	}

	// Copy connections to avoid holding lock during writes
	var targeted []*connState
	for c := range s.conns {
		targeted = append(targeted, c)
	}
	s.lock.Unlock()

	for _, state := range targeted {
		go func(st *connState) {
			st.mu.Lock()
			defer st.mu.Unlock()
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			st.conn.Write(ctx, websocket.MessageText, msg)
		}(state)
	}
}
