package af

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode"
)

const (
	ServerName           = "technikolor-core"
	ServerVersion        = "0.3.0"
	autopilotOfferAfter  = 3 // approved manual runs of a task type before offering autopilot
	daysPerMonth         = 30.4
	defaultChangeLimitPc = 20
)

// TaskTypes is the one list of task types. Agents and the server both read it (task_types tool).
var TaskTypes = func() *OMap {
	o := NewOMap()
	for _, p := range [][2]string{
		{"meta.budget_change", "Change a Meta ad set/campaign daily budget. changes: current_daily_budget, new_daily_budget, optional max_daily_spend, days_remaining."},
		{"meta.pause_ad", "Pause or turn off a Meta ad, ad set or campaign."},
		{"meta.edit_copy", "Edit Meta ad text. changes: ad_copy, headline."},
		{"meta.creative_settings", "Change Meta creative settings: Advantage+ creative enhancements, Essential/Standard enhancements, multi-advertiser ads, AI text, translation."},
		{"meta.new_campaign", "Build a new Meta campaign. changes: new_daily_budget, start, end, ad_copy, headline, audience."},
		{"meta.schedule_change", "Change start/end dates. changes: start, end, new_daily_budget if spend changes."},
		{"google.budget_change", "Change a Google Ads campaign daily budget."},
		{"google.negative_keywords", "Add negative keywords / clean search terms."},
		{"gbp.post", "Publish a Google Business Profile post. changes: post_text."},
		{"gbp.review_reply", "Reply to a Google review. changes: reply_text."},
		{"gbp.hours_or_info", "Change hours, photos or business info."},
		{"social.post", "Publish an organic Facebook/Instagram post or Reel. changes: post_text."},
		{"youtube.upload", "Upload or edit a YouTube video."},
		{"clubos.campaign", "Send a Club OS email/SMS campaign. changes: message_text, audience_count."},
		{"email.send", "Send an email from the club account. changes: message_text, recipient_count."},
	} {
		o.Set(p[0], p[1])
	}
	return o
}()

func sortedTaskTypes() []string {
	ks := append([]string(nil), TaskTypes.Keys...)
	sortStrings(ks)
	return ks
}

// defaultAlerts is the single source for performance-check thresholds (agents read them via club_get).
func defaultAlerts() *OMap {
	o := NewOMap()
	o.Set("cost_per_result_rise_pct", json.Number("30")) // vs the campaign's first days / previous week
	o.Set("ctr_drop_pct", json.Number("25"))
	o.Set("frequency_max", json.Number("3.0"))
	o.Set("budget_mismatch_pct", json.Number("5")) // live budget vs intended budget in the profile
	o.Set("cap_warn_pct", json.Number("90"))       // projected month spend vs cap
	return o
}

// mergeAlerts is {**DEFAULT_ALERTS, **a, **b, ...}.
func mergeAlerts(layers ...Obj) *OMap {
	o := defaultAlerts()
	for _, l := range layers {
		for _, k := range sortedKeys(l) {
			o.Set(k, l[k])
		}
	}
	return o
}

// How "dry run" works per channel. Meta auto-saves any field edit as a draft, so dry run there is look-only.
var dryRunNotes = map[string]string{
	"meta": "DRY RUN on Meta = LOOK ONLY. Ads Manager auto-saves any edit as an unpublished draft, so do not type into, " +
		"toggle or change any field, and do not click Publish, Review and publish, Discard or Save. Open the edit view, " +
		"confirm the current values and the exact control that would change, check for other unpublished edits on the " +
		"same object, screenshot, then record_result with outcome 'dry_run'.",
	"default": "DRY RUN: do not change anything that saves automatically. Go only as far as the site lets you without saving " +
		"or sending, screenshot, then record_result with outcome 'dry_run'.",
}

// DefaultBanned is the draft list — Technikolor must approve before launch (see design doc).
var DefaultBanned = []any{
	"guarantee", "guaranteed", "lose weight fast", "cheapest", "best gym",
	"#1 gym", "free forever", "no strings attached", "miracle", "risk-free",
}

// The patterns run on pyText(text), which makes Go's ASCII \b \s \d behave like Python's Unicode ones.
var (
	offerRe      = regexp.MustCompile(`(?i)(\$\s?\d|\bfree\b|\b\d+\s?%\s?off\b|\bjoin for\b|\bno enrol|\bno enroll)`)
	disclaimerRe = regexp.MustCompile(`(?i)(conditions apply|terms apply|restrictions apply|des conditions s.appliquent)`)
)

