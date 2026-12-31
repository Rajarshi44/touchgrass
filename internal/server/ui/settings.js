// settings.js: the CV page, and Settings in six tabs. Each tab shows only what belongs together.
"use strict";

async function cvPage() {
  const c = await api("/api/cv");
  main().innerHTML = `
    <header class="head"><div><h1>Your CV</h1><p class="sub">Matching, scoring and every letter start from this text. Keep everything true here; touchgrass picks what fits each job.</p></div>
      <div class="row"><button id="cv-edit" aria-expanded="false">Edit the text</button><label class="btn" style="margin:0;font-size:inherit">Replace from a file<input type="file" id="cv-file" accept=".pdf,.docx,.txt,.md,.markdown" hidden></label><button id="cv-pdf">Make a PDF</button><button id="cv-word">Word file</button><button class="primary" id="cv-save" hidden>Save</button></div></header>
    <div id="cv-note"></div>
    <div class="grid" id="cv-both"><section id="cv-text" hidden><h2 style="margin-bottom:8px">Text</h2><textarea id="cv-md" style="min-height:66vh;font-family:ui-monospace,Consolas,monospace;font-size:14px" aria-label="CV text">${esc(c.markdown)}</textarea>
      <p class="small muted" style="margin-top:6px">The signs give it its shape: one # before your name, ## before a section such as Experience, - before a point in a list. Leave them where they are and change the words.</p></section>
      <section class="card"><div class="prose" id="cv-prev">${c.html}</div></section></div>`;
  const save = async () => { $("#cv-prev").innerHTML = (await post("/api/cv", { markdown: $("#cv-md").value })).html; };
  const edit = () => { $("#cv-text").hidden = $("#cv-save").hidden = false; $("#cv-both").classList.add("g2"); $("#cv-edit").hidden = true; };
  $("#cv-edit").onclick = () => { edit(); $("#cv-md").focus(); };
  $("#cv-file").onchange = async (e) => {
    const f = e.target.files[0];
    if (!f) return;
    try {
      const r = await api("/api/cv/import?name=" + encodeURIComponent(f.name), { body: f, raw: true, type: "application/octet-stream" });
      $("#cv-md").value = r.markdown; $("#cv-prev").innerHTML = r.html; edit();
      $("#cv-note").innerHTML = `<div class="banner nudge" style="margin-bottom:18px"><b>Not saved yet.</b> This is ${esc(f.name)} as text. Fix anything that came out wrong, then save.${r.warnings?.length ? `<ul>${r.warnings.map((w) => `<li>${esc(w)}</li>`).join("")}</ul>` : ""}</div>`;
    } catch (err) { toast(err.message, true); }
    e.target.value = "";
  };
  $("#cv-save").onclick = (e) => busy(e.currentTarget, "Saving", async () => { await save(); $("#cv-note").innerHTML = ""; toast("Saved."); });
  $("#cv-word").onclick = (e) => busy(e.currentTarget, "Saving", async () => { await save(); location.href = "/api/cv/word"; });
  $("#cv-pdf").onclick = (e) => busy(e.currentTarget, "Printing", async () => {
    await save();
    const r = await post("/api/cv/pdf");
    if (r.pdf_url) { window.open(r.pdf_url, "_blank", "noopener"); toast("Your PDF is ready.", false, { label: "Open", run: () => window.open(r.pdf_url, "_blank", "noopener") }); } else toast(r.warning || "Could not make a PDF.", true);
  });
}

// ---------- settings ----------

const SETTINGS = [["you", "You and your search", setYou], ["sources", "Where jobs come from", setSources], ["ai", "AI", setAI], ["applying", "Applying", setApplying], ["alerts", "Email and alerts", setAlerts], ["data", "Privacy and data", setData]];

async function settings(tab = "you") {
  const [, , draw] = SETTINGS.find((t) => t[0] === tab) || SETTINGS[0];
  const d = await getSettings();
  main().innerHTML = `<header class="head" style="margin-bottom:16px"><h1>Settings</h1></header>
    <nav class="tabs" aria-label="Settings">${SETTINGS.map(([k, l]) => `<a href="#/settings/${k}" ${k === tab ? 'aria-current="page"' : ""}>${l}</a>`).join("")}</nav><div class="stack" id="set"></div>`;
  await draw($("#set"), d, d.settings);
}

const field = (id, label, value, hint = "", attrs = "") => `<div class="field"><label for="${id}">${label}</label><input id="${id}" value="${esc(value ?? "")}" ${attrs}>${hint ? `<span class="hint">${hint}</span>` : ""}</div>`;
const val = (id) => $(id).value.trim(), num = (id) => Number($(id).value) || 0;
const saveBar = `<div class="savebar row spread"><span class="muted">Kept in touchgrass.yml on this computer.</span><button class="primary" id="save">Save</button></div>`;
function wireSave(s, read, after) {
  $("#save").onclick = (e) => busy(e.currentTarget, "Saving", async () => { await read(); await saveSettings(s); await loadStatus(); toast("Saved."); if (after) await after(); });
}
// A list of keys with one box to paste into. The names go to ai-keys.env.
const keyForm = (id, label, options) => `<div class="row"><select id="${id}-name" aria-label="${label}">${options.map(([k, l, on]) => `<option value="${esc(k)}">${esc(l)}${on ? " (saved)" : ""}</option>`).join("")}</select><input id="${id}-val" type="password" class="grow" aria-label="Value" placeholder="Paste it here" autocomplete="off"><button id="${id}-save">Save</button></div>`;
const wireKey = (id) => ($(`#${id}-save`).onclick = (e) => busy(e.currentTarget, "Saving", async () => { await post("/api/keys", { name: $(`#${id}-name`).value, value: $(`#${id}-val`).value }); toast("Saved."); await loadStatus(); await route(); }));

