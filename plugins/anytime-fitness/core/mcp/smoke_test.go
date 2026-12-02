package mcp

// Go port of core/test_server.py: the same checks, driven through the JSON-RPC
// handler in-process with a throwaway data folder. Run: go test ./...

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TechniKolor/Claude/plugins/anytime-fitness/core/af"
)

type client struct {
	t *testing.T
	s *Server
	n int
}

func (c *client) rpc(method string, params any) map[string]any {
	c.t.Helper()
	c.n++
	line, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": c.n, "method": method, "params": params})
	out, err := c.s.Handle(line)
	if err != nil {
		c.t.Fatalf("%s: %v", method, err)
	}
	var r map[string]any
	if err := json.Unmarshal(out, &r); err != nil {
		c.t.Fatalf("%s: bad reply %s", method, out)
	}
	return r
}

type M = map[string]any

func (c *client) call(tool string, args M) M {
	c.t.Helper()
	r := c.rpc("tools/call", M{"name": tool, "arguments": args})["result"].(M)
	text := r["content"].([]any)[0].(M)["text"].(string)
	if r["isError"] == true {
		return M{"error": text}
	}
	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		c.t.Fatalf("%s: bad JSON %s", tool, text)
	}
	if m, ok := v.(M); ok {
		return m
	}
	return M{"value": v}
}

func floats(v any) []float64 {
	var out []float64
	for _, x := range v.([]any) {
		out = append(out, x.(float64))
	}
	return out
}

func withinLimit(start float64, steps []float64, target float64) bool {
	prev := start
	for _, x := range steps {
		if math.Abs(x-prev)/prev > 0.2+1e-9 {
			return false
		}
		prev = x
	}
	return len(steps) > 0 && steps[len(steps)-1] == target
}

