#!/usr/bin/env python3
"""Smoke tests for the technikolor-core MCP server, driven over stdio with a throwaway data folder.

Run against the shipped binary for this computer:  python3 -I core/test_server.py
Run against any other build or server command:     python3 -I core/test_server.py <command> [args...]
Zero dependencies. The same checks run in-process with `go test ./...` (mcp/smoke_test.go)."""
import json
import os
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
BIN = os.path.join(HERE, "bin", "Windows_NT" if os.name == "nt" else "darwin", "technikolor-core")
SERVER_CMD = sys.argv[1:] or [BIN + (".exe" if os.name == "nt" else "")]
FAILS = []


class Server:
    def __init__(self, data, brand=None):
        # the brand pack defaults to an empty folder inside data, so a pack installed on this computer can't leak in
        self.p = subprocess.Popen(SERVER_CMD, stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True,
                                  env={**os.environ, "TECHNIKOLOR_AF_DATA": data,
                                       "TECHNIKOLOR_AF_BRAND": brand or os.path.join(data, "_no-brand-pack")})
        self.n = 0
        self.rpc("initialize", {"protocolVersion": "2025-06-18"})

    def rpc(self, method, params=None):
        self.n += 1
        self.p.stdin.write(json.dumps({"jsonrpc": "2.0", "id": self.n, "method": method, "params": params or {}}) + "\n")
        self.p.stdin.flush()
        return json.loads(self.p.stdout.readline())

    def call(self, _tool, **a):
        r = self.rpc("tools/call", {"name": _tool, "arguments": a})["result"]
        t = r["content"][0]["text"]
        return {"error": t} if r.get("isError") else json.loads(t)

    def close(self):
        self.p.stdin.close()
        self.p.wait()


def check(name, cond):
    print(("PASS " if cond else "FAIL ") + name)
    if not cond:
        FAILS.append(name)


