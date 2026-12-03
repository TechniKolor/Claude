package af

import "fmt"

// Tool is one MCP tool: name, description, JSON schema and handler.
type Tool struct {
	Name        string
	Description string
	InputSchema Obj
	run         func(*Engine, Obj) (any, error)
}

func schema(props Obj, required ...string) Obj {
	if required == nil {
		required = []string{}
	}
	return Obj{"type": "object", "properties": props, "required": required}
}

func with(extra Obj) Obj {
	p := Obj{"club_id": Obj{"type": "string", "description": "Club slug, e.g. 'downtown'"}}
	for k, v := range extra {
		p[k] = v
	}
	return p
}

var (
	tString = Obj{"type": "string"}
	tNumber = Obj{"type": "number"}
	tBool   = Obj{"type": "boolean"}
	tObject = Obj{"type": "object"}
)

func strArray() Obj { return Obj{"type": "array", "items": tString} }

func desc(t Obj, d string) Obj {
	o := copyObj(t)
	o["description"] = d
	return o
}

// Tools is every tool, in the order tools/list returns them.
var Tools = []Tool{
	{"club_setup", "Create or update a club profile: caps, change limit, approver, banned words, dry-run flag, accounts.", schema(with(Obj{
		"name": tString, "af_location_id": tString, "province": tString,
		"language": tString, "approver": tString,
		"monthly_caps":         desc(tObject, `Per channel, e.g. {"meta": 1500, "google": 800}`),
		"max_daily_change_pct": tNumber, "banned_words": strArray(),
		"dry_run": tBool, "accounts": desc(tObject, "Merged key by key into the saved accounts; a null value removes that key"),
		"campaigns": desc(tObject, `Intended budgets by campaign/ad set ID: {"<id>": {"name", "channel", "intended_daily_budget", "end"}}`),
		"alerts":    desc(tObject, "Override alert thresholds: cost_per_result_rise_pct, ctr_drop_pct, frequency_max, budget_mismatch_pct, cap_warn_pct")}),
		"club_id"), (*Engine).clubSetup},
	{"club_get", "Read a club profile, including intended campaign budgets, alert thresholds, task types and the evidence folder.", schema(with(nil), "club_id"), (*Engine).clubGet},
	{"club_list", "List the clubs set up on this computer (club_id, name, province, dry_run). Use it to find the club: one club, use it; several, ask the owner which.", schema(Obj{}), (*Engine).clubList},
	{"brief_get", "Read the club's shared campaign brief (what corporate is running, offer and disclaimer, dates, landing page, localized creatives, website, corporate updates, brand notes), with age_days and stale. Read it before writing copy or building anything.", schema(with(nil), "club_id"), (*Engine).briefGet},
	{"brief_update", "Update the shared campaign brief. Each section you pass replaces that section; sections you leave out are kept (to add one creative, pass the whole list). No member details, passwords or copied documents.", schema(with(Obj{
		"campaign":          desc(tObject, "name, offer, disclaimer, start, end (YYYY-MM-DD), landing_page_url"),
		"creatives":         Obj{"type": "array", "items": tObject, "description": "[{name, format, language, where, localized, file}]"},
		"website":           desc(tObject, "hours, banner, staff_photos"),
		"corporate_updates": Obj{"type": "array", "items": tObject, "description": "[{date, title, summary}]"},
		"brand_notes":       desc(strArray(), "Short notes from the SOM and resources"),
		"social_calendar":   desc(tObject, "The month's AF social media planning calendar: month, theme, dated posts [{date, title, creative, notes}], campaign dates, trends"),
		"updated_by":        desc(tString, "Agent name, e.g. dashboard")}),
		"club_id"), (*Engine).briefUpdate},
	{"brand_get", "Read the Anytime Fitness brand pack installed on this computer: voice, tagline and naming rules, colours, logo, type, photography, social and hashtag rules, plus the paths to the full brand guide (markdown and PDF). Read it before writing copy, captions or choosing creatives.", schema(Obj{}), (*Engine).brandGet},
	{"task_types", "List every task type propose_action understands, with what goes in `changes`.", schema(Obj{}), (*Engine).taskTypes},
	{"plan_budget_steps", "Split a budget change bigger than the daily change limit into allowed steps (one per day).", schema(with(Obj{
		"current_daily_budget": tNumber, "target_daily_budget": tNumber}),
		"club_id", "current_daily_budget", "target_daily_budget"), (*Engine).planBudgetSteps},
	{"pace_check", "Read-only check: compare live budgets/metrics you read against intended budgets, the monthly cap (using Meta's maximum daily spend) and alert thresholds. Returns flags.", schema(with(Obj{
		"days_left_in_month": tNumber,
		"observations":       Obj{"type": "array", "items": tObject, "description": "Per campaign/ad set: id, name, channel, live_daily_budget, max_daily_spend, month_spend, frequency, cost_per_result_change_pct, ctr_change_pct"}}),
		"club_id", "observations"), (*Engine).paceCheck},
	{"check_copy", "Check ad/post/reply/message copy against banned words, offer-disclaimer rules, the Anytime Fitness brand rules (built-in plus the brand pack) and, with format, the platform's character and hashtag limits.", schema(with(Obj{
		"text":   tString,
		"format": Obj{"type": "string", "enum": copyFormats(), "description": "Optional character limit to check: google_headline 30, google_description 90, google_path 15, youtube_title 100, youtube_description 5000, gbp_post 1500, instagram_caption 2200 (and 30 hashtags), instagram_bio 150"}}),
		"club_id", "text"), (*Engine).checkCopy},
	{"propose_action", "REQUIRED before any change that goes live, spends money, or messages anyone. Runs the rules and returns blocked / pending_approval / auto_approved.", schema(with(Obj{
		"channel":   Obj{"type": "string", "enum": []string{"meta", "google", "gbp", "social", "youtube", "clubos", "email", "dashboard", "digitalstack"}},
		"task_type": desc(tString, "One of the task_types tool's keys, e.g. meta.budget_change, meta.creative_settings, gbp.review_reply"),
		"summary":   tString, "target": desc(tString, "Campaign/ad set/post name and ID"),
		"changes": desc(tObject, "current_daily_budget, new_daily_budget, max_daily_spend, days_remaining, other_unpublished_edits (bool), ad_copy, headline, headlines[], descriptions[], paths[], title, description, post_text, reply_text, message_text, purpose, consent_confirmed, start, end, ...")}),
		"club_id", "channel", "task_type", "summary", "changes"), (*Engine).proposeAction},
	{"approve_action", "Record the owner's yes for a pending action. Only call after the owner explicitly said yes in chat to THIS action.", schema(with(Obj{
		"action_id": tString, "approved_by": tString,
		"approval_quote": desc(tString, "The owner's own words approving it")}), "club_id", "action_id", "approval_quote"), (*Engine).approveAction},
	{"reject_action", "Record that the owner said no.", schema(with(Obj{"action_id": tString, "reason": tString}), "club_id", "action_id"), (*Engine).rejectAction},
	{"record_result", "Record what happened after carrying out an approved action.", schema(with(Obj{
		"action_id": tString, "outcome": Obj{"type": "string", "enum": []string{"done", "dry_run", "failed"}},
		"note": tString, "evidence": desc(tString, "IDs, URLs, what you saw"),
		"evidence_files": Obj{"type": "array", "items": tString, "description": "Screenshot file paths; copied into the club's evidence folder"}}),
		"club_id", "action_id", "outcome"), (*Engine).recordResult},
	{"list_actions", "List recent actions, optionally by status.", schema(with(Obj{"status": tString, "limit": tNumber}), "club_id"), (*Engine).listActions},
	{"autopilot_set", "Turn autopilot on/off for a task type, with limits. Turning on needs the owner's words.", schema(with(Obj{
		"task_type": tString, "enabled": tBool, "declined": tBool,
		"max_change_pct": tNumber, "max_daily_budget": tNumber,
		"approved_by": tString, "approval_quote": tString}), "club_id", "task_type", "enabled"), (*Engine).autopilotSet},
	{"autopilot_status", "Show autopilot rules for a club.", schema(with(nil), "club_id"), (*Engine).autopilotStatus},
	{"weekly_report", "Build the weekly report (markdown) from the action log.", schema(with(Obj{"days": tNumber}), "club_id"), (*Engine).weeklyReport},
}