func TestSmoke(t *testing.T) {
	data := t.TempDir()
	c := &client{t: t, s: &Server{Engine: &af.Engine{DataRoot: data, Now: af.NewEngine().Now}}}
	check := func(name string, ok bool) {
		t.Helper()
		if !ok {
			t.Errorf("FAIL %s", name)
		}
	}
	c.rpc("initialize", M{"protocolVersion": "2025-06-18"})
	const C = "test-club"

	names := map[string]bool{}
	for _, x := range c.rpc("tools/list", M{})["result"].(M)["tools"].([]any) {
		names[x.(M)["name"].(string)] = true
	}
	check("lists new tools", names["task_types"] && names["plan_budget_steps"] && names["pace_check"])

	c.call("club_setup", M{"club_id": C, "name": "Test", "monthly_caps": M{"meta": 1500}, "max_daily_change_pct": 20, "dry_run": true,
		"campaigns": M{"111": M{"name": "Ad set A", "channel": "meta", "intended_daily_budget": 50}}})
	prof := c.call("club_get", M{"club_id": C})
	st, err := os.Stat(prof["evidence_dir"].(string))
	tt := fmt.Sprint(prof["task_types"])
	check("club_get has alerts, task types, evidence dir",
		prof["alerts"].(M)["frequency_max"] == 3.0 && strings.Contains(tt, "meta.creative_settings") && err == nil && st.IsDir())

	// rules
	r := c.call("propose_action", M{"club_id": C, "channel": "meta", "task_type": "meta.budget_change", "summary": "x",
		"changes": M{"current_daily_budget": 30, "new_daily_budget": 60}})
	check("blocks cap + change limit", r["status"] == "blocked" && len(r["violations"].([]any)) == 2)
	r = c.call("propose_action", M{"club_id": C, "channel": "meta", "task_type": "meta.edit_copy", "summary": "x",
		"changes": M{"ad_copy": "Guaranteed results! Join for $0"}})
	check("blocks banned words + missing disclaimer", r["status"] == "blocked")
	r = c.call("propose_action", M{"club_id": C, "channel": "meta", "task_type": "meta.budget_change", "summary": "x",
		"changes": M{"current_daily_budget": 40, "new_daily_budget": 48, "days_remaining": 10}})
	check("exactly 20% is allowed", r["status"] == "pending_approval")
	note, _ := r["dry_run_note"].(string)
	check("meta dry run note is look-only", strings.Contains(note, "LOOK ONLY"))
	r = c.call("propose_action", M{"club_id": C, "channel": "meta", "task_type": "meta.budget_change", "summary": "x",
		"changes": M{"current_daily_budget": 40, "new_daily_budget": 48, "max_daily_spend": 84, "other_unpublished_edits": true}})
	check("warns on max daily spend + unpublished edits", len(r["warnings"].([]any)) == 2 && r["status"] == "pending_approval")
	r = c.call("propose_action", M{"club_id": C, "channel": "meta", "task_type": "meta.made_up", "summary": "x", "changes": M{}})
	check("warns on unknown task type", strings.Contains(fmt.Sprint(r["warnings"]), "Unknown task type"))

	// budget steps
	s := c.call("plan_budget_steps", M{"club_id": C, "current_daily_budget": 80, "target_daily_budget": 100})
	check("80 -> 100 steps = [96, 100]", fmt.Sprint(floats(s["steps"])) == "[96 100]")
	s = c.call("plan_budget_steps", M{"club_id": C, "current_daily_budget": 100, "target_daily_budget": 50})
	check("100 -> 50 steps all within 20% and end at 50", withinLimit(100, floats(s["steps"]), 50))
	s = c.call("plan_budget_steps", M{"club_id": C, "current_daily_budget": 3, "target_daily_budget": 10})
	check("small budgets (3 -> 10) stay within 20%", withinLimit(3, floats(s["steps"]), 10))

	// pace check
	pc := c.call("pace_check", M{"club_id": C, "days_left_in_month": 10, "observations": []any{
		M{"id": "111", "name": "Ad set A", "channel": "meta", "live_daily_budget": 40, "max_daily_spend": 70,
			"month_spend": 900, "frequency": 3.4, "cost_per_result_change_pct": 35, "ctr_change_pct": -10}}})
	var fl []string
	for _, x := range pc["flags"].([]any) {
		fl = append(fl, x.(string))
	}
	f := strings.Join(fl, " | ")
	check("pace flags budget mismatch", strings.Contains(f, "intended $50.00"))
	check("pace flags frequency + cost per result", strings.Contains(f, "frequency") && strings.Contains(f, "cost per result"))
	check("pace flags cap at max daily spend", strings.Contains(f, "maximum daily spend") || strings.Contains(f, "over 90%"))
	check("pace ignores small CTR drop", !strings.Contains(f, "CTR"))

	// approvals, dry run, evidence, autopilot
	_, isErr := c.call("approve_action", M{"club_id": C, "action_id": "x", "approval_quote": ""})["error"]
	check("approve needs quote", isErr)
	ev := filepath.Join(data, "shot.png")
	os.WriteFile(ev, []byte("png"), 0o644)
	var offer any
	for i := 0; i < 3; i++ {
		a := c.call("propose_action", M{"club_id": C, "channel": "meta", "task_type": "meta.budget_change", "summary": fmt.Sprintf("r%d", i),
			"changes": M{"current_daily_budget": 30, "new_daily_budget": 33}})
		id := a["id"]
		_, e := c.call("record_result", M{"club_id": C, "action_id": id, "outcome": "dry_run"})["error"]
		check(fmt.Sprintf("cannot record before approval #%d", i+1), e)
		ap := c.call("approve_action", M{"club_id": C, "action_id": id, "approval_quote": "yes"})
		offer = ap["autopilot_offer"]
		_, e = c.call("record_result", M{"club_id": C, "action_id": id, "outcome": "done"})["error"]
		check(fmt.Sprintf("'done' refused in dry run #%d", i+1), e)
		rr := c.call("record_result", M{"club_id": C, "action_id": id, "outcome": "dry_run", "evidence_files": []any{ev}})
		files := rr["evidence_files"].([]any)
		ok := len(files) == 1
		if ok {
			_, err := os.Stat(files[0].(string))
			ok = err == nil
		}
		check(fmt.Sprintf("evidence copied #%d", i+1), ok)
	}
	check("autopilot offered after 3 approvals", offer != nil && offer != "")
	_, isErr = c.call("autopilot_set", M{"club_id": C, "task_type": "meta.budget_change", "enabled": true})["error"]
	check("autopilot needs quote", isErr)
	c.call("autopilot_set", M{"club_id": C, "task_type": "meta.budget_change", "enabled": true, "max_change_pct": 15,
		"max_daily_budget": 40, "approval_quote": "yes"})
	r = c.call("propose_action", M{"club_id": C, "channel": "meta", "task_type": "meta.budget_change", "summary": "small",
		"changes": M{"current_daily_budget": 33, "new_daily_budget": 36}})
	check("autopilot covers small change", r["status"] == "auto_approved")
	r = c.call("propose_action", M{"club_id": C, "channel": "meta", "task_type": "meta.budget_change", "summary": "big",
		"changes": M{"current_daily_budget": 38, "new_daily_budget": 42}})
	check("autopilot stops above its max", r["status"] == "pending_approval")
	md, _ := c.call("weekly_report", M{"club_id": C})["markdown"].(string)
	check("weekly report builds", strings.Contains(md, "Autopilot rules on"))
}