async function setYou(el, d, s) {
  const c = s.candidate, q = s.search, w = s.wellbeing, levels = ["intern", "entry", "mid", "senior", "staff", "principal", "manager", "director"];
  el.innerHTML = `<section class="card"><h2>What you want</h2><div class="fields">
      ${field("s-roles", "Jobs", list(q.roles), "Most wanted first, with commas between.")}
      ${field("s-loc", "Places", list(q.locations), "Countries, cities, Remote, or Remote in a country. A country includes remote jobs there. Empty = anywhere.")}</div>
      <label id="lv">Levels</label><div class="row" role="group" aria-labelledby="lv">${levels.map((l) => `<label class="tick" style="margin:0 10px 0 0"><input type="checkbox" name="lv" value="${l}" ${(q.levels || []).includes(l) ? "checked" : ""}> ${levelLabel(l)}</label>`).join("")}</div>
      <label for="s-wish">What you want and won't accept, in your own words</label><textarea id="s-wish" style="min-height:90px" placeholder="Such as: no night shifts, good mentoring, full-time only">${esc(q.wishes)}</textarea><span class="hint">Scoring weighs it for every job.</span>
      <details style="margin-top:16px"><summary>Finer filters</summary><div class="fields">
        ${field("s-inc", "Title must contain one of", list(q.include_keywords), "Empty = the usual words for your roles. * = any title.")}
        ${field("s-exc", "Leave out titles with", list(q.exclude_keywords))}
        ${field("s-years", "Most years of experience asked", q.max_years_required || 0, "Jobs asking for more are left out. 0 = keep all.", 'type="number" min="0"')}
        ${field("s-age", "Oldest posting, in days", q.max_posting_age_days || 0, "0 = any age.", 'type="number" min="0"')}</div></details></section>
    <section class="card"><h2>About you</h2><div class="fields">
      ${field("c-name", "Name", c.name)}${field("c-loc", "Where you live", c.location, "Jobs you can take without a visa come first.")}
      ${field("c-grad", "Graduation, if you study", c.graduation_date, "", 'type="month"')}${field("c-years", "Years of experience", c.years_experience || 0, "", 'type="number" step="0.5" min="0"')}
      ${field("c-head", "One line about you", c.headline, "Used in messages you ask touchgrass to write.")}</div>
      <label class="tick"><input type="checkbox" id="c-visa" ${c.needs_visa_sponsorship_abroad ? "checked" : ""}> I need a visa to work abroad</label>
      <p class="muted small">Leave it off only if you never need one. While it is off, forms that ask about a visa for a country you can't already work in are left to you.</p></section>
    <section class="card"><h2>What you said no to</h2><div id="taste"></div></section>
    <section class="card"><h2>Rest</h2><p class="muted small">touchgrass can suggest a break. It never blocks you. 0 turns a line off.</p><div class="fields">
      ${field("w-min", "Minutes a day", w.daily_minutes_limit || 0, "", 'type="number" min="0"')}${field("w-streak", "Rejections in a row", w.rejection_streak_break || 0, "", 'type="number" min="0"')}
      ${field("w-cap", "Applications a week", w.weekly_application_cap || 0, "", 'type="number" min="0"')}${field("w-rest", "Rest days", list(w.rest_days))}</div></section>${saveBar}`;
  const showTaste = (t) => {
    const rows = [...Object.entries(t.companies || {}).map(([k, n]) => ["companies", k, n, "hidden"]), ...["levels", "places", "words"].flatMap((kind) => Object.entries(t[kind] || {}).map(([k, n]) => [kind, k, kind === "levels" ? levelLabel(k) : k, `lower in the list (${n}×)`]))];
    $("#taste").innerHTML = rows.length ? `<p class="small muted">From your “Not for me” reasons. Take a line out and it stops counting.</p><ul class="plain">${rows.map(([kind, k, name, what]) => `<li class="row spread"><span><b>${esc(name)}</b> <span class="muted">${what}</span></span><button class="link" data-forget="${esc(kind)}" data-key="${esc(k)}">Forget</button></li>`).join("")}</ul>`
      : `<p class="muted">Nothing yet. When you press “Not for me” on a job and say why, it is listed here and you can take it back.</p>`;
    $$("[data-forget]").forEach((b) => (b.onclick = async () => showTaste(await post("/api/taste/forget", { kind: b.dataset.forget, key: b.dataset.key }))));
  };
  showTaste(await api("/api/taste"));
  wireSave(s, () => {
    q.roles = unlist(val("#s-roles")); q.locations = unlist(val("#s-loc")); q.levels = $$("[name=lv]:checked").map((x) => x.value);
    q.include_keywords = unlist(val("#s-inc")); q.exclude_keywords = unlist(val("#s-exc")); q.max_years_required = num("#s-years"); q.max_posting_age_days = num("#s-age"); q.wishes = val("#s-wish");
    c.name = val("#c-name"); c.location = val("#c-loc"); c.graduation_date = val("#c-grad"); c.years_experience = num("#c-years"); c.headline = val("#c-head"); c.needs_visa_sponsorship_abroad = $("#c-visa").checked;
    w.daily_minutes_limit = num("#w-min"); w.rejection_streak_break = num("#w-streak"); w.weekly_application_cap = num("#w-cap"); w.rest_days = unlist(val("#w-rest"));
  });
}

