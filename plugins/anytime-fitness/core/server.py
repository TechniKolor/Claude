#!/usr/bin/env python3
"""Technikolor Media — Anytime Fitness core MCP server (SPIKE, throwaway).

Zero-dependency stdio MCP server. Holds the parts that must not live only in
prompts: club profiles, the rules engine (budget caps, daily change limits,
banned words, offer disclaimers), the approval queue, autopilot rules, and an
append-only action log.

Data lives in $TECHNIKOLOR_AF_DATA or ~/.technikolor-af/<club_id>/.
"""
import json
import os
import re
import sys
import uuid
from datetime import datetime, timedelta, timezone

SERVER_NAME = "technikolor-core"
SERVER_VERSION = "0.1.0-spike"
DATA_ROOT = os.path.expanduser(os.environ.get("TECHNIKOLOR_AF_DATA", "~/.technikolor-af"))
AUTOPILOT_OFFER_AFTER = 3  # approved manual runs of a task type before offering autopilot
DAYS_PER_MONTH = 30.4

# Draft list — Technikolor must approve before launch (see design doc).
DEFAULT_BANNED = [
    "guarantee", "guaranteed", "lose weight fast", "cheapest", "best gym",
    "#1 gym", "free forever", "no strings attached", "miracle", "risk-free",
]
OFFER_PATTERN = re.compile(r"(\$\s?\d|\bfree\b|\b\d+\s?%\s?off\b|\bjoin for\b|\bno enrol|\bno enroll)", re.I)
DISCLAIMER_PATTERN = re.compile(r"(conditions apply|terms apply|restrictions apply|des conditions s.appliquent)", re.I)


def now():
    return datetime.now(timezone.utc).isoformat(timespec="seconds")


# ---------- storage ----------

def club_dir(club_id):
    if not re.fullmatch(r"[a-z0-9][a-z0-9-]{1,40}", club_id or ""):
        raise ValueError("club_id must be lowercase letters, numbers and dashes (e.g. 'downtown')")
    d = os.path.join(DATA_ROOT, club_id)
    os.makedirs(d, exist_ok=True)
    return d


def load(club_id, name, default):
    p = os.path.join(club_dir(club_id), name)
    if not os.path.exists(p):
        return default
    with open(p) as f:
        return json.load(f)


def save(club_id, name, data):
    p = os.path.join(club_dir(club_id), name)
    tmp = p + ".tmp"
    with open(tmp, "w") as f:
        json.dump(data, f, indent=2)
    os.replace(tmp, p)


def log_event(club_id, event, **fields):
    rec = {"at": now(), "event": event, **fields}
    with open(os.path.join(club_dir(club_id), "log.jsonl"), "a") as f:
        f.write(json.dumps(rec) + "\n")


def get_profile(club_id):
    prof = load(club_id, "profile.json", None)
    if prof is None:
        raise ValueError(f"No club profile for '{club_id}'. Run /club-setup first.")
    return prof


# ---------- rules engine ----------

def copy_violations(profile, text):
    out = []
    if not text:
        return out
    low = text.lower()
    for w in profile.get("banned_words", DEFAULT_BANNED):
        if w.lower() in low:
            out.append(f"Banned wording: '{w}'")
    if OFFER_PATTERN.search(text) and not DISCLAIMER_PATTERN.search(text):
        out.append("Mentions an offer/price but has no disclaimer (e.g. 'Conditions apply.')")
    return out


def budget_violations(profile, channel, changes):
    out = []
    new = changes.get("new_daily_budget")
    cur = changes.get("current_daily_budget")
    if new is None:
        return out, None
    new = float(new)
    cap = (profile.get("monthly_caps") or {}).get(channel)
    if cap is not None and new * DAYS_PER_MONTH > float(cap):
        out.append(f"Daily budget ${new:.2f} projects to ${new * DAYS_PER_MONTH:.0f}/month, over the {channel} cap of ${float(cap):.0f}")
    pct = None
    if cur:
        cur = float(cur)
        pct = abs(new - cur) / cur * 100 if cur else None
        lim = profile.get("max_daily_change_pct")
        if pct is not None and lim is not None and pct > float(lim):
            out.append(f"Change of {pct:.0f}% exceeds the {float(lim):.0f}% daily change limit")
    return out, pct


def autopilot_covers(profile, rule, changes, pct):
    if not rule or not rule.get("enabled"):
        return False
    if rule.get("max_change_pct") is not None and pct is not None and pct > float(rule["max_change_pct"]):
        return False
    if rule.get("max_daily_budget") is not None and changes.get("new_daily_budget") is not None:
        if float(changes["new_daily_budget"]) > float(rule["max_daily_budget"]):
            return False
    return True


# ---------- tools ----------

