package hosted

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type env struct {
	t    *testing.T
	srv  *httptest.Server
	h    *Handler
	data string
	http *http.Client
}

func newEnv(t *testing.T) *env {
	data := t.TempDir()
	acc := OpenAccounts(data)
	o, err := OpenOAuth(data, acc)
	if err != nil {
		t.Fatal(err)
	}
	h := &Handler{DataDir: data, Accounts: acc, OAuth: o, AllowedOrigins: []string{"https://claude.ai"}}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	h.BaseURL = srv.URL
	noRedirect := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &env{t: t, srv: srv, h: h, data: data, http: noRedirect}
}

func (e *env) addAccount(id string) string {
	code := NewAccessCode()
	if err := e.h.Accounts.Update(func(m map[string]Account) error {
		m[id] = Account{ID: id, Name: id, CodeHash: CodeHash(code), Generation: 1}
		return nil
	}); err != nil {
		e.t.Fatal(err)
	}
	return code
}

func (e *env) rotate(id string) {
	e.h.Accounts.Update(func(m map[string]Account) error {
		a := m[id]
		a.Generation++
		a.CodeHash = CodeHash(NewAccessCode())
		m[id] = a
		return nil
	})
}

// connect runs the whole OAuth flow a Claude client runs and returns the tokens.
func (e *env) connect(code string) (access, refresh, clientID string) {
	t := e.t
	reg, _ := json.Marshal(map[string]any{"redirect_uris": []string{"https://claude.ai/api/mcp/auth_callback"}, "client_name": "Claude"})
	resp, err := e.http.Post(e.srv.URL+"/register", "application/json", bytes.NewReader(reg))
	if err != nil || resp.StatusCode != 201 {
		t.Fatalf("register: %v %v", err, resp.Status)
	}
	var c map[string]any
	json.NewDecoder(resp.Body).Decode(&c)
	clientID = c["client_id"].(string)

	verifier := strings.Repeat("v", 50)
	sum := sha256.Sum256([]byte(verifier))
	q := url.Values{"response_type": {"code"}, "client_id": {clientID}, "redirect_uri": {"https://claude.ai/api/mcp/auth_callback"},
		"state": {"xyz"}, "code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"},
		"resource": {e.srv.URL + "/mcp"}}
	resp, _ = e.http.Get(e.srv.URL + "/authorize?" + q.Encode())
	page, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || !strings.Contains(string(page), "Club access code") {
		t.Fatalf("authorize page: %d %s", resp.StatusCode, page)
	}
	form := url.Values{}
	for k, v := range q {
		form[k] = v
	}
	form.Set("access_code", strings.ToUpper(code)) // owners may type it in capitals
	form.Set("action", "connect")
	resp, err = e.http.PostForm(e.srv.URL+"/authorize", form)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 302 {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("authorize post: %d %s", resp.StatusCode, b)
	}
	loc, _ := url.Parse(resp.Header.Get("Location"))
	if loc.Query().Get("state") != "xyz" || loc.Query().Get("code") == "" {
		t.Fatalf("bad redirect %s", loc)
	}
	authCode := loc.Query().Get("code")

	// wrong verifier fails and burns the code
	tokForm := url.Values{"grant_type": {"authorization_code"}, "code": {authCode}, "client_id": {clientID},
		"redirect_uri": {"https://claude.ai/api/mcp/auth_callback"}, "code_verifier": {verifier}}
	resp, _ = e.http.PostForm(e.srv.URL+"/token", tokForm)
	var tok map[string]any
	json.NewDecoder(resp.Body).Decode(&tok)
	if resp.StatusCode != 200 {
		t.Fatalf("token: %d %v", resp.StatusCode, tok)
	}
	resp, _ = e.http.PostForm(e.srv.URL+"/token", tokForm)
	if resp.StatusCode != 400 {
		t.Fatalf("auth code reused: %d", resp.StatusCode)
	}
	return tok["access_token"].(string), tok["refresh_token"].(string), clientID
}