async function setSources(el, d, s) {
  const [c, g, ix] = await Promise.all([api("/api/companies"), api("/api/growth"), api("/api/index")]);
  const sources = c.sources || [], cos = c.companies || [], fresh = sources.filter((x) => x.new && !x.missing_keys?.length);
  const row = (x) => `<li><label class="tick"><input type="checkbox" data-src="${esc(x.name)}" ${x.on ? "checked" : ""} ${x.missing_keys?.length && !x.on ? "disabled" : ""}> ${esc(x.label)}${x.new && !x.missing_keys?.length ? ' <span class="small muted">(new)</span>' : ""}</label>
    <div class="small muted" style="padding-left:26px">${out(x.home, esc(x.home.replace(/^https?:\/\/(www\.)?/, "").replace(/\/$/, "")))}${x.last_read ? `, read ${ago(x.last_read)}` : ""}${x.missing_keys?.length ? `. Needs ${x.missing_keys.map(esc).join(" and ")}` : ""}${x.risk ? `<br>${esc(x.risk)}` : ""}</div></li>`;
  const free = sources.filter((x) => !x.risk && !(x.missing_keys?.length || /key/i.test(x.name))), keyed = sources.filter((x) => !x.risk && !free.includes(x)), risky = sources.filter((x) => x.risk);
  const r = Scan.last?.result;
  el.innerHTML = `
    <section class="card"><div class="row spread"><h2>Looking for jobs</h2>${scanButton("primary")}</div>
      <p>touchgrass knows <b>${g.boards.toLocaleString()}</b> companies' own job boards. Every scan reads the ones it has not read for longest, so all of them come round.</p>
      <p style="margin-top:8px">The list grows by itself: whenever a posting links to a company board touchgrass does not know, the board is added. ${g.found ? `<b>${g.found.toLocaleString()}</b> were found that way on this computer, ${g.week.toLocaleString()} in the last week.` : "Your next scans will start adding them."}</p>
      ${r ? `<p class="banner" style="margin-top:12px">Last scan here: ${many(r.added, "new job")}, ${r.kept.toLocaleString()} matches out of ${r.seen.toLocaleString()} postings.${r.new_boards ? ` ${many(r.new_boards, "company board")} added to the list.` : ""}${r.errors?.length ? ` ${many(r.errors.length, "source")} could not be read.` : ""}</p>${r.errors?.length ? `<details class="small"><summary>What could not be read</summary><ul>${r.errors.map((x) => `<li>${esc(x)}</li>`).join("")}</ul></details>` : ""}` : ""}
      <div class="fields">${field("s-auto", "Look again by itself after this many hours", s.search.auto_scan_hours, "When you open the dashboard. -1 = only when you ask.", 'type="number" min="-1"')}</div>
      <div class="row" style="margin-top:14px"><button id="auto-save">Save</button><button id="ix-btn">Read every board now</button><span class="small muted">About ten minutes. ${ix.built ? `Last done ${ago(ix.built)}.` : ""}</span></div></section>
    ${fresh.length ? `<section class="banner nudge row spread"><span><b>${many(fresh.length, "new free source")}:</b> ${fresh.slice(0, 5).map((x) => esc(x.label)).join(", ")}${fresh.length > 5 ? ` and ${fresh.length - 5} more, marked “new” below` : ""}</span><button id="src-new">Turn on</button></section>` : ""}
    <section class="card"><h2>Job sites</h2><ul class="plain sources">${free.map(row).join("")}</ul>
      ${keyed.length ? `<h3 style="margin-top:20px">With your own key</h3><p class="small muted">These list postings from LinkedIn, Indeed, Glassdoor, Naukri and more, and have free plans.</p><ul class="plain sources">${keyed.map(row).join("")}</ul>
      <div style="margin-top:12px">${keyForm("a", "Key", [["JSEARCH_API_KEY", "JSearch (openwebninja.com)"], ["RAPIDAPI_KEY", "JSearch through RapidAPI"], ["SERPAPI_API_KEY", "SerpApi (serpapi.com)"], ["JOOBLE_API_KEY", "Jooble (jooble.org/api/about)"], ["JOOBLE_COUNTRY", "Jooble country, such as gb"], ["ADZUNA_APP_ID", "Adzuna app id (developer.adzuna.com)"], ["ADZUNA_APP_KEY", "Adzuna app key"], ["REED_API_KEY", "Reed (reed.co.uk/developers)"], ["SEARXNG_URL", "Address of your SearXNG"]].map(([k, l]) => [k, l, d.notify[k]]))}</div>` : ""}
      ${risky.length ? `<h3 style="margin-top:20px">Your decision</h3><ul class="plain">${risky.map(row).join("")}</ul>` : ""}</section>
    <section class="card"><h2>Companies you follow (${cos.length})</h2><p class="small muted">Read in full on every scan. Type a name, or paste the link to their job board.</p>
      <form id="co-form" class="row" style="margin:10px 0"><input id="co-url" class="grow" placeholder="Stripe, or https://jobs.ashbyhq.com/company" required aria-label="Company"><button>Follow</button></form>
      <details><summary>Show them</summary><ul class="plain sources">${cos.map((x) => `<li class="row spread"><span>${esc(x.name)} <span class="small muted">${esc(x.ats)}</span></span><button class="link" data-rm="${esc(x.name)}">Remove</button></li>`).join("")}</ul></details></section>`;
  const save = async (extra = []) => { await post("/api/sources", { sources: [...$$("[data-src]:checked").map((x) => x.dataset.src), ...extra] }); toast("Saved. The next scan uses these."); };
  $$("[data-src]").forEach((cb) => (cb.onchange = async () => { try { await save(); } catch (err) { toast(err.message, true); cb.checked = !cb.checked; } }));
  if ($("#src-new")) $("#src-new").onclick = (e) => busy(e.currentTarget, "Saving", async () => { await save(fresh.map((x) => x.name)); await route(); });
  if ($("#a-save")) wireKey("a");
  $("#auto-save").onclick = (e) => busy(e.currentTarget, "Saving", async () => { s.search.auto_scan_hours = num("#s-auto"); await saveSettings(s); toast("Saved."); });
  $("#ix-btn").onclick = (e) => busy(e.currentTarget, "Reading", async (say) => { const x = await runTask(post("/api/index/build"), say); toast(`${x.jobs.toLocaleString()} open jobs read from ${x.boards.toLocaleString()} companies. Now looking for yours.`); Scan.start().catch((y) => toast(y.message, true)); });
  $("#co-form").onsubmit = (e) => { e.preventDefault(); busy(e.submitter, "Looking", async () => {
    const x = await post("/api/companies", { url: val("#co-url") });
    toast(`Following ${x.company.name}: ${many(x.open_postings, "open posting")}.${x.sample?.length ? ` For example ${x.sample.slice(0, 2).join("; ")}.` : ""}`);
    await route();
  }); };
  $$("[data-rm]").forEach((b) => (b.onclick = () => busy(b, "Removing", async () => { await post("/api/companies/remove", { name: b.dataset.rm }); await route(); })));
}

