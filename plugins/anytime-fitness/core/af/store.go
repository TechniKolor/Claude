package af

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Engine is the core: club profiles, rules, approvals, autopilot and the
// action log, stored under DataRoot/<club_id>/. It has no transport; the MCP
// stdio server (package mcp) and, later, a hosted server wrap it.
type Engine struct {
	DataRoot string
	// BrandDir holds the private brand pack (brand-rules.json, brand-guide.md, the PDF).
	BrandDir string
	// Now is the clock (UTC). Tests may replace it.
	Now func() time.Time
	// Hosted is set by the hosted (remote) server: the engine then never reads
	// files at paths the client sends (they are on the owner's computer, not
	// the server), returns the brand guide's text instead of server paths, and
	// offers brand_install.
	Hosted bool
}

// NewHostedEngine is one club account's engine on the hosted server: its own
// data and brand folders, which no other account's engine can reach.
func NewHostedEngine(dataRoot, brandDir string) *Engine {
	return &Engine{DataRoot: dataRoot, BrandDir: brandDir, Hosted: true, Now: func() time.Time { return time.Now().UTC() }}
}

// NewEngine uses $TECHNIKOLOR_AF_DATA or ~/.technikolor-af.
func NewEngine() *Engine {
	root := os.Getenv("TECHNIKOLOR_AF_DATA")
	if root == "" {
		root = "~/.technikolor-af"
	}
	return &Engine{DataRoot: expandUser(root), BrandDir: defaultBrandDir(), Now: func() time.Time { return time.Now().UTC() }}
}

func expandUser(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[1:])
		}
	}
	return p
}

// now matches Python's datetime.now(timezone.utc).isoformat(timespec="seconds").
func (e *Engine) now() string {
	return e.Now().UTC().Format("2006-01-02T15:04:05") + "+00:00"
}

var clubIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,40}$`)

func (e *Engine) clubDir(clubID any) (string, error) {
	s, _ := clubID.(string)
	if !clubIDRe.MatchString(s) {
		return "", errors.New("club_id must be lowercase letters, numbers and dashes (e.g. 'downtown')")
	}
	d := filepath.Join(e.DataRoot, s)
	if err := os.MkdirAll(d, 0o755); err != nil {
		return "", err
	}
	return d, nil
}

// load reads <club>/<name>; missing file returns (nil, nil).
func (e *Engine) load(clubID any, name string) ([]byte, error) {
	d, err := e.clubDir(clubID)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(filepath.Join(d, name))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return b, err
}

func (e *Engine) loadOMap(clubID any, name string) (*OMap, error) {
	b, err := e.load(clubID, name)
	if err != nil || b == nil {
		return NewOMap(), err
	}
	return decodeOMap(b)
}

func (e *Engine) loadObj(clubID any, name string) (Obj, error) {
	b, err := e.load(clubID, name)
	if err != nil || b == nil {
		return nil, err
	}
	v, err := decodeAny(b)
	if err != nil {
		return nil, err
	}
	return asObj(v), nil
}

func (e *Engine) save(clubID any, name string, data any) error {
	d, err := e.clubDir(clubID)
	if err != nil {
		return err
	}
	p := filepath.Join(d, name)
	b, err := MarshalIndent(data)
	if err != nil {
		return err
	}
	if err := os.WriteFile(p+".tmp", b, 0o644); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

type kv struct {
	k string
	v any
}

// logEvent appends one JSON line {"at", "event", ...fields} to <club>/log.jsonl.
func (e *Engine) logEvent(clubID any, event string, fields ...kv) error {
	d, err := e.clubDir(clubID)
	if err != nil {
		return err
	}
	rec := NewOMap()
	rec.Set("at", e.now())
	rec.Set("event", event)
	for _, f := range fields {
		rec.Set(f.k, f.v)
	}
	b, err := marshal(rec)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(d, "log.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(b, '\n'))
	return err
}

func (e *Engine) getProfile(clubID any) (Obj, error) {
	p, err := e.loadObj(clubID, "profile.json")
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, fmt.Errorf("No club profile for '%s'. Run /club-setup first.", pyStr(clubID))
	}
	return p, nil
}

func (e *Engine) evidenceDir(clubID any) (string, error) {
	d, err := e.clubDir(clubID)
	if err != nil {
		return "", err
	}
	d = filepath.Join(d, "evidence")
	return d, os.MkdirAll(d, 0o755)
}

// pyExt is os.path.splitext(p)[1]: leading dots of the file name don't start an extension.
func pyExt(p string) string {
	base := filepath.Base(p)
	trimmed := strings.TrimLeft(base, ".")
	i := strings.LastIndex(trimmed, ".")
	if i < 0 {
		return ""
	}
	return trimmed[i:]
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.Mode().IsRegular()
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, in); err != nil {
		return err
	}
	return os.WriteFile(dst, buf.Bytes(), 0o644)
}