def t_club_setup(a):
    cid = a["club_id"]
    prof = load(cid, "profile.json", {}) or {}
    prof.update({
        "club_id": cid,
        "name": a.get("name", prof.get("name")),
        "af_location_id": a.get("af_location_id", prof.get("af_location_id")),
        "province": a.get("province", prof.get("province")),
        "language": a.get("language", prof.get("language", "en")),
        "approver": a.get("approver", prof.get("approver")),
        "monthly_caps": a.get("monthly_caps", prof.get("monthly_caps", {})),
        "max_daily_change_pct": a.get("max_daily_change_pct", prof.get("max_daily_change_pct", 20)),
        "banned_words": a.get("banned_words", prof.get("banned_words", DEFAULT_BANNED)),
        "dry_run": a.get("dry_run", prof.get("dry_run", True)),
        "accounts": a.get("accounts", prof.get("accounts", {})),
        "updated_at": now(),
    })
    save(cid, "profile.json", prof)
    log_event(cid, "club_setup", profile=prof)
    return prof


def t_club_get(a):
    return get_profile(a["club_id"])


def t_check_copy(a):
    prof = get_profile(a["club_id"])
    v = copy_violations(prof, a.get("text", ""))
    return {"ok": not v, "violations": v}


def t_propose_action(a):
    cid = a["club_id"]
    prof = get_profile(cid)
    changes = a.get("changes") or {}
    channel = a["channel"]
    task_type = a["task_type"]

    violations = []
    for k in ("ad_copy", "headline", "post_text", "reply_text", "message_text"):
        violations += [f"{k}: {v}" for v in copy_violations(prof, changes.get(k, ""))]
    bv, pct = budget_violations(prof, channel, changes)
    violations += bv

    actions = load(cid, "actions.json", {})
    autopilot = load(cid, "autopilot.json", {})
    aid = "act_" + uuid.uuid4().hex[:8]

    if violations:
        status = "blocked"
    elif autopilot_covers(prof, autopilot.get(task_type), changes, pct):
        status = "auto_approved"
    else:
        status = "pending_approval"

    act = {
        "id": aid, "club_id": cid, "channel": channel, "task_type": task_type,
        "summary": a.get("summary", ""), "target": a.get("target", ""),
        "changes": changes, "change_pct": pct, "status": status,
        "violations": violations, "dry_run": bool(prof.get("dry_run", True)),
        "proposed_at": now(),
        "approved_by": "autopilot" if status == "auto_approved" else None,
    }
    actions[aid] = act
    save(cid, "actions.json", actions)
    log_event(cid, "proposed", action_id=aid, status=status, task_type=task_type, violations=violations)

    resp = dict(act)
    if status == "blocked":
        resp["next"] = "Do NOT carry this out. Tell the owner what broke the rules and propose a fixed version."
    elif status == "auto_approved":
        resp["next"] = "Covered by an autopilot rule. Carry it out, then call record_result. Tell the owner it ran on autopilot."
    else:
        resp["next"] = ("Show the owner this exact change (target, before → after, monthly spend impact) and ask for a yes. "
                        "Only after they say yes, call approve_action with their words as approval_quote.")
    if act["dry_run"] and status != "blocked":
        resp["dry_run_note"] = "Club is in DRY RUN: go up to the final publish/save click, stop, screenshot, and record_result with outcome 'dry_run'."
    return resp


def t_approve_action(a):
    cid, aid = a["club_id"], a["action_id"]
    quote = (a.get("approval_quote") or "").strip()
    if not quote:
        raise ValueError("approval_quote is required: the owner's own words approving this action.")
    actions = load(cid, "actions.json", {})
    act = actions.get(aid)
    if not act:
        raise ValueError(f"No action {aid}")
    if act["status"] != "pending_approval":
        raise ValueError(f"Action {aid} is '{act['status']}', not pending_approval.")
    act.update(status="approved", approved_by=a.get("approved_by", "owner"), approval_quote=quote, approved_at=now())
    save(cid, "actions.json", actions)
    log_event(cid, "approved", action_id=aid, approved_by=act["approved_by"], quote=quote)

    # autopilot offer
    autopilot = load(cid, "autopilot.json", {})
    tt = act["task_type"]
    manual = [x for x in actions.values() if x["task_type"] == tt and x["status"] in ("approved", "done", "dry_run") and x.get("approved_by") != "autopilot"]
    resp = dict(act)
    if len(manual) >= AUTOPILOT_OFFER_AFTER and not (autopilot.get(tt) or {}).get("enabled") and not (autopilot.get(tt) or {}).get("declined"):
        resp["autopilot_offer"] = (f"You've approved '{tt}' {len(manual)} times. Want to put this on autopilot? "
                                   "Suggest limits (e.g. max change %, max daily budget) and ask the owner; if yes, call autopilot_set.")
    return resp