// The yes to the AI tool that is already installed.
function wireOffer(after) {
  if ($("#use-tool")) $("#use-tool").onclick = (e) => busy(e.currentTarget, "Connecting", async () => { const { settings } = await getSettings(); settings.ai.provider = STATUS.engine.offer_provider; await saveSettings(settings); await loadStatus(); toast(`Using ${STATUS.engine.label}.`); await after(); });
}

async function setAI(el, d, s) {
  const a = s.ai, tools = d.providers.filter((p) => p.tool && p.ready);
  const stuck = !d.engine.ready && a.provider !== "auto" && a.provider !== "harness" && d.doctor.find((c) => !c.ok && /^AI/.test(c.name)); // chosen, and why it does not work
  el.innerHTML = `<section class="card"><h2>${d.engine.ready ? `Using ${esc(d.engine.label)}` : "No AI connected"}</h2>
      <p>${d.engine.ready ? esc(d.engine.why || "") : "Finding, matching and tracking work without one. An AI adds full scoring, tailored CVs, letters and answers on forms."}</p>
      ${stuck ? `<p class="banner stop" style="margin-top:10px">${esc(stuck.info)}</p>` : ""}
      <h3 style="margin-top:18px">With a key</h3><p class="small muted">Google Gemini and Groq give one for free. You find it on the provider's website, under API keys. It stays on this computer.</p>${keyForm("k", "Provider", d.providers.filter((p) => p.key && p.name !== "custom").map((p) => [p.key, p.label, p.ready]))}
      <h3 style="margin-top:18px">With an AI tool on this computer</h3><p class="small muted">${tools.length ? `Found: ${tools.map((p) => esc(p.name)).join(", ")}. ${d.engine.offer ? `<button class="link" id="use-tool">Use ${esc(d.engine.offer)}</button>. It then counts against your plan there.` : "When it is used, it counts against your plan there. You choose below."}` : "Claude Code, Codex, Gemini CLI or OpenCode is used when it is installed. None was found."}</p></section>
    <section class="card"><h2>Which one</h2><div class="fields">
      <div class="field"><label for="ai-prov">Use</label><select id="ai-prov">${["auto", "harness", "anthropic", "openai", "gemini", "openrouter", "groq", "deepseek", "mistral", "xai", "together", "fireworks", "ollama", "lmstudio", "custom", "claude", "codex", "gemini-cli", "opencode"].map((p) => `<option value="${p}" ${p === a.provider ? "selected" : ""}>${p === "auto" ? "Whatever is connected" : p === "harness" ? "None: only the AI tool I open touchgrass in" : p === "custom" ? "My own server" : esc(d.providers.find((x) => x.name === p)?.label || p)}</option>`).join("")}</select></div>
      ${field("ai-model", "Model", a.model, "Empty = the provider's default. Your own server needs one.")}</div>
      <div class="fields" id="ai-own" hidden>${field("ai-url", "Address of your server", a.base_url, "It has to speak the OpenAI way, such as http://localhost:8000/v1", 'type="url"')}<div class="field"><label for="ai-own-key">Its key, if it has one</label><input id="ai-own-key" type="password" autocomplete="off"></div></div>
      <details style="margin-top:14px"><summary>Costs</summary><div class="fields">
      ${field("ai-triage", "Cheaper model for a first look", a.triage_model, "Weak fits then skip the full scoring. Empty = off.")}
      ${field("ai-pin", "Price per million input tokens, $", a.price_in_per_million || "", "From your provider's price page.", 'type="number" step="0.01" min="0"')}
      ${field("ai-pout", "Price per million output tokens, $", a.price_out_per_million || "", "With both, each job shows its cost.", 'type="number" step="0.01" min="0"')}</div></details></section>
    <details class="card"><summary>Setup check</summary><div style="margin-top:8px">${d.doctor.map((c) => `<div class="check"><b class="${c.ok ? "" : "bad"}">${c.ok ? "OK" : "Fix"}</b><span><b>${esc(c.name)}</b> <span class="muted">${esc(c.info)}</span></span></div>`).join("")}</div></details>${saveBar}`;
  wireKey("k"); wireOffer(route);
  const own = () => { $("#ai-own").hidden = $("#ai-prov").value !== "custom"; };
  $("#ai-prov").onchange = own; own();
  wireSave(s, async () => { if ($("#ai-own-key").value) await post("/api/keys", { name: "AI_API_KEY", value: $("#ai-own-key").value }); if ($("#ai-prov").value === "custom") a.base_url = val("#ai-url"); else if (a.provider === "custom") a.base_url = ""; a.provider = $("#ai-prov").value; a.model = val("#ai-model"); a.triage_model = val("#ai-triage"); a.price_in_per_million = num("#ai-pin"); a.price_out_per_million = num("#ai-pout"); }, route);
}

