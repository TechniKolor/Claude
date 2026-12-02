package af

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	ServerName           = "technikolor-core"
	ServerVersion        = "0.6.0"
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
		{"google.budget_change", "Change a Google Ads campaign daily budget. changes: current_daily_budget, new_daily_budget, days_remaining (no max_daily_spend: Google caps a month at 30.4x the daily budget)."},
		{"google.negative_keywords", "Add negative keywords from the search terms report. changes: keywords, match_type, level (campaign or ad group)."},
		{"google.pause", "Pause or enable a Google Ads campaign, ad group, ad or keyword."},
		{"google.edit_copy", "Edit a responsive search ad. changes: headlines (each 30 characters max), descriptions (90), paths (15), final_url."},
		{"google.bid_strategy", "Change a campaign's bid strategy or target. changes: current_strategy, new_strategy, target_cpa or target_roas."},
		{"google.new_campaign", "Build a new Google Ads campaign. changes: campaign_type, new_daily_budget, start, end, locations, headlines, descriptions, keywords."},
		{"gbp.post", "Publish a Google Business Profile post. changes: post_text."},
		{"gbp.review_reply", "Reply to a Google review. changes: reply_text."},
		{"gbp.hours_or_info", "Change hours, photos or business info."},
		{"social.post", "Publish or schedule an organic Facebook/Instagram post, Reel or Story through Meta Business Suite. changes: platforms (facebook, instagram), format (post, reel, story), post_text, creative (Digital Stack name or file), hashtags, publish_at (empty = now), feed_plan_item."},
		{"social.boost", "Boost a published Facebook/Instagram post (spends money). changes: post, total_budget, days, audience_description."},
		{"social.comment_reply", "Reply to a comment or message on the club's Facebook/Instagram. changes: reply_text."},
		{"profile.update", "Optimize a profile: Facebook page, Instagram bio, YouTube channel or Business Profile (avatar, cover, bio, hours, links, contact). changes: platform, field, current_value, new_value, file."},
		{"youtube.upload", "Upload a video to the club's channel as Private. changes: file, title, description, made_for_kids (false), altered_content."},
		{"youtube.publish", "Make a Private video Public or Unlisted, or schedule it. changes: video_id, visibility, publish_at."},
		{"youtube.edit_details", "Edit a video's title (100 characters max), description (5000), tags, thumbnail or playlists. changes: video_id, title, description, tags, thumbnail, playlists."},
		{"youtube.comment_reply", "Reply to a comment on the club's channel. changes: video_id, reply_text."},
		{"clubos.campaign", "Send a Club OS email/SMS campaign. changes: purpose (promotion, personal_training or accounts_receivable), audience_description, audience_count, consent_confirmed (required for promotion and personal_training), subject, message_text, send_at."},
		{"clubos.automation", "Change a Club OS automated response or follow-up sequence. changes: automation_name, trigger, current_text, new_text."},
		{"clubos.record_update", "Log a contact or change a lead's status in Club OS. changes: record (first name and lead or member), field, current_value, new_value."},
		{"email.send", "Send or reply to an email from the club's inbox. changes: kind (management or one_to_one), to_description, recipient_count, subject, message_text."},
		{"dashboard.website_update", "Change the club website through the AF dashboard: hours, banner or staff photos. changes: field, current_value, new_value, file."},
		{"dashboard.landing_page", "Set up or change a campaign landing page for ads in the AF dashboard. changes: campaign, page_url, offer, disclaimer, start, end."},
		{"digitalstack.localize", "Localize a Digital Stack creative for the club. changes: creative, format, language, club_details (what gets filled in)."},
		{"digitalstack.download", "Download approved Digital Stack creatives into the club's creatives folder. changes: creatives (names and formats), folder."},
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
	"google": "DRY RUN on Google Ads = LOOK ONLY. Google Ads applies an edit as soon as you click Save, and some panels " +
		"save as you go, so do not type into, toggle or change any field, and do not click Save, Apply, Publish or Enable. " +
		"Open the view, confirm the current values and the exact control that would change, screenshot, then " +
		"record_result with outcome 'dry_run'.",
	"youtube": "DRY RUN on YouTube = LOOK ONLY. Choosing a file in YouTube Studio starts the upload and saves a draft, and " +
		"detail edits save on Save, so do not choose files, type into fields, or click Save, Publish or Schedule. Open " +
		"the view, confirm what would change, screenshot, then record_result with outcome 'dry_run'.",
	"gbp": "DRY RUN on Google Business Profile = LOOK ONLY. Posts, replies and edits go live or into Google review the " +
		"moment you submit, so do not type, upload or click Post, Reply or Save. Open the view, screenshot, then " +
		"record_result with outcome 'dry_run'.",
	"clubos": "DRY RUN on Club OS = LOOK ONLY. Do not type into, save, schedule or send anything. Open the view, " +
		"screenshot, then record_result with outcome 'dry_run'.",
	"dashboard": "DRY RUN on the AF dashboard = LOOK ONLY. Website, landing page and staff edits can go live on Save, so do " +
		"not type into, upload to or change any field, and do not click Save, Publish or Submit. Open the view, confirm " +
		"the current values and the exact control that would change, screenshot, then record_result with outcome 'dry_run'.",
	"digitalstack": "DRY RUN on Digital Stack = LOOK ONLY. Localizing saves a customized copy and downloads create files, so " +
		"do not fill in, customize, download or order anything. Open the creative, confirm its formats, languages and " +
		"what localizing would fill in, screenshot, then record_result with outcome 'dry_run'.",
	"social": "DRY RUN on Facebook/Instagram = LOOK ONLY. Meta Business Suite saves drafts and publishes or schedules on " +
		"Publish, Schedule or Boost, so do not type into the composer, attach media, or click Publish, Schedule, Save or " +
		"Boost. Open the view, confirm where the post would go and the exact control, screenshot, then record_result " +
		"with outcome 'dry_run'.",
	"default": "DRY RUN: do not change anything that saves automatically. Go only as far as the site lets you without saving " +
		"or sending, screenshot, then record_result with outcome 'dry_run'.",
}