// Python's re is Unicode-aware; the Go port must flag the same copy.
func TestCopyRulesUnicode(t *testing.T) {
	data := t.TempDir()
	c := &client{t: t, s: &Server{Engine: &af.Engine{DataRoot: data, Now: af.NewEngine().Now}}}
	c.call("club_setup", M{"club_id": "c1"})
	for text, ok := range map[string]bool{
		"50 % off today": false, // NBSP is whitespace for Python's \s
		"café free":      false,
		"freeé class":    true, // \bfree\b does not match inside a word
		"Rejoignez-nous. Des conditions s’appliquent.": true,
		"Join for $0. Des conditions s’appliquent.":    true,
	} {
		got := c.call("check_copy", M{"club_id": "c1", "text": text})["ok"]
		if got != ok {
			t.Errorf("check_copy(%q) ok=%v, want %v", text, got, ok)
		}
	}
}

// 0.4.0: club_list, Google/YouTube task types, look-only dry runs, copy limits, channel-aware spend warning.
func TestChannels(t *testing.T) {
	data := t.TempDir()
	c := &client{t: t, s: &Server{Engine: &af.Engine{DataRoot: data, Now: af.NewEngine().Now}}}
	check := func(name string, ok bool) {
		t.Helper()
		if !ok {
			t.Errorf("FAIL %s", name)
		}
	}
	c.rpc("initialize", M{"protocolVersion": "2025-06-18"})
	cl := c.call("club_list", M{})
	clubs, _ := cl["clubs"].([]any)
	check("club_list empty is []", cl["error"] == nil && clubs != nil && len(clubs) == 0)

	const C = "test-club"
	c.call("club_setup", M{"club_id": C, "name": "Test", "province": "BC", "monthly_caps": M{"google": 300}, "dry_run": true})
	clubs, _ = c.call("club_list", M{})["clubs"].([]any)
	check("club_list lists test-club", len(clubs) == 1 && clubs[0].(M)["club_id"] == C && clubs[0].(M)["name"] == "Test")

	for _, ch := range [][2]string{{"google", "google.budget_change"}, {"youtube", "youtube.upload"}} {
		r := c.call("propose_action", M{"club_id": C, "channel": ch[0], "task_type": ch[1], "summary": "x", "changes": M{}})
		note, _ := r["dry_run_note"].(string)
		check(ch[0]+" dry run note is look-only", strings.HasPrefix(note, "DRY RUN on ") && strings.Contains(note, "LOOK ONLY"))
	}

	long := "Anytime Fitness Surrey 24/7 gym" // 31 characters
	cc := c.call("check_copy", M{"club_id": C, "text": long, "format": "google_headline"})
	check("check_copy flags 31-char google headline", cc["ok"] == false && strings.Contains(fmt.Sprint(cc["violations"]), "30"))
	cc = c.call("check_copy", M{"club_id": C, "text": long})
	check("check_copy without format has no length limit", cc["ok"] == true)

	r := c.call("propose_action", M{"club_id": C, "channel": "google", "task_type": "google.edit_copy", "summary": "x",
		"changes": M{"headlines": []any{"Join Anytime Fitness", long}, "descriptions": []any{"Open 24/7 in Surrey."}}})
	check("one long headline blocks google.edit_copy", r["status"] == "blocked" && strings.Contains(fmt.Sprint(r["violations"]), "headlines[1]"))
	check("google.edit_copy is known", !strings.Contains(fmt.Sprint(r["warnings"]), "Unknown task type"))

	r = c.call("propose_action", M{"club_id": C, "channel": "google", "task_type": "google.edit_copy", "summary": "x",
		"changes": M{"headlines": []any{"Join for $1 Today"}, "descriptions": []any{"Open 24/7 in Surrey. Conditions apply.", "Book a tour. Conditions apply."}}})
	check("offer headline passes when every description has the disclaimer", r["status"] == "pending_approval")
	r = c.call("propose_action", M{"club_id": C, "channel": "google", "task_type": "google.edit_copy", "summary": "x",
		"changes": M{"headlines": []any{"Join for $1 Today"}, "descriptions": []any{"Open 24/7. Conditions apply.", "Book a tour today."}}})
	check("offer headline blocked when a description lacks the disclaimer", r["status"] == "blocked" && strings.Contains(fmt.Sprint(r["violations"]), "descriptions[1]"))

	r = c.call("propose_action", M{"club_id": C, "channel": "youtube", "task_type": "youtube.edit_details", "summary": "x",
		"changes": M{"title": strings.Repeat("a", 101)}})
	check("youtube title over 100 blocked", r["status"] == "blocked" && strings.Contains(fmt.Sprint(r["violations"]), "title"))

	r = c.call("propose_action", M{"club_id": C, "channel": "google", "task_type": "google.budget_change", "summary": "x",
		"changes": M{"new_daily_budget": 9, "max_daily_spend": 18}})
	ws := fmt.Sprint(r["warnings"])
	check("max spend warning names the channel", strings.Contains(ws, "Google may spend") && !strings.Contains(ws, "Meta"))
}

