// technikolor-core-server: the hosted (remote) Technikolor core, for the
// Anytime Fitness plugin in Claude's plugin directory. Same engine and tools
// as the technikolor-core program the GitHub edition runs on the owner's
// computer, served over MCP streamable HTTP with OAuth, one sealed-off data
// folder per club account.
//
//	technikolor-core-server serve                      run the server (PORT, DATA_DIR, PUBLIC_URL)
//	technikolor-core-server account add <id> <name>    create a club account; prints its access code once
//	technikolor-core-server account list
//	technikolor-core-server account rotate <id>        new access code; signs out every connection
//	technikolor-core-server account disable <id>       block the account and sign it out
//	technikolor-core-server account enable <id>
//	technikolor-core-server account import <id> <dir>  copy a club folder from a GitHub install (~/.technikolor-af/<club_id>)
//
// Environment: DATA_DIR (default /data), PUBLIC_URL (e.g. https://mcp.technikolormedia.com),
// PORT (default 8080), TRUST_PROXY=1 behind Fly.io or another proxy,
// ALLOWED_ORIGINS (comma-separated browser origins for /mcp; default https://claude.ai,https://claude.com).
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cgi"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/TechniKolor/Claude/plugins/anytime-fitness/core/af"
	"github.com/TechniKolor/Claude/plugins/anytime-fitness/core/hosted"
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	args := os.Args[1:]
	if os.Getenv("GATEWAY_INTERFACE") != "" { // run by a web server as CGI (shared hosting)
		args = []string{"cgi"}
	} else if len(args) == 0 {
		args = []string{"serve"}
	}
	dataDir := env("DATA_DIR", "/data")
	var err error
	switch args[0] {
	case "cgi":
		err = serveCGI(dataDir)
	case "serve":
		err = serve(dataDir)
	case "account":
		err = account(dataDir, args[1:])
	case "--version", "-v", "version":
		fmt.Println(af.ServerName+"-server", af.ServerVersion)
	default:
		err = fmt.Errorf("unknown command %q (serve, account, version)", args[0])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "technikolor-core-server:", err)
		os.Exit(1)
	}
}

func newHandler(dataDir string, logOut io.Writer) (*hosted.Handler, error) {
	base := strings.TrimRight(env("PUBLIC_URL", ""), "/")
	if base == "" {
		return nil, errors.New("set PUBLIC_URL to the server's public https address")
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, err
	}
	accounts := hosted.OpenAccounts(dataDir)
	oauth, err := hosted.OpenOAuth(dataDir, accounts)
	if err != nil {
		return nil, err
	}
	origins := []string{}
	for _, o := range strings.Split(env("ALLOWED_ORIGINS", "https://claude.ai,https://claude.com"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			origins = append(origins, o)
		}
	}
	return &hosted.Handler{BaseURL: base, DataDir: dataDir, Accounts: accounts, OAuth: oauth,
		Log: log.New(logOut, "", log.LstdFlags|log.LUTC), TrustProxy: os.Getenv("TRUST_PROXY") == "1", AllowedOrigins: origins}, nil
}

// serveCGI answers one request (Apache on shared hosting runs the program per request).
// Settings come from the environment (SetEnv in .htaccess) or technikolor-core.env next to the program.
func serveCGI(dataDir string) error {
	loadEnvFile()
	// Apache passes the Authorization header only through a rewrite rule, and after an
	// internal rewrite the variable gets a REDIRECT_ prefix.
	if os.Getenv("HTTP_AUTHORIZATION") == "" {
		for _, k := range []string{"REDIRECT_HTTP_AUTHORIZATION", "REDIRECT_REDIRECT_HTTP_AUTHORIZATION"} {
			if v := os.Getenv(k); v != "" {
				os.Setenv("HTTP_AUTHORIZATION", v)
				break
			}
		}
	}
	dataDir = env("DATA_DIR", dataDir)
	logOut := io.Discard
	if f, err := os.OpenFile(filepath.Join(dataDir, "server.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
		defer f.Close()
		logOut = f
	}
	h, err := newHandler(dataDir, logOut)
	if err != nil {
		return err
	}
	return cgi.Serve(buffered{h})
}

// buffered reads the whole request body before handling it (a CGI program that exits
// without reading it can make Apache cut the reply short) and sends the reply with a
// Content-Length instead of chunked encoding.
type buffered struct{ h http.Handler }

func (b buffered) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	io.Copy(io.Discard, r.Body)
	r.Body = io.NopCloser(bytes.NewReader(body))
	rec := &recorder{header: http.Header{}, status: 200}
	b.h.ServeHTTP(rec, r)
	for k, v := range rec.header {
		w.Header()[k] = v
	}
	w.Header().Set("Content-Length", strconv.Itoa(rec.buf.Len()))
	w.WriteHeader(rec.status)
	w.Write(rec.buf.Bytes())
}

type recorder struct {
	header http.Header
	status int
	wrote  bool
	buf    bytes.Buffer
}

func (r *recorder) Header() http.Header { return r.header }
func (r *recorder) WriteHeader(code int) {
	if !r.wrote {
		r.status, r.wrote = code, true
	}
}
func (r *recorder) Write(b []byte) (int, error) {
	r.wrote = true
	return r.buf.Write(b)
}

