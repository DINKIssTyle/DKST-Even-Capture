package simulator

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

//go:embed bridge_host.html
var hostHTML []byte

type bridgeCall struct {
	ID   string          `json:"id"`
	Args json.RawMessage `json:"args"`
}

type bridgeReply struct {
	ID    string          `json:"id,omitempty"`
	Value json.RawMessage `json:"value,omitempty"`
	Error string          `json:"error,omitempty"`
}

// Bridge forwards SDK messages between our phone webview and the official renderer's webview.
type Bridge struct {
	URL    string
	server *http.Server
	ctx    context.Context
	cancel context.CancelFunc
	ready  chan struct{}
	once   sync.Once
	calls  chan bridgeCall
	events chan json.RawMessage

	mu      sync.Mutex
	nextID  uint64
	pending map[string]chan bridgeReply
}

func NewBridge() (*Bridge, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	token := "/" + rand.Text() + "/"
	ctx, cancel := context.WithCancel(context.Background())
	b := &Bridge{
		URL: "http://" + listener.Addr().String() + token,
		ctx: ctx, cancel: cancel, ready: make(chan struct{}),
		calls: make(chan bridgeCall, 32), events: make(chan json.RawMessage, 64),
		pending: make(map[string]chan bridgeReply),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+token+"{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(hostHTML)
	})
	mux.HandleFunc("GET "+token+"next", b.next)
	mux.HandleFunc("POST "+token+"reply", b.reply)
	mux.HandleFunc("POST "+token+"event", b.event)
	mux.HandleFunc("POST "+token+"call", b.call)
	mux.HandleFunc("GET "+token+"events", b.readEvents)
	b.server = &http.Server{
		Handler: mux, ReadHeaderTimeout: 3 * time.Second,
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	go func() { _ = b.server.Serve(listener) }()
	return b, nil
}

func (b *Bridge) Wait(ctx context.Context) error {
	select {
	case <-b.ready:
		return nil
	case <-ctx.Done():
		return errors.New("the official simulator did not initialize its SDK relay")
	case <-b.ctx.Done():
		return errors.New("the SDK relay was closed")
	}
}

func (b *Bridge) Close() {
	b.cancel()
	_ = b.server.Close()
}

func readJSON(w http.ResponseWriter, r *http.Request, value any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
	decoder := json.NewDecoder(r.Body)
	if decoder.Decode(value) != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		http.Error(w, "invalid SDK message", http.StatusBadRequest)
		return false
	}
	return true
}

func sendJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(value)
}

func (b *Bridge) next(w http.ResponseWriter, r *http.Request) {
	b.once.Do(func() { close(b.ready) })
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	for {
		select {
		case call := <-b.calls:
			b.mu.Lock()
			_, active := b.pending[call.ID]
			b.mu.Unlock()
			if active {
				sendJSON(w, call)
				return
			}
		case <-r.Context().Done():
			return
		case <-timer.C:
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
}

func (b *Bridge) call(w http.ResponseWriter, r *http.Request) {
	var args []json.RawMessage
	if !readJSON(w, r, &args) {
		return
	}
	if len(args) < 2 || string(args[0]) != `"evenAppMessage"` {
		http.Error(w, "unsupported SDK handler", http.StatusBadRequest)
		return
	}
	payload, err := json.Marshal(args)
	if err != nil {
		http.Error(w, "invalid SDK arguments", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	response := make(chan bridgeReply, 1)
	b.mu.Lock()
	if len(b.pending) >= 64 {
		b.mu.Unlock()
		http.Error(w, "SDK bridge is busy", http.StatusServiceUnavailable)
		return
	}
	b.nextID++
	id := strconv.FormatUint(b.nextID, 10)
	b.pending[id] = response
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		delete(b.pending, id)
		b.mu.Unlock()
	}()
	select {
	case b.calls <- bridgeCall{ID: id, Args: payload}:
	case <-ctx.Done():
		sendJSON(w, bridgeReply{Error: "simulator SDK did not accept the request"})
		return
	}
	select {
	case reply := <-response:
		reply.ID = ""
		sendJSON(w, reply)
	case <-ctx.Done():
		sendJSON(w, bridgeReply{Error: "simulator SDK request timed out"})
	}
}

func (b *Bridge) reply(w http.ResponseWriter, r *http.Request) {
	var reply bridgeReply
	if !readJSON(w, r, &reply) {
		return
	}
	b.mu.Lock()
	waiter := b.pending[reply.ID]
	b.mu.Unlock()
	select {
	case waiter <- reply:
	default:
	}
	w.WriteHeader(http.StatusNoContent)
}

func (b *Bridge) event(w http.ResponseWriter, r *http.Request) {
	var args json.RawMessage
	if !readJSON(w, r, &args) {
		return
	}
	select {
	case b.events <- args:
	default:
		// The renderer can produce audio messages while the plugin navigates.
		select {
		case <-b.events:
		default:
		}
		select {
		case b.events <- args:
		default:
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (b *Bridge) readEvents(w http.ResponseWriter, r *http.Request) {
	var events []json.RawMessage
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	select {
	case first := <-b.events:
		events = append(events, first)
	case <-timer.C:
		sendJSON(w, []json.RawMessage{})
		return
	case <-r.Context().Done():
		return
	}
	for len(events) < 8 {
		select {
		case next := <-b.events:
			events = append(events, next)
		default:
			sendJSON(w, events)
			return
		}
	}
	sendJSON(w, events)
}