// copyLimits are platform character limits, by check_copy format.
var copyLimits = map[string]struct {
	label string
	max   int
}{
	"google_headline":     {"a Google headline", 30},
	"google_description":  {"a Google description", 90},
	"google_path":         {"a Google display path", 15},
	"youtube_title":       {"a YouTube title", 100},
	"youtube_description": {"a YouTube description", 5000},
	"gbp_post":            {"a Business Profile post", 1500},
	"instagram_caption":   {"an Instagram caption", 2200},
	"instagram_bio":       {"an Instagram bio", 150},
}

func copyFormats() []string {
	ks := make([]string, 0, len(copyLimits))
	for k := range copyLimits {
		ks = append(ks, k)
	}
	sortStrings(ks)
	return ks
}

// lengthViolation returns a violation when text is over the format's limit, counted in characters.
func lengthViolation(format, text string) (string, error) {
	l, ok := copyLimits[format]
	if !ok {
		return "", fmt.Errorf("Unknown format '%s'. Known formats: %s", format, strings.Join(copyFormats(), ", "))
	}
	if n := utf8.RuneCountInString(text); n > l.max {
		return fmt.Sprintf("Too long for %s: %d characters (limit %d)", l.label, n, l.max), nil
	}
	return "", nil
}

// listCopyFields are responsive search ad parts in propose_action changes; each item is checked on its own.
var listCopyFields = [][2]string{{"headlines", "google_headline"}, {"descriptions", "google_description"}, {"paths", "google_path"}}

// channelCopyFields are single fields whose length limit depends on the channel.
var channelCopyFields = map[string][][2]string{
	"youtube": {{"title", "youtube_title"}, {"description", "youtube_description"}},
	"gbp":     {{"post_text", "gbp_post"}},
	"social":  {{"post_text", "instagram_caption"}},
}

// channelNames are how warnings name a channel.
var channelNames = map[string]string{"meta": "Meta", "google": "Google", "youtube": "YouTube", "gbp": "Google Business Profile",
	"social": "Facebook/Instagram", "clubos": "Club OS", "email": "Email", "dashboard": "the AF dashboard", "digitalstack": "Digital Stack"}

// promoRe finds promotional wording (not bare amounts, which payment reminders need).
var promoRe = regexp.MustCompile(`(?i)(\bfree\b|\b\d+\s?%\s?off\b|\bjoin for\b|\bno enrol|\bno enroll|\bpromo|\bdiscount|\bspecial offer|\blimited time|\bgratuit|\brabais)`)

