package hosted

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// OAuth 2.1 authorization server for the MCP endpoint, as the MCP authorization
// spec expects: protected-resource and authorization-server metadata, dynamic
// client registration, the authorization code flow with PKCE (S256 only) and
// rotating refresh tokens. "Signing in" means typing the club account's access
// code, which Technikolor Media sends the owner. The owner types it themselves
// in the browser: agents never see it.

const (
	accessTTL  = time.Hour
	refreshTTL = 60 * 24 * time.Hour
	codeTTL    = 10 * time.Minute
	maxClients = 20000
)

type client struct {
	ID           string   `json:"client_id"`
	SecretHash   string   `json:"secret_hash,omitempty"`
	Name         string   `json:"client_name,omitempty"`
	RedirectURIs []string `json:"redirect_uris"`
	AuthMethod   string   `json:"token_endpoint_auth_method"`
	Created      int64    `json:"created"`
}

type token struct {
	Account    string `json:"account"`
	Generation int    `json:"generation"`
	Client     string `json:"client"`
	Refresh    bool   `json:"refresh,omitempty"`
	Expires    int64  `json:"expires"`
}

type authCode struct {
	Account    string `json:"account"`
	Generation int    `json:"generation"`
	Client     string `json:"client"`
	Redirect   string `json:"redirect"`
	Challenge  string `json:"challenge"`
	Expires    int64  `json:"expires"`
}

type oauthState struct {
	Clients map[string]client   `json:"clients"`
	Tokens  map[string]token    `json:"tokens"` // by SHA-256 of the token
	Codes   map[string]authCode `json:"codes"`  // pending sign-in codes, by SHA-256
	Fails   map[string][]int64  `json:"fails"`  // wrong access codes per client IP (unix times)
}

const (
	maxFails   = 10
	failWindow = 15 * time.Minute
)

// OAuth holds clients, tokens, pending codes and failed attempts in oauth.json.
// Every operation runs under lock(), which takes a file lock and rereads the
// file, so it works both as one long-running server and as CGI (one process per request).
type OAuth struct {
	path     string
	accounts *Accounts
	mu       sync.Mutex
	release  func()
	st       oauthState
	now      func() time.Time
}

func (s *oauthState) fill() {
	if s.Clients == nil {
		s.Clients = map[string]client{}
	}
	if s.Tokens == nil {
		s.Tokens = map[string]token{}
	}
	if s.Codes == nil {
		s.Codes = map[string]authCode{}
	}
	if s.Fails == nil {
		s.Fails = map[string][]int64{}
	}
}

// lock takes the in-process and file locks and loads the current state.
func (o *OAuth) lock() {
	o.mu.Lock()
	release, err := lockFile(o.path + ".lock")
	if err != nil {
		release = func() {}
	}
	o.release = release
	if b, err := os.ReadFile(o.path); err == nil {
		var st oauthState
		if json.Unmarshal(b, &st) == nil {
			o.st = st
		}
	}
	o.st.fill()
}

func (o *OAuth) unlock() {
	o.release()
	o.mu.Unlock()
}