async function setApplying(el, d, s) {
  const a = s.apply, wr = s.writing, { topics } = await api("/api/forms/topics");
  el.innerHTML = `<section class="card"><h2>How touchgrass applies</h2>
      <p class="muted small">It fills the company's real form in its own browser window. It never solves a CAPTCHA, types a password or makes up an answer: those come back to you.</p>
      <p class="muted small">By itself means: while touchgrass is open it scans, scores the best new jobs, writes a CV, fills in the form, sends it and reads the replies. It starts after you have read and sent five applications this way. Then: one application per company a month, only jobs scored 3.5 or more, at most 20 a day, none through recruiters, and any AI answer your CV doesn't back up waits for you.</p>
      <div class="fields"><div class="field"><label for="ap-mode">Sending</label><select id="ap-mode"><option value="approve">I approve each one</option><option value="batch">I approve several, then it sends them</option><option value="auto">By itself after each scan</option></select></div>
        ${field("ap-min", "By itself: lowest score", a.min_score, "Out of 5.", 'type="number" step="0.1" min="1" max="5"')}${field("ap-cap", "Most it sends in a day", a.daily_cap, "", 'type="number" min="1"')}${field("ap-score", "By itself: new jobs it scores after a scan", a.auto_score, "Each one is a question to your AI. -1 = none.", 'type="number" min="-1" max="50"')}</div>
      <label class="tick"><input type="checkbox" id="ap-tailor" ${a.auto_same_cv ? "" : "checked"}> By itself: write a CV for each job before it applies. One more question to your AI per job.</label></section>
    <section class="card"><h2>What it writes for you</h2>
      <label for="wr-let">How your letters should read</label><textarea id="wr-let" placeholder="Such as: short and plain, start with my best result, end with Kind regards">${esc(wr.letters)}</textarea>
      <label for="wr-msg">How messages to people should sound</label><textarea id="wr-msg" style="min-height:90px">${esc(wr.messages)}</textarea>
      ${field("wr-no", "Words you never use", wr.avoid)}
      <label class="tick"><input type="checkbox" id="wr-re" ${wr.reword ? "checked" : ""}> Let the AI choose its own words about me</label>
      <p class="small muted" style="margin-top:2px">Off: texts say only what your CV says, in its words, and the AI picks and orders the lines. On: they read more freely, but an AI can get facts wrong, so each one waits until you have read it and said it is true.</p>
      <label for="wr-st">Work you are proud of, one story per line</label><textarea id="wr-st" placeholder="What you did | what was hard | what changed">${esc((wr.stories || []).map((x) => [x.did, x.hard, x.result].join(" | ").replace(/( \|\s*)+$/, "")).join("\n"))}</textarea>
      <p class="small muted" style="margin-top:6px">Letters may use these facts beside your CV. Put | between what you did, what was hard and what changed.</p></section>
    <section class="card"><h2>What it may answer for you</h2><div class="fields">
      ${field("ap-auth", "Countries where you may work without a visa", list(a.authorized_countries), "Empty = where you live.")}${field("ap-sal", "Salary expectation", a.salary_expectation, "", 'placeholder="Such as €50,000 a year"')}
      ${field("ap-from", "Available from", a.available_from, "", 'placeholder="Such as June 2027"')}${field("ap-school", "University", a.school)}${field("ap-deg", "Degree", a.degree)}${field("ap-heard", "How you heard about them", a.how_did_you_hear)}</div>
      <label class="tick"><input type="checkbox" id="ap-reloc" ${a.willing_to_relocate ? "checked" : ""}> I would move for a job</label>
      <label class="tick"><input type="checkbox" id="ap-notice" ${a.accept_privacy_notices ? "checked" : ""}> Tick privacy notices and consent boxes for me</label>
      <label for="ap-ans">Your own answers, one per line: words in the question = answer</label><textarea id="ap-ans" placeholder="18 years = Yes&#10;notice period = Immediately">${esc(Object.entries(a.answers || {}).map(([k, v]) => k + " = " + v).join("\n"))}</textarea>
      <p class="small muted" style="margin-top:6px">Questions about gender, ethnicity, disability and military service get “prefer not to say” where the form allows it.</p></section>
    <section class="card"><h2>Questions most forms ask</h2><p class="small muted">Answer once and every wording of it is filled in. Leave empty what you want to answer each time; touchgrass never guesses these.</p>
      <div class="fields">${topics.map((t) => t.options ? `<div class="field"><label for="tp-${t.key}">${esc(t.ask)}</label><select id="tp-${t.key}" data-topic="${t.key}"><option value="">Ask me</option>${t.options.map((o) => `<option ${o === (a.facts || {})[t.key] ? "selected" : ""}>${esc(o)}</option>`).join("")}</select></div>` : `<div class="field"><label for="tp-${t.key}">${esc(t.ask)}</label><input id="tp-${t.key}" data-topic="${t.key}" value="${esc((a.facts || {})[t.key] || "")}"></div>`).join("")}</div></section>
    <section class="card"><h2>Questions forms asked you</h2><p class="small muted">Answer once and the same question is filled on later forms, on any site. Essays are never reused.</p><div id="formmem"></div>
      <div class="row" style="margin-top:12px"><button id="forms-check">Read the forms of my best matches</button><span class="small muted" id="forms-out">Shows what they will ask before you apply. Nothing is filled in or sent.</span></div></section>
    <section class="card"><h2>Sites you are signed in to</h2><p class="small muted">Sign in once to a Workday or other careers site in touchgrass's browser window. It then applies there and reads “My applications” for news. It never sees your password.</p>
      <div id="sites-list"></div><div class="row"><input id="site-url" class="grow" placeholder="https://company.wd5.myworkdayjobs.com" aria-label="Site address"><button id="site-add">Connect</button><button id="site-check">Check for news</button></div><div id="site-out" style="margin-top:12px"></div></section>${saveBar}`;
  $("#ap-mode").value = a.mode || "approve";
  const showSites = (sites) => { $("#sites-list").innerHTML = sites?.length ? `<ul class="plain">${sites.map((x) => `<li class="row spread"><span><b>${esc(x.host)}</b> ${x.last_check ? (x.signed_in ? "signed in" : '<span class="care">signed out</span>') : ""} <span class="small muted">${esc(x.note || "")}</span></span><button class="link" data-site-rm="${esc(x.host)}">Remove</button></li>`).join("")}</ul>` : `<p style="margin:8px 0">None yet.</p>`;
    $$("[data-site-rm]").forEach((b) => (b.onclick = async () => showSites((await post("/api/sites/remove", { host: b.dataset.siteRm })).sites))); };
  const showMem = (m) => {
    const asks = m.unanswered || [], mem = m.remembered || [];
    $("#formmem").innerHTML = (asks.length ? `<h3 style="margin-top:12px">Still unanswered</h3><ul class="plain">${asks.slice(0, 12).map((q, i) => `<li class="row spread"><label for="mem${i}" style="margin:0" class="grow">${esc(q.question)}</label>${q.options?.length ? `<select id="mem${i}"><option value="">Choose</option>${q.options.map((o) => `<option>${esc(o)}</option>`).join("")}</select>` : `<input id="mem${i}">`}<button data-mem-save="${i}">Save</button></li>`).join("")}</ul>` : "")
      + (mem.length ? `<h3 style="margin-top:12px">Remembered</h3><ul class="plain">${mem.map((r, i) => `<li class="row spread"><span>${esc(r.question)}: <b>${esc(r.answer)}</b></span><button class="link" data-mem-rm="${i}">Forget</button></li>`).join("")}</ul>` : "") || `<p style="margin-top:8px">Nothing yet.</p>`;
    const set = async (key, answer) => { try { showMem(await post("/api/formmemory", { key, answer })); } catch (e) { toast(e.message, true); } };
    $$("[data-mem-save]").forEach((b) => (b.onclick = () => { const v = $("#mem" + b.dataset.memSave).value; if (v) set(asks[b.dataset.memSave].key, v); }));
    $$("[data-mem-rm]").forEach((b) => (b.onclick = () => set(mem[b.dataset.memRm].key, "")));
  };
  const [sites, mem] = await Promise.all([api("/api/sites"), api("/api/formmemory")]);
  showSites(sites.sites); showMem(mem);
  $("#forms-check").onclick = (e) => busy(e.currentTarget, "Reading", async (say) => {
    const r = await runTask(post("/api/forms/check"), say);
    $("#forms-out").textContent = `${many(r.forms, "form")}: touchgrass can answer ${r.answered} of ${r.required} required questions without AI. The rest are listed above.`;
    showMem(await api("/api/formmemory"));
  });
  $("#site-add").onclick = (e) => busy(e.currentTarget, "Opening", async () => { await post("/api/sites", { url: val("#site-url") }); toast("Sign in in the window that opened."); showSites((await api("/api/sites")).sites); });
  $("#site-check").onclick = (e) => busy(e.currentTarget, "Checking", async (say) => { const r = await runTask(post("/api/sites/check"), say); showSites(r.sites); suggestionList($("#site-out"), r.suggestions || [], "No news on your connected sites."); });
  wireSave(s, () => {
    a.mode = $("#ap-mode").value; a.min_score = num("#ap-min") || 4; a.daily_cap = num("#ap-cap") || 5; a.auto_score = num("#ap-score") || 10; a.auto_same_cv = !$("#ap-tailor").checked; a.authorized_countries = unlist(val("#ap-auth"));
    a.salary_expectation = val("#ap-sal"); a.available_from = val("#ap-from"); a.school = val("#ap-school"); a.degree = val("#ap-deg"); a.how_did_you_hear = val("#ap-heard");
    a.willing_to_relocate = $("#ap-reloc").checked; a.accept_privacy_notices = $("#ap-notice").checked;
    wr.letters = val("#wr-let"); wr.messages = val("#wr-msg"); wr.avoid = val("#wr-no"); wr.reword = $("#wr-re").checked;
    wr.stories = $("#wr-st").value.split("\n").map((l) => l.split("|").map((x) => x.trim())).filter((x) => x[0]).map(([did, hard = "", result = ""]) => ({ did, hard, result }));
    a.facts = Object.fromEntries($$("[data-topic]").map((i) => [i.dataset.topic, i.value.trim()]).filter((p) => p[1]));
    a.answers = Object.fromEntries($("#ap-ans").value.split("\n").map((l) => l.split("=")).filter((p) => p.length >= 2 && p[0].trim()).map(([k, ...v]) => [k.trim(), v.join("=").trim()]));
  });
}