// 0.5.0: campaign brief, accounts merge, CASL rules, dashboard and Digital Stack channels.
func TestEcosystem(t *testing.T) {
	data := t.TempDir()
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	c := &client{t: t, s: &Server{Engine: &af.Engine{DataRoot: data, Now: func() time.Time { return now }}}}
	check := func(name string, ok bool) {
		t.Helper()
		if !ok {
			t.Errorf("FAIL %s", name)
		}
	}
	c.rpc("initialize", M{"protocolVersion": "2025-06-18"})
	const C = "test-club"
	c.call("club_setup", M{"club_id": C, "name": "Test", "accounts": M{"meta_ad_account": "111", "google_ads": "222"}})

	b := c.call("brief_get", M{"club_id": C})
	br, _ := b["brief"].(M)
	check("brief_get empty is stale", b["error"] == nil && br != nil && len(br) == 0 && b["stale"] == true)

	c.call("brief_update", M{"club_id": C, "creatives": []any{M{"name": "Holiday 1:1", "format": "1:1"}}, "updated_by": "digital-stack"})
	c.call("brief_update", M{"club_id": C, "campaign": M{"name": "Holiday", "offer": "Join for $0", "disclaimer": "Conditions apply.", "end": "2026-12-31"}, "updated_by": "dashboard"})
	b = c.call("brief_get", M{"club_id": C})
	br, _ = b["brief"].(M)
	camp, _ := br["campaign"].(M)
	cr, _ := br["creatives"].([]any)
	check("brief_update merges sections", camp["name"] == "Holiday" && len(cr) == 1 && br["updated_by"] == "dashboard" && b["stale"] == false)

	now = now.Add(8 * 24 * time.Hour)
	check("brief stale after 7 days", c.call("brief_get", M{"club_id": C})["stale"] == true)
	c.call("brief_update", M{"club_id": C, "campaign": M{"name": "Old", "end": "2026-12-01"}})
	check("brief stale when campaign ended", c.call("brief_get", M{"club_id": C})["stale"] == true)

	c.call("club_setup", M{"club_id": C, "accounts": M{"youtube_channel": "@x"}})
	acc, _ := c.call("club_get", M{"club_id": C})["accounts"].(M)
	check("accounts merge keeps other keys", acc["meta_ad_account"] == "111" && acc["youtube_channel"] == "@x")
	c.call("club_setup", M{"club_id": C, "accounts": M{"google_ads": nil}})
	acc, _ = c.call("club_get", M{"club_id": C})["accounts"].(M)
	_, has := acc["google_ads"]
	check("accounts null removes key", !has && acc["meta_ad_account"] == "111")

	camp1 := func(ch M) M {
		return c.call("propose_action", M{"club_id": C, "channel": "clubos", "task_type": "clubos.campaign", "summary": "x", "changes": ch})
	}
	r := camp1(M{"purpose": "accounts_receivable", "message_text": "Your payment is past due. Join for $0 this month! Conditions apply."})
	check("CASL: AR campaign with offer blocked", r["status"] == "blocked" && strings.Contains(fmt.Sprint(r["violations"]), "CASL"))
	r = camp1(M{"purpose": "accounts_receivable", "message_text": "Hi, your account has a past-due balance of $45. Please update your payment at the front desk."})
	check("CASL: AR reminder with a balance amount allowed", r["status"] == "pending_approval")
	r = camp1(M{"purpose": "promotion", "message_text": "Book a free personal training session. Conditions apply."})
	check("CASL: promotion without consent blocked", r["status"] == "blocked" && strings.Contains(fmt.Sprint(r["violations"]), "consent"))
	r = camp1(M{"purpose": "promotion", "consent_confirmed": true, "message_text": "Book a free personal training session. Conditions apply."})
	check("CASL: promotion with consent pending", r["status"] == "pending_approval")

	for _, ch := range [][2]string{{"dashboard", "dashboard.website_update"}, {"digitalstack", "digitalstack.localize"}} {
		r := c.call("propose_action", M{"club_id": C, "channel": ch[0], "task_type": ch[1], "summary": "x", "changes": M{}})
		note, _ := r["dry_run_note"].(string)
		check(ch[0]+" dry run note is look-only", strings.HasPrefix(note, "DRY RUN on ") && strings.Contains(note, "LOOK ONLY"))
	}
	tt := c.call("task_types", M{})
	for _, k := range []string{"dashboard.website_update", "dashboard.landing_page", "digitalstack.localize", "digitalstack.download", "clubos.automation", "clubos.record_update"} {
		check("task type known: "+k, tt[k] != nil)
	}
}