// HostedTools are offered only by the hosted server, after Tools.
var HostedTools = []Tool{
	{"brand_install", "Install or update the club account's private Anytime Fitness brand pack on the hosted core, from the two small files in the club's private Google Drive folder: brand-rules.json (pass its parsed JSON as rules) and brand-guide.md (pass its text as guide_markdown). The previous pack is kept as a backup.", schema(Obj{
		"rules":          desc(tObject, "The parsed contents of brand-rules.json; must include version"),
		"guide_markdown": desc(tString, "The full text of brand-guide.md"),
		"source":         desc(tString, "Where it came from, e.g. the Drive folder link")}, "rules", "guide_markdown"), (*Engine).brandInstall},
}

// ToolList is every tool this engine offers, in tools/list order.
func (e *Engine) ToolList() []Tool {
	if !e.Hosted {
		return Tools
	}
	return append(append([]Tool{}, Tools...), HostedTools...)
}

// ErrUnknownTool is returned by Call for a tool name that doesn't exist.
type ErrUnknownTool string

func (e ErrUnknownTool) Error() string { return fmt.Sprintf("Unknown tool %s", string(e)) }

// Call runs one tool. Errors are meant for the model (shown as "Error: ...").
func (e *Engine) Call(name string, args Obj) (out any, err error) {
	for _, t := range e.ToolList() {
		if t.Name == name {
			defer func() {
				if r := recover(); r != nil {
					out, err = nil, fmt.Errorf("%v", r)
				}
			}()
			if args == nil {
				args = Obj{}
			}
			return t.run(e, args)
		}
	}
	return nil, ErrUnknownTool(name)
}