def main():
    with tempfile.TemporaryDirectory() as data:
        s = Server(data)
        C = "test-club"
        tools = [t["name"] for t in s.rpc("tools/list")["result"]["tools"]]
        check("lists new tools", {"task_types", "plan_budget_steps", "pace_check"} <= set(tools))

        s.call("club_setup", club_id=C, name="Test", monthly_caps={"meta": 1500}, max_daily_change_pct=20, dry_run=True,
               campaigns={"111": {"name": "Ad set A", "channel": "meta", "intended_daily_budget": 50}})
        prof = s.call("club_get", club_id=C)
        check("club_get has alerts, task types, evidence dir",
              prof["alerts"]["frequency_max"] == 3.0 and "meta.creative_settings" in prof["task_types"]
              and os.path.isdir(prof["evidence_dir"]))

        # rules
        r = s.call("propose_action", club_id=C, channel="meta", task_type="meta.budget_change", summary="x",
                   changes={"current_daily_budget": 30, "new_daily_budget": 60})
        check("blocks cap + change limit", r["status"] == "blocked" and len(r["violations"]) == 2)
        r = s.call("propose_action", club_id=C, channel="meta", task_type="meta.edit_copy", summary="x",
                   changes={"ad_copy": "Guaranteed results! Join for $0"})
        check("blocks banned words + missing disclaimer", r["status"] == "blocked")
        r = s.call("propose_action", club_id=C, channel="meta", task_type="meta.budget_change", summary="x",
                   changes={"current_daily_budget": 40, "new_daily_budget": 48, "days_remaining": 10})
        check("exactly 20% is allowed", r["status"] == "pending_approval")
        check("meta dry run note is look-only", "LOOK ONLY" in r.get("dry_run_note", ""))
        r = s.call("propose_action", club_id=C, channel="meta", task_type="meta.budget_change", summary="x",
                   changes={"current_daily_budget": 40, "new_daily_budget": 48, "max_daily_spend": 84,
                            "other_unpublished_edits": True})
        check("warns on max daily spend + unpublished edits", len(r["warnings"]) == 2 and r["status"] == "pending_approval")
        r = s.call("propose_action", club_id=C, channel="meta", task_type="meta.made_up", summary="x", changes={})
        check("warns on unknown task type", any("Unknown task type" in w for w in r["warnings"]))

        # budget steps
        st = s.call("plan_budget_steps", club_id=C, current_daily_budget=80, target_daily_budget=100)
        check("80 -> 100 steps = [96, 100]", st["steps"] == [96.0, 100.0])
        st = s.call("plan_budget_steps", club_id=C, current_daily_budget=100, target_daily_budget=50)
        steps, prev, ok = st["steps"], 100.0, True
        for x in steps:
            ok = ok and abs(x - prev) / prev <= 0.2 + 1e-9
            prev = x
        check("100 -> 50 steps all within 20% and end at 50", ok and steps[-1] == 50.0)
        st = s.call("plan_budget_steps", club_id=C, current_daily_budget=3, target_daily_budget=10)
        steps, prev, ok = st["steps"], 3.0, True
        for x in steps:
            ok = ok and abs(x - prev) / prev <= 0.2 + 1e-9
            prev = x
        check("small budgets (3 -> 10) stay within 20%", ok and steps[-1] == 10.0)

        # pace check
        pc = s.call("pace_check", club_id=C, days_left_in_month=10, observations=[
            {"id": "111", "name": "Ad set A", "channel": "meta", "live_daily_budget": 40, "max_daily_spend": 70,
             "month_spend": 900, "frequency": 3.4, "cost_per_result_change_pct": 35, "ctr_change_pct": -10}])
        f = " | ".join(pc["flags"])
        check("pace flags budget mismatch", "intended $50.00" in f)
        check("pace flags frequency + cost per result", "frequency" in f and "cost per result" in f)
        check("pace flags cap at max daily spend", "maximum daily spend" in f or "over 90%" in f)
        check("pace ignores small CTR drop", "CTR" not in f)

        # approvals, dry run, evidence, autopilot
        check("approve needs quote", "error" in s.call("approve_action", club_id=C, action_id="x", approval_quote=""))
        ev = os.path.join(data, "shot.png")
        open(ev, "wb").write(b"png")
        offer = None
        for i in range(3):
            a = s.call("propose_action", club_id=C, channel="meta", task_type="meta.budget_change", summary=f"r{i}",
                       changes={"current_daily_budget": 30, "new_daily_budget": 33})
            check(f"cannot record before approval #{i + 1}",
                  "error" in s.call("record_result", club_id=C, action_id=a["id"], outcome="dry_run"))
            ap = s.call("approve_action", club_id=C, action_id=a["id"], approval_quote="yes")
            offer = ap.get("autopilot_offer")
            check(f"'done' refused in dry run #{i + 1}",
                  "error" in s.call("record_result", club_id=C, action_id=a["id"], outcome="done"))
            rr = s.call("record_result", club_id=C, action_id=a["id"], outcome="dry_run", evidence_files=[ev])
            check(f"evidence copied #{i + 1}", len(rr["evidence_files"]) == 1 and os.path.isfile(rr["evidence_files"][0]))
        check("autopilot offered after 3 approvals", bool(offer))
        check("autopilot needs quote", "error" in s.call("autopilot_set", club_id=C, task_type="meta.budget_change", enabled=True))
        s.call("autopilot_set", club_id=C, task_type="meta.budget_change", enabled=True, max_change_pct=15,
               max_daily_budget=40, approval_quote="yes")
        r = s.call("propose_action", club_id=C, channel="meta", task_type="meta.budget_change", summary="small",
                   changes={"current_daily_budget": 33, "new_daily_budget": 36})
        check("autopilot covers small change", r["status"] == "auto_approved")
        r = s.call("propose_action", club_id=C, channel="meta", task_type="meta.budget_change", summary="big",
                   changes={"current_daily_budget": 38, "new_daily_budget": 42})
        check("autopilot stops above its max", r["status"] == "pending_approval")
        check("weekly report builds", "Autopilot rules on" in s.call("weekly_report", club_id=C)["markdown"])
        s.close()

    channels()
    ecosystem()
    brand()
    print(f"\n{'ALL PASSED' if not FAILS else str(len(FAILS)) + ' FAILED'}")
    sys.exit(1 if FAILS else 0)