// recentFails prunes and returns the failures within the window. Caller holds the lock.
func (o *OAuth) recentFails(ip string) int {
	cut := o.now().Add(-failWindow).Unix()
	kept := []int64{}
	for _, t := range o.st.Fails[ip] {
		if t > cut {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(o.st.Fails, ip)
	} else {
		o.st.Fails[ip] = kept
	}
	return len(kept)
}

func OpenOAuth(dataDir string, accounts *Accounts) (*OAuth, error) {
	o := &OAuth{path: filepath.Join(dataDir, "oauth.json"), accounts: accounts, now: time.Now}
	b, err := os.ReadFile(o.path)
	if err == nil {
		if err := json.Unmarshal(b, &o.st); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	o.st.fill()
	return o, nil
}

// saveLocked prunes expired tokens and codes and writes oauth.json. Caller holds the lock.
func (o *OAuth) saveLocked() error {
	now := o.now().Unix()
	for h, t := range o.st.Tokens {
		if t.Expires < now {
			delete(o.st.Tokens, h)
		}
	}
	for h, c := range o.st.Codes {
		if c.Expires < now {
			delete(o.st.Codes, h)
		}
	}
	if len(o.st.Fails) > 10000 { // don't grow without bound under attack
		o.st.Fails = map[string][]int64{}
	}
	return writeJSON(o.path, o.st)
}

// AccountForToken returns the account an access token belongs to.
func (o *OAuth) AccountForToken(tok string) (Account, bool) {
	o.lock()
	t, ok := o.st.Tokens[HashSecret(tok)]
	o.unlock()
	if !ok || t.Refresh || t.Expires < o.now().Unix() {
		return Account{}, false
	}
	acc, ok := o.accounts.Get(t.Account)
	if !ok || acc.Generation != t.Generation {
		return Account{}, false
	}
	return acc, true
}

func (o *OAuth) issueLocked(acc Account, clientID string) (map[string]any, error) {
	access, refresh := randomToken("tka_"), randomToken("tkr_")
	now := o.now()
	o.st.Tokens[HashSecret(access)] = token{Account: acc.ID, Generation: acc.Generation, Client: clientID, Expires: now.Add(accessTTL).Unix()}
	o.st.Tokens[HashSecret(refresh)] = token{Account: acc.ID, Generation: acc.Generation, Client: clientID, Refresh: true, Expires: now.Add(refreshTTL).Unix()}
	if err := o.saveLocked(); err != nil {
		return nil, err
	}
	return map[string]any{"access_token": access, "token_type": "Bearer", "expires_in": int(accessTTL.Seconds()),
		"refresh_token": refresh, "scope": "mcp"}, nil
}

// ---- metadata ----

func (h *Handler) protectedResourceMetadata(w http.ResponseWriter, r *http.Request) {
	writeJSONResponse(w, 200, map[string]any{
		"resource":                 h.BaseURL + "/mcp",
		"authorization_servers":    []string{h.BaseURL},
		"bearer_methods_supported": []string{"header"},
		"scopes_supported":         []string{"mcp"},
		"resource_name":            "Technikolor core for Anytime Fitness clubs",
	})
}

func (h *Handler) authServerMetadata(w http.ResponseWriter, r *http.Request) {
	writeJSONResponse(w, 200, map[string]any{
		"issuer":                                h.BaseURL,
		"authorization_endpoint":                h.BaseURL + "/authorize",
		"token_endpoint":                        h.BaseURL + "/token",
		"registration_endpoint":                 h.BaseURL + "/register",
		"response_types_supported":              []string{"code"},
		"grant_types_supported":                 []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":      []string{"S256"},
		"token_endpoint_auth_methods_supported": []string{"none", "client_secret_post", "client_secret_basic"},
		"scopes_supported":                      []string{"mcp"},
	})
}

// ---- dynamic client registration (RFC 7591) ----

func validRedirect(u string) bool {
	p, err := url.Parse(u)
	if err != nil || p.Fragment != "" || p.Host == "" {
		return false
	}
	if p.Scheme == "https" {
		return true
	}
	host := p.Hostname()
	return p.Scheme == "http" && (host == "localhost" || host == "127.0.0.1" || host == "::1")
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	var req struct {
		RedirectURIs []string `json:"redirect_uris"`
		Name         string   `json:"client_name"`
		AuthMethod   string   `json:"token_endpoint_auth_method"`
		GrantTypes   []string `json:"grant_types"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		oauthError(w, 400, "invalid_client_metadata", "Request body must be JSON client metadata")
		return
	}
	if len(req.RedirectURIs) == 0 || len(req.RedirectURIs) > 10 {
		oauthError(w, 400, "invalid_redirect_uri", "Give between 1 and 10 redirect_uris")
		return
	}
	for _, u := range req.RedirectURIs {
		if !validRedirect(u) {
			oauthError(w, 400, "invalid_redirect_uri", "Redirect URIs must be https, or http on localhost")
			return
		}
	}
	method := req.AuthMethod
	switch method {
	case "":
		method = "none"
	case "none", "client_secret_post", "client_secret_basic":
	default:
		oauthError(w, 400, "invalid_client_metadata", "Unsupported token_endpoint_auth_method")
		return
	}
	if len(req.Name) > 200 {
		req.Name = req.Name[:200]
	}
	c := client{ID: randomToken("tkc_")[:28], Name: req.Name, RedirectURIs: req.RedirectURIs, AuthMethod: method, Created: h.OAuth.now().Unix()}
	secret := ""
	if method != "none" {
		secret = randomToken("tks_")
		c.SecretHash = HashSecret(secret)
	}
	o := h.OAuth
	o.lock()
	if len(o.st.Clients) >= maxClients {
		o.unlock()
		oauthError(w, 503, "temporarily_unavailable", "Too many registered clients")
		return
	}
	o.st.Clients[c.ID] = c
	err := o.saveLocked()
	o.unlock()
	if err != nil {
		serverError(w, err)
		return
	}
	out := map[string]any{"client_id": c.ID, "client_id_issued_at": c.Created, "redirect_uris": c.RedirectURIs,
		"token_endpoint_auth_method": method, "grant_types": []string{"authorization_code", "refresh_token"},
		"response_types": []string{"code"}}
	if c.Name != "" {
		out["client_name"] = c.Name
	}
	if secret != "" {
		out["client_secret"] = secret
		out["client_secret_expires_at"] = 0
	}
	writeJSONResponse(w, 201, out)
}

// ---- authorization endpoint ----

type authRequest struct {
	ClientID, RedirectURI, State, Challenge, Resource, Scope string
	client                                                   client
}

// parseAuthRequest validates the request. A bad client or redirect URI is shown
// on the page (never redirected); other problems go back to the client.
func (h *Handler) parseAuthRequest(v url.Values) (authRequest, string, string) {
	ar := authRequest{ClientID: v.Get("client_id"), RedirectURI: v.Get("redirect_uri"), State: v.Get("state"),
		Challenge: v.Get("code_challenge"), Resource: v.Get("resource"), Scope: v.Get("scope")}
	h.OAuth.lock()
	c, ok := h.OAuth.st.Clients[ar.ClientID]
	h.OAuth.unlock()
	if !ok {
		return ar, "page", "This sign-in link is from an app that isn't registered. Start again from Claude."
	}
	ar.client = c
	if ar.RedirectURI == "" && len(c.RedirectURIs) == 1 {
		ar.RedirectURI = c.RedirectURIs[0]
	}
	found := false
	for _, u := range c.RedirectURIs {
		if u == ar.RedirectURI {
			found = true
		}
	}
	if !found {
		return ar, "page", "This sign-in link has a return address the app didn't register. Start again from Claude."
	}
	if v.Get("response_type") != "code" {
		return ar, "unsupported_response_type", "Only response_type=code is supported"
	}
	if ar.Challenge == "" || v.Get("code_challenge_method") != "S256" {
		return ar, "invalid_request", "PKCE with code_challenge_method=S256 is required"
	}
	if ar.Resource != "" && strings.TrimRight(ar.Resource, "/") != h.BaseURL+"/mcp" && strings.TrimRight(ar.Resource, "/") != h.BaseURL {
		return ar, "invalid_target", "Unknown resource"
	}
	return ar, "", ""
}

func redirectWith(w http.ResponseWriter, r *http.Request, base string, params map[string]string) {
	u, _ := url.Parse(base)
	q := u.Query()
	for k, v := range params {
		if v != "" {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()
	http.Redirect(w, r, u.String(), http.StatusFound)
}

func (h *Handler) authorize(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self' https: http://localhost:* http://127.0.0.1:*; frame-ancestors 'none'")
	switch r.Method {
	case http.MethodGet:
		ar, errCode, msg := h.parseAuthRequest(r.URL.Query())
		if errCode == "page" {
			renderSignIn(w, 400, ar, msg, false)
			return
		}
		if errCode != "" {
			redirectWith(w, r, ar.RedirectURI, map[string]string{"error": errCode, "error_description": msg, "state": ar.State})
			return
		}
		renderSignIn(w, 200, ar, "", true)
	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Bad form", 400)
			return
		}
		ar, errCode, msg := h.parseAuthRequest(r.PostForm)
		if errCode == "page" {
			renderSignIn(w, 400, ar, msg, false)
			return
		}
		if errCode != "" {
			redirectWith(w, r, ar.RedirectURI, map[string]string{"error": errCode, "error_description": msg, "state": ar.State})
			return
		}
		if r.PostForm.Get("action") == "cancel" {
			redirectWith(w, r, ar.RedirectURI, map[string]string{"error": "access_denied", "state": ar.State})
			return
		}
		ip := h.clientIP(r)
		o := h.OAuth
		o.lock()
		tooMany := o.recentFails(ip) >= maxFails
		o.unlock()
		if tooMany {
			renderSignIn(w, 429, ar, "Too many wrong codes. Wait 15 minutes and try again, or ask Technikolor Media for a new code.", true)
			return
		}
		acc, ok := h.OAuth.accounts.ByCode(r.PostForm.Get("access_code"))
		if !ok {
			o.lock()
			o.recentFails(ip)
			o.st.Fails[ip] = append(o.st.Fails[ip], o.now().Unix())
			o.saveLocked()
			o.unlock()
			renderSignIn(w, 401, ar, "That access code didn't work. Check it against the one Technikolor Media sent you.", true)
			return
		}
		code := randomToken("tkac_")
		o.lock()
		o.st.Codes[HashSecret(code)] = authCode{Account: acc.ID, Generation: acc.Generation, Client: ar.ClientID,
			Redirect: ar.RedirectURI, Challenge: ar.Challenge, Expires: o.now().Add(codeTTL).Unix()}
		err := o.saveLocked()
		o.unlock()
		if err != nil {
			serverError(w, err)
			return
		}
		h.logf("sign-in account=%s client=%q", acc.ID, ar.client.Name)
		redirectWith(w, r, ar.RedirectURI, map[string]string{"code": code, "state": ar.State, "iss": h.BaseURL})
	default:
		methodNotAllowed(w, "GET, POST")
	}
}

var signInPage = template.Must(template.New("signin").Parse(`<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Connect your club · Technikolor Media</title>
<style>
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;background:#f4f2f7;color:#1d1a22;margin:0;display:flex;min-height:100vh;align-items:center;justify-content:center}
main{background:#fff;max-width:420px;width:100%;margin:24px;padding:32px;border-radius:14px;box-shadow:0 2px 16px rgba(40,20,60,.08)}
h1{font-size:22px;margin:0 0 8px}p{line-height:1.5;color:#4a4552}
label{display:block;font-weight:600;margin:20px 0 6px}
input[type=text]{width:100%;box-sizing:border-box;font:16px ui-monospace,Menlo,monospace;padding:12px;border:1px solid #c9c3d1;border-radius:8px}
.row{display:flex;gap:10px;margin-top:20px}button{flex:1;font-size:16px;padding:12px;border-radius:8px;border:0;cursor:pointer}
.go{background:#5e2a84;color:#fff}.cancel{background:#ece8f1;color:#1d1a22}
.err{background:#fdecec;color:#8a1c1c;padding:10px 12px;border-radius:8px}.small{font-size:13px;color:#77707f}
</style></head><body><main>
<h1>Connect your club</h1>
<p>{{if .App}}<strong>{{.App}}</strong> wants to connect to{{else}}Claude wants to connect to{{end}} your club's Technikolor core: club profiles, approvals, the campaign brief and the action log.</p>
{{if .Msg}}<p class="err">{{.Msg}}</p>{{end}}
{{if .Form}}<form method="post" action="/authorize" autocomplete="off">
<input type="hidden" name="client_id" value="{{.R.ClientID}}"><input type="hidden" name="redirect_uri" value="{{.R.RedirectURI}}">
<input type="hidden" name="state" value="{{.R.State}}"><input type="hidden" name="code_challenge" value="{{.R.Challenge}}">
<input type="hidden" name="code_challenge_method" value="S256"><input type="hidden" name="response_type" value="code">
<input type="hidden" name="resource" value="{{.R.Resource}}"><input type="hidden" name="scope" value="{{.R.Scope}}">
<label for="code">Club access code</label>
<input id="code" type="text" name="access_code" placeholder="tkm-xxxx-xxxx-…" spellcheck="false" autocapitalize="off">
<p class="small">The code Technikolor Media sent you when your club joined. Type it yourself: never paste it into a chat.</p>
<div class="row"><button class="cancel" name="action" value="cancel">Cancel</button><button class="go" name="action" value="connect">Connect</button></div>
</form>{{end}}
<p class="small">Technikolormedia.com x Anytime Fitness CANADA</p>
</main></body></html>`))

func renderSignIn(w http.ResponseWriter, status int, ar authRequest, msg string, form bool) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	signInPage.Execute(w, map[string]any{"R": ar, "Msg": msg, "Form": form, "App": ar.client.Name})
}

// ---- token endpoint ----

func pkceOK(verifier, challenge string) bool {
	if len(verifier) < 43 || len(verifier) > 128 {
		return false
	}
	sum := sha256.Sum256([]byte(verifier))
	got := base64.RawURLEncoding.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(got), []byte(challenge)) == 1
}

// authClient finds and authenticates the client on the token endpoint.
func (o *OAuth) authClient(r *http.Request) (client, bool) {
	id, secret, hasBasic := r.BasicAuth()
	if hasBasic {
		id, _ = url.QueryUnescape(id)
		secret, _ = url.QueryUnescape(secret)
	} else {
		id, secret = r.PostForm.Get("client_id"), r.PostForm.Get("client_secret")
	}
	o.lock()
	c, ok := o.st.Clients[id]
	o.unlock()
	if !ok {
		return client{}, false
	}
	if c.SecretHash != "" && subtle.ConstantTimeCompare([]byte(HashSecret(secret)), []byte(c.SecretHash)) != 1 {
		return client{}, false
	}
	return c, true
}

func (h *Handler) token(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	if err := r.ParseForm(); err != nil {
		oauthError(w, 400, "invalid_request", "Expected a form body")
		return
	}
	o := h.OAuth
	c, ok := o.authClient(r)
	if !ok {
		oauthError(w, 401, "invalid_client", "Unknown client or wrong secret")
		return
	}
	switch r.PostForm.Get("grant_type") {
	case "authorization_code":
		key := HashSecret(r.PostForm.Get("code"))
		o.lock()
		ac, found := o.st.Codes[key]
		delete(o.st.Codes, key) // single use, even when the rest fails
		o.saveLocked()
		o.unlock()
		if !found || o.now().Unix() > ac.Expires || ac.Client != c.ID {
			oauthError(w, 400, "invalid_grant", "The code is wrong, used or expired. Connect again.")
			return
		}
		if ru := r.PostForm.Get("redirect_uri"); ru != "" && ru != ac.Redirect {
			oauthError(w, 400, "invalid_grant", "redirect_uri doesn't match")
			return
		}
		if !pkceOK(r.PostForm.Get("code_verifier"), ac.Challenge) {
			oauthError(w, 400, "invalid_grant", "PKCE check failed")
			return
		}
		acc, ok := o.accounts.Get(ac.Account)
		if !ok || acc.Generation != ac.Generation {
			oauthError(w, 400, "invalid_grant", "This club account is disabled or its code changed")
			return
		}
		o.lock()
		out, err := o.issueLocked(acc, c.ID)
		o.unlock()
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSONResponse(w, 200, out)
	case "refresh_token":
		key := HashSecret(r.PostForm.Get("refresh_token"))
		o.lock()
		t, found := o.st.Tokens[key]
		if !found || !t.Refresh || t.Client != c.ID || t.Expires < o.now().Unix() {
			o.unlock()
			oauthError(w, 400, "invalid_grant", "The refresh token is wrong or expired. Connect again.")
			return
		}
		delete(o.st.Tokens, key) // rotate
		acc, ok := o.accounts.Get(t.Account)
		if !ok || acc.Generation != t.Generation {
			o.saveLocked()
			o.unlock()
			oauthError(w, 400, "invalid_grant", "This club account is disabled or its code changed. Connect again.")
			return
		}
		out, err := o.issueLocked(acc, c.ID)
		o.unlock()
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSONResponse(w, 200, out)
	default:
		oauthError(w, 400, "unsupported_grant_type", "Use authorization_code or refresh_token")
	}
}

// ---- helpers ----

func writeJSONResponse(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func oauthError(w http.ResponseWriter, status int, code, desc string) {
	writeJSONResponse(w, status, map[string]string{"error": code, "error_description": desc})
}

func methodNotAllowed(w http.ResponseWriter, allow string) {
	w.Header().Set("Allow", allow)
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func serverError(w http.ResponseWriter, err error) {
	http.Error(w, "Server error", http.StatusInternalServerError)
}