async function setAlerts(el, d) {
  const n = d.notify, mail = n.TOUCHGRASS_IMAP_USER && n.TOUCHGRASS_IMAP_PASSWORD, s = d.settings, box = await api("/api/replies");
  el.innerHTML = `<section class="card"><h2>Your email ${mail ? '<span class="pill green">Connected</span>' : ""}</h2>
      ${box.note ? `<p class="banner nudge">${esc(box.note)}</p>` : ""}<p>Connect the mailbox you apply from. touchgrass looks for:</p><ul style="margin-top:6px"><li><b>Replies</b> to your applications, referral asks and cold messages, all under <a href="#/applications/replies">Applications</a>. It asks before it changes a stage.</li><li><b>Messages you sent</b> to people touchgrass helped you write to: who they went to and when, so that it can remind you once. It does not read their text.</li><li><b>Job alerts</b> you set up on LinkedIn, Indeed, Naukri, Glassdoor or Wellfound. Their jobs join your list.</li></ul>
      <p class="small muted" style="margin:10px 0">Read only: nothing is sent, deleted or marked. What it reads stays on this computer.</p>
      ${mail ? `<div class="row"><button id="mc-check">Check now</button><button class="link" id="mc-off">Disconnect</button></div>` : `<form id="mc"><div class="fields">
        ${field("mc-user", "Email address", s.candidate.email, "The one on your applications.", 'type="email" autocomplete="off" required')}
        ${field("mc-pass", "App password", "", "Not your normal password. Outlook and Hotmail: leave this empty.", 'type="password" autocomplete="new-password"')}</div><div id="mc-ms"></div>
        <details class="small" style="margin:6px 0 12px"><summary>How do I get an app password?</summary><ol style="margin-top:8px"><li>Gmail: turn on 2-Step Verification in your Google account.</li><li>Open ${out("https://myaccount.google.com/apppasswords", "myaccount.google.com/apppasswords")}, type "touchgrass" and create it.</li><li>Paste the 16 letters above. You can delete it there at any time.</li></ol><p>Yahoo, iCloud, Zoho and Fastmail have the same thing under account security. Work or university accounts may need an administrator to allow it.</p></details><details class="small" id="mc-more" style="margin:0 0 12px"><summary>My provider needs a mail server name</summary><div style="margin-top:8px">${field("mc-host", "Mail server", "", "touchgrass finds it by itself for most addresses. Your provider calls it the IMAP server.")}</div></details>
        <button class="primary">Connect</button></form>`}</section>
    <section class="card"><h2>New jobs on your phone</h2><p class="small muted" style="margin-bottom:10px">A message after each scan that finds matches.</p>
      ${keyForm("n", "Channel", [["NTFY_URL", "ntfy topic address"], ["DISCORD_WEBHOOK_URL", "Discord webhook"], ["SLACK_WEBHOOK_URL", "Slack webhook"], ["TELEGRAM_BOT_TOKEN", "Telegram bot token"], ["TELEGRAM_CHAT_ID", "Telegram chat id"]].map(([k, l]) => [k, l, n[k]]))}
      <button id="n-test" style="margin-top:12px">Send a test</button></section>
    <section class="card"><h2>Finding people</h2><label class="tick"><input type="checkbox" id="ps" ${s.search.no_people_search ? "" : "checked"}> Search the web for people who work at a company</label><p class="small muted" style="margin:6px 0 10px">Free, no account. The search (Exa, or You.com when Exa is busy) receives the company's name and the kind of job, nothing about you. A free key from exa.ai allows more searches a day; one from hunter.io adds addresses it has seen published.</p>${keyForm("h", "Key", [["EXA_API_KEY", "Exa API key (optional)", n.EXA_API_KEY], ["HUNTER_API_KEY", "Hunter API key (optional)", n.HUNTER_API_KEY]])}</section>
    <section class="card"><h2>People you know</h2><p class="small muted">Upload Connections.csv from LinkedIn (Settings, Data privacy, Get a copy of your data) and jobs show who you know there. The file stays on this computer.</p><input type="file" id="conn" accept=".csv" aria-label="Connections.csv" style="margin-top:10px"></section>`;
  wireKey("n"); wireKey("h");
  if ($("#mc")) $("#mc").onsubmit = (e) => { e.preventDefault(); busy(e.submitter, "Signing in", async (say) => {
    const ms = await post("/api/mail/connect", { user: $("#mc-user").value, password: $("#mc-pass").value, host: $("#mc-host").value }).catch((err) => { if (/mail server/i.test(err.message)) { $("#mc-more").open = true; $("#mc-host").focus(); } throw err; });
    if (ms.code) { // Outlook: the sign-in happens on Microsoft's page, touchgrass never sees the password
      $("#mc-ms").innerHTML = `<div class="banner nudge"><b>Finish on Microsoft's page.</b> Open ${out(ms.page, ms.page.replace("https://", ""))} and type this code: <b class="kbd" style="font-size:1.3em">${esc(ms.code)}</b><div class="small">You allow "Read your mail" and nothing else. You can take it back in your Microsoft account at any time.</div></div>`;
      await runTask(Promise.resolve(ms), say);
    }
    say("Reading");
    const r = await runTask(post("/api/mail/check"), say).catch(() => ({}));
    toast(`Connected. ${r.new ? many(r.new, "reply", "replies") + " found." : "No replies found yet."}`);
    await loadStatus(); await route();
  }); };
  if ($("#mc-check")) $("#mc-check").onclick = (e) => busy(e.currentTarget, "Reading", async (say) => { const r = await runTask(post("/api/mail/check"), say); toast(r.new ? `${many(r.new, "new reply", "new replies")}.` : "No new replies."); });
  if ($("#mc-off")) $("#mc-off").onclick = (e) => busy(e.currentTarget, "Removing", async () => { await post("/api/mail/disconnect"); toast("Disconnected. The password is gone from this computer."); await loadStatus(); await route(); });
  $("#ps").onchange = async (e) => { s.search.no_people_search = !e.target.checked; await saveSettings(s); toast("Saved."); };
  $("#n-test").onclick = (e) => busy(e.currentTarget, "Sending", async () => { const r = await post("/api/notify/test"); toast(r.sent?.length ? "Sent to " + r.sent.join(", ") + "." : "Nothing is set up yet.", !r.sent?.length); });
  $("#conn").onchange = async (e) => { const f = e.target.files[0]; if (!f) return; try { const r = await api("/api/connections", { body: await f.text(), raw: true }); toast(`${many(r.contacts, "contact")} saved. You know people at ${many(r.companies_with_contacts, "company", "companies")} in your list.`); } catch (err) { toast(err.message, true); } };
}