def channels():
    """0.4.0: club_list, Google/YouTube task types, look-only dry runs, copy limits, channel-aware spend warning."""
    with tempfile.TemporaryDirectory() as data:
        s = Server(data)
        cl = s.call("club_list")
        check("club_list empty is []", cl.get("clubs") == [])
        C = "test-club"
        s.call("club_setup", club_id=C, name="Test", province="BC", monthly_caps={"google": 300}, dry_run=True)
        clubs = s.call("club_list").get("clubs") or []
        check("club_list lists test-club", len(clubs) == 1 and clubs[0]["club_id"] == C and clubs[0]["name"] == "Test")
        for ch, tt in (("google", "google.budget_change"), ("youtube", "youtube.upload")):
            note = s.call("propose_action", club_id=C, channel=ch, task_type=tt, summary="x", changes={}).get("dry_run_note", "")
            check(f"{ch} dry run note is look-only", note.startswith("DRY RUN on ") and "LOOK ONLY" in note)
        long = "Anytime Fitness Surrey 24/7 gym"  # 31 characters
        cc = s.call("check_copy", club_id=C, text=long, format="google_headline")
        check("check_copy flags 31-char google headline", cc.get("ok") is False and "30" in str(cc.get("violations")))
        check("check_copy without format has no length limit", s.call("check_copy", club_id=C, text=long).get("ok") is True)
        r = s.call("propose_action", club_id=C, channel="google", task_type="google.edit_copy", summary="x",
                   changes={"headlines": ["Join Anytime Fitness", long], "descriptions": ["Open 24/7 in Surrey."]})
        check("one long headline blocks google.edit_copy", r.get("status") == "blocked" and "headlines[1]" in str(r.get("violations")))
        check("google.edit_copy is known", "Unknown task type" not in str(r.get("warnings")))
        r = s.call("propose_action", club_id=C, channel="google", task_type="google.edit_copy", summary="x",
                   changes={"headlines": ["Join for $1 Today"], "descriptions": ["Open 24/7 in Surrey. Conditions apply.", "Book a tour. Conditions apply."]})
        check("offer headline passes when every description has the disclaimer", r.get("status") == "pending_approval")
        r = s.call("propose_action", club_id=C, channel="google", task_type="google.edit_copy", summary="x",
                   changes={"headlines": ["Join for $1 Today"], "descriptions": ["Open 24/7. Conditions apply.", "Book a tour today."]})
        check("offer headline blocked when a description lacks the disclaimer", r.get("status") == "blocked" and "descriptions[1]" in str(r.get("violations")))
        r = s.call("propose_action", club_id=C, channel="youtube", task_type="youtube.edit_details", summary="x",
                   changes={"title": "a" * 101})
        check("youtube title over 100 blocked", r.get("status") == "blocked" and "title" in str(r.get("violations")))
        r = s.call("propose_action", club_id=C, channel="google", task_type="google.budget_change", summary="x",
                   changes={"new_daily_budget": 9, "max_daily_spend": 18})
        ws = str(r.get("warnings"))
        check("max spend warning names the channel", "Google may spend" in ws and "Meta" not in ws)
        s.close()


def ecosystem():
    """0.5.0: campaign brief, accounts merge, CASL rules, dashboard and Digital Stack channels."""
    with tempfile.TemporaryDirectory() as data:
        s = Server(data)
        C = "test-club"
        s.call("club_setup", club_id=C, name="Test", accounts={"meta_ad_account": "111", "google_ads": "222"})
        b = s.call("brief_get", club_id=C)
        check("brief_get empty is stale", b.get("brief") == {} and b.get("stale") is True)
        s.call("brief_update", club_id=C, creatives=[{"name": "Holiday 1:1", "format": "1:1"}], updated_by="digital-stack")
        s.call("brief_update", club_id=C, campaign={"name": "Holiday", "offer": "Join for $0", "end": "2099-12-31"}, updated_by="dashboard")
        b = s.call("brief_get", club_id=C)
        br = b.get("brief") or {}
        check("brief_update merges sections", (br.get("campaign") or {}).get("name") == "Holiday"
              and len(br.get("creatives") or []) == 1 and br.get("updated_by") == "dashboard" and b.get("stale") is False)
        s.call("brief_update", club_id=C, campaign={"name": "Old", "end": "2020-01-01"})
        check("brief stale when campaign ended", s.call("brief_get", club_id=C).get("stale") is True)
        s.call("club_setup", club_id=C, accounts={"youtube_channel": "@x"})
        acc = s.call("club_get", club_id=C).get("accounts") or {}
        check("accounts merge keeps other keys", acc.get("meta_ad_account") == "111" and acc.get("youtube_channel") == "@x")
        s.call("club_setup", club_id=C, accounts={"google_ads": None})
        acc = s.call("club_get", club_id=C).get("accounts") or {}
        check("accounts null removes key", "google_ads" not in acc and acc.get("meta_ad_account") == "111")

        def camp(**ch):
            return s.call("propose_action", club_id=C, channel="clubos", task_type="clubos.campaign", summary="x", changes=ch)
        r = camp(purpose="accounts_receivable", message_text="Your payment is past due. Join for $0 this month! Conditions apply.")
        check("CASL: AR campaign with offer blocked", r.get("status") == "blocked" and "CASL" in str(r.get("violations")))
        r = camp(purpose="accounts_receivable", message_text="Hi, your account has a past-due balance of $45. Please update your payment at the front desk.")
        check("CASL: AR reminder with a balance amount allowed", r.get("status") == "pending_approval")
        r = camp(purpose="promotion", message_text="Book a free personal training session. Conditions apply.")
        check("CASL: promotion without consent blocked", r.get("status") == "blocked" and "consent" in str(r.get("violations")))
        r = camp(purpose="promotion", consent_confirmed=True, message_text="Book a free personal training session. Conditions apply.")
        check("CASL: promotion with consent pending", r.get("status") == "pending_approval")
        for ch, tt in (("dashboard", "dashboard.website_update"), ("digitalstack", "digitalstack.localize")):
            note = s.call("propose_action", club_id=C, channel=ch, task_type=tt, summary="x", changes={}).get("dry_run_note", "")
            check(f"{ch} dry run note is look-only", note.startswith("DRY RUN on ") and "LOOK ONLY" in note)
        tts = s.call("task_types")
        for k in ("dashboard.website_update", "dashboard.landing_page", "digitalstack.localize", "digitalstack.download",
                  "clubos.automation", "clubos.record_update"):
            check(f"task type known: {k}", k in tts)
        s.close()


