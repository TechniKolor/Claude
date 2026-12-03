package af

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// The brand pack is private to each club's computer (never in the public repo): the AF brand guide PDF,
// brand-rules.json (the rules distilled from it and the AF Canada dashboard) and brand-guide.md (the study).
// It lives in $TECHNIKOLOR_AF_BRAND or ~/Documents/Technikolor-AF/brand and is installed with /brand-setup.

const (
	brandRulesFile = "brand-rules.json"
	brandGuideFile = "brand-guide.md"
	brandName      = "Anytime Fitness"
	brandTagline   = "That's Real AF"
)

func defaultBrandDir() string {
	if d := os.Getenv("TECHNIKOLOR_AF_BRAND"); d != "" {
		return expandUser(d)
	}
	return expandUser("~/Documents/Technikolor-AF/brand")
}

// loadBrandPack returns the pack's rules, or nil when no pack is installed.
func (e *Engine) loadBrandPack() (Obj, error) {
	if e.BrandDir == "" {
		return nil, nil
	}
	b, err := os.ReadFile(filepath.Join(e.BrandDir, brandRulesFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var o Obj
	if err := json.Unmarshal(b, &o); err != nil {
		return nil, fmt.Errorf("%s in the brand pack isn't valid JSON (%v). Run /brand-setup again", brandRulesFile, err)
	}
	return o, nil
}

func (e *Engine) brandGet(a Obj) (any, error) {
	pack, err := e.loadBrandPack()
	if err != nil {
		return nil, err
	}
	if e.Hosted {
		return e.hostedBrandGet(pack)
	}
	if pack == nil {
		return Obj{"installed": false, "dir": e.BrandDir,
			"built_in_checks": builtInBrandChecks,
			"next": "The Anytime Fitness brand pack isn't installed on this computer. Ask the owner to run /brand-setup " +
				"with the brand pack Technikolor Media sent them. Until then, follow the built-in checks and don't create " +
				"new visual designs; use Digital Stack creatives as they are."}, nil
	}
	out := Obj{"installed": true, "dir": e.BrandDir, "rules": pack, "built_in_checks": builtInBrandChecks}
	if _, err := os.Stat(filepath.Join(e.BrandDir, brandGuideFile)); err == nil {
		out["guide"] = filepath.Join(e.BrandDir, brandGuideFile)
	}
	if pdfs, _ := filepath.Glob(filepath.Join(e.BrandDir, "*.pdf")); len(pdfs) > 0 {
		out["pdf"] = pdfs
	}
	return out, nil
}

var builtInBrandChecks = []string{
	"The name is always 'Anytime Fitness' (or ANYTIME FITNESS in an all-caps headline), never AnyTime, Any Time or Anytime fitness; hashtags, web addresses and emails are fine",
	"'That's Real AF' is a signature after a headline, never on its own, and spelled exactly that way",
	"'Hell yeah!' is the brand's beacon, never a tagline: fine inside copy or as a hashtag, never alone",
	"Brand framework wording (purpose, positioning) guides choices and is never used as ad or website copy",
	"No Ted Lasso name or image",
	"Instagram captions: 2,200 characters and 30 hashtags at most",
}

var (
	brandNameRe      = regexp.MustCompile(`(?i)(^|[^#@./\w])(any\s*time\s*fitness)\b`)
	taglineRe        = regexp.MustCompile(`(?i)(^|[^#\w])(that\s*[’'´]?\s*s|that\s+is)\s+real\s+af\b`)
	beaconOnlyRe     = regexp.MustCompile(`(?i)^\W*hell\s*yeah\W*$`)
	tedLassoRe       = regexp.MustCompile(`(?i)\bted\s+lasso\b`)
	hashtagRe        = regexp.MustCompile(`#\w+`)
	nonWordRe        = regexp.MustCompile(`[^\w]+`)
	frameworkPhrases = []string{
		"ignite self-confidence", "ignite self confidence", "for one and for all",
		"no other health and wellness brand supports people better",
	}
)

// brandViolations checks copy against the brand guide: the built-in rules plus the pack's never_use list.
func brandViolations(pack Obj, s string) []string {
	out := []string{}
	if strings.TrimSpace(s) == "" {
		return out
	}
	for _, ix := range brandNameRe.FindAllStringSubmatchIndex(s, -1) {
		n, rest := s[ix[4]:ix[5]], s[ix[5]:]
		if len(rest) > 1 && (rest[0] == '.' || rest[0] == '@') && isWordByte(rest[1]) {
			continue // a web address or email, e.g. anytimefitness.com
		}
		if n != brandName && n != strings.ToUpper(brandName) {
			out = append(out, fmt.Sprintf("Brand name written '%s': always write 'Anytime Fitness' (ANYTIME FITNESS in an all-caps headline)", n))
		}
	}
	tags := taglineRe.FindAllStringSubmatch(s, -1)
	for _, m := range tags {
		got := m[0][len(m[1]):]
		norm := strings.NewReplacer("’", "'", "´", "'").Replace(got)
		if norm != brandTagline && norm != strings.ToUpper(brandTagline) {
			out = append(out, fmt.Sprintf("Tagline written '%s': write it exactly 'That's Real AF'", got))
		}
	}
	if len(tags) > 0 && nonWordRe.ReplaceAllString(taglineRe.ReplaceAllString(s, " "), "") == "" {
		out = append(out, "The tagline 'That's Real AF' never stands alone: use it as a signature after a headline")
	}
	if beaconOnlyRe.MatchString(s) {
		out = append(out, "'Hell yeah!' is the brand's beacon, not a tagline: use it inside copy or as a hashtag, never on its own")
	}
	low := strings.ToLower(s)
	for _, p := range frameworkPhrases {
		if strings.Contains(low, p) {
			out = append(out, fmt.Sprintf("'%s' is brand framework wording: it guides choices and is never used as ad or website copy", p))
		}
	}
	if tedLassoRe.MatchString(s) {
		out = append(out, "No Ted Lasso name or image: the brand voice is inspired by him but never associated with him")
	}
	if items, ok := get(pack, "never_use", nil).([]any); ok {
		for _, it := range items {
			phrase, why := "", ""
			switch v := it.(type) {
			case string:
				phrase = v
			case map[string]any:
				phrase, why = pyStr(v["phrase"]), pyStr(v["why"])
			}
			if phrase != "" && strings.Contains(low, strings.ToLower(phrase)) {
				msg := fmt.Sprintf("Off brand: '%s'", phrase)
				if why != "" && why != "None" {
					msg += " (" + why + ")"
				}
				out = append(out, msg)
			}
		}
	}
	return out
}

// hashtagViolation applies Instagram's 30-hashtag limit.
func hashtagViolation(format, s string) string {
	if format != "instagram_caption" {
		return ""
	}
	if n := len(hashtagRe.FindAllString(s, -1)); n > 30 {
		return fmt.Sprintf("Instagram allows 30 hashtags at most; this has %d", n)
	}
	return ""
}

// boostViolations: a boost spends Meta money, so it needs a total and a length, and stays inside the Meta cap.
func boostViolations(profile Obj, changes Obj) ([]string, error) {
	tb, days := get(changes, "total_budget", nil), get(changes, "days", nil)
	if tb == nil || days == nil {
		return []string{"A boost needs total_budget and days"}, nil
	}
	total, err := toFloat(tb)
	if err != nil {
		return nil, err
	}
	if capV := get(orObj(get(profile, "monthly_caps", nil)), "meta", nil); capV != nil {
		cp, err := toFloat(capV)
		if err != nil {
			return nil, err
		}
		if total > cp {
			return []string{fmt.Sprintf("A $%.0f boost is over the Meta monthly cap of $%.0f", total, cp)}, nil
		}
	}
	return nil, nil
}

func isWordByte(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// maxGuideBytes bounds brand-guide.md on the hosted core (the real one is a few dozen KB).
const maxGuideBytes = 2 << 20

// hostedBrandGet returns the pack with the guide's text, since server paths mean nothing to the owner's computer.
func (e *Engine) hostedBrandGet(pack Obj) (any, error) {
	if pack == nil {
		return Obj{"installed": false, "built_in_checks": builtInBrandChecks,
			"next": "The Anytime Fitness brand pack isn't installed for this club account yet. Ask the owner to run /brand-setup " +
				"with the private Google Drive link Technikolor Media sent them. Until then, follow the built-in checks and don't create " +
				"new visual designs; use Digital Stack creatives as they are."}, nil
	}
	out := Obj{"installed": true, "rules": pack, "built_in_checks": builtInBrandChecks}
	if b, err := os.ReadFile(filepath.Join(e.BrandDir, brandGuideFile)); err == nil {
		out["guide_markdown"] = string(b)
	}
	if b, err := os.ReadFile(filepath.Join(e.BrandDir, "installed.json")); err == nil {
		var meta Obj
		if json.Unmarshal(b, &meta) == nil {
			out["installed_at"], out["source"] = meta["at"], meta["source"]
		}
	}
	out["pdf"] = "The full brand guide PDF stays in the club's private Google Drive folder (accounts.brand_drive in club_get)."
	return out, nil
}

// brandInstall (hosted only) writes the pack's two small files into this account's brand folder, keeping the old ones.
func (e *Engine) brandInstall(a Obj) (any, error) {
	if !e.Hosted || e.BrandDir == "" {
		return nil, errors.New("brand_install is only on the hosted core; on this computer run /brand-setup")
	}
	rules, ok := a["rules"].(map[string]any)
	if !ok {
		return nil, errors.New("rules must be the parsed JSON object from brand-rules.json")
	}
	if v := pyStr(rules["version"]); v == "" || v == "None" {
		return nil, errors.New("brand-rules.json has no version; check you have the file Technikolor Media sent")
	}
	guide, _ := a["guide_markdown"].(string)
	if strings.TrimSpace(guide) == "" {
		return nil, errors.New("guide_markdown is empty; pass the full text of brand-guide.md")
	}
	if len(guide) > maxGuideBytes {
		return nil, errors.New("brand-guide.md is larger than 2 MB; check you have the right file")
	}
	rulesJSON, err := MarshalIndent(rules)
	if err != nil {
		return nil, err
	}
	if len(rulesJSON) > maxGuideBytes {
		return nil, errors.New("brand-rules.json is larger than 2 MB; check you have the right file")
	}
	if err := os.MkdirAll(e.BrandDir, 0o700); err != nil {
		return nil, err
	}
	backup := ""
	if isFile(filepath.Join(e.BrandDir, brandRulesFile)) {
		backup = filepath.Join(e.BrandDir, "previous-"+e.Now().UTC().Format("2006-01-02T150405"))
		if err := os.MkdirAll(backup, 0o700); err != nil {
			return nil, err
		}
		for _, f := range []string{brandRulesFile, brandGuideFile, "installed.json"} {
			if isFile(filepath.Join(e.BrandDir, f)) {
				if err := os.Rename(filepath.Join(e.BrandDir, f), filepath.Join(backup, f)); err != nil {
					return nil, err
				}
			}
		}
	}
	meta, _ := MarshalIndent(Obj{"at": e.now(), "source": get(a, "source", ""), "version": rules["version"]})
	for name, b := range map[string][]byte{brandRulesFile: rulesJSON, brandGuideFile: []byte(guide), "installed.json": meta} {
		p := filepath.Join(e.BrandDir, name)
		if err := os.WriteFile(p+".tmp", b, 0o600); err != nil {
			return nil, err
		}
		if err := os.Rename(p+".tmp", p); err != nil {
			return nil, err
		}
	}
	return Obj{"installed": true, "version": rules["version"], "kept_previous": backup != ""}, nil
}