func (e *env) mcp(token string, body any) (int, map[string]any) {
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", e.srv.URL+"/mcp", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := e.http.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func (e *env) call(token, tool string, args map[string]any) (map[string]any, string) {
	status, out := e.mcp(token, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": tool, "arguments": args}})
	if status != 200 {
		e.t.Fatalf("%s: HTTP %d", tool, status)
	}
	res := out["result"].(map[string]any)
	text := res["content"].([]any)[0].(map[string]any)["text"].(string)
	if res["isError"] == true {
		return nil, text
	}
	var v map[string]any
	json.Unmarshal([]byte(text), &v)
	return v, ""
}

func TestUnauthorizedPointsToMetadata(t *testing.T) {
	e := newEnv(t)
	status, _ := e.mcp("", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{}})
	if status != 401 {
		t.Fatalf("want 401, got %d", status)
	}
	req, _ := http.NewRequest("POST", e.srv.URL+"/mcp", strings.NewReader("{}"))
	resp, _ := e.http.Do(req)
	if !strings.Contains(resp.Header.Get("WWW-Authenticate"), e.srv.URL+"/.well-known/oauth-protected-resource") {
		t.Fatalf("WWW-Authenticate: %q", resp.Header.Get("WWW-Authenticate"))
	}
	if s, _ := e.mcp("tka_madeup", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}); s != 401 {
		t.Fatalf("made-up token: %d", s)
	}
	resp, _ = e.http.Get(e.srv.URL + "/.well-known/oauth-authorization-server")
	var md map[string]any
	json.NewDecoder(resp.Body).Decode(&md)
	if md["registration_endpoint"] != e.srv.URL+"/register" || md["code_challenge_methods_supported"].([]any)[0] != "S256" {
		t.Fatalf("metadata %v", md)
	}
}

func TestOAuthFlowAndIsolation(t *testing.T) {
	e := newEnv(t)
	codeA, codeB := e.addAccount("af-the-grand"), e.addAccount("af-other")
	tokA, refreshA, clientA := e.connect(codeA)
	tokB, _, _ := e.connect(codeB)

	status, init := e.mcp(tokA, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{"protocolVersion": "2025-06-18"}})
	if status != 200 || init["result"].(map[string]any)["serverInfo"].(map[string]any)["name"] != "technikolor-core" {
		t.Fatalf("initialize: %d %v", status, init)
	}
	if s, _ := e.mcp(tokA, map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}); s != 202 {
		t.Fatalf("notification: want 202, got %d", s)
	}
	_, list := e.mcp(tokA, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
	names := []string{}
	for _, tl := range list["result"].(map[string]any)["tools"].([]any) {
		names = append(names, tl.(map[string]any)["name"].(string))
	}
	if !strings.Contains(strings.Join(names, ","), "brand_install") || !strings.Contains(strings.Join(names, ","), "propose_action") {
		t.Fatalf("tools: %v", names)
	}

	if _, errText := e.call(tokA, "club_setup", map[string]any{"club_id": "surrey", "name": "AF The Grand", "province": "BC",
		"monthly_caps": map[string]any{"meta": 1000}}); errText != "" {
		t.Fatal(errText)
	}
	prop, errText := e.call(tokA, "propose_action", map[string]any{"club_id": "surrey", "channel": "meta", "task_type": "meta.budget_change",
		"summary": "raise", "changes": map[string]any{"current_daily_budget": 20, "new_daily_budget": 22}})
	if errText != "" {
		t.Fatal(errText)
	}

	// account B sees none of A's clubs, actions or files
	lst, _ := e.call(tokB, "club_list", nil)
	if n := len(lst["clubs"].([]any)); n != 0 {
		t.Fatalf("B sees %d clubs", n)
	}
	if _, errText := e.call(tokB, "club_get", map[string]any{"club_id": "surrey"}); !strings.Contains(errText, "No club profile") {
		t.Fatalf("B read A's profile: %q", errText)
	}
	if _, errText := e.call(tokB, "approve_action", map[string]any{"club_id": "surrey", "action_id": prop["id"], "approval_quote": "yes"}); errText == "" {
		t.Fatal("B approved A's action")
	}
	if _, errText := e.call(tokB, "club_get", map[string]any{"club_id": "../af-the-grand/clubs/surrey"}); !strings.Contains(errText, "club_id must be") {
		t.Fatalf("path traversal not refused: %q", errText)
	}
	got, _ := e.call(tokA, "club_get", map[string]any{"club_id": "surrey"})
	if got["name"] != "AF The Grand" || got["evidence_dir"] != nil {
		t.Fatalf("A's profile: %v", got)
	}
	if _, err := os.Stat(filepath.Join(e.data, "accounts", "af-the-grand", "clubs", "surrey", "profile.json")); err != nil {
		t.Fatal("A's profile not in A's folder")
	}

	// the access code itself also works as a bearer token (Claude Code headers)
	if lst, _ := e.call(codeA, "club_list", nil); len(lst["clubs"].([]any)) != 1 {
		t.Fatal("access code bearer")
	}

	// refresh rotates
	resp, _ := e.http.PostForm(e.srv.URL+"/token", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refreshA}, "client_id": {clientA}})
	var tok map[string]any
	json.NewDecoder(resp.Body).Decode(&tok)
	if resp.StatusCode != 200 || tok["access_token"] == nil {
		t.Fatalf("refresh: %d %v", resp.StatusCode, tok)
	}
	resp, _ = e.http.PostForm(e.srv.URL+"/token", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refreshA}, "client_id": {clientA}})
	if resp.StatusCode != 400 {
		t.Fatal("old refresh token still works")
	}

	// rotating the code signs out every token
	e.rotate("af-the-grand")
	if s, _ := e.mcp(tok["access_token"].(string), map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}); s != 401 {
		t.Fatalf("token survived rotation: %d", s)
	}
	if s, _ := e.mcp(codeA, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}); s != 401 {
		t.Fatal("old code survived rotation")
	}
	if s, _ := e.mcp(tokB, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}); s != 200 {
		t.Fatal("B signed out by A's rotation")
	}
}

