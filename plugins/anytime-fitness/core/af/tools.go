package af

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func sortStrings(s []string) { sort.Strings(s) }

func sortedKeys(m Obj) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func copyObj(m Obj) Obj {
	o := make(Obj, len(m))
	for k, v := range m {
		o[k] = v
	}
	return o
}

func newActionID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return "act_" + hex.EncodeToString(b)
}

// ---------- tools ----------

func (e *Engine) clubSetup(a Obj) (any, error) {
	cid, err := req(a, "club_id")
	if err != nil {
		return nil, err
	}
	prof, err := e.loadObj(cid, "profile.json")
	if err != nil {
		return nil, err
	}
	if prof == nil {
		prof = Obj{}
	}
	pick := func(k string, def any) any { return get(a, k, get(prof, k, def)) }
	// accounts merge key by key, so saving one account never drops the others; a null value removes that key.
	accounts := copyObj(orObj(get(prof, "accounts", nil)))
	if na := get(a, "accounts", nil); na != nil {
		no := asObj(na)
		if no == nil {
			return nil, fmt.Errorf("accounts must be an object")
		}
		for k, v := range no {
			if v == nil {
				delete(accounts, k)
			} else {
				accounts[k] = v
			}
		}
	}
	upd := Obj{
		"club_id":              cid,
		"name":                 pick("name", nil),
		"af_location_id":       pick("af_location_id", nil),
		"province":             pick("province", nil),
		"language":             pick("language", "en"),
		"approver":             pick("approver", nil),
		"monthly_caps":         pick("monthly_caps", Obj{}),
		"max_daily_change_pct": pick("max_daily_change_pct", defaultChangeLimitPc),
		"banned_words":         pick("banned_words", DefaultBanned),
		"dry_run":              pick("dry_run", true),
		"accounts":             accounts,
		// intended budgets per campaign/ad set, keyed by Meta/Google ID:
		// {"52567805942312": {"name": "...", "channel": "meta", "intended_daily_budget": 100, "end": "2026-12-17"}}
		"campaigns":  pick("campaigns", Obj{}),
		"alerts":     mergeAlerts(orObj(get(prof, "alerts", nil)), orObj(get(a, "alerts", nil))),
		"updated_at": e.now(),
	}
	for k, v := range upd {
		prof[k] = v
	}
	if err := e.save(cid, "profile.json", prof); err != nil {
		return nil, err
	}
	if err := e.logEvent(cid, "club_setup", kv{"profile", prof}); err != nil {
		return nil, err
	}
	return prof, nil
}

func (e *Engine) clubGet(a Obj) (any, error) {
	cid, err := req(a, "club_id")
	if err != nil {
		return nil, err
	}
	p, err := e.getProfile(cid)
	if err != nil {
		return nil, err
	}
	prof := copyObj(p)
	if _, ok := prof["campaigns"]; !ok {
		prof["campaigns"] = Obj{}
	}
	prof["alerts"] = mergeAlerts(orObj(get(prof, "alerts", nil)))
	if !e.Hosted {
		if prof["evidence_dir"], err = e.evidenceDir(cid); err != nil {
			return nil, err
		}
	}
	prof["task_types"] = sortedTaskTypes()
	return prof, nil
}

// clubList lists every club with a profile on this computer, so an agent can find its club.
func (e *Engine) clubList(a Obj) (any, error) {
	clubs := []any{}
	entries, err := os.ReadDir(e.DataRoot)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Obj{"clubs": clubs}, nil
		}
		return nil, err
	}
	for _, d := range entries {
		if !d.IsDir() || !clubIDRe.MatchString(d.Name()) || !isFile(filepath.Join(e.DataRoot, d.Name(), "profile.json")) {
			continue
		}
		p, err := e.loadObj(d.Name(), "profile.json")
		if err != nil {
			return nil, err
		}
		clubs = append(clubs, Obj{"club_id": d.Name(), "name": get(p, "name", nil), "province": get(p, "province", nil),
			"dry_run": truthy(get(p, "dry_run", true))})
	}
	return Obj{"clubs": clubs}, nil
}

