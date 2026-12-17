# Club dashboard page

Generated from the GitHub edition's `dashboard/index.html`; never edit by hand. `/club-dashboard` writes the block below,
exactly as it is and without the fence lines, to `index.html` next to the club's `data.json`.

````html
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Club Performance · Anytime Fitness The Grand</title>
<meta name="claude:search" content="A club performance dashboard for an Anytime Fitness franchise, by Technikolor Media. It shows new members who came from ads against a monthly goal, an ad-to-member funnel, Meta and Google ad spend against the monthly cap, missed-payment follow-ups as counts, social media and Google reviews, the current national campaign and approvals waiting. Purple and white, styled like a club portal, with charts and infographics.">
<meta name="robots" content="noindex">
<link rel="preconnect" href="https://fonts.googleapis.com">
<link href="https://fonts.googleapis.com/css2?family=Montserrat:wght@500;600;700;800;900&display=swap" rel="stylesheet">
<style>
  :root{
    --violet:#440099; --blurple:#6E38D5; --aqua:#2ED7DE; --orange:#FF7500; --red:#EF3340; --purple2:#A42AF9;
    /* chart steps validated for white (dataviz validator: lightness, chroma, CVD, contrast all pass) */
    --c-meta:#6E38D5; --c-google:#0E9EA6; --c-third:#E36A00;
    --ink:#2B1F4A; --muted:#5E5577; --line:#E6DFF5; --page:#F5F1FC; --card:#FFFFFF; --track:#ECE6F8;
    --good:#0E8A5F; --warn:#B45A00;
    --r:16px;
    font-family: Montserrat, "Century Gothic", system-ui, sans-serif;
  }
  *{box-sizing:border-box}
  body{margin:0;background:var(--page);color:var(--ink);font-size:14px;font-weight:500}
  .app{display:grid;grid-template-columns:248px 1fr;min-height:100vh}
  /* sidebar */
  aside{background:var(--violet);color:#fff;padding:22px 18px;position:sticky;top:0;height:100vh;display:flex;flex-direction:column;gap:18px}
  aside .logo{width:150px;height:auto;display:block}
  aside .by{font-size:12px;opacity:.85;margin-top:-6px}
  .clubcard{background:rgba(255,255,255,.10);border-radius:14px;padding:14px}
  .clubcard .k{font-size:10.5px;letter-spacing:.08em;text-transform:uppercase;font-weight:800;opacity:.8}
  .clubcard .v{font-size:15px;font-weight:900;text-transform:uppercase;margin-top:4px;line-height:1.25}
  nav{display:flex;flex-direction:column;gap:6px}
  nav a{color:#fff;text-decoration:none;font-weight:800;font-size:12.5px;letter-spacing:.06em;text-transform:uppercase;padding:11px 14px;border-radius:999px;display:flex;justify-content:space-between;align-items:center}
  nav a:hover{background:rgba(255,255,255,.10)}
  nav a.on{background:var(--aqua);color:var(--violet)}
  .pill{display:inline-block;border-radius:999px;padding:3px 9px;font-size:10.5px;font-weight:900;letter-spacing:.04em;text-transform:uppercase;line-height:1.4}
  .pill.orange{background:var(--orange);color:#fff}
  .pill.aqua{background:var(--aqua);color:var(--violet)}
  .pill.violet{background:var(--violet);color:#fff}
  .pill.lilac{background:var(--track);color:var(--violet)}
  aside .foot{margin-top:auto;font-size:11.5px;opacity:.8;line-height:1.5}
  /* main */
  main{padding:0 0 48px}
  .demo{background:var(--violet);color:#fff;font-size:12px;font-weight:700;padding:7px 28px}
  header{padding:26px 28px 18px;display:flex;justify-content:space-between;align-items:flex-end;gap:16px;flex-wrap:wrap;border-bottom:1px solid var(--line);background:#fff}
  .eyebrow{font-size:11.5px;font-weight:900;letter-spacing:.1em;text-transform:uppercase;color:var(--blurple)}
  h1{margin:6px 0 4px;font-size:30px;font-weight:900;text-transform:uppercase;color:var(--violet);line-height:1.05}
  h1 span{color:#0E9EA6}
  .sub{color:var(--muted);font-size:13px}
  .seg{display:flex;background:var(--track);border-radius:999px;padding:4px}
  .seg button{border:0;background:transparent;font:inherit;font-weight:800;font-size:11.5px;letter-spacing:.05em;text-transform:uppercase;color:var(--violet);padding:8px 14px;border-radius:999px;cursor:pointer}
  .seg button.on{background:var(--violet);color:#fff}
  section{padding:22px 28px 0}
  h2{font-size:13px;font-weight:900;letter-spacing:.08em;text-transform:uppercase;color:var(--violet);margin:0 0 12px;display:flex;align-items:center;gap:10px}
  h2 .src{font-weight:700;letter-spacing:0;text-transform:none;color:var(--muted);font-size:12px}
  .grid{display:grid;gap:14px}
  .g-hero{grid-template-columns:1.25fr 1fr}
  .g3{grid-template-columns:repeat(3,1fr)}
  .g4{grid-template-columns:repeat(4,1fr)}
  .g2{grid-template-columns:1.4fr 1fr}
  .card{background:var(--card);border:1px solid var(--line);border-radius:var(--r);padding:18px}
  .card h3{margin:0 0 4px;font-size:12px;font-weight:900;letter-spacing:.06em;text-transform:uppercase;color:var(--violet)}
  .card .note{color:var(--muted);font-size:12px;margin-top:8px;line-height:1.45}
  .card .upd{color:var(--muted);font-size:11px;margin-top:10px}
  .big{font-size:52px;font-weight:900;color:var(--violet);line-height:1}
  .mid{font-size:28px;font-weight:900;color:var(--ink);line-height:1.05}
  .kpi .lab{font-size:11px;font-weight:800;letter-spacing:.06em;text-transform:uppercase;color:var(--muted)}
  .delta{font-size:12px;font-weight:800;margin-top:4px}
  .delta.up{color:var(--good)} .delta.down{color:var(--warn)}
  .legend{display:flex;gap:14px;flex-wrap:wrap;font-size:12px;color:var(--muted);margin-top:10px}
  .legend i{display:inline-block;width:10px;height:10px;border-radius:3px;margin-right:6px;vertical-align:-1px}
  .hero{background:linear-gradient(135deg,var(--violet),#5A1FC0 60%,var(--blurple));color:#fff;border:0;position:relative;overflow:hidden}
  .hero h3{color:#fff;opacity:.9}
  .hero .big{color:#fff;font-size:76px}
  .hero .goal{font-weight:800;font-size:14px;opacity:.95}
  .hero .legend{color:rgba(255,255,255,.88)}
  .hero .lines{position:absolute;right:-60px;top:-40px;width:320px;opacity:.18;pointer-events:none}
  .people{display:grid;grid-template-columns:repeat(15,1fr);gap:6px;margin-top:16px;max-width:520px}
  .people svg{width:100%;height:auto;display:block}
  svg text{font-family:Montserrat,"Century Gothic",system-ui,sans-serif}
  .list{list-style:none;margin:0;padding:0}
  .list li{display:flex;justify-content:space-between;align-items:center;gap:12px;padding:11px 0;border-top:1px solid var(--line);font-size:13px}
  .list li:first-child{border-top:0}
  .list .when{color:var(--muted);font-size:11.5px;white-space:nowrap}
  .stars{color:var(--orange);font-size:20px;letter-spacing:2px}
  .tt{position:fixed;pointer-events:none;background:var(--ink);color:#fff;font-size:12px;font-weight:600;padding:8px 10px;border-radius:10px;box-shadow:0 6px 20px rgba(43,31,74,.25);opacity:0;transition:opacity .08s;z-index:10;line-height:1.45;max-width:240px}
  .tt b{font-weight:900}
  details.tbl{margin-top:10px;font-size:12px;color:var(--muted)}
  details.tbl summary{cursor:pointer;font-weight:800;color:var(--blurple)}
  details.tbl table{border-collapse:collapse;margin-top:8px;width:100%}
  details.tbl td,details.tbl th{border-top:1px solid var(--line);padding:5px 6px;text-align:right}
  details.tbl td:first-child,details.tbl th:first-child{text-align:left}
  .tagline{padding:26px 28px 0;font-weight:900;text-transform:uppercase;color:var(--violet);font-size:13px;letter-spacing:.06em}
  @media (max-width:1100px){.g4{grid-template-columns:repeat(2,1fr)}.g-hero,.g2,.g3{grid-template-columns:1fr}}
  @media (max-width:760px){.app{grid-template-columns:1fr}aside{position:static;height:auto}nav{flex-direction:row;flex-wrap:wrap}}
</style>
</head>
<body>
<div class="app">
  <aside>
    <img class="logo" src="af-logo-white.png" alt="Anytime Fitness">
    <div class="by">Club dashboard by Technikolor Media</div>
    <div class="clubcard"><div class="k">Your club</div><div class="v" id="clubName"></div></div>
    <nav>
      <a href="#overview" class="on">Overview</a>
      <a href="#ads">Ads</a>
      <a href="#members">Members &amp; billing</a>
      <a href="#social">Social</a>
      <a href="#corporate">From corporate</a>
      <a href="#team">Your team</a>
      <a href="#approvals">Approvals <span class="pill orange" id="apprCount"></span></a>
    </nav>
    <div class="foot" id="updated"></div>
  </aside>

  <main>
    <div class="demo" id="demoBar"></div>
    <header>
      <div>
        <div class="eyebrow">Your club's performance</div>
        <h1 id="title"></h1>
        <div class="sub" id="period"></div>
      </div>
      <div class="seg" role="group" aria-label="Period">
        <button class="on" type="button">This month</button>
        <button type="button" disabled title="Fills in once your agents have a full month">Last month</button>
      </div>
    </header>

    <!-- OVERVIEW -->
    <section id="overview">
      <div class="grid g-hero">
        <div class="card hero" id="heroCard">
          <svg class="lines" viewBox="0 0 320 320" aria-hidden="true"><g fill="none" stroke="#2ED7DE" stroke-width="10" stroke-linecap="round"><path d="M10 300 C 120 220, 180 120, 310 20"/><path d="M40 310 C 150 230, 210 130, 330 40"/><path d="M70 320 C 180 240, 240 140, 340 60"/></g></svg>
          <h3>New members from ads</h3>
          <div style="display:flex;align-items:flex-end;gap:16px;flex-wrap:wrap">
            <div class="big" id="heroNum"></div>
            <div class="goal" id="heroGoal" style="padding-bottom:12px"></div>
          </div>
          <div class="people" id="people" aria-hidden="true"></div>
          <div class="legend" id="heroLegend"></div>
        </div>
        <div class="card" id="funnelCard">
          <h3>From ad to member</h3>
          <div class="note" style="margin-top:0">Every step this month, across Meta and Google.</div>
          <svg id="funnel" viewBox="0 0 420 250" role="img" aria-label="Funnel from ad clicks to new members" style="width:100%;margin-top:6px"></svg>
        </div>
      </div>
      <div class="grid g4" style="margin-top:14px" id="kpis"></div>
    </section>

    <!-- ADS -->
    <section id="ads">
      <h2>Ads <span class="src" id="adsSrc"></span></h2>
      <div class="grid g2">
        <div class="card">
          <h3>Leads per day</h3>
          <svg id="leadsChart" viewBox="0 0 640 240" role="img" aria-label="Leads per day by channel" style="width:100%"></svg>
          <div class="legend"><span><i style="background:var(--c-meta)"></i>Meta (Facebook + Instagram)</span><span><i style="background:var(--c-google)"></i>Google Ads</span></div>
          <details class="tbl"><summary>Show the numbers</summary><table id="leadsTable"></table></details>
        </div>
        <div class="card">
          <h3>Spend vs monthly cap</h3>
          <div style="display:flex;gap:10px;justify-content:space-around;flex-wrap:wrap" id="gauges"></div>
          <div class="note" id="paceNote"></div>
        </div>
      </div>
    </section>

    <!-- MEMBERS -->
    <section id="members">
      <h2>Members &amp; billing <span class="src">Club OS · ABC · counts only, no names</span></h2>
      <div class="grid g2">
        <div class="card">
          <h3>Missed payments this month</h3>
          <div style="display:flex;gap:28px;align-items:flex-end;flex-wrap:wrap;margin-top:8px">
            <div class="kpi"><div class="lab">Members overdue</div><div class="mid" id="odCount"></div></div>
            <div class="kpi"><div class="lab">Amount overdue</div><div class="mid" id="odAmount"></div></div>
            <div class="kpi"><div class="lab">Recovered</div><div class="mid" id="odRecovered" style="color:var(--good)"></div></div>
          </div>
          <svg id="billingBar" viewBox="0 0 600 70" role="img" aria-label="Where overdue members stand" style="width:100%;margin-top:14px"></svg>
          <div class="legend" id="billingLegend"></div>
          <div class="note">The Club OS agent drafts each reminder; nothing is sent without your OK.</div>
        </div>
        <div class="card">
          <h3>Leads &amp; tours</h3>
          <div class="grid" style="grid-template-columns:1fr 1fr;gap:14px;margin-top:8px" id="leadTiles"></div>
        </div>
      </div>
    </section>

    <!-- SOCIAL -->
    <section id="social">
      <h2>Social <span class="src">Facebook · Instagram · YouTube · Google</span></h2>
      <div class="grid g4" id="socialCards"></div>
    </section>

    <!-- CORPORATE -->
    <section id="corporate">
      <h2>From corporate <span class="src">AF dashboard · Digital Stack</span></h2>
      <div class="grid g2">
        <div class="card">
          <h3 id="campName"></h3>
          <div class="note" id="campOffer" style="margin-top:2px"></div>
          <svg id="campTimeline" viewBox="0 0 600 84" role="img" aria-label="National campaign dates" style="width:100%;margin-top:10px"></svg>
          <ul class="list" id="deadlines" style="margin-top:6px"></ul>
        </div>
        <div class="card">
          <h3>Latest updates</h3>
          <ul class="list" id="updates"></ul>
        </div>
      </div>
    </section>

    <!-- TEAM -->
    <section id="team">
      <h2>Your marketing team <span class="src">8 agents · you approve every change</span></h2>
      <div class="grid g4" id="teamCards"></div>
    </section>

    <!-- APPROVALS -->
    <section id="approvals">
      <h2>Waiting for your OK</h2>
      <div class="card"><ul class="list" id="approvalList"></ul></div>
    </section>

    <div class="tagline" id="signoff"></div>
  </main>
</div>
<div class="tt" id="tt" role="tooltip"></div>

<!-- The agents replace this block every morning. -->
<script id="dashboard-data" type="application/json">
{
  "sample": true,
  "club": {
    "name": "Anytime Fitness The Grand",
    "short": "The Grand",
    "place": "Surrey, BC"
  },
  "updated": "2026-12-17T07:00:00",
  "period": {
    "label": "December 2026, to date",
    "start": "2026-12-01",
    "today": "2026-12-17",
    "days_in_month": 31
  },
  "new_members": {
    "from_ads": 23,
    "goal": 30,
    "meta": 15,
    "google": 8,
    "other_joins": 11,
    "last_month_from_ads": 18
  },
  "funnel": [
    {
      "step": "Ad clicks",
      "value": 3920
    },
    {
      "step": "Leads",
      "value": 212
    },
    {
      "step": "Tours booked",
      "value": 61
    },
    {
      "step": "New members",
      "value": 23
    }
  ],
  "ads": {
    "meta": {
      "spend": 860,
      "cap": 1500,
      "leads": 148,
      "max_daily": 140
    },
    "google": {
      "spend": 380,
      "cap": 800,
      "leads": 64
    },
    "daily_leads": {
      "meta": [
        6,
        7,
        5,
        9,
        8,
        11,
        9,
        7,
        10,
        12,
        8,
        9,
        11,
        10,
        9,
        8,
        9
      ],
      "google": [
        3,
        4,
        2,
        5,
        3,
        4,
        4,
        3,
        5,
        4,
        3,
        4,
        5,
        4,
        3,
        4,
        4
      ]
    }
  },
  "billing": {
    "overdue_members": 14,
    "overdue_amount": 2180,
    "recovered_members": 5,
    "recovered_amount": 940,
    "contacted_waiting": 4,
    "not_contacted": 5
  },
  "leads": {
    "uncontacted": 6,
    "tours_next_7_days": 12,
    "tour_show_rate": 0.72,
    "close_rate": 0.38
  },
  "social": [
    {
      "name": "Facebook",
      "followers": 2840,
      "change": 46,
      "reach_label": "Reach, last 7 days",
      "reach": 9200,
      "weekly": [
        6100,
        6800,
        7200,
        6900,
        7900,
        8300,
        8800,
        9200
      ]
    },
    {
      "name": "Instagram",
      "followers": 1960,
      "change": 71,
      "reach_label": "Reach, last 7 days",
      "reach": 6450,
      "weekly": [
        3900,
        4200,
        4700,
        5100,
        5000,
        5600,
        6100,
        6450
      ]
    },
    {
      "name": "YouTube",
      "followers": 214,
      "change": 5,
      "reach_label": "Views, last 7 days",
      "reach": 1120,
      "weekly": [
        640,
        700,
        820,
        760,
        900,
        980,
        1050,
        1120
      ]
    },
    {
      "name": "Google",
      "rating": 4.7,
      "reviews": 128,
      "unanswered": 2,
      "calls": 38,
      "directions": 64
    }
  ],
  "corporate": {
    "campaign": {
      "name": "National holiday campaign",
      "start": "2026-12-01",
      "end": "2026-12-24",
      "offer": "Local offer: Join for $1. Conditions apply."
    },
    "deadlines": [
      {
        "what": "January campaign creatives in Digital Stack",
        "when": "2026-12-22"
      },
      {
        "what": "Q1 local marketing plan due",
        "when": "2027-01-05"
      }
    ],
    "updates": [
      {
        "what": "New January campaign brief posted on the AF dashboard",
        "when": "2026-12-15"
      },
      {
        "what": "Holiday hours reminder for club websites",
        "when": "2026-12-12"
      },
      {
        "what": "Updated social media calendar for January",
        "when": "2026-12-10"
      }
    ]
  },
  "approvals": [
    {
      "what": "Raise Meta daily budget $45 → $54 (Join for $1)",
      "agent": "Meta Ads"
    },
    {
      "what": "Payment reminder email to 5 overdue members",
      "agent": "Club OS"
    },
    {
      "what": "Reply to 2 new Google reviews",
      "agent": "Business Profile"
    }
  ],
  "sources": {
    "ads": {
      "from": "Meta Ads Manager · Google Ads",
      "read_at": "2026-12-17T07:02:00"
    },
    "members": {
      "from": "Club OS · ABC · counts only, no names",
      "read_at": "2026-12-17T07:06:00"
    },
    "social": {
      "from": "Facebook · Instagram · YouTube · Google",
      "read_at": "2026-12-17T07:09:00"
    },
    "corporate": {
      "from": "AF dashboard · Digital Stack",
      "read_at": "2026-12-17T07:11:00"
    }
  },
  "team": [
    {
      "name": "AF Dashboard",
      "initials": "DB",
      "color": "#440099",
      "does": "Reads corporate updates and the national campaign, keeps the campaign brief.",
      "last_run": "Today 7:11 a.m.",
      "status": "done",
      "status_label": "Done"
    },
    {
      "name": "AF Digital Stack",
      "initials": "DS",
      "color": "#6E38D5",
      "does": "Finds approved campaign creatives and localizes them for the club.",
      "last_run": "Today 7:12 a.m.",
      "status": "done",
      "status_label": "Done"
    },
    {
      "name": "AF Club OS",
      "initials": "CO",
      "color": "#0E9EA6",
      "does": "Leads, tours and missed payments; drafts reminders for your OK.",
      "last_run": "Today 7:06 a.m.",
      "status": "waiting",
      "status_label": "Needs your OK"
    },
    {
      "name": "AF Meta Ads",
      "initials": "MA",
      "color": "#6E38D5",
      "does": "Facebook and Instagram ads inside your monthly cap.",
      "last_run": "Today 7:02 a.m.",
      "status": "waiting",
      "status_label": "Needs your OK"
    },
    {
      "name": "AF Google Ads",
      "initials": "GA",
      "color": "#0E9EA6",
      "does": "Search ads; blocks junk searches every week.",
      "last_run": "Today 7:03 a.m.",
      "status": "done",
      "status_label": "Done"
    },
    {
      "name": "AF YouTube",
      "initials": "YT",
      "color": "#E36A00",
      "does": "Channel checks, uploads (private first) and comment replies.",
      "last_run": "Today 7:08 a.m.",
      "status": "done",
      "status_label": "Done"
    },
    {
      "name": "AF Business Profile",
      "initials": "GB",
      "color": "#0E9EA6",
      "does": "Google rating, reviews and calls; drafts review replies.",
      "last_run": "Today 7:09 a.m.",
      "status": "waiting",
      "status_label": "Needs your OK"
    },
    {
      "name": "AF Social",
      "initials": "SO",
      "color": "#440099",
      "does": "Weekly feed plan for Facebook, Instagram, Google and YouTube.",
      "last_run": "Today 7:10 a.m.",
      "status": "done",
      "status_label": "Done"
    }
  ]
}
</script>
<script>
async function boot() {
  let data = null;
  try { const r = await fetch('data.json', {cache: 'no-store'}); if (r.ok) data = await r.json(); } catch (e) { /* local file: use the embedded block */ }
  if (!data) data = JSON.parse(document.getElementById('dashboard-data').textContent);
  render(data);
}
function render(D) {
const done = new Set();
function missing(target, who) {
  if (done.has(target)) return; done.add(target);
  const t = document.getElementById(target); if (!t) return;
  const msg = '<h3>Not read yet</h3><div class="note">' + who.charAt(0).toUpperCase() + who.slice(1) + ' fill this in on the next refresh. Run /club-dashboard in Claude to refresh now.</div>';
  if (t.tagName === 'SECTION') {
    const h = t.querySelector('h2'); t.innerHTML = ''; if (h) t.appendChild(h);
    const c = document.createElement('div'); c.className = 'card'; c.dataset.missing = '1'; c.innerHTML = msg; t.appendChild(c);
  } else if (t.classList.contains('card')) {
    t.classList.remove('hero'); t.dataset.missing = '1'; t.innerHTML = msg;
  } else {
    t.innerHTML = '<div class="card" data-missing="1" style="grid-column:1/-1">' + msg + '</div>';
  }
}
const nm = D.new_members || {};
function safe(sec, who, fn) { if (done.has(sec)) return; try { fn(); } catch (e) { console.warn('dashboard section', sec, e); missing(sec, who); } }

const css = (v) => getComputedStyle(document.documentElement).getPropertyValue(v).trim();
const C = {meta: css('--c-meta'), google: css('--c-google'), third: css('--c-third'), track: css('--track'), ink: css('--ink'), muted: css('--muted'), line: css('--line'), violet: css('--violet'), aqua: css('--aqua'), good: css('--good')};
const fmt = (n) => Number(n).toLocaleString('en-CA');
const money = (n) => '$' + Number(n).toLocaleString('en-CA', {maximumFractionDigits: 0});
const $ = (id) => document.getElementById(id);
const NS = 'http://www.w3.org/2000/svg';
const el = (tag, attrs = {}, parent) => { const e = document.createElementNS(NS, tag); for (const k in attrs) e.setAttribute(k, attrs[k]); if (parent) parent.appendChild(e); return e; };
const dateFmt = (s) => new Date(s + 'T12:00:00').toLocaleDateString('en-CA', {month: 'short', day: 'numeric'});

// tooltip
const tt = $('tt');
const showTip = (html, ev) => { tt.innerHTML = html; tt.style.opacity = 1; moveTip(ev); };
const moveTip = (ev) => { const x = ev.clientX + 14, y = ev.clientY + 14; tt.style.left = Math.min(x, innerWidth - 260) + 'px'; tt.style.top = Math.min(y, innerHeight - 80) + 'px'; };
const hideTip = () => { tt.style.opacity = 0; };
const tip = (node, html) => { node.addEventListener('mouseenter', (e) => showTip(html, e)); node.addEventListener('mousemove', moveTip); node.addEventListener('mouseleave', hideTip); };

// where each section's numbers came from, and when they were read
Object.entries(D.sources || {}).forEach(([sec, v]) => {
  const h = document.querySelector('#' + sec + ' h2 .src'); if (!h || !v) return;
  const t = v.read_at ? new Date(v.read_at).toLocaleString('en-CA', {month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit'}) : '';
  h.textContent = v.from + (t ? ' · read ' + t : '');
});

// header + sidebar
$('clubName').innerHTML = D.club.name.replace('Anytime Fitness ', 'Anytime Fitness<br>') + '<br><span style="font-weight:700;opacity:.8;font-size:12px;text-transform:none">' + D.club.place + '</span>';
$('title').innerHTML = D.club.short + ' <span>performance</span>';
$('period').textContent = D.period.label;
const upd = new Date(D.updated);
$('updated').innerHTML = 'Updated by your agents<br><b>' + upd.toLocaleDateString('en-CA', {weekday: 'short', month: 'short', day: 'numeric'}) + ', ' + upd.toLocaleTimeString('en-CA', {hour: 'numeric', minute: '2-digit'}) + '</b>';
$('demoBar').textContent = D.sample ? 'Demo preview: every number on this page is sample data. Your agents fill in the real numbers each morning.' : 'Numbers read by your agents from your club’s own accounts.';
if (!D.sample) $('demoBar').style.display = 'none';
$('apprCount').textContent = (D.approvals || []).length || ''; if (!(D.approvals || []).length) $('apprCount').style.display = 'none';

// hero: pictogram of members vs goal
safe('heroCard', 'the Club OS, Meta Ads and Google Ads agents', () => {
if (!D.new_members) throw new Error('no new_members');
$('heroNum').textContent = nm.from_ads;
$('heroGoal').innerHTML = 'of ' + nm.goal + ' goal<br>' + Math.round(nm.from_ads / nm.goal * 100) + '% there · ' + (nm.from_ads - nm.last_month_from_ads >= 0 ? '+' : '') + (nm.from_ads - nm.last_month_from_ads) + ' vs last month';
const people = $('people');
const slots = Math.max(nm.goal, nm.from_ads);
for (let i = 0; i < slots; i++) {
  const color = i < nm.meta ? '#FFFFFF' : i < nm.meta + nm.google ? C.aqua : 'rgba(255,255,255,.22)';
  const s = el('svg', {viewBox: '0 0 20 28'});
  el('circle', {cx: 10, cy: 5, r: 4.2, fill: color}, s);
  el('path', {d: 'M3 27 V15 a7 7 0 0 1 14 0 V27 Z', fill: color}, s);
  people.appendChild(s);
}
$('heroLegend').innerHTML = '<span><i style="background:#fff"></i>From Meta: ' + nm.meta + '</span><span><i style="background:' + C.aqua + '"></i>From Google: ' + nm.google + '</span><span><i style="background:rgba(255,255,255,.22)"></i>To reach goal: ' + Math.max(0, nm.goal - nm.from_ads) + '</span>';

});

// funnel
safe('funnelCard', 'the Meta Ads, Google Ads and Club OS agents', () => {
  // Horizontal funnel: step name on the left, bar length on a square-root scale (so the small
  // last steps stay visible), the true count at the bar's end, and each step's conversion below it.
  const svg = $('funnel'), W = 420, L = 112, maxW = W - L - 58, rowH = 34, pitch = 60;
  const steps = D.funnel; const max = steps[0].value;
  const fills = ['#D9CCF4', '#B79CEC', '#8E64E0', C.meta];
  steps.forEach((s, i) => {
    const w = Math.max(16, maxW * Math.sqrt(s.value / max));
    const y = i * pitch + 6;
    el('text', {x: 0, y: y + rowH / 2 + 4, 'font-size': 11, 'font-weight': 800, 'letter-spacing': '.05em', fill: C.violet}, svg).textContent = s.step.toUpperCase();
    const r = el('rect', {x: L, y, width: w, height: rowH, rx: 4, fill: fills[i]}, svg);
    el('text', {x: L + w + 8, y: y + rowH / 2 + 6, 'font-size': 17, 'font-weight': 900, fill: C.ink}, svg).textContent = fmt(s.value);
    const conv = i > 0 ? Math.round(s.value / steps[i - 1].value * 1000) / 10 : null;
    tip(r, '<b>' + s.step + ': ' + fmt(s.value) + '</b>' + (conv !== null ? '<br>' + conv + '% of ' + steps[i - 1].step.toLowerCase() : ''));
    if (i < steps.length - 1) {
      const next = Math.round(steps[i + 1].value / s.value * 1000) / 10;
      el('text', {x: L, y: y + rowH + 16, 'font-size': 11, 'font-weight': 700, fill: C.muted}, svg).textContent = '↓ ' + next + '% became ' + steps[i + 1].step.toLowerCase();
    }
  });
});

// KPI tiles
safe('kpis', 'the Meta Ads, Google Ads and Club OS agents', () => {
  const a = D.ads, spend = a.meta.spend + a.google.spend, leads = a.meta.leads + a.google.leads;
  const tiles = [
    {lab: 'Cost per new member', val: money(spend / nm.from_ads), d: 'Ad spend ÷ members from ads'},
    {lab: 'Cost per lead', val: '$' + (spend / leads).toFixed(2), d: fmt(leads) + ' leads from ' + money(spend)},
    {lab: 'All new members', val: fmt(nm.from_ads + nm.other_joins), d: nm.other_joins + ' from walk-ins, referrals and the website'},
    {lab: 'Waiting for your OK', val: D.approvals.length, d: 'Open Approvals to review', orange: true}
  ];
  $('kpis').innerHTML = tiles.map(t => '<div class="card kpi"><div class="lab">' + t.lab + '</div><div class="mid" style="margin-top:6px' + (t.orange ? ';color:var(--orange)' : '') + '">' + t.val + '</div><div class="note">' + t.d + '</div></div>').join('');
});

// leads per day line chart, one axis
safe('ads', 'the Meta Ads and Google Ads agents', () => {
  const svg = $('leadsChart'), W = 640, H = 240, L = 34, R = 16, T = 14, B = 28;
  const m = D.ads.daily_leads.meta, g = D.ads.daily_leads.google, n = m.length;
  const max = Math.ceil(Math.max(...m, ...g) / 4) * 4;
  const x = (i) => L + i * (W - L - R) / (n - 1), y = (v) => T + (H - T - B) * (1 - v / max);
  for (let v = 0; v <= max; v += max / 4) {
    el('line', {x1: L, x2: W - R, y1: y(v), y2: y(v), stroke: C.line, 'stroke-width': 1}, svg);
    el('text', {x: L - 8, y: y(v) + 4, 'text-anchor': 'end', 'font-size': 10.5, fill: C.muted}, svg).textContent = v;
  }
  const start = new Date(D.period.start + 'T12:00:00');
  const day = (i) => { const d = new Date(start); d.setDate(d.getDate() + i); return d; };
  [0, Math.floor((n - 1) / 2), n - 1].forEach(i => el('text', {x: x(i), y: H - 8, 'text-anchor': 'middle', 'font-size': 10.5, fill: C.muted}, svg).textContent = day(i).toLocaleDateString('en-CA', {month: 'short', day: 'numeric'}));
  const path = (arr) => arr.map((v, i) => (i ? 'L' : 'M') + x(i).toFixed(1) + ' ' + y(v).toFixed(1)).join(' ');
  el('path', {d: path(m), fill: 'none', stroke: C.meta, 'stroke-width': 2, 'stroke-linejoin': 'round', 'stroke-linecap': 'round'}, svg);
  el('path', {d: path(g), fill: 'none', stroke: C.google, 'stroke-width': 2, 'stroke-linejoin': 'round', 'stroke-linecap': 'round'}, svg);
  // end labels
  el('text', {x: x(n - 1) - 4, y: y(m[n - 1]) - 8, 'text-anchor': 'end', 'font-size': 11, 'font-weight': 800, fill: C.ink}, svg).textContent = 'Meta ' + m[n - 1];
  el('text', {x: x(n - 1) - 4, y: y(g[n - 1]) + 16, 'text-anchor': 'end', 'font-size': 11, 'font-weight': 800, fill: C.ink}, svg).textContent = 'Google ' + g[n - 1];
  // crosshair
  const cross = el('line', {y1: T, y2: H - B, stroke: C.muted, 'stroke-width': 1, 'stroke-dasharray': '3 3', opacity: 0}, svg);
  const dm = el('circle', {r: 5, fill: C.meta, stroke: '#fff', 'stroke-width': 2, opacity: 0}, svg);
  const dg = el('circle', {r: 5, fill: C.google, stroke: '#fff', 'stroke-width': 2, opacity: 0}, svg);
  const hit = el('rect', {x: L, y: T, width: W - L - R, height: H - T - B, fill: 'transparent'}, svg);
  hit.addEventListener('mousemove', (e) => {
    const pt = svg.createSVGPoint(); pt.x = e.clientX; pt.y = e.clientY; const p = pt.matrixTransform(svg.getScreenCTM().inverse());
    const i = Math.max(0, Math.min(n - 1, Math.round((p.x - L) / ((W - L - R) / (n - 1)))));
    [cross, dm, dg].forEach(z => z.setAttribute('opacity', 1));
    cross.setAttribute('x1', x(i)); cross.setAttribute('x2', x(i));
    dm.setAttribute('cx', x(i)); dm.setAttribute('cy', y(m[i])); dg.setAttribute('cx', x(i)); dg.setAttribute('cy', y(g[i]));
    showTip('<b>' + day(i).toLocaleDateString('en-CA', {weekday: 'short', month: 'short', day: 'numeric'}) + '</b><br>Meta: ' + m[i] + ' leads<br>Google: ' + g[i] + ' leads', e);
  });
  hit.addEventListener('mouseleave', () => { [cross, dm, dg].forEach(z => z.setAttribute('opacity', 0)); hideTip(); });
  $('leadsTable').innerHTML = '<tr><th>Day</th><th>Meta</th><th>Google</th></tr>' + m.map((v, i) => '<tr><td>' + day(i).toLocaleDateString('en-CA', {month: 'short', day: 'numeric'}) + '</td><td>' + v + '</td><td>' + g[i] + '</td></tr>').join('');
});

// spend vs cap gauges (one ring each, its own scale)
safe('ads', 'the Meta Ads and Google Ads agents', () => {
  const box = $('gauges');
  const p = D.period, elapsed = (new Date(p.today) - new Date(p.start)) / 864e5 + 1, frac = elapsed / p.days_in_month;
  [['Meta', D.ads.meta, C.meta], ['Google', D.ads.google, C.google]].forEach(([name, a, color]) => {
    const pct = a.spend / a.cap, projected = a.spend / frac;
    const s = el('svg', {viewBox: '0 0 160 170', width: 170, role: 'img', 'aria-label': name + ' spend ' + money(a.spend) + ' of ' + money(a.cap)});
    const cx = 80, cy = 78, r = 58, circ = 2 * Math.PI * r;
    el('circle', {cx, cy, r, fill: 'none', stroke: C.track, 'stroke-width': 14}, s);
    const arc = el('circle', {cx, cy, r, fill: 'none', stroke: color, 'stroke-width': 14, 'stroke-linecap': 'round', 'stroke-dasharray': (circ * Math.min(pct, 1)) + ' ' + circ, transform: 'rotate(-90 ' + cx + ' ' + cy + ')'}, s);
    // pace tick: where spend should be today
    const ang = (-90 + 360 * frac) * Math.PI / 180;
    el('line', {x1: cx + (r - 11) * Math.cos(ang), y1: cy + (r - 11) * Math.sin(ang), x2: cx + (r + 11) * Math.cos(ang), y2: cy + (r + 11) * Math.sin(ang), stroke: C.ink, 'stroke-width': 2.5, 'stroke-linecap': 'round'}, s);
    el('text', {x: cx, y: cy - 2, 'text-anchor': 'middle', 'font-size': 22, 'font-weight': 900, fill: C.ink}, s).textContent = money(a.spend);
    el('text', {x: cx, y: cy + 16, 'text-anchor': 'middle', 'font-size': 11, 'font-weight': 700, fill: C.muted}, s).textContent = 'of ' + money(a.cap) + ' cap';
    el('text', {x: cx, y: 160, 'text-anchor': 'middle', 'font-size': 12, 'font-weight': 900, fill: C.violet, 'letter-spacing': '.06em'}, s).textContent = name.toUpperCase();
    tip(arc, '<b>' + name + ': ' + money(a.spend) + ' spent</b><br>' + Math.round(pct * 100) + '% of the ' + money(a.cap) + ' cap<br>On pace for ' + money(projected) + ' this month<br>Black tick = where spend should be today');
    box.appendChild(s);
  });
  const tot = D.ads.meta.spend + D.ads.google.spend, cap = D.ads.meta.cap + D.ads.google.cap, proj = tot / frac;
  $('paceNote').innerHTML = 'On pace for <b>' + money(proj) + '</b> of ' + money(cap) + ' this month. The black tick shows where spend should be today.' + (D.ads.meta.max_daily ? ' Meta may spend up to ' + money(D.ads.meta.max_daily) + ' on a single day.' : '');
});

// billing
safe('members', 'the Club OS agent', () => {
  const b = D.billing;
  $('odCount').textContent = b.overdue_members; $('odAmount').textContent = money(b.overdue_amount); $('odRecovered').textContent = money(b.recovered_amount);
  const segs = [['Recovered', b.recovered_members, C.good], ['Contacted, waiting', b.contacted_waiting, C.meta], ['Not contacted yet', b.not_contacted, C.third]];
  const total = segs.reduce((s, x) => s + x[1], 0), svg = $('billingBar'), W = 600, gap = 2;
  let x = 0;
  segs.forEach(([name, v, color], i) => {
    const w = (W - gap * (segs.length - 1)) * v / total;
    const r = el('rect', {x, y: 8, width: w, height: 30, rx: 4, fill: color}, svg);
    el('text', {x: x + 10, y: 28, 'font-size': 13, 'font-weight': 900, fill: '#fff'}, svg).textContent = v;
    tip(r, '<b>' + name + ': ' + v + ' members</b><br>' + Math.round(v / total * 100) + '% of overdue');
    x += w + gap;
  });
  el('text', {x: 0, y: 60, 'font-size': 11, fill: C.muted}, svg).textContent = total + ' members overdue this month';
  $('billingLegend').innerHTML = segs.map(([n, v, c]) => '<span><i style="background:' + c + '"></i>' + n + ' (' + v + ')</span>').join('');
  const l = D.leads;
  $('leadTiles').innerHTML = [
    ['Leads not contacted', l.uncontacted, 'Club OS agent can draft the follow-ups', true],
    ['Tours, next 7 days', l.tours_next_7_days, 'Booked in Club OS'],
    ['Tour show rate', Math.round(l.tour_show_rate * 100) + '%', 'Tours that showed up'],
    ['Tour to member', Math.round(l.close_rate * 100) + '%', 'Tours that joined']
  ].map(([lab, v, d, warn]) => '<div class="kpi"><div class="lab">' + lab + '</div><div class="mid" style="margin-top:6px' + (warn ? ';color:var(--orange)' : '') + '">' + v + '</div><div class="note">' + d + '</div></div>').join('');
});

// social cards with sparklines
safe('social', 'the Social, YouTube and Business Profile agents', () => {
  const box = $('socialCards');
  D.social.forEach(s => {
    const c = document.createElement('div'); c.className = 'card';
    if (s.rating !== undefined) {
      const full = Math.round(s.rating);
      c.innerHTML = '<h3>' + s.name + ' Business Profile</h3><div style="display:flex;align-items:baseline;gap:10px;margin-top:6px"><div class="mid">' + s.rating.toFixed(1) + '</div><div class="stars" aria-label="' + s.rating + ' out of 5">' + '★'.repeat(full) + '<span style="color:var(--track)">' + '★'.repeat(5 - full) + '</span></div></div><div class="note">' + fmt(s.reviews) + ' reviews · ' + fmt(s.calls) + ' calls · ' + fmt(s.directions) + ' direction requests, last 28 days</div>' + (s.unanswered ? '<div style="margin-top:10px"><span class="pill orange">' + s.unanswered + ' reviews need a reply</span></div>' : '');
    } else {
      c.innerHTML = '<h3>' + s.name + '</h3><div class="kpi"><div class="mid" style="margin-top:6px">' + fmt(s.followers) + '</div><div class="lab" style="margin-top:2px">' + (s.name === 'YouTube' ? 'Subscribers' : 'Followers') + '</div><div class="delta ' + (s.change >= 0 ? 'up' : 'down') + '">' + (s.change >= 0 ? '▲ +' : '▼ ') + fmt(s.change) + ' this month</div></div>';
      const sv = el('svg', {viewBox: '0 0 220 56', style: 'width:100%;margin-top:10px', role: 'img', 'aria-label': s.reach_label + ' trend'});
      const w = s.weekly, mx = Math.max(...w), mn = Math.min(...w), px = (i) => 4 + i * 212 / (w.length - 1), py = (v) => 50 - 42 * (v - mn) / ((mx - mn) || 1);
      el('path', {d: w.map((v, i) => (i ? 'L' : 'M') + px(i) + ' ' + py(v)).join(' ') + ' L ' + px(w.length - 1) + ' 54 L 4 54 Z', fill: C.meta, opacity: .10}, sv);
      el('path', {d: w.map((v, i) => (i ? 'L' : 'M') + px(i) + ' ' + py(v)).join(' '), fill: 'none', stroke: C.meta, 'stroke-width': 2, 'stroke-linejoin': 'round'}, sv);
      w.forEach((v, i) => { const h = el('circle', {cx: px(i), cy: py(v), r: 9, fill: 'transparent'}, sv); tip(h, '<b>' + s.name + '</b><br>Week ' + (i + 1) + ' of 8: ' + fmt(v)); });
      el('circle', {cx: px(w.length - 1), cy: py(w[w.length - 1]), r: 4, fill: C.meta, stroke: '#fff', 'stroke-width': 2}, sv);
      c.appendChild(sv);
      const n = document.createElement('div'); n.className = 'note'; n.innerHTML = s.reach_label + ': <b>' + fmt(s.reach) + '</b> · 8-week trend'; c.appendChild(n);
    }
    box.appendChild(c);
  });
});

// corporate: campaign timeline + deadlines + updates
safe('corporate', 'the AF Dashboard and Digital Stack agents', () => {
  const cp = D.corporate.campaign, svg = $('campTimeline'), W = 600;
  $('campName').textContent = cp.name; $('campOffer').textContent = cp.offer;
  const mStart = new Date(D.period.start + 'T12:00:00'), mEnd = new Date(mStart); mEnd.setMonth(mEnd.getMonth() + 1); mEnd.setDate(0);
  const span = (mEnd - mStart) / 864e5 + 1, x = (d) => 8 + (W - 16) * (((new Date(d + 'T12:00:00') - mStart) / 864e5) / span);
  el('rect', {x: 8, y: 30, width: W - 16, height: 14, rx: 7, fill: C.track}, svg);
  const bar = el('rect', {x: x(cp.start), y: 30, width: x(cp.end) - x(cp.start), height: 14, rx: 7, fill: C.meta}, svg);
  tip(bar, '<b>' + cp.name + '</b><br>' + dateFmt(cp.start) + ' – ' + dateFmt(cp.end));
  const tx = x(D.period.today);
  el('line', {x1: tx, x2: tx, y1: 20, y2: 54, stroke: C.ink, 'stroke-width': 2}, svg);
  el('text', {x: tx, y: 14, 'text-anchor': 'middle', 'font-size': 11, 'font-weight': 900, fill: C.ink}, svg).textContent = 'TODAY';
  el('text', {x: x(cp.start), y: 70, 'font-size': 11, fill: C.muted}, svg).textContent = dateFmt(cp.start);
  el('text', {x: x(cp.end), y: 70, 'text-anchor': 'end', 'font-size': 11, fill: C.muted}, svg).textContent = 'Ends ' + dateFmt(cp.end);
  const daysLeft = Math.round((new Date(cp.end) - new Date(D.period.today)) / 864e5);
  $('deadlines').innerHTML = '<li><span><b>' + daysLeft + ' days left</b> in the national campaign</span><span class="pill aqua">Live</span></li>' + D.corporate.deadlines.map(d => '<li><span>' + d.what + '</span><span class="pill lilac">Due ' + dateFmt(d.when) + '</span></li>').join('');
  $('updates').innerHTML = D.corporate.updates.map(u => '<li><span>' + u.what + '</span><span class="when">' + dateFmt(u.when) + '</span></li>').join('');
});

$('signoff').innerHTML = 'Every new member started with one step. Keep them coming, ' + D.club.short + '. <span style="color:#0E9EA6">That’s Real AF.</span>';

// team: one card per agent, like the customer portal
safe('team', 'the agents', () => {
  const tone = {done: 'aqua', waiting: 'orange', idle: 'lilac', off: 'lilac'};
  $('teamCards').innerHTML = D.team.map(a => '<div class="card"><div style="display:flex;gap:10px;align-items:center"><span style="width:34px;height:34px;border-radius:50%;background:' + (a.color || C.violet) + ';color:#fff;display:grid;place-items:center;font-weight:900;font-size:12px">' + a.initials + '</span><h3 style="margin:0">' + a.name + '</h3></div><div class="note">' + a.does + '</div><div style="display:flex;justify-content:space-between;align-items:center;margin-top:10px"><span class="when" style="color:var(--muted);font-size:11.5px">' + (a.last_run || 'Not run yet') + '</span>' + (a.status ? '<span class="pill ' + (tone[a.status] || 'lilac') + '">' + a.status_label + '</span>' : '') + '</div></div>').join('');
});

// approvals
(D.approvals ? 0 : missing('approvals', 'the technikolor core')); if (D.approvals) $('approvalList').innerHTML = D.approvals.map(a => '<li><span>' + a.what + '<br><span class="when">' + a.agent + ' agent</span></span><span class="pill orange">Needs your OK</span></li>').join('');
}
boot();
</script>
</body>
</html>
````