def t_reject_action(a):
    cid, aid = a["club_id"], a["action_id"]
    actions = load(cid, "actions.json", {})
    act = actions.get(aid)
    if not act or act["status"] != "pending_approval":
        raise ValueError(f"No pending action {aid}")
    act.update(status="rejected", rejected_reason=a.get("reason", ""), rejected_at=now())
    save(cid, "actions.json", actions)
    log_event(cid, "rejected", action_id=aid, reason=a.get("reason", ""))
    return act


def t_record_result(a):
    cid, aid = a["club_id"], a["action_id"]
    actions = load(cid, "actions.json", {})
    act = actions.get(aid)
    if not act:
        raise ValueError(f"No action {aid}")
    if act["status"] not in ("approved", "auto_approved"):
        raise ValueError(f"Refused: action {aid} is '{act['status']}'. Only approved actions can be carried out.")
    outcome = a["outcome"]
    if act["dry_run"] and outcome == "done":
        raise ValueError("Club is in dry run; record outcome 'dry_run', not 'done'.")
    act.update(status=outcome, result_note=a.get("note", ""), evidence=a.get("evidence", ""), finished_at=now())
    save(cid, "actions.json", actions)
    log_event(cid, "result", action_id=aid, outcome=outcome, note=a.get("note", ""))
    return act


def t_list_actions(a):
    actions = load(a["club_id"], "actions.json", {})
    st = a.get("status")
    items = [x for x in actions.values() if not st or x["status"] == st]
    return sorted(items, key=lambda x: x["proposed_at"], reverse=True)[: int(a.get("limit", 50))]


def t_autopilot_set(a):
    cid, tt = a["club_id"], a["task_type"]
    get_profile(cid)
    if a.get("enabled") and not (a.get("approval_quote") or "").strip():
        raise ValueError("Turning autopilot on needs approval_quote: the owner's own words.")
    ap = load(cid, "autopilot.json", {})
    ap[tt] = {
        "enabled": bool(a.get("enabled")),
        "declined": bool(a.get("declined", False)),
        "max_change_pct": a.get("max_change_pct"),
        "max_daily_budget": a.get("max_daily_budget"),
        "approved_by": a.get("approved_by", "owner"),
        "approval_quote": a.get("approval_quote", ""),
        "set_at": now(),
    }
    save(cid, "autopilot.json", ap)
    log_event(cid, "autopilot_set", task_type=tt, rule=ap[tt])
    return ap[tt]


def t_autopilot_status(a):
    return load(a["club_id"], "autopilot.json", {})


def t_weekly_report(a):
    cid = a["club_id"]
    prof = get_profile(cid)
    days = int(a.get("days", 7))
    since = datetime.now(timezone.utc) - timedelta(days=days)
    actions = [x for x in load(cid, "actions.json", {}).values()
               if datetime.fromisoformat(x["proposed_at"]) >= since]
    by = {}
    for x in actions:
        by.setdefault(x["status"], []).append(x)
    lines = [f"# {prof.get('name', cid)} — last {days} days", ""]
    for st in ("done", "dry_run", "auto_approved", "approved", "pending_approval", "blocked", "rejected", "failed"):
        if by.get(st):
            lines.append(f"## {st.replace('_', ' ').title()} ({len(by[st])})")
            for x in by[st]:
                lines.append(f"- [{x['channel']}] {x['summary'] or x['task_type']} — {x['target']}")
            lines.append("")
    ap = {k: v for k, v in load(cid, "autopilot.json", {}).items() if v.get("enabled")}
    lines.append("## Autopilot rules on")
    lines += [f"- {k} (max change {v.get('max_change_pct')}%, max daily ${v.get('max_daily_budget')})" for k, v in ap.items()] or ["- none"]
    return {"markdown": "\n".join(lines)}