func TestBrand(t *testing.T) {
	data, brand := t.TempDir(), t.TempDir()
	c := &client{t: t, s: &Server{Engine: &af.Engine{DataRoot: data, BrandDir: brand, Now: func() time.Time { return time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC) }}}}
	check := func(name string, ok bool) {
		t.Helper()
		if !ok {
			t.Errorf("FAIL %s", name)
		}
	}
	c.rpc("initialize", M{"protocolVersion": "2025-06-18"})
	const C = "test-club"
	c.call("club_setup", M{"club_id": C, "name": "Test"})

	g := c.call("brand_get", M{})
	check("brand_get without a pack says not installed", g["error"] == nil && g["installed"] == false && strings.Contains(fmt.Sprint(g["next"]), "/brand-setup"))
	cc := func(text string, extra ...M) M {
		a := M{"club_id": C, "text": text}
		for _, e := range extra {
			for k, v := range e {
				a[k] = v
			}
		}
		return c.call("check_copy", a)
	}
	r := cc("Real plans. Real coaching. Right in your neighbourhood.")
	check("clean copy ok, says pack missing", r["ok"] == true && r["brand_pack"] == false)

	has := func(r M, sub string) bool { return strings.Contains(fmt.Sprint(r["violations"]), sub) }
	check("misspelt brand name", has(cc("Join AnyTime Fitness today."), "Anytime Fitness"))
	check("brand name with space", has(cc("Any Time Fitness Surrey"), "Anytime Fitness"))
	check("correct and ALL CAPS brand name ok", cc("Anytime Fitness Surrey. ANYTIME FITNESS THE GRAND. anytimefitness.com #anytimefitness")["ok"] == true)
	check("tagline alone blocked", has(cc("That's Real AF."), "tagline"))
	check("tagline after headline ok", cc("We build more than muscle here. That's Real AF.")["ok"] == true)
	check("tagline misspelt", has(cc("Strong starts here. Thats real AF"), "That's Real AF"))
	check("curly apostrophe tagline ok", cc("Strong starts here. That’s Real AF.")["ok"] == true)
	check("hashtag thatsrealaf ok", cc("New week, new plan. #thatsrealaf")["ok"] == true)
	check("Hell yeah as tagline blocked", has(cc("Hell yeah!"), "Hell yeah"))
	check("Hell yeah in copy ok", cc("Your first PT session is booked? Hell yeah! See you Monday.")["ok"] == true)
	check("framework wording blocked", has(cc("We exist to ignite self-confidence for one and for all."), "framework"))
	check("Ted Lasso blocked", has(cc("Be the Ted Lasso of your gym."), "Ted Lasso"))
	caption := "Fitmas is here."
	for i := 0; i < 31; i++ {
		caption += fmt.Sprintf(" #tag%d", i)
	}
	check("instagram hashtags over 30 blocked", has(cc(caption, M{"format": "instagram_caption"}), "30 hashtags"))

	os.WriteFile(filepath.Join(brand, "brand-rules.json"), []byte(`{"version":"test pack","never_use":[{"phrase":"beach body","why":"body shaming"}],"hashtags":{"brand":["#thatsrealaf"]}}`), 0o644)
	os.WriteFile(filepath.Join(brand, "brand-guide.md"), []byte("# Guide"), 0o644)
	g = c.call("brand_get", M{})
	rules, _ := g["rules"].(M)
	check("brand_get reads the pack", g["installed"] == true && rules["version"] == "test pack" && strings.HasSuffix(fmt.Sprint(g["guide"]), "brand-guide.md"))
	r = cc("Get your beach body at Anytime Fitness.")
	check("pack never_use blocked with why", r["brand_pack"] == true && has(r, "beach body") && has(r, "body shaming"))

	p := c.call("propose_action", M{"club_id": C, "channel": "social", "task_type": "social.post", "summary": "x",
		"changes": M{"platforms": []any{"facebook", "instagram"}, "post_text": "That's Real AF", "publish_at": "2026-12-07T09:00"}})
	check("propose_action applies brand rules", p["status"] == "blocked" && strings.Contains(fmt.Sprint(p["violations"]), "post_text"))
	p = c.call("propose_action", M{"club_id": C, "channel": "social", "task_type": "social.post", "summary": "x",
		"changes": M{"post_text": "Fitmas starts Monday.", "facebook_text": "Join AnyTime Fitness for Fitmas."}})
	p2 := c.call("propose_action", M{"club_id": C, "channel": "social", "task_type": "profile.update", "summary": "x",
		"changes": M{"platform": "instagram", "field": "bio", "new_value": "Any Time Fitness Surrey"}})
	check("profile.update bio gets brand rules", p2["status"] == "blocked")
	check("facebook_text gets brand rules", p["status"] == "blocked" && strings.Contains(fmt.Sprint(p["violations"]), "facebook_text"))
	p = c.call("propose_action", M{"club_id": C, "channel": "google", "task_type": "google.edit_copy", "summary": "x",
		"changes": M{"headlines": []any{"AnyTime Fitness Surrey"}, "descriptions": []any{"Real coaching near you."}}})
	check("brand rules on RSA headlines", p["status"] == "blocked" && strings.Contains(fmt.Sprint(p["violations"]), "headlines[0]"))
	p = c.call("propose_action", M{"club_id": C, "channel": "social", "task_type": "social.boost", "summary": "x", "changes": M{"post": "Fitmas"}})
	check("boost needs total_budget and days", p["status"] == "blocked" && strings.Contains(fmt.Sprint(p["violations"]), "total_budget"))
	c.call("club_setup", M{"club_id": C, "monthly_caps": M{"meta": 100}})
	p = c.call("propose_action", M{"club_id": C, "channel": "social", "task_type": "social.boost", "summary": "x", "changes": M{"post": "Fitmas", "total_budget": 150, "days": 7}})
	check("boost over the Meta cap blocked", p["status"] == "blocked" && strings.Contains(fmt.Sprint(p["violations"]), "cap"))
	p = c.call("propose_action", M{"club_id": C, "channel": "social", "task_type": "social.post", "summary": "x", "changes": M{"post_text": "Fitmas starts Monday."}})
	note, _ := p["dry_run_note"].(string)
	check("social dry run note is look-only", strings.HasPrefix(note, "DRY RUN on ") && strings.Contains(note, "LOOK ONLY"))
	tt := c.call("task_types", M{})
	for _, k := range []string{"social.post", "social.boost", "profile.update"} {
		check("task type known: "+k, tt[k] != nil)
	}
	c.call("brief_update", M{"club_id": C, "social_calendar": M{"month": "2026-12", "theme": "Finish strong"}})
	b := c.call("brief_get", M{"club_id": C})["brief"].(M)
	check("brief keeps social_calendar", b["social_calendar"] != nil)
}