// caslViolations applies Canada's anti-spam law (CASL) to a Club OS campaign.
func caslViolations(changes Obj) []string {
	text := pyStr(get(changes, "subject", "")) + " " + pyStr(get(changes, "message_text", ""))
	switch pyStr(get(changes, "purpose", "")) {
	case "promotion", "personal_training":
		if get(changes, "consent_confirmed", nil) != true {
			return []string{"CASL: promotional messages (promotions, personal training) go only to people who agreed to receive " +
				"marketing. Filter the audience with Club OS's marketing-consent setting, then pass consent_confirmed: true"}
		}
	case "accounts_receivable":
		if promoRe.MatchString(pyText(text)) {
			return []string{"CASL: a payment reminder can't include an offer or promotion. Send the promotion separately, " +
				"to people who agreed to receive marketing"}
		}
	default:
		return []string{"Club OS campaigns need a purpose: promotion, personal_training or accounts_receivable"}
	}
	return nil
}

// briefStaleAfterDays is how long a campaign brief stays fresh.
const briefStaleAfterDays = 7

// briefStatus says whether the brief is stale, and why, at time now.
func briefStatus(b Obj, now time.Time) (bool, any, []string) {
	reasons := []string{}
	var age any
	up, err := time.Parse("2006-01-02T15:04:05Z07:00", pyStr(get(b, "updated_at", "")))
	if err != nil {
		reasons = append(reasons, "no brief yet")
	} else {
		d := int(now.Sub(up).Hours() / 24)
		age = d
		if d > briefStaleAfterDays {
			reasons = append(reasons, fmt.Sprintf("last updated %d days ago", d))
		}
	}
	if end, err := time.Parse("2006-01-02", pyStr(get(orObj(get(b, "campaign", nil)), "end", ""))); err == nil &&
		now.UTC().Format("2006-01-02") > end.Format("2006-01-02") {
		reasons = append(reasons, "the campaign ended "+end.Format("2006-01-02"))
	}
	return len(reasons) > 0, age, reasons
}

func channelName(ch any) string {
	if n, ok := channelNames[pyStr(ch)]; ok {
		return n
	}
	return pyStr(ch)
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
	out = append(out, bannedViolations(profile, s)...)
	if mentionsOffer(s) && !hasDisclaimer(s) {
		out = append(out, "Mentions an offer/price but has no disclaimer (e.g. 'Conditions apply.')")
	}
	return out, nil
}

// bannedViolations is the banned-wording half of copyViolations.
func bannedViolations(profile Obj, s string) []string {
	out := []string{}
	low := strings.ToLower(s)
	banned, _ := get(profile, "banned_words", DefaultBanned).([]any)
	for _, w := range banned {
		ws := str(w)
		if strings.Contains(low, strings.ToLower(ws)) {
			out = append(out, fmt.Sprintf("Banned wording: '%s'", ws))
		}
	}
	return out
}

func mentionsOffer(s string) bool { return offerRe.MatchString(pyText(s)) }
func hasDisclaimer(s string) bool { return disclaimerRe.MatchString(pyText(s)) }

// adDisclaimerViolations applies the offer-disclaimer rule to a responsive search ad as a whole:
// Google can show any description with any headline, so an offer anywhere needs the disclaimer in every description.
func adDisclaimerViolations(parts map[string][]string) []string {
	offer := false
	for _, items := range parts {
		for _, s := range items {
			offer = offer || mentionsOffer(s)
		}
	}
	if !offer {
		return nil
	}
	descs := parts["descriptions"]
	if len(descs) == 0 {
		return []string{"The ad mentions an offer/price: include all its descriptions, each with the disclaimer (e.g. 'Conditions apply.'), since Google can show any description with any headline"}
	}
	out := []string{}
	for i, d := range descs {
		if !hasDisclaimer(d) {
			out = append(out, fmt.Sprintf("descriptions[%d]: The ad mentions an offer/price, so every description needs the disclaimer (e.g. 'Conditions apply.'): Google can show any description with any headline", i))
		}
	}
	return out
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
				why := ""
				if ch == "meta" {
					why = " (budget sharing)"
				}
				warn = append(warn, fmt.Sprintf("%s may spend up to $%.0f/day%s; at that maximum the month could reach "+
					"$%.0f, over the $%.0f cap. Tell the owner.", channelName(ch), mx, why, mx*days, cp))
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
