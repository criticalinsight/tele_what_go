package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
)

type Event struct {
	Type      string      `json:"type"`
	Timestamp string      `json:"timestamp"`
	Payload   interface{} `json:"payload"`
}

type Server struct {
	conns   map[*websocket.Conn]struct{}
	lock    sync.Mutex
	OnEvent func(typ string, payload string)
	cache   map[string]string // Store latest for specific events (qr, tg_prompt, etc)
}

func New() *Server {
	return &Server{
		conns: make(map[*websocket.Conn]struct{}),
		cache: make(map[string]string),
	}
}

func (s *Server) Start(addr string) {
	mux := http.NewServeMux()

	// Serve Static UI
	fs := http.FileServer(http.Dir("./web"))
	mux.Handle("/", fs)

	// Serve Temp Media
	mux.Handle("/media/", http.StripPrefix("/media/", http.FileServer(http.Dir("./tmp"))))

	// WebSocket Endpoint
	mux.HandleFunc("/ws", s.handleWS)

	fmt.Printf("UI Server started on http://%s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal("Server failed:", err)
	}
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true, // Allow dev connections
	})
	if err != nil {
		log.Println("WS Accept error:", err)
		return
	}
	defer c.Close(websocket.StatusInternalError, "server closing")

	s.lock.Lock()
	s.conns[c] = struct{}{}
	// Send cached auth events immediately
	for k, v := range s.cache {
		evt := Event{
			Type:      k,
			Timestamp: time.Now().Format("15:04:05"),
			Payload:   v,
		}
		msg, _ := json.Marshal(evt)
		c.Write(r.Context(), websocket.MessageText, msg)
	}
	s.lock.Unlock()

	defer func() {
		s.lock.Lock()
		delete(s.conns, c)
		s.lock.Unlock()
	}()

	// Read loop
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
			if err := json.Unmarshal(msg, &evt); err == nil {
				if s.OnEvent != nil {
					s.OnEvent(evt.Type, evt.Payload)
				}
			}
		}
	}
}

func (s *Server) Broadcast(typ string, payload interface{}) {
	evt := Event{
		Type:      typ,
		Timestamp: time.Now().Format("15:04:05"),
		Payload:   payload,
	}

	msg, _ := json.Marshal(evt)

	s.lock.Lock()
	defer s.lock.Unlock()

	// Cache specific event types
	if typ == "qr" || typ == "wa_pair_code" || typ == "tg_prompt" {
		if payloadStr, ok := payload.(string); ok {
			s.cache[typ] = payloadStr
		}
	}

	for c := range s.conns {
		go func(conn *websocket.Conn) {
			// Write with timeout
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			conn.Write(ctx, websocket.MessageText, msg)
		}(c)
	}
}
