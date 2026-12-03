package hosted

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/TechniKolor/Claude/plugins/anytime-fitness/core/af"
	"github.com/TechniKolor/Claude/plugins/anytime-fitness/core/mcp"
)

// maxBody bounds one MCP request (brand_install sends the brand guide's text).
const maxBody = 6 << 20

// Handler is the whole hosted server: OAuth endpoints plus the MCP endpoint at /mcp.
type Handler struct {
	BaseURL  string // public origin, e.g. https://mcp.technikolormedia.com (no trailing slash)
	DataDir  string
	Accounts *Accounts
	OAuth    *OAuth
	Log      *log.Logger
	// TrustProxy reads the client IP from Fly-Client-IP / X-Forwarded-For (set it only behind a proxy that sets them).
	TrustProxy bool
	// AllowedOrigins are browser origins allowed to call /mcp; requests without an Origin header are always allowed.
	AllowedOrigins []string

	mu      sync.Mutex
	locks   map[string]*sync.Mutex
	mux     *http.ServeMux
	initMux sync.Once
}

func (h *Handler) routes() {
	m := http.NewServeMux()
	m.HandleFunc("/mcp", h.mcpEndpoint)
	m.HandleFunc("/.well-known/oauth-protected-resource", h.protectedResourceMetadata)
	m.HandleFunc("/.well-known/oauth-protected-resource/mcp", h.protectedResourceMetadata)
	m.HandleFunc("/.well-known/oauth-authorization-server", h.authServerMetadata)
	m.HandleFunc("/.well-known/oauth-authorization-server/mcp", h.authServerMetadata)
	m.HandleFunc("/register", h.register)
	m.HandleFunc("/authorize", h.authorize)
	m.HandleFunc("/token", h.token)
	m.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok\n") })
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, "Technikolor core for Anytime Fitness clubs (Technikolormedia.com x Anytime Fitness CANADA).\n"+
			"This is an MCP server for Claude. Connect it from the Anytime Fitness plugin; see https://www.technikolormedia.com/anytime-fitness-marketing/\n")
	})
	h.mux = m
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.initMux.Do(h.routes)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Strict-Transport-Security", "max-age=31536000")
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) clientIP(r *http.Request) string {
	if h.TrustProxy {
		if ip := r.Header.Get("Fly-Client-IP"); ip != "" {
			return ip
		}
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			return strings.TrimSpace(strings.Split(xff, ",")[0])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (h *Handler) originAllowed(r *http.Request) bool {
	o := r.Header.Get("Origin")
	if o == "" {
		return true
	}
	if u, err := url.Parse(h.BaseURL); err == nil && o == u.Scheme+"://"+u.Host {
		return true
	}
	for _, a := range h.AllowedOrigins {
		if o == a {
			return true
		}
	}
	return false
}

// accountLock serializes one account's tool calls (the engine reads and writes files).
func (h *Handler) accountLock(id string) *sync.Mutex {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.locks == nil {
		h.locks = map[string]*sync.Mutex{}
	}
	l, ok := h.locks[id]
	if !ok {
		l = &sync.Mutex{}
		h.locks[id] = l
	}
	return l
}

// authenticate returns the account for the request's bearer token: an OAuth access token,
// or (for Claude Code's headers setting and testing) the account's access code itself.
func (h *Handler) authenticate(r *http.Request) (Account, bool) {
	auth := r.Header.Get("Authorization")
	if len(auth) < 8 || !strings.EqualFold(auth[:7], "bearer ") {
		return Account{}, false
	}
	tok := strings.TrimSpace(auth[7:])
	if strings.HasPrefix(tok, "tka_") {
		return h.OAuth.AccountForToken(tok)
	}
	if strings.HasPrefix(strings.ToLower(tok), "tkm") {
		return h.Accounts.ByCode(tok)
	}
	return Account{}, false
}

func (h *Handler) unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer resource_metadata="`+h.BaseURL+`/.well-known/oauth-protected-resource", scope="mcp"`)
	writeJSONResponse(w, http.StatusUnauthorized, map[string]string{"error": "invalid_token",
		"error_description": "Connect your club: sign in with the access code Technikolor Media sent you."})
}

// mcpEndpoint is the streamable HTTP transport: each POST carries one JSON-RPC
// message (or a batch) and gets a JSON reply. The server never starts messages
// itself, so GET (a server-to-client stream) is not offered.
func (h *Handler) mcpEndpoint(w http.ResponseWriter, r *http.Request) {
	if !h.originAllowed(r) {
		http.Error(w, "Origin not allowed", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	acc, ok := h.authenticate(r)
	if !ok {
		h.unauthorized(w)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		writeJSONResponse(w, http.StatusRequestEntityTooLarge, rpcErr(nil, -32600, "Request too large"))
		return
	}
	clubs, brand := AccountDirs(h.DataDir, acc.ID)
	srv := &mcp.Server{Engine: af.NewHostedEngine(clubs, brand)}

	lock := h.accountLock(acc.ID)
	lock.Lock()
	defer lock.Unlock()
	if err := os.MkdirAll(filepath.Dir(clubs), 0o700); err != nil {
		serverError(w, err)
		return
	}
	release, err := lockFile(filepath.Join(filepath.Dir(clubs), ".lock")) // other processes (CGI)
	if err != nil {
		serverError(w, err)
		return
	}
	defer release()

	trimmed := bytes.TrimSpace(body)
	if len(trimmed) > 0 && trimmed[0] == '[' { // JSON-RPC batch (older protocol versions)
		var msgs []json.RawMessage
		if err := json.Unmarshal(trimmed, &msgs); err != nil {
			writeJSONResponse(w, 400, rpcErr(nil, -32700, "Parse error"))
			return
		}
		var out []json.RawMessage
		for _, m := range msgs {
			resp, err := srv.Handle(m)
			if err != nil {
				out = append(out, mustJSON(rpcErr(nil, -32600, "Invalid request")))
			} else if resp != nil {
				out = append(out, resp)
			}
			h.logCall(acc.ID, m)
		}
		if len(out) == 0 {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		writeJSONResponse(w, 200, out)
		return
	}
	resp, err := srv.Handle(trimmed)
	h.logCall(acc.ID, trimmed)
	if err != nil {
		writeJSONResponse(w, 400, rpcErr(nil, -32700, "Parse error"))
		return
	}
	if resp == nil { // notification or response from the client
		w.WriteHeader(http.StatusAccepted)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(resp)
}

func (h *Handler) logf(format string, args ...any) {
	if h.Log != nil {
		h.Log.Printf(format, args...)
	}
}

// logCall logs the account and method/tool name only: never arguments, which can hold member or ad details.
func (h *Handler) logCall(account string, msg []byte) {
	if h.Log == nil {
		return
	}
	var m struct {
		Method string `json:"method"`
		Params struct {
			Name string `json:"name"`
		} `json:"params"`
	}
	if json.Unmarshal(msg, &m) != nil || m.Method == "" {
		return
	}
	if m.Method == "tools/call" {
		h.Log.Printf("account=%s tool=%s", account, m.Params.Name)
	} else if m.Method == "initialize" {
		h.Log.Printf("account=%s initialize", account)
	}
}

func rpcErr(id any, code int, msg string) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": code, "message": msg}}
}

func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}