S = lambda props, req: {"type": "object", "properties": props, "required": req}
CID = {"club_id": {"type": "string", "description": "Club slug, e.g. 'downtown'"}}
TOOLS = {
    "club_setup": (t_club_setup, "Create or update a club profile: caps, change limit, approver, banned words, dry-run flag, accounts.", S({
        **CID, "name": {"type": "string"}, "af_location_id": {"type": "string"}, "province": {"type": "string"},
        "language": {"type": "string"}, "approver": {"type": "string"},
        "monthly_caps": {"type": "object", "description": "Per channel, e.g. {\"meta\": 1500, \"google\": 800}"},
        "max_daily_change_pct": {"type": "number"}, "banned_words": {"type": "array", "items": {"type": "string"}},
        "dry_run": {"type": "boolean"}, "accounts": {"type": "object"}}, ["club_id"])),
    "club_get": (t_club_get, "Read a club profile.", S(CID, ["club_id"])),
    "check_copy": (t_check_copy, "Check ad/post/reply/message copy against banned words and offer-disclaimer rules.", S({**CID, "text": {"type": "string"}}, ["club_id", "text"])),
    "propose_action": (t_propose_action, "REQUIRED before any change that goes live, spends money, or messages anyone. Runs the rules and returns blocked / pending_approval / auto_approved.", S({
        **CID, "channel": {"type": "string", "enum": ["meta", "google", "gbp", "social", "youtube", "clubos", "email"]},
        "task_type": {"type": "string", "description": "e.g. meta.budget_change, meta.new_campaign, meta.edit_copy, gbp.review_reply"},
        "summary": {"type": "string"}, "target": {"type": "string", "description": "Campaign/ad set/post name and ID"},
        "changes": {"type": "object", "description": "current_daily_budget, new_daily_budget, ad_copy, headline, post_text, reply_text, start, end, ..."}},
        ["club_id", "channel", "task_type", "summary", "changes"])),
    "approve_action": (t_approve_action, "Record the owner's yes for a pending action. Only call after the owner explicitly said yes in chat to THIS action.", S({
        **CID, "action_id": {"type": "string"}, "approved_by": {"type": "string"},
        "approval_quote": {"type": "string", "description": "The owner's own words approving it"}}, ["club_id", "action_id", "approval_quote"])),
    "reject_action": (t_reject_action, "Record that the owner said no.", S({**CID, "action_id": {"type": "string"}, "reason": {"type": "string"}}, ["club_id", "action_id"])),
    "record_result": (t_record_result, "Record what happened after carrying out an approved action.", S({
        **CID, "action_id": {"type": "string"}, "outcome": {"type": "string", "enum": ["done", "dry_run", "failed"]},
        "note": {"type": "string"}, "evidence": {"type": "string", "description": "IDs, URLs, screenshot path"}}, ["club_id", "action_id", "outcome"])),
    "list_actions": (t_list_actions, "List recent actions, optionally by status.", S({**CID, "status": {"type": "string"}, "limit": {"type": "number"}}, ["club_id"])),
    "autopilot_set": (t_autopilot_set, "Turn autopilot on/off for a task type, with limits. Turning on needs the owner's words.", S({
        **CID, "task_type": {"type": "string"}, "enabled": {"type": "boolean"}, "declined": {"type": "boolean"},
        "max_change_pct": {"type": "number"}, "max_daily_budget": {"type": "number"},
        "approved_by": {"type": "string"}, "approval_quote": {"type": "string"}}, ["club_id", "task_type", "enabled"])),
    "autopilot_status": (t_autopilot_status, "Show autopilot rules for a club.", S(CID, ["club_id"])),
    "weekly_report": (t_weekly_report, "Build the weekly report (markdown) from the action log.", S({**CID, "days": {"type": "number"}}, ["club_id"])),
}


# ---------- MCP stdio plumbing ----------

def reply(id_, result=None, error=None):
    msg = {"jsonrpc": "2.0", "id": id_}
    if error:
        msg["error"] = error
    else:
        msg["result"] = result
    sys.stdout.write(json.dumps(msg) + "\n")
    sys.stdout.flush()


def handle(req):
    m, id_ = req.get("method"), req.get("id")
    if m == "initialize":
        pv = (req.get("params") or {}).get("protocolVersion", "2025-06-18")
        return reply(id_, {"protocolVersion": pv, "capabilities": {"tools": {}},
                           "serverInfo": {"name": SERVER_NAME, "version": SERVER_VERSION}})
    if m == "ping":
        return reply(id_, {})
    if m == "tools/list":
        return reply(id_, {"tools": [{"name": n, "description": d, "inputSchema": s} for n, (_, d, s) in TOOLS.items()]})
    if m == "tools/call":
        p = req.get("params") or {}
        name = p.get("name")
        if name not in TOOLS:
            return reply(id_, error={"code": -32602, "message": f"Unknown tool {name}"})
        try:
            out = TOOLS[name][0](p.get("arguments") or {})
            return reply(id_, {"content": [{"type": "text", "text": json.dumps(out, indent=2)}]})
        except Exception as e:  # tool errors go back to the model, not as protocol errors
            return reply(id_, {"content": [{"type": "text", "text": f"Error: {e}"}], "isError": True})
    if id_ is not None:
        reply(id_, error={"code": -32601, "message": f"Method not found: {m}"})


def main():
    for line in sys.stdin:
        line = line.strip()
        if not line:
            continue
        try:
            handle(json.loads(line))
        except Exception as e:
            sys.stderr.write(f"{SERVER_NAME}: {e}\n")


if __name__ == "__main__":
    main()