// briefSections are the parts of the campaign brief; brief_update replaces each one it is given.
var briefSections = []string{"campaign", "creatives", "website", "corporate_updates", "brand_notes", "social_calendar"}

func (e *Engine) briefGet(a Obj) (any, error) {
	cid, err := req(a, "club_id")
	if err != nil {
		return nil, err
	}
	if _, err := e.getProfile(cid); err != nil {
		return nil, err
	}
	b, err := e.loadObj(cid, "brief.json")
	if err != nil {
		return nil, err
	}
	if b == nil {
		b = Obj{}
	}
	stale, age, reasons := briefStatus(b, e.Now())
	out := Obj{"brief": b, "age_days": age, "stale": stale, "stale_reasons": reasons}
	if stale {
		out["next"] = "Tell the owner the campaign brief is out of date (" + strings.Join(reasons, "; ") + ") and suggest " +
			"refreshing it with the Dashboard agent (AF Dashboard) before writing new content."
	}
	return out, nil
}

func (e *Engine) briefUpdate(a Obj) (any, error) {
	cid, err := req(a, "club_id")
	if err != nil {
		return nil, err
	}
	if _, err := e.getProfile(cid); err != nil {
		return nil, err
	}
	b, err := e.loadObj(cid, "brief.json")
	if err != nil {
		return nil, err
	}
	if b == nil {
		b = Obj{}
	}
	changed := []string{}
	for _, k := range briefSections {
		if v, ok := a[k]; ok && v != nil {
			b[k] = v
			changed = append(changed, k)
		}
	}
	if len(changed) == 0 {
		return nil, fmt.Errorf("Pass at least one section: %s", strings.Join(briefSections, ", "))
	}
	b["updated_by"] = get(a, "updated_by", get(b, "updated_by", nil))
	b["updated_at"] = e.now()
	if err := e.save(cid, "brief.json", b); err != nil {
		return nil, err
	}
	if err := e.logEvent(cid, "brief_update", kv{"sections", changed}, kv{"updated_by", b["updated_by"]}); err != nil {
		return nil, err
	}
	return b, nil
}

func (e *Engine) taskTypes(a Obj) (any, error) { return TaskTypes, nil }

func (e *Engine) planBudgetSteps(a Obj) (any, error) {
	cid, err := req(a, "club_id")
	if err != nil {
		return nil, err
	}
	prof, err := e.getProfile(cid)
	if err != nil {
		return nil, err
	}
	limV := get(prof, "max_daily_change_pct", defaultChangeLimitPc)
	curV, err := req(a, "current_daily_budget")
	if err != nil {
		return nil, err
	}
	tgtV, err := req(a, "target_daily_budget")
	if err != nil {
		return nil, err
	}
	cur, err := toFloat(curV)
	if err != nil {
		return nil, err
	}
	tgt, err := toFloat(tgtV)
	if err != nil {
		return nil, err
	}
	lim, err := toFloat(limV)
	if err != nil {
		return nil, err
	}
	steps := BudgetSteps(cur, tgt, lim)
	next := "Already at target."
	if len(steps) > 0 {
		next = fmt.Sprintf("Propose only the first step ($%.2f) now with propose_action; one step per day. "+
			"Tell the owner the full path.", steps[0])
	}
	return Obj{"limit_pct": limV, "steps": steps, "next": next}, nil
}

type channelPace struct {
	monthSpend, daily, dailyMax float64
	extra                       Obj
}

