// Package hosted serves the af engine as a remote MCP server (streamable HTTP)
// for many club accounts at once, each sealed off from the others.
//
// Layout under the data folder:
//
//	accounts.json                  club accounts (written only by the admin commands)
//	oauth.json                     registered clients and token hashes (written only by the server)
//	accounts/<id>/clubs/<club_id>/ the account's club profiles, approvals, autopilot, brief and log
//	accounts/<id>/brand/           the account's private brand pack (brand-rules.json, brand-guide.md)
//
// An account is one franchisee (one or more clubs). Technikolor Media creates it
// and sends the owner a one-time access code; the owner types that code into
// the sign-in page when Claude connects. Every request is bound to exactly one
// account and gets an engine rooted in that account's folder, so no tool call
// can reach another account's files.
package hosted

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

var accountIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,40}$`)

// Account is one club account. CodeHash is the SHA-256 of its access code; the code itself is never stored.
type Account struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	CodeHash string `json:"code_hash"`
	// Generation goes up when the code is rotated or the account disabled; tokens from an older generation stop working.
	Generation int    `json:"generation"`
	Disabled   bool   `json:"disabled,omitempty"`
	Created    string `json:"created"`
	Updated    string `json:"updated,omitempty"`
}

// Accounts reads accounts.json, reloading it when the admin commands change it.
type Accounts struct {
	path  string
	mu    sync.Mutex
	mtime time.Time
	size  int64
	byID  map[string]Account
}

func OpenAccounts(dataDir string) *Accounts {
	return &Accounts{path: filepath.Join(dataDir, "accounts.json"), byID: map[string]Account{}}
}

func (a *Accounts) refresh() error {
	st, err := os.Stat(a.path)
	if errors.Is(err, os.ErrNotExist) {
		a.byID = map[string]Account{}
		return nil
	}
	if err != nil {
		return err
	}
	if st.ModTime().Equal(a.mtime) && st.Size() == a.size {
		return nil
	}
	b, err := os.ReadFile(a.path)
	if err != nil {
		return err
	}
	var list []Account
	if err := json.Unmarshal(b, &list); err != nil {
		return fmt.Errorf("accounts.json: %w", err)
	}
	m := make(map[string]Account, len(list))
	for _, acc := range list {
		m[acc.ID] = acc
	}
	a.byID, a.mtime, a.size = m, st.ModTime(), st.Size()
	return nil
}

// Get returns an enabled account.
func (a *Accounts) Get(id string) (Account, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.refresh(); err != nil {
		return Account{}, false
	}
	acc, ok := a.byID[id]
	return acc, ok && !acc.Disabled
}

// ByCode returns the enabled account whose access code this is.
func (a *Accounts) ByCode(code string) (Account, bool) {
	h := CodeHash(code)
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.refresh(); err != nil {
		return Account{}, false
	}
	for _, acc := range a.byID {
		if acc.CodeHash == h && !acc.Disabled {
			return acc, true
		}
	}
	return Account{}, false
}

// List returns every account, sorted by ID.
func (a *Accounts) List() ([]Account, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.refresh(); err != nil {
		return nil, err
	}
	out := make([]Account, 0, len(a.byID))
	for _, acc := range a.byID {
		out = append(out, acc)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Update applies f to the account list and saves it (admin commands only).
func (a *Accounts) Update(f func(map[string]Account) error) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.refresh(); err != nil {
		return err
	}
	m := make(map[string]Account, len(a.byID))
	for k, v := range a.byID {
		m[k] = v
	}
	if err := f(m); err != nil {
		return err
	}
	list := make([]Account, 0, len(m))
	for _, acc := range m {
		list = append(list, acc)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	if err := writeJSON(a.path, list); err != nil {
		return err
	}
	a.mtime = time.Time{} // force a reload
	return a.refresh()
}

// NewAccessCode makes a code like tkm-abcd-efgh-... (100 random bits).
func NewAccessCode() string {
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	s := strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b))
	groups := []string{}
	for i := 0; i < len(s); i += 4 {
		groups = append(groups, s[i:min(i+4, len(s))])
	}
	return "tkm-" + strings.Join(groups, "-")
}

// NormalizeCode lets the owner paste the code with spaces, capitals or without dashes.
func NormalizeCode(code string) string {
	c := strings.ToLower(strings.TrimSpace(code))
	c = strings.TrimPrefix(c, "tkm")
	c = strings.NewReplacer("-", "", " ", "", "\t", "").Replace(c)
	if c == "" {
		return ""
	}
	return "tkm-" + c
}

// CodeHash is how an access code is stored: the hash of its normalized form.
func CodeHash(code string) string { return HashSecret(NormalizeCode(code)) }

// HashSecret is how codes and tokens are stored: SHA-256 hex.
func HashSecret(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func randomToken(prefix string) string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return prefix + strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b))
}

// AccountDirs are the account's club data folder and brand pack folder.
func AccountDirs(dataDir, id string) (clubs, brand string) {
	base := filepath.Join(dataDir, "accounts", id)
	return filepath.Join(base, "clubs"), filepath.Join(base, "brand")
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ValidAccountID checks an account ID (same rules as a club_id).
func ValidAccountID(id string) bool { return accountIDRe.MatchString(id) }
