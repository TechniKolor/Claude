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
    <img class="logo" src="data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAArwAAAC6CAYAAABMfJ53AAAWfmNhQlgAABZ+anVtYgAAAB5qdW1kYzJwYQARABCAAACqADibcQNjMnBhAAAAFlhqdW1iAAAAR2p1bWRjMm1hABEAEIAAAKoAOJtxA3VybjpjMnBhOjYzZjc1MTRhLWEzMDAtNDE1Yy05OTE5LTRmYzM0ZDliNTNkMAAAAAOTanVtYgAAAClqdW1kYzJhcwARABCAAACqADibcQNjMnBhLmFzc2VydGlvbnMAAAAAuGp1bWIAAABEanVtZGNib3IAEQAQgAAAqgA4m3ETYzJwYS5pbmdyZWRpZW50LnYzAAAAABhjMnNoLhnl4v2sBTkEd4UNDV3yygAAAGxjYm9yo2lkYzpmb3JtYXRpaW1hZ2UvcG5namluc3RhbmNlSUR4LHhtcDppaWQ6MzBhMWJlZmMtNjBkOC00YzYzLWJjNzUtM2I2MjBmYjg2YzcxbHJlbGF0aW9uc2hpcGhwYXJlbnRPZgAAAeJqdW1iAAAAQWp1bWRjYm9yABEAEIAAAKoAOJtxE2MycGEuYWN0aW9ucy52MgAAAAAYYzJzaD4Ts30yQTCTUy1TQi7GUD4AAAGZY2JvcqJnYWN0aW9uc4KiZmFjdGlvbmtjMnBhLm9wZW5lZGpwYXJhbWV0ZXJzoWtpbmdyZWRpZW50c4GiY3VybHgtc2VsZiNqdW1iZj1jMnBhLmFzc2VydGlvbnMvYzJwYS5pbmdyZWRpZW50LnYzZGhhc2hYIAqHLiExOCKlZFGYll37uy2UbyNC/NWGpb/HYoF5E9G4pGZhY3Rpb254HWNvbS5hbnRocm9waWMuY2xhdWRlLnByb3ZpZGVkanBhcmFtZXRlcnOheB9jb20uYW50aHJvcGljLm9yaWdpbi1jb25maWRlbmNlZ3Vua25vd25rZGVzY3JpcHRpb254ZkNsYXVkZSBwcm92aWRlZCB0aGlzIGZpbGUgYXQgdGhlIHJlcXVlc3Qgb2YgYSB1c2VyIGFuZCBtYXkgaGF2ZSBjcmVhdGVkIG9yIG1vZGlmaWVkIHRoZSBmaWxlIGNvbnRlbnRzLm1zb2Z0d2FyZUFnZW50oWRuYW1lZkNsYXVkZXJhbGxBY3Rpb25zSW5jbHVkZWT1AAAAyGp1bWIAAABAanVtZGNib3IAEQAQgAAAqgA4m3ETYzJwYS5oYXNoLmRhdGEAAAAAGGMyc2hEm0lbBW4JR1w3JNc/LZJuAAAAgGNib3KlY2FsZ2ZzaGEyNTZjcGFkTQAAAAAAAAAAAAAAAABkaGFzaFggPy/3eTruMnjYWaj77hymKv4Hvwegw8gzco4x2i8DZclkbmFtZW5qdW1iZiBtYW5pZmVzdGpleGNsdXNpb25zgaJlc3RhcnQYIWZsZW5ndGgZFooAAAI+anVtYgAAACdqdW1kYzJjbAARABCAAACqADibcQNjMnBhLmNsYWltLnYyAAAAAg9jYm9ypWNhbGdmc2hhMjU2aXNpZ25hdHVyZXhNc2VsZiNqdW1iZj0vYzJwYS91cm46YzJwYTo2M2Y3NTE0YS1hMzAwLTQxNWMtOTkxOS00ZmMzNGQ5YjUzZDAvYzJwYS5zaWduYXR1cmVqaW5zdGFuY2VJRHgseG1wOmlpZDo2YzNjMjRiYS1jYWZlLTQwYjAtODk5Zi1jNzFlZTVkOGJlNTlyY3JlYXRlZF9hc3NlcnRpb25zg6JjdXJseC1zZWxmI2p1bWJmPWMycGEuYXNzZXJ0aW9ucy9jMnBhLmluZ3JlZGllbnQudjNkaGFzaFggCocuITE4IqVkUZiWXfu7LZRvI0L81Yalv8digXkT0biiY3VybHgqc2VsZiNqdW1iZj1jMnBhLmFzc2VydGlvbnMvYzJwYS5hY3Rpb25zLnYyZGhhc2hYIIoeNW7mrazouGJqinmWFrYNNCsXj6hgdaGYUejltSf1omN1cmx4KXNlbGYjanVtYmY9YzJwYS5hc3NlcnRpb25zL2MycGEuaGFzaC5kYXRhZGhhc2hYICSwdMJXHRIo7d1TjpSlWvqpbvJu337rWOsyxCcht2yUdGNsYWltX2dlbmVyYXRvcl9pbmZvo2RuYW1lb0FudGhyb3BpYyBGaWxlc2d2ZXJzaW9uZTEuMC4wa3NwZWNWZXJzaW9uZTIuNC4wAAAQOGp1bWIAAAAoanVtZGMyY3MAEQAQgAAAqgA4m3EDYzJwYS5zaWduYXR1cmUAAAAQCGNib3LShFkCEqIBJhghWQIKMIICBjCCAY2gAwIBAgIUQOWgCu7COdC+uIP6BkIFPWdVEwAwCgYIKoZIzj0EAwMwSTEXMBUGA1UEChMOQW50aHJvcGljLCBQQkMxLjAsBgNVBAMTJUFudGhyb3BpYyBDb250ZW50IENyZWRlbnRpYWxzIFJvb3QgQ0EwHhcNMjYwODA3MTg0MzU2WhcNMjgwODA2MTk0MzU2WjBEMRcwFQYDVQQKEw5BbnRocm9waWMsIFBCQzEpMCcGA1UEAxMgQW50aHJvcGljIENsYXVkZSBDb250ZW50IFNpZ25pbmcwWTATBgcqhkjOPQIBBggqhkjOPQMBBwNCAASYegpry1AYBRTVNL1CpTlbROnY3dey+UrsF9C3phYrATN3ZHf93Mo8RQN0KOUuOn19P4oWNFWe5n2/She9N7eTo1gwVjAOBgNVHQ8BAf8EBAMCB4AwFQYDVR0lBA4wDAYKKwYBBAGD6F4CATAMBgNVHRMBAf8EAjAAMB8GA1UdIwQYMBaAFM5R4gSBTmRbI/jjxM+aPpzB11zCMAoGCCqGSM49BAMDA2cAMGQCMDFzHRSeAXrSy1WOzkbhPZ6Km2wGTmZ/2gK18k8BQGXyqz88Rdrz6CTX9flAnYNVxgIwcF9c3fVhqmJKpi+UhasNUMko69cyX6STPfta3Q8EjyzDjzoyrol46FP6VFHhvUcJoWNwYWRZDZ4AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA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" alt="Anytime Fitness">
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
      "name": "AF Club OS & ABC",
      "initials": "CO",
      "color": "#0E9EA6",
      "does": "ABC members and missed payments; Club OS follow-ups and reminders for your OK.",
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