func TestWrongCodeAndBadRequests(t *testing.T) {
	e := newEnv(t)
	e.addAccount("af-the-grand")
	reg, _ := json.Marshal(map[string]any{"redirect_uris": []string{"http://evil.example/cb"}})
	resp, _ := e.http.Post(e.srv.URL+"/register", "application/json", bytes.NewReader(reg))
	if resp.StatusCode != 400 {
		t.Fatalf("plain-http redirect registered: %d", resp.StatusCode)
	}
	reg, _ = json.Marshal(map[string]any{"redirect_uris": []string{"http://localhost:33418/callback"}})
	resp, _ = e.http.Post(e.srv.URL+"/register", "application/json", bytes.NewReader(reg))
	var c map[string]any
	json.NewDecoder(resp.Body).Decode(&c)
	id := c["client_id"].(string)
	base := url.Values{"response_type": {"code"}, "client_id": {id}, "redirect_uri": {"http://localhost:33418/callback"},
		"code_challenge": {"abc"}, "code_challenge_method": {"S256"}}
	// redirect URI the client didn't register: shown on the page, not redirected
	bad := url.Values{}
	for k, v := range base {
		bad[k] = v
	}
	bad.Set("redirect_uri", "https://evil.example/cb")
	resp, _ = e.http.Get(e.srv.URL + "/authorize?" + bad.Encode())
	if resp.StatusCode != 400 || resp.Header.Get("Location") != "" {
		t.Fatalf("unregistered redirect: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}
	// no PKCE: error goes back to the client
	noPKCE := url.Values{}
	for k, v := range base {
		noPKCE[k] = v
	}
	noPKCE.Del("code_challenge")
	resp, _ = e.http.Get(e.srv.URL + "/authorize?" + noPKCE.Encode())
	if resp.StatusCode != 302 || !strings.Contains(resp.Header.Get("Location"), "error=invalid_request") {
		t.Fatalf("no PKCE: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}
	// wrong codes get rate limited
	for i := 0; i < 12; i++ {
		f := url.Values{}
		for k, v := range base {
			f[k] = v
		}
		f.Set("access_code", "tkm-nope")
		resp, _ = e.http.PostForm(e.srv.URL+"/authorize", f)
		if i < 10 && resp.StatusCode != 401 || i >= 10 && resp.StatusCode != 429 {
			t.Fatalf("attempt %d: %d", i, resp.StatusCode)
		}
	}
	// other origins and GET on /mcp
	req, _ := http.NewRequest("POST", e.srv.URL+"/mcp", strings.NewReader("{}"))
	req.Header.Set("Origin", "https://evil.example")
	resp, _ = e.http.Do(req)
	if resp.StatusCode != 403 {
		t.Fatalf("foreign origin: %d", resp.StatusCode)
	}
	resp, _ = e.http.Get(e.srv.URL + "/mcp")
	if resp.StatusCode != 405 {
		t.Fatalf("GET /mcp: %d", resp.StatusCode)
	}
}

func TestHostedBrandAndEvidence(t *testing.T) {
	e := newEnv(t)
	codeA, codeB := e.addAccount("af-the-grand"), e.addAccount("af-other")
	if got, _ := e.call(codeA, "brand_get", nil); got["installed"] != false || got["dir"] != nil {
		t.Fatalf("brand_get before install: %v", got)
	}
	if _, errText := e.call(codeA, "brand_install", map[string]any{"rules": map[string]any{}, "guide_markdown": "x"}); !strings.Contains(errText, "version") {
		t.Fatalf("no version accepted: %q", errText)
	}
	rules := map[string]any{"version": "2026.1", "never_use": []any{map[string]any{"phrase": "beach body", "why": "body shaming"}}}
	if _, errText := e.call(codeA, "brand_install", map[string]any{"rules": rules, "guide_markdown": "# Guide\nBe real.", "source": "drive"}); errText != "" {
		t.Fatal(errText)
	}
	got, _ := e.call(codeA, "brand_get", nil)
	if got["installed"] != true || got["guide_markdown"] != "# Guide\nBe real." || got["dir"] != nil {
		t.Fatalf("brand_get: %v", got)
	}
	if got, _ := e.call(codeB, "brand_get", nil); got["installed"] != false {
		t.Fatal("B sees A's brand pack")
	}
	e.call(codeA, "club_setup", map[string]any{"club_id": "surrey", "name": "Grand", "dry_run": false, "max_daily_change_pct": 50})
	chk, _ := e.call(codeA, "check_copy", map[string]any{"club_id": "surrey", "text": "Get your beach body"})
	if chk["ok"] != false {
		t.Fatalf("pack rule not applied: %v", chk)
	}
	// a second install keeps the first
	e.call(codeA, "brand_install", map[string]any{"rules": map[string]any{"version": "2026.2"}, "guide_markdown": "v2"})
	prev, _ := filepath.Glob(filepath.Join(e.data, "accounts", "af-the-grand", "brand", "previous-*", "brand-rules.json"))
	if len(prev) != 1 {
		t.Fatalf("backup: %v", prev)
	}

	// evidence_files are paths on the owner's computer: recorded, never read on the server
	secret := filepath.Join(e.data, "accounts", "af-other", "secret.txt")
	os.MkdirAll(filepath.Dir(secret), 0o700)
	os.WriteFile(secret, []byte("B's file"), 0o600)
	prop, errText := e.call(codeA, "propose_action", map[string]any{"club_id": "surrey", "channel": "meta", "task_type": "meta.budget_change",
		"summary": "raise", "changes": map[string]any{"current_daily_budget": 20, "new_daily_budget": 22}})
	if errText != "" {
		t.Fatal(errText)
	}
	if prop["status"] == "pending_approval" {
		if _, errText := e.call(codeA, "approve_action", map[string]any{"club_id": "surrey", "action_id": prop["id"], "approval_quote": "yes do it"}); errText != "" {
			t.Fatal(errText)
		}
	}
	res, errText := e.call(codeA, "record_result", map[string]any{"club_id": "surrey", "action_id": prop["id"], "outcome": "done", "evidence_files": []any{secret}})
	if errText != "" {
		t.Fatal(errText)
	}
	if files := res["evidence_files"].([]any); len(files) != 1 || files[0] != secret {
		t.Fatalf("evidence_files: %v", files)
	}
	if m, _ := filepath.Glob(filepath.Join(e.data, "accounts", "af-the-grand", "clubs", "surrey", "evidence", "*")); len(m) != 0 {
		t.Fatalf("server copied a file: %v", m)
	}
}