// loadEnvFile reads KEY=VALUE lines from technikolor-core.env beside the program, without overriding the environment.
func loadEnvFile() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	b, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "technikolor-core.env"))
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		k, v, ok := strings.Cut(line, "=")
		if !ok || strings.HasPrefix(line, "#") || os.Getenv(strings.TrimSpace(k)) != "" {
			continue
		}
		os.Setenv(strings.TrimSpace(k), strings.Trim(strings.TrimSpace(v), `"`))
	}
}

func serve(dataDir string) error {
	h, err := newHandler(dataDir, os.Stdout)
	if err != nil {
		return err
	}
	logger := h.Log
	base := h.BaseURL
	addr := ":" + env("PORT", "8080")
	logger.Printf("%s-server %s on %s for %s", af.ServerName, af.ServerVersion, addr, base)
	srv := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout: 60 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 120 * time.Second}
	return srv.ListenAndServe()
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

func account(dataDir string, args []string) error {
	if len(args) == 0 {
		return errors.New("account add|list|rotate|disable|enable|import")
	}
	accounts := hosted.OpenAccounts(dataDir)
	need := func(n int, usage string) error {
		if len(args) < n {
			return errors.New("usage: account " + usage)
		}
		if !hosted.ValidAccountID(args[1]) {
			return errors.New("account id must be lowercase letters, numbers and dashes, e.g. af-the-grand")
		}
		return nil
	}
	switch args[0] {
	case "list":
		list, err := accounts.List()
		if err != nil {
			return err
		}
		for _, a := range list {
			state := "active"
			if a.Disabled {
				state = "disabled"
			}
			fmt.Printf("%-28s %-8s gen %-3d created %s  %s\n", a.ID, state, a.Generation, a.Created, a.Name)
		}
		return nil
	case "add":
		if err := need(3, "add <id> <name>"); err != nil {
			return err
		}
		code := hosted.NewAccessCode()
		err := accounts.Update(func(m map[string]hosted.Account) error {
			if _, ok := m[args[1]]; ok {
				return fmt.Errorf("account %s already exists (use rotate for a new code)", args[1])
			}
			m[args[1]] = hosted.Account{ID: args[1], Name: strings.Join(args[2:], " "), CodeHash: hosted.CodeHash(code), Generation: 1, Created: now()}
			return nil
		})
		if err != nil {
			return err
		}
		fmt.Printf("Created %s. Access code (shown once; send it to the owner privately):\n\n  %s\n\n", args[1], code)
		return nil
	case "rotate", "disable", "enable":
		if err := need(2, args[0]+" <id>"); err != nil {
			return err
		}
		code := ""
		err := accounts.Update(func(m map[string]hosted.Account) error {
			a, ok := m[args[1]]
			if !ok {
				return fmt.Errorf("no account %s", args[1])
			}
			switch args[0] {
			case "rotate":
				code = hosted.NewAccessCode()
				a.CodeHash = hosted.CodeHash(code)
				a.Generation++
			case "disable":
				a.Disabled = true
				a.Generation++
			case "enable":
				a.Disabled = false
			}
			a.Updated = now()
			m[a.ID] = a
			return nil
		})
		if err != nil {
			return err
		}
		if code != "" {
			fmt.Printf("New access code for %s (every existing connection is signed out):\n\n  %s\n\n", args[1], code)
		} else {
			fmt.Println(args[0]+"d", args[1])
		}
		return nil
	case "import":
		if err := need(3, "import <id> <club folder>"); err != nil {
			return err
		}
		if _, ok := accounts.Get(args[1]); !ok {
			return fmt.Errorf("no active account %s", args[1])
		}
		return importClub(dataDir, args[1], args[2])
	}
	return fmt.Errorf("unknown account command %q", args[0])
}

var clubIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,40}$`)

// importClub copies one club folder from a GitHub install (profile, brief, approvals, autopilot, log),
// leaving out evidence screenshots, which stay on the owner's computer.
func importClub(dataDir, accountID, src string) error {
	src = filepath.Clean(src)
	clubID := filepath.Base(src)
	if !clubIDRe.MatchString(clubID) {
		return fmt.Errorf("%s doesn't look like a club folder (its name is the club_id)", src)
	}
	clubs, _ := hosted.AccountDirs(dataDir, accountID)
	dst := filepath.Join(clubs, clubID)
	if _, err := os.Stat(dst); err == nil {
		return fmt.Errorf("%s already has a club %s", accountID, clubID)
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o700); err != nil {
		return err
	}
	n := 0
	for _, e := range entries {
		if !e.Type().IsRegular() || !(strings.HasSuffix(e.Name(), ".json") || strings.HasSuffix(e.Name(), ".jsonl")) {
			continue
		}
		in, err := os.Open(filepath.Join(src, e.Name()))
		if err != nil {
			return err
		}
		out, err := os.OpenFile(filepath.Join(dst, e.Name()), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			in.Close()
			return err
		}
		_, err = io.Copy(out, in)
		in.Close()
		out.Close()
		if err != nil {
			return err
		}
		n++
	}
	fmt.Printf("Imported %d files into %s/%s\n", n, accountID, clubID)
	return nil
}