const kb = (n) => (n >= 1048576 ? (n / 1048576).toFixed(1) + " MB" : n >= 1024 ? (n / 1024).toFixed(1) + " KB" : (n || 0) + " B");
const purposeLabel = (p) => ({ jobs: "Reading job boards and job sites", ai: "Your AI provider", "company research": "Finding people at a company: its public pages, and a web search", notify: "Notifications you set up", "visa data": "Public visa-sponsor data", "email (read-only)": "Your mailbox (read-only)" }[p] || p.replace(/^apply/, "Application form").replace(/^connected site/, "A careers site you connected"));

async function setData(el) {
  const [o, v] = await Promise.all([api("/api/outbound"), api("/api/visa")]);
  const why = {}, sum = o.last_30_days || [], recent = o.recent || [];
  sum.forEach((x) => { const w = (why[x.purpose] ||= { count: 0, sent: 0, hosts: 0 }); w.count += x.count; w.sent += x.sent_bytes; w.hosts++; });
  el.innerHTML = `<section class="card"><h2>What left this computer</h2><p>Your CV, settings and jobs are stored only here. There is no touchgrass account, server or analytics. This is every kind of request made in the last 30 days:</p>
      ${sum.length ? `<table style="margin-top:10px"><thead><tr><th>Why</th><th>Sites</th><th>Requests</th><th>Sent</th></tr></thead><tbody>${Object.entries(why).map(([k, w]) => `<tr><td>${esc(purposeLabel(k))}</td><td>${w.hosts}</td><td>${w.count.toLocaleString()}</td><td>${kb(w.sent)}</td></tr>`).join("")}</tbody></table>
      <details style="margin-top:12px"><summary>The latest requests</summary><div class="scrollx"><table><thead><tr><th>When</th><th>Why</th><th>Where</th><th>Sent</th><th>Received</th></tr></thead><tbody>${recent.map((x) => `<tr><td>${esc(new Date(x.at).toLocaleString())}</td><td>${esc(purposeLabel(x.purpose))}${x.error ? " (failed)" : ""}</td><td>${esc(x.host)}${esc(x.path.length > 60 ? x.path.slice(0, 60) + "..." : x.path)}</td><td>${kb(x.sent_bytes)}</td><td>${kb(x.received_bytes)}</td></tr>`).join("")}</tbody></table></div></details>
      <button id="ob-clear" class="link" style="margin-top:12px">Clear this log</button>` : `<p class="muted" style="margin-top:8px">Nothing yet.</p>`}</section>
    <section class="card"><h2>Backup</h2><p class="small muted">One file with your settings, CV, jobs and documents. <span class="kbd">touchgrass restore file.zip</span> brings it back on any computer.</p><div class="row" style="margin-top:12px"><a class="btn" href="/api/backup">Download backup</a><a class="btn" href="/api/backup?keys=1">With API keys (keep it private)</a></div></section>
    <section class="card"><h2>Browser extension</h2><p class="small muted">Saves jobs from any site you browse and copies your details into forms. Paste this token into it once.</p><div class="row" style="margin-top:10px"><input id="ext-tok" class="grow" type="password" readonly aria-label="Extension token"><button id="ext-show">Show token</button><button id="ext-new" class="link">Make a new one</button></div></section>
    <section class="card"><h2>Visa sponsor registers</h2><p class="small muted">Public lists of employers that sponsored work visas (US and UK), about 10 MB. Job pages then show a company's history.</p><div id="visa-src"></div><button id="visa-dl" style="margin-top:10px">Download</button></section>
    <section class="card"><h2>Share a list</h2><p class="small muted">Open internships and entry-level jobs as a Markdown table, for a GitHub list or your classmates.</p><a class="btn" style="margin-top:10px" href="/api/export/list?levels=intern,entry">Download list</a></section>`;
  const showVisa = (src) => ($("#visa-src").innerHTML = src?.length ? `<ul class="small" style="margin-top:8px">${src.map((x) => `<li>${esc(x.country)}: ${x.employers.toLocaleString()} employers, ${esc(x.name)}, ${esc(x.period)}</li>`).join("")}</ul>` : "");
  showVisa(v.sources);
  if ($("#ob-clear")) $("#ob-clear").onclick = (e) => busy(e.currentTarget, "Clearing", async () => { await post("/api/outbound/clear"); await route(); });
  const token = async (fresh) => { const r = await post("/api/extension/token", { new: fresh }); const i = $("#ext-tok"); i.value = r.token; i.type = "text"; i.select(); };
  $("#ext-show").onclick = (e) => busy(e.currentTarget, "Reading", () => token(false));
  $("#ext-new").onclick = (e) => busy(e.currentTarget, "Making", async () => { await token(true); toast("New token made. The old one stopped working."); });
  $("#visa-dl").onclick = (e) => busy(e.currentTarget, "Downloading", async (say) => { const r = await runTask(post("/api/visa/download"), say); showVisa(r.sources); toast("Saved."); });
}