def brand():
    """0.6.0: brand pack, brand rules in check_copy and propose_action, social task types."""
    with tempfile.TemporaryDirectory() as data, tempfile.TemporaryDirectory() as bdir:
        s = Server(data, bdir)
        C = "test-club"
        s.call("club_setup", club_id=C, name="Test")
        g = s.call("brand_get")
        check("brand_get without a pack says not installed", g.get("installed") is False and "/brand-setup" in str(g.get("next")))
        bad = lambda t, sub, **kw: sub in str(s.call("check_copy", club_id=C, text=t, **kw).get("violations"))
        ok = lambda t: s.call("check_copy", club_id=C, text=t).get("ok") is True
        check("misspelt brand name", bad("Join AnyTime Fitness today.", "Anytime Fitness"))
        check("correct brand name, address and hashtag ok", ok("Anytime Fitness Surrey. anytimefitness.com #anytimefitness"))
        check("tagline alone blocked", bad("That's Real AF.", "tagline"))
        check("tagline after headline ok", ok("We build more than muscle here. That’s Real AF."))
        check("Hell yeah as tagline blocked", bad("Hell yeah!", "Hell yeah"))
        check("framework wording blocked", bad("We exist to ignite self-confidence.", "framework"))
        check("Ted Lasso blocked", bad("Be the Ted Lasso of your gym.", "Ted Lasso"))
        check("31 hashtags blocked", bad("Hi " + " ".join(f"#t{i}" for i in range(31)), "30 hashtags", format="instagram_caption"))
        with open(os.path.join(bdir, "brand-rules.json"), "w") as f:
            json.dump({"version": "test pack", "never_use": [{"phrase": "beach body", "why": "body shaming"}]}, f)
        g = s.call("brand_get")
        check("brand_get reads the pack", g.get("installed") is True and (g.get("rules") or {}).get("version") == "test pack")
        check("pack never_use blocked", bad("Get your beach body.", "body shaming"))
        r = s.call("propose_action", club_id=C, channel="social", task_type="social.post", summary="x",
                   changes={"platforms": ["facebook", "instagram"], "post_text": "That's Real AF"})
        check("propose_action applies brand rules", r.get("status") == "blocked")
        r = s.call("propose_action", club_id=C, channel="social", task_type="social.boost", summary="x", changes={"post": "x"})
        check("boost needs total_budget and days", r.get("status") == "blocked" and "total_budget" in str(r.get("violations")))
        tts = s.call("task_types")
        for k in ("social.post", "social.boost", "social.comment_reply", "profile.update"):
            check(f"task type known: {k}", k in tts)
        s.close()


if __name__ == "__main__":
    main()