// pyText maps non-ASCII characters so ASCII-only regexp classes match what Python's
// Unicode-aware re would: Unicode whitespace -> ' ', decimal digits -> '0', other
// letters/numbers -> 'x' (a word character that appears in no pattern), and the
// characters Python's IGNORECASE folds onto ASCII letters.
func pyText(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r < 0x80:
			b.WriteRune(r)
		case r == 0x131: // dotless i
			b.WriteByte('i')
		case r == 0x17f: // long s
			b.WriteByte('s')
		case r == 0x212a: // Kelvin sign
			b.WriteByte('k')
		case unicode.IsSpace(r) || unicode.In(r, unicode.Z) || (r >= 0x1c && r <= 0x1f):
			b.WriteByte(' ')
		case unicode.Is(unicode.Nd, r):
			b.WriteByte('0')
		case unicode.IsLetter(r) || unicode.IsNumber(r):
			b.WriteByte('x')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func copyViolations(profile Obj, text any) ([]string, error) {
	out := []string{}
	if !truthy(text) {
		return out, nil
	}
	s, ok := text.(string)
	if !ok {
		return nil, fmt.Errorf("'%s' object has no attribute 'lower'", pyTypeName(text))
	}
	low := strings.ToLower(s)
	banned, _ := get(profile, "banned_words", DefaultBanned).([]any)
	for _, w := range banned {
		ws := str(w)
		if strings.Contains(low, strings.ToLower(ws)) {
			out = append(out, fmt.Sprintf("Banned wording: '%s'", ws))
		}
	}
	t := pyText(s)
	if offerRe.MatchString(t) && !disclaimerRe.MatchString(t) {
		out = append(out, "Mentions an offer/price but has no disclaimer (e.g. 'Conditions apply.')")
	}
	return out, nil
}

// budgetViolations returns violations, warnings and the change percent (nil when unknown).
func budgetViolations(profile Obj, channel any, changes Obj) ([]string, []string, any, error) {
	out, warn := []string{}, []string{}
	newV := get(changes, "new_daily_budget", nil)
	if newV == nil {
		return out, warn, nil, nil
	}
	nw, err := toFloat(newV)
	if err != nil {
		return nil, nil, nil, err
	}
	days, err := toFloat(or(get(changes, "days_remaining", nil), daysPerMonth))
	if err != nil {
		return nil, nil, nil, err
	}
	days = math.Min(days, daysPerMonth)
	ch, _ := channel.(string)
	if capV := get(orObj(get(profile, "monthly_caps", nil)), ch, nil); capV != nil {
		cp, err := toFloat(capV)
		if err != nil {
			return nil, nil, nil, err
		}
		projected := nw * days
		if projected > cp {
			out = append(out, fmt.Sprintf("Daily budget $%.2f over %.0f days projects to $%.0f, over the %s cap of $%.0f", nw, days, projected, pyStr(channel), cp))
		}
		if mxV := get(changes, "max_daily_spend", nil); mxV != nil {
			mx, err := toFloat(mxV)
			if err != nil {
				return nil, nil, nil, err
			}
			if mx*days > cp {
				warn = append(warn, fmt.Sprintf("Meta may spend up to $%.0f/day (budget sharing); at that maximum the month could reach "+
					"$%.0f, over the $%.0f cap. Tell the owner.", mx, mx*days, cp))
			}
		}
	}
	var pct any
	if curV := get(changes, "current_daily_budget", nil); truthy(curV) {
		cur, err := toFloat(curV)
		if err != nil {
			return nil, nil, nil, err
		}
		if cur != 0 {
			p := math.Abs(nw-cur) / cur * 100
			pct = p
			if limV := get(profile, "max_daily_change_pct", nil); limV != nil {
				lim, err := toFloat(limV)
				if err != nil {
					return nil, nil, nil, err
				}
				if p > lim+1e-9 {
					out = append(out, fmt.Sprintf("Change of %.0f%% exceeds the %.0f%% daily change limit "+
						"(use plan_budget_steps to reach $%.2f in allowed steps)", p, lim, nw))
				}
			}
		}
	}
	return out, warn, pct, nil
}

// BudgetSteps splits current -> target into whole-dollar steps within limitPct each.
func BudgetSteps(current, target, limitPct float64) []float64 {
	steps := []float64{}
	cur := current
	lim := limitPct / 100.0
	for math.Abs(target-cur) > 0.005 && len(steps) < 30 {
		var raw, nxt float64
		if target > cur {
			raw = math.Min(target, cur*(1+lim))
			nxt = math.Floor(raw)
		} else {
			raw = math.Max(target, cur*(1-lim))
			nxt = math.Ceil(raw)
		}
		// whole dollars, rounded toward the current value so every step stays inside the limit
		if raw == target || math.Abs(nxt-cur) < 0.01 {
			if raw != target {
				nxt = round2(raw)
			} else {
				nxt = target
			}
		}
		steps = append(steps, round2(nxt))
		cur = nxt
	}
	return steps
}

func autopilotCovers(rule Obj, changes Obj, pct any) (bool, error) {
	if rule == nil || !truthy(get(rule, "enabled", nil)) {
		return false, nil
	}
	if mc := get(rule, "max_change_pct", nil); mc != nil && pct != nil {
		m, err := toFloat(mc)
		if err != nil {
			return false, err
		}
		if pct.(float64) > m {
			return false, nil
		}
	}
	if md := get(rule, "max_daily_budget", nil); md != nil {
		if nb := get(changes, "new_daily_budget", nil); nb != nil {
			n, err := toFloat(nb)
			if err != nil {
				return false, err
			}
			m, err := toFloat(md)
			if err != nil {
				return false, err
			}
			if n > m {
				return false, nil
			}
		}
	}
	return true, nil
}