// paceCheck compares what the agent read live against the profile's intended budgets, the cap, and alert thresholds.
func (e *Engine) paceCheck(a Obj) (any, error) {
	cid, err := req(a, "club_id")
	if err != nil {
		return nil, err
	}
	prof, err := e.getProfile(cid)
	if err != nil {
		return nil, err
	}
	alerts := mergeAlerts(orObj(get(prof, "alerts", nil)))
	al := func(k string) (float64, error) { return toFloat(alerts.M[k]) }
	intended := orObj(get(prof, "campaigns", Obj{}))
	flags, rows := []string{}, []any{}
	byChannel := NewOMap()
	obs, _ := get(a, "observations", []any{}).([]any)
	for _, ov := range obs {
		o := asObj(ov)
		if o == nil {
			return nil, fmt.Errorf("'%s' object has no attribute 'get'", pyTypeName(ov))
		}
		oid := str(get(o, "id", ""))
		ch := get(o, "channel", "meta")
		live := get(o, "live_daily_budget", nil)
		mx := get(o, "max_daily_spend", nil)
		want := get(orObj(get(intended, oid, nil)), "intended_daily_budget", nil)
		name := pyStr(get(o, "name", oid))
		if want != nil && live != nil {
			lv, err := toFloat(live)
			if err != nil {
				return nil, err
			}
			wv, err := toFloat(want)
			if err != nil {
				return nil, err
			}
			if wv == 0 {
				return nil, errors.New("float division by zero")
			}
			lim, err := al("budget_mismatch_pct")
			if err != nil {
				return nil, err
			}
			if abs(lv-wv)/wv*100 > lim {
				flags = append(flags, fmt.Sprintf("%s: live budget $%.2f/day but intended $%.2f/day", name, lv, wv))
			}
		}
		if fq := get(o, "frequency", nil); fq != nil {
			f, err := toFloat(fq)
			if err != nil {
				return nil, err
			}
			lim, err := al("frequency_max")
			if err != nil {
				return nil, err
			}
			if f > lim {
				flags = append(flags, fmt.Sprintf("%s: frequency %s > %s", name, pyStr(fq), pyStr(alerts.M["frequency_max"])))
			}
		}
		if cp := get(o, "cost_per_result_change_pct", nil); cp != nil {
			f, err := toFloat(cp)
			if err != nil {
				return nil, err
			}
			lim, err := al("cost_per_result_rise_pct")
			if err != nil {
				return nil, err
			}
			if f > lim {
				flags = append(flags, fmt.Sprintf("%s: cost per result up %s%%", name, pyStr(cp)))
			}
		}
		if ct := get(o, "ctr_change_pct", nil); ct != nil {
			f, err := toFloat(ct)
			if err != nil {
				return nil, err
			}
			lim, err := al("ctr_drop_pct")
			if err != nil {
				return nil, err
			}
			if -f > lim {
				flags = append(flags, fmt.Sprintf("%s: CTR down %s%%", name, pyFloat(-f)))
			}
		}
		chKey := pyStr(ch)
		cv, ok := byChannel.Get(chKey)
		if !ok {
			cv = &channelPace{}
			byChannel.Set(chKey, cv)
		}
		c := cv.(*channelPace)
		ms, err := toFloat(or(get(o, "month_spend", nil), 0.0))
		if err != nil {
			return nil, err
		}
		d, err := toFloat(or(live, 0.0))
		if err != nil {
			return nil, err
		}
		dm, err := toFloat(or(mx, live, 0.0))
		if err != nil {
			return nil, err
		}
		c.monthSpend += ms
		c.daily += d
		c.dailyMax += dm
		row := copyObj(o)
		row["intended_daily_budget"] = want
		rows = append(rows, row)
	}
	daysLeft, err := toFloat(get(a, "days_left_in_month", 0.0))
	if err != nil {
		return nil, err
	}
	caps := orObj(get(prof, "monthly_caps", nil))
	warnPct, err := al("cap_warn_pct")
	if err != nil {
		return nil, err
	}
	channels := NewOMap()
	for _, ch := range byChannel.Keys {
		c := byChannel.M[ch].(*channelPace)
		out := NewOMap()
		out.Set("month_spend", c.monthSpend)
		out.Set("daily", c.daily)
		out.Set("daily_max", c.dailyMax)
		channels.Set(ch, out)
		capV := get(caps, ch, nil)
		if capV == nil {
			continue
		}
		cp, err := toFloat(capV)
		if err != nil {
			return nil, err
		}
		exp := c.monthSpend + c.daily*daysLeft
		worst := c.monthSpend + c.dailyMax*daysLeft
		out.Set("cap", capV)
		out.Set("projected", round2(exp))
		out.Set("projected_at_max", round2(worst))
		if exp > cp*warnPct/100 {
			flags = append(flags, fmt.Sprintf("%s: projected month spend $%.0f is over %s%% of the $%.0f cap", ch, exp, pyStr(alerts.M["cap_warn_pct"]), cp))
		} else if worst > cp {
			flags = append(flags, fmt.Sprintf("%s: at %s's maximum daily spend the month could reach $%.0f, over the $%.0f cap", ch, channelName(ch), worst, cp))
		}
	}
	if err := e.logEvent(cid, "pace_check", kv{"flags", flags}); err != nil {
		return nil, err
	}
	return Obj{"flags": flags, "channels": channels, "rows": rows, "alerts_used": alerts}, nil
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func (e *Engine) checkCopy(a Obj) (any, error) {
	cid, err := req(a, "club_id")
	if err != nil {
		return nil, err
	}
	prof, err := e.getProfile(cid)
	if err != nil {
		return nil, err
	}
	text := get(a, "text", "")
	v, err := copyViolations(prof, text)
	if err != nil {
		return nil, err
	}
	pack, err := e.loadBrandPack()
	if err != nil {
		return nil, err
	}
	v = append(v, brandViolations(pack, pyStr(text))...)
	if f := get(a, "format", nil); truthy(f) {
		lv, err := lengthViolation(pyStr(f), pyStr(text))
		if err != nil {
			return nil, err
		}
		if lv != "" {
			v = append(v, lv)
		}
		if hv := hashtagViolation(pyStr(f), pyStr(text)); hv != "" {
			v = append(v, hv)
		}
	}
	return Obj{"ok": len(v) == 0, "violations": v, "brand_pack": pack != nil}, nil
}

func (e *Engine) proposeAction(a Obj) (any, error) {
	cid, err := req(a, "club_id")
	if err != nil {
		return nil, err
	}
	prof, err := e.getProfile(cid)
	if err != nil {
		return nil, err
	}
	changesV := or(get(a, "changes", nil), Obj{})
	changes := asObj(changesV)
	if changes == nil {
		return nil, fmt.Errorf("'%s' object has no attribute 'get'", pyTypeName(changesV))
	}
	channel, err := req(a, "channel")
	if err != nil {
		return nil, err
	}
	taskTypeV, err := req(a, "task_type")
	if err != nil {
		return nil, err
	}
	taskType := pyStr(taskTypeV)

	violations, warnings := []string{}, []string{}
	if _, ok := TaskTypes.M[taskType]; !ok {
		warnings = append(warnings, fmt.Sprintf("Unknown task type '%s'. Known types: %s", taskType, strings.Join(sortedTaskTypes(), ", ")))
	}
	pack, err := e.loadBrandPack()
	if err != nil {
		return nil, err
	}
	isAR := taskType == "clubos.campaign" && pyStr(get(changes, "purpose", "")) == "accounts_receivable"
	for _, k := range []string{"ad_copy", "headline", "post_text", "facebook_text", "reply_text", "message_text", "title", "description"} {
		if isAR && k == "message_text" {
			// a payment reminder states the balance; that's not an offer, so only the banned-wording rule applies
			for _, v := range bannedViolations(prof, pyStr(get(changes, k, ""))) {
				violations = append(violations, k+": "+v)
			}
			continue
		}
		vs, err := copyViolations(prof, get(changes, k, ""))
		if err != nil {
			return nil, err
		}
		if s, ok := get(changes, k, "").(string); ok {
			vs = append(vs, brandViolations(pack, s)...)
			if k == "post_text" && pyStr(channel) == "social" {
				if hv := hashtagViolation("instagram_caption", s); hv != "" {
					vs = append(vs, hv)
				}
			}
		}
		for _, v := range vs {
			violations = append(violations, k+": "+v)
		}
	}
	adParts := map[string][]string{}
	for _, lf := range listCopyFields {
		items, _ := get(changes, lf[0], nil).([]any)
		for i, it := range items {
			s, ok := it.(string)
			if !ok {
				s = pyStr(it)
			}
			adParts[lf[0]] = append(adParts[lf[0]], s)
			vs := append(bannedViolations(prof, s), brandViolations(pack, s)...)
			if lv, _ := lengthViolation(lf[1], s); lv != "" {
				vs = append(vs, lv)
			}
			for _, v := range vs {
				violations = append(violations, fmt.Sprintf("%s[%d]: %s", lf[0], i, v))
			}
		}
	}
	violations = append(violations, adDisclaimerViolations(adParts)...)
	if taskType == "clubos.campaign" {
		violations = append(violations, caslViolations(changes)...)
	}
	if taskType == "profile.update" {
		for _, v := range brandViolations(pack, pyStr(get(changes, "new_value", ""))) {
			violations = append(violations, "new_value: "+v)
		}
	}
	if taskType == "social.boost" {
		bv, err := boostViolations(prof, changes)
		if err != nil {
			return nil, err
		}
		violations = append(violations, bv...)
	}
	if pack == nil && (pyStr(channel) == "social" || strings.HasSuffix(taskType, "copy") || strings.HasSuffix(taskType, "campaign") ||
		strings.HasSuffix(taskType, "post") || taskType == "profile.update" || strings.HasPrefix(taskType, "youtube.")) {
		warnings = append(warnings, "The brand pack isn't installed (run /brand-setup), so only the built-in brand checks ran.")
	}
	for _, cf := range channelCopyFields[pyStr(channel)] {
		if s, ok := get(changes, cf[0], nil).(string); ok {
			if lv, _ := lengthViolation(cf[1], s); lv != "" {
				violations = append(violations, cf[0]+": "+lv)
			}
		}
	}
	bv, bw, pct, err := budgetViolations(prof, channel, changes)
	if err != nil {
		return nil, err
	}
	violations = append(violations, bv...)
	warnings = append(warnings, bw...)
	if truthy(get(changes, "other_unpublished_edits", nil)) {
		warnings = append(warnings, "The target has other unpublished edits; publishing would push them too. Show the owner what they are first.")
	}

	actions, err := e.loadOMap(cid, "actions.json")
	if err != nil {
		return nil, err
	}
	autopilot, err := e.loadOMap(cid, "autopilot.json")
	if err != nil {
		return nil, err
	}
	aid := newActionID()

	status := "pending_approval"
	if len(violations) > 0 {
		status = "blocked"
	} else {
		rule, _ := autopilot.Get(taskType)
		ok, err := autopilotCovers(asObj(rule), changes, pct)
		if err != nil {
			return nil, err
		}
		if ok {
			status = "auto_approved"
		}
	}
	var approvedBy any
	if status == "auto_approved" {
		approvedBy = "autopilot"
	}
	dryRun := truthy(get(prof, "dry_run", true))
	act := Obj{
		"id": aid, "club_id": cid, "channel": channel, "task_type": taskTypeV,
		"summary": get(a, "summary", ""), "target": get(a, "target", ""),
		"changes": changes, "change_pct": pct, "status": status,
		"violations": violations, "warnings": warnings, "dry_run": dryRun,
		"proposed_at": e.now(),
		"approved_by": approvedBy,
	}
	actions.Set(aid, act)
	if err := e.save(cid, "actions.json", actions); err != nil {
		return nil, err
	}
	if err := e.logEvent(cid, "proposed", kv{"action_id", aid}, kv{"status", status}, kv{"task_type", taskTypeV}, kv{"violations", violations}); err != nil {
		return nil, err
	}

	resp := copyObj(act)
	switch status {
	case "blocked":
		resp["next"] = "Do NOT carry this out. Tell the owner what broke the rules and propose a fixed version."
	case "auto_approved":
		resp["next"] = "Covered by an autopilot rule. Carry it out, then call record_result. Tell the owner it ran on autopilot."
	default:
		resp["next"] = "Show the owner this exact change (target, before → after, monthly spend impact, and any warnings) " +
			"and ask for a yes. Only after they say yes, call approve_action with their words as approval_quote."
	}
	if dryRun && status != "blocked" {
		note, ok := dryRunNotes[pyStr(channel)]
		if !ok {
			note = dryRunNotes["default"]
		}
		resp["dry_run_note"] = note
	}
	return resp, nil
}

func (e *Engine) actionArgs(a Obj) (any, any, error) {
	cid, err := req(a, "club_id")
	if err != nil {
		return nil, nil, err
	}
	aid, err := req(a, "action_id")
	return cid, aid, err
}

func (e *Engine) approveAction(a Obj) (any, error) {
	cid, aid, err := e.actionArgs(a)
	if err != nil {
		return nil, err
	}
	quote := strings.TrimSpace(str(or(get(a, "approval_quote", nil), "")))
	if quote == "" {
		return nil, errors.New("approval_quote is required: the owner's own words approving this action.")
	}
	actions, err := e.loadOMap(cid, "actions.json")
	if err != nil {
		return nil, err
	}
	av, _ := actions.Get(pyStr(aid))
	act := asObj(av)
	if !truthy(act) {
		return nil, fmt.Errorf("No action %s", pyStr(aid))
	}
	if st := act["status"]; st != "pending_approval" {
		return nil, fmt.Errorf("Action %s is '%s', not pending_approval.", pyStr(aid), pyStr(st))
	}
	act["status"] = "approved"
	act["approved_by"] = get(a, "approved_by", "owner")
	act["approval_quote"] = quote
	act["approved_at"] = e.now()
	if err := e.save(cid, "actions.json", actions); err != nil {
		return nil, err
	}
	if err := e.logEvent(cid, "approved", kv{"action_id", aid}, kv{"approved_by", act["approved_by"]}, kv{"quote", quote}); err != nil {
		return nil, err
	}

	// autopilot offer
	autopilot, err := e.loadOMap(cid, "autopilot.json")
	if err != nil {
		return nil, err
	}
	tt := pyStr(act["task_type"])
	manual := 0
	for _, k := range actions.Keys {
		x := asObj(actions.M[k])
		st := x["status"]
		if pyStr(x["task_type"]) == tt && (st == "approved" || st == "done" || st == "dry_run") && get(x, "approved_by", nil) != "autopilot" {
			manual++
		}
	}
	resp := copyObj(act)
	rv, _ := autopilot.Get(tt)
	rule := orObj(rv)
	if manual >= autopilotOfferAfter && !truthy(get(rule, "enabled", nil)) && !truthy(get(rule, "declined", nil)) {
		resp["autopilot_offer"] = fmt.Sprintf("You've approved '%s' %d times. Want to put this on autopilot? "+
			"Suggest limits (e.g. max change %%, max daily budget) and ask the owner; if yes, call autopilot_set.", tt, manual)
	}
	return resp, nil
}

func (e *Engine) rejectAction(a Obj) (any, error) {
	cid, aid, err := e.actionArgs(a)
	if err != nil {
		return nil, err
	}
	actions, err := e.loadOMap(cid, "actions.json")
	if err != nil {
		return nil, err
	}
	av, _ := actions.Get(pyStr(aid))
	act := asObj(av)
	if !truthy(act) || act["status"] != "pending_approval" {
		return nil, fmt.Errorf("No pending action %s", pyStr(aid))
	}
	act["status"] = "rejected"
	act["rejected_reason"] = get(a, "reason", "")
	act["rejected_at"] = e.now()
	if err := e.save(cid, "actions.json", actions); err != nil {
		return nil, err
	}
	if err := e.logEvent(cid, "rejected", kv{"action_id", aid}, kv{"reason", get(a, "reason", "")}); err != nil {
		return nil, err
	}
	return act, nil
}

func (e *Engine) recordResult(a Obj) (any, error) {
	cid, aid, err := e.actionArgs(a)
	if err != nil {
		return nil, err
	}
	actions, err := e.loadOMap(cid, "actions.json")
	if err != nil {
		return nil, err
	}
	av, _ := actions.Get(pyStr(aid))
	act := asObj(av)
	if !truthy(act) {
		return nil, fmt.Errorf("No action %s", pyStr(aid))
	}
	if st := act["status"]; st != "approved" && st != "auto_approved" {
		return nil, fmt.Errorf("Refused: action %s is '%s'. Only approved actions can be carried out.", pyStr(aid), pyStr(st))
	}
	outcome, err := req(a, "outcome")
	if err != nil {
		return nil, err
	}
	if truthy(act["dry_run"]) && outcome == "done" {
		return nil, errors.New("Club is in dry run; record outcome 'dry_run', not 'done'.")
	}
	// Copy any evidence files (e.g. screenshots in Claude's tool-results folder) into the club's evidence folder.
	kept := []string{}
	files, _ := or(get(a, "evidence_files", nil), []any{}).([]any)
	for _, fv := range files {
		if e.Hosted { // the files are on the owner's computer: record where, never read server paths
			kept = append(kept, str(fv))
			continue
		}
		p := expandUser(str(fv))
		if isFile(p) {
			ed, err := e.evidenceDir(cid)
			if err != nil {
				return nil, err
			}
			dest := filepath.Join(ed, fmt.Sprintf("%s-%d%s", pyStr(aid), len(kept)+1, pyExt(p)))
			if err := copyFile(p, dest); err != nil {
				return nil, err
			}
			kept = append(kept, dest)
		}
	}
	act["status"] = outcome
	act["result_note"] = get(a, "note", "")
	act["evidence"] = get(a, "evidence", "")
	act["evidence_files"] = kept
	act["finished_at"] = e.now()
	if err := e.save(cid, "actions.json", actions); err != nil {
		return nil, err
	}
	if err := e.logEvent(cid, "result", kv{"action_id", aid}, kv{"outcome", outcome}, kv{"note", get(a, "note", "")}); err != nil {
		return nil, err
	}
	return act, nil
}

func (e *Engine) listActions(a Obj) (any, error) {
	cid, err := req(a, "club_id")
	if err != nil {
		return nil, err
	}
	actions, err := e.loadOMap(cid, "actions.json")
	if err != nil {
		return nil, err
	}
	st := get(a, "status", nil)
	items := []Obj{}
	for _, k := range actions.Keys {
		x := asObj(actions.M[k])
		if !truthy(st) || x["status"] == st {
			items = append(items, x)
		}
	}
	// sorted(..., key=proposed_at, reverse=True) keeps equal items in their original order
	sort.SliceStable(items, func(i, j int) bool { return str(items[i]["proposed_at"]) > str(items[j]["proposed_at"]) })
	n, err := toInt(get(a, "limit", 50))
	if err != nil {
		return nil, err
	}
	if n < 0 {
		n += len(items)
		if n < 0 {
			n = 0
		}
	}
	if n < len(items) {
		items = items[:n]
	}
	return items, nil
}

func (e *Engine) autopilotSet(a Obj) (any, error) {
	cid, err := req(a, "club_id")
	if err != nil {
		return nil, err
	}
	ttV, err := req(a, "task_type")
	if err != nil {
		return nil, err
	}
	if _, err := e.getProfile(cid); err != nil {
		return nil, err
	}
	if truthy(get(a, "enabled", nil)) && strings.TrimSpace(str(or(get(a, "approval_quote", nil), ""))) == "" {
		return nil, errors.New("Turning autopilot on needs approval_quote: the owner's own words.")
	}
	ap, err := e.loadOMap(cid, "autopilot.json")
	if err != nil {
		return nil, err
	}
	rule := Obj{
		"enabled":          truthy(get(a, "enabled", nil)),
		"declined":         truthy(get(a, "declined", false)),
		"max_change_pct":   get(a, "max_change_pct", nil),
		"max_daily_budget": get(a, "max_daily_budget", nil),
		"approved_by":      get(a, "approved_by", "owner"),
		"approval_quote":   get(a, "approval_quote", ""),
		"set_at":           e.now(),
	}
	tt := pyStr(ttV)
	ap.Set(tt, rule)
	if err := e.save(cid, "autopilot.json", ap); err != nil {
		return nil, err
	}
	if err := e.logEvent(cid, "autopilot_set", kv{"task_type", ttV}, kv{"rule", rule}); err != nil {
		return nil, err
	}
	return rule, nil
}

func (e *Engine) autopilotStatus(a Obj) (any, error) {
	cid, err := req(a, "club_id")
	if err != nil {
		return nil, err
	}
	return e.loadOMap(cid, "autopilot.json")
}

var reportStatuses = [][2]string{
	{"done", "Done"}, {"dry_run", "Dry Run"}, {"auto_approved", "Auto Approved"}, {"approved", "Approved"},
	{"pending_approval", "Pending Approval"}, {"blocked", "Blocked"}, {"rejected", "Rejected"}, {"failed", "Failed"},
}

func (e *Engine) weeklyReport(a Obj) (any, error) {
	cid, err := req(a, "club_id")
	if err != nil {
		return nil, err
	}
	prof, err := e.getProfile(cid)
	if err != nil {
		return nil, err
	}
	days, err := toInt(get(a, "days", 7))
	if err != nil {
		return nil, err
	}
	since := e.Now().UTC().Add(-time.Duration(days) * 24 * time.Hour)
	actions, err := e.loadOMap(cid, "actions.json")
	if err != nil {
		return nil, err
	}
	by := map[string][]Obj{}
	for _, k := range actions.Keys {
		x := asObj(actions.M[k])
		t, err := time.Parse(time.RFC3339, str(x["proposed_at"]))
		if err != nil {
			return nil, fmt.Errorf("Invalid isoformat string: '%s'", str(x["proposed_at"]))
		}
		if !t.Before(since) {
			st := pyStr(x["status"])
			by[st] = append(by[st], x)
		}
	}
	lines := []string{fmt.Sprintf("# %s — last %d days", pyStr(get(prof, "name", cid)), days), ""}
	for _, s := range reportStatuses {
		if xs := by[s[0]]; len(xs) > 0 {
			lines = append(lines, fmt.Sprintf("## %s (%d)", s[1], len(xs)))
			for _, x := range xs {
				what := x["summary"]
				if !truthy(what) {
					what = x["task_type"]
				}
				lines = append(lines, fmt.Sprintf("- [%s] %s — %s", pyStr(x["channel"]), pyStr(what), pyStr(x["target"])))
			}
			lines = append(lines, "")
		}
	}
	ap, err := e.loadOMap(cid, "autopilot.json")
	if err != nil {
		return nil, err
	}
	lines = append(lines, "## Autopilot rules on")
	on := 0
	for _, k := range ap.Keys {
		v := asObj(ap.M[k])
		if truthy(get(v, "enabled", nil)) {
			lines = append(lines, fmt.Sprintf("- %s (max change %s%%, max daily $%s)", k, pyStr(get(v, "max_change_pct", nil)), pyStr(get(v, "max_daily_budget", nil))))
			on++
		}
	}
	if on == 0 {
		lines = append(lines, "- none")
	}
	return Obj{"markdown": strings.Join(lines, "\n")}, nil
}
