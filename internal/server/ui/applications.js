// applications.js: every job the user acted on, by stage, with what comes next.
"use strict";

const STAGES = [
  ["saved", "Saved", "shortlisted", "Save a job on Home or Jobs and it waits here until you apply."],
  ["applied", "Applied", "applied", "Applications you send, here or on the company's site, are tracked from this page."],
  ["interview", "Interviewing", "interview", "When a company wants to talk, set its stage to Interviewing."],
  ["offer", "Offers", "offer,hired", "Good things take time."],
  ["ended", "Ended", "rejected,withdrawn,skipped,closed", "Rejections, closed postings and jobs you turned down end up here."],
];

async function applications(tab = "") {
  const [w, needs, mail] = await Promise.all([api("/api/applications?waiting=1"), api("/api/needs"), api("/api/replies")]);
  const { counts } = await api("/api/search?limit=1&status=applied");
  const n = (st) => st.split(",").reduce((s, k) => s + (counts[k] || 0), 0);
  const fresh = mail.replies.filter((x) => x.new).length;
  tab = tab || (fresh ? "replies" : n("applied") ? "applied" : n("interview") ? "interview" : "saved");
  const waiting = w.applications || [], own = (needs.needs || []).filter((x) => x.kind !== "reply" && x.kind !== "answer"); // those are under Replies
  main().innerHTML = `
    <header class="head"><div><h1>Applications</h1><p class="sub">${n("applied") || n("interview") || n("offer,hired") ? `${many(n("applied"), "application")} waiting for an answer, ${n("interview")} in interviews.` : "Nothing sent yet. Saved jobs are ready when you are."}</p></div>
      <div class="row"><a class="btn" href="/calendar.ics" download title="Interviews, last days to apply and follow-ups, for any calendar app">Add dates to my calendar</a>${mail.connected ? `<button id="mail-check">Check email for replies</button>` : `<a class="btn" href="#/settings/alerts">Connect my email</a>`}${w.mode === "auto" && !w.auto_locked ? `<button class="primary" id="auto-go">Apply to the best matches now</button>` : ""}</div></header>
    ${w.mode === "auto" && w.auto_locked ? `<p class="banner nudge" style="margin-bottom:14px">${esc(w.auto_locked)}.</p>` : ""}
    ${own.length ? `<section class="needs"><h2>Needs you</h2><ul class="plain">${own.map(needRow).join("")}</ul></section>` : ""}
    <nav class="tabs" aria-label="Stage"><a href="#/applications/replies" ${tab === "replies" ? 'aria-current="page"' : ""}>Replies <span class="n">${fresh ? `${fresh} new` : mail.replies.length}</span></a>${STAGES.map(([k, l, st]) => `<a href="#/applications/${k}" ${k === tab ? 'aria-current="page"' : ""}>${l} <span class="n">${n(st)}</span></a>`).join("")}<a href="#/applications/progress" ${tab === "progress" ? 'aria-current="page"' : ""}>Progress</a></nav>
    <div id="stage"></div>`;
  wireNeeds(own);
  if ($("#mail-check")) $("#mail-check").onclick = (e) => busy(e.currentTarget, "Reading", async (say) => {
    const r = await runTask(post("/api/mail/check"), say);
    toast(`${r.new ? many(r.new, "new reply", "new replies") : "No new replies"}.${r.alert_jobs ? ` Your job-alert emails added ${many(r.alert_jobs, "job")}.` : ""}`);
    if (location.hash === "#/applications/replies" || !r.new) await applications(tab); else location.hash = "#/applications/replies";
  });
  if ($("#auto-go")) $("#auto-go").onclick = (e) => busy(e.currentTarget, "Applying", async (say) => {
    const r = await runTask(post("/api/apply/auto"), say);
    toast(`${r.sent.length} sent. ${r.waiting.length ? r.waiting.length + " need you. " : ""}${(r.skipped || []).join(" ")}`);
    await applications(tab);
  });
  if (tab === "progress") return progress($("#stage"));
  if (tab === "replies") return replies($("#stage"), mail);
  const [, , status, hint] = STAGES.find((s) => s[0] === tab) || STAGES[0];
  const load = async (offset) => {
    const { page } = await api(`/api/search?limit=50&offset=${offset}&sort=${tab === "saved" ? "" : "stage"}&status=${status}`);
    const rows = page.jobs.map((x) => { const j = x.job; return `<li data-id="${esc(j.id)}"><div><a class="t" href="#/jobs/${esc(j.id)}">${esc(j.title)}</a>
        <div class="meta"><b>${esc(j.company)}</b> · ${esc(j.location || "Place not stated")}${j.applied_at ? ` · applied ${ago(j.applied_at)}` : ""}${x.until && tab === "saved" ? ` · <b>apply by ${esc(shortDate(x.until))}</b>` : ""}${j.open ? "" : ' · <span class="bad">posting closed</span>'}</div>
        ${j.notes ? `<div class="why"><span>${esc(j.notes.split("\n").pop().replace(/^(.{160}\S*)\s.+$/, "$1…"))}</span></div>` : ""}</div>
      <div class="acts"><select data-stage aria-label="Stage of ${esc(j.title)}">${STATUS.statuses.filter((s) => s !== "new" && s !== "evaluated" || s === j.status).map((s) => `<option value="${s}" ${s === j.status ? "selected" : ""}>${esc(statusLabel(s))}</option>`).join("")}</select>${tab === "saved" ? `<a class="btn primary" href="#/jobs/${esc(j.id)}">Apply</a>` : ""}</div></li>`; }).join("");
    if (offset) $("#rows").insertAdjacentHTML("beforeend", rows);
    else $("#stage").innerHTML = page.total ? `<ul class="jobs" id="rows">${rows}</ul><div class="row" style="justify-content:center;margin-top:18px"><button id="rows-more">Show more</button></div>`
      : `<div class="empty"><h2>Nothing here yet</h2><p>${hint}</p>${tab === "saved" ? `<a class="btn" href="#/jobs">Browse jobs</a>` : ""}</div>`;
    if (!offset) $("#stage").insertAdjacentHTML("beforeend", `<p class="small muted" style="margin-top:26px">Tracked your applications in a spreadsheet until now? <label class="link" style="display:inline;font-size:inherit;margin:0;cursor:pointer">Bring them in<input type="file" id="tracker" accept=".csv,.tsv,.md,.txt" hidden></label> (CSV or Markdown with company and role).</p>`);
    if (!page.total) { wireImport(); return; }
    const next = offset + page.jobs.length;
    $("#rows-more").hidden = next >= page.total;
    $("#rows-more").onclick = () => load(next);
    $$("[data-stage]").forEach((s) => (s.onchange = async () => {
      try { const r = await post(`/api/jobs/${s.closest("li").dataset.id}/status`, { status: s.value }); toast(r.nudge || `Moved to ${statusLabel(s.value).toLowerCase()}.`); await applications(tab); }
      catch (e) { toast(e.message, true); }
    }));
    wireImport();
  };
  const wireImport = () => { $("#tracker").onchange = async (e) => {
    const f = e.target.files[0];
    if (!f) return;
    try { const r = await api("/api/import/tracker", { body: await f.text(), raw: true }); toast(`${many(r.rows, "row")} read: ${r.added} added, ${r.updated} moved to a later stage${r.skipped.length ? `, ${r.skipped.length} without a company or title` : ""}${r.no_date ? `. ${many(r.no_date, "date")} could not be read, so today is used: write them like 2026-12-05` : ""}.`); await applications(tab); }
    catch (err) { toast(err.message, true); }
  }; };
  await load(0);
}

// ---------- replies: from companies, and from people you wrote to ----------

const replyKind = { application: "Applications", referral: "Referrals", cold: "Cold messages" };
const replyWhat = { interview: ["Interview", "green"], assessment: ["Test to take", "green"], offer: ["Offer", "green"], rejection: ["A no", "red"], received: ["Received", ""], message: ["Message", "green"], documents: ["They need something", "amber"],
  answered: ["Answered", "green"], accepted: ["Connected", "green"], away: ["Away", "amber"], bounced: ["Did not arrive", "red"] };
let replyFilter = "";

function replies(el, mail) {
  if (!mail.connected && !mail.replies.length) {
    el.innerHTML = `<div class="empty"><h2>See every answer here</h2><p>Connect the mailbox you apply from. touchgrass then shows answers to your applications, referral asks and cold messages in one place. It only reads: nothing is sent, deleted or marked.</p><a class="btn primary" href="#/settings/alerts">Connect your email</a></div>`;
    return;
  }
  const count = (k) => mail.replies.filter((r) => !k || r.kind === k).length;
  const list = mail.replies.filter((r) => !replyFilter || r.kind === replyFilter);
  const suggestion = new Map(mail.suggestions.map((s) => [s.key, s]));
  el.innerHTML = `${mail.note ? `<p class="banner nudge">${esc(mail.note)}</p>` : ""}
    <div class="chips" role="group" aria-label="Answers to" style="margin-bottom:14px">${[["", "All"], ...Object.entries(replyKind)].map(([k, l]) => `<button data-reply-kind="${k}" aria-pressed="${k === replyFilter}">${l} ${count(k)}</button>`).join("")}</div>
    ${list.length ? `<ul class="jobs">${list.map((r) => replyRow(r, suggestion.get(r.key))).join("")}</ul>` : `<div class="empty"><h2>${mail.replies.length ? "None of these yet" : "No replies yet"}</h2><p>Answers show here as they arrive in your mailbox.</p></div>`}
    <p class="small muted" style="margin-top:16px">${mail.connected ? `Last looked ${mail.last ? esc(ago(mail.last)) : "never"}. touchgrass looks again when you open it and with every scan.` : `<a href="#/settings/alerts">Connect your email</a> to keep this up to date.`}</p>`;
  $$("[data-reply-kind]", el).forEach((b) => (b.onclick = () => { replyFilter = b.dataset.replyKind; replies(el, mail); }));
  const byKey = new Map(mail.replies.map((r) => [r.key, r])), of = (b) => byKey.get(b.closest("li").dataset.key);
  $$("[data-reply-ok]", el).forEach((b) => (b.onclick = () => busy(b, "Saving", async () => { await acceptMail(suggestion.get(of(b).key)); await applications("replies"); })));
  $$("[data-reply-done]", el).forEach((b) => (b.onclick = () => busy(b, "Saving", async () => { await post("/api/mail/dismiss", { key: of(b).key }); await applications("replies"); })));
  $$("[data-reply-wrong]", el).forEach((b) => (b.onclick = () => busy(b, "Removing", async () => { await post("/api/mail/wrong", { key: of(b).key }); await applications("replies"); })));
}

function replyRow(r, s) {
  const [label, tone] = replyWhat[r.what] || ["Message", ""];
  const next = r.what === "documents" ? "Send it in their thread, before the day they name." : r.kind === "application" ? "" : r.what === "answered" ? (r.kind === "referral" ? "Answer within a day. If they said yes, send them the short text about you from the message." : "Answer within a day, in their thread.")
    : r.what === "accepted" ? "You can now write to them on LinkedIn without the 300 character limit." : r.what === "bounced" ? "That address does not work. Try the LinkedIn note, or another person." : "";
  return `<li data-key="${esc(r.key)}"><div><div><span class="pill ${tone}">${label}</span> ${r.new ? `<b>New</b>` : ""}</div>
      <a class="t" href="#/jobs/${esc(r.job_id)}">${r.person ? `${esc(r.person)}, ${esc(r.company)}` : esc(r.company)}</a>
      <div class="meta">${esc(r.title)} · ${{ application: "your application", referral: "your referral message", cold: "your message" }[r.kind]} · ${esc(ago(r.at))}</div>
      <div class="why"><span>${esc(r.text || r.subject)}</span></div>${next ? `<p class="small muted">${next}</p>` : ""}</div>
    <div class="acts">${s ? `<button class="primary" data-reply-ok>Mark ${esc(statusLabel(s.suggested_status).toLowerCase())}</button>` : r.new ? `<button data-reply-done>Done</button>` : ""}<button class="link" data-reply-wrong>Not about this</button></div></li>`;
}

// suggestionList shows news found on a connected site, each with a button that moves the job.
function suggestionList(el, list, empty) {
  el.innerHTML = list.length ? `<ul class="jobs">${list.map((s, i) => `<li><div><a class="t" href="#/jobs/${esc(s.job_id)}">${esc(s.company)}</a><div class="meta">${esc(s.title)}</div><div class="why"><span>${esc(s.evidence || s.subject)}</span></div></div>
    <div class="acts"><button class="primary" data-news="${i}">Mark ${esc(statusLabel(s.suggested_status).toLowerCase())}</button></div></li>`).join("")}</ul>` : `<p class="small muted">${esc(empty)}</p>`;
  $$("[data-news]", el).forEach((b) => (b.onclick = () => busy(b, "Saving", async () => { await acceptMail(list[b.dataset.news]); suggestionList(el, list.filter((_, i) => i !== Number(b.dataset.news)), "Done."); })));
}

// ---------- progress: only once there is something to read from it ----------

async function progress(el) {
  const [i, learn] = await Promise.all([api("/api/insights"), api("/api/learning")]);
  const rep = i.report || {}, max = Math.max(1, ...i.funnel.map((f) => f.count));
  const from = (rep.by_source || []).filter((g) => g.applied);
  el.innerHTML = `<div class="stack">
    ${rep.findings?.length ? `<section class="card"><h2>What your results say</h2><ul class="plain">${rep.findings.map((f) => `<li><span class="pill ${{ "do-more": "green", "do-less": "red", watch: "amber" }[f.kind] || ""}">${esc({ "do-more": "Do more", "do-less": "Do less", watch: "Watch", info: "Note" }[f.kind] || f.kind)}</span> ${esc(f.text)}</li>`).join("")}</ul>${rep.calibration?.verdict ? `<p class="small muted" style="margin-top:8px">${esc(rep.calibration.verdict)}</p>` : ""}</section>` : ""}
    <section class="card"><h2>From found to offer</h2><div class="funnel">${i.funnel.map((f) => `<div><b>${esc(f.stage)}</b><span><i style="width:${f.count ? Math.max(0.4, (f.count / max) * 100) : 0}%"></i></span>${f.count.toLocaleString()}</div>`).join("")}</div>
      <p style="margin-top:12px">${i.response_rate ? `${Math.round(i.response_rate * 100)}% of your applications led to an interview or a test.` : "The share that leads to an interview shows here after your first results."}</p></section>
    <div class="grid g2">
      <section class="card"><h2>Skills to learn next</h2>${rep.learn_next?.length ? `<p class="small muted">Asked for by jobs you want, and not on your CV.</p><table><thead><tr><th>Skill</th><th>Jobs</th><th>Strong fits</th></tr></thead><tbody>${rep.learn_next.slice(0, 8).map((k) => `<tr><td>${esc(k.name)}</td><td>${k.jobs}</td><td>${k.strong_jobs}</td></tr>`).join("")}</tbody></table>` : `<p class="muted">Shows after your first scan.</p>`}</section>
      <section class="card"><h2>Where replies come from</h2>${from.length ? `<table><thead><tr><th>Source</th><th>Applied</th><th>Replies</th><th>Interviews</th></tr></thead><tbody>${from.map((g) => `<tr><td>${esc(g.key)}</td><td>${g.applied}</td><td>${g.responses}</td><td>${g.interviews}</td></tr>`).join("")}</tbody></table>` : `<p class="muted">Shows after your first applications.</p>`}</section></div>
    <section class="card"><div class="row spread"><h2>Scores that learn from your results</h2><button id="relearn">Update now</button></div>
      ${learn.weights ? `<p class="small muted">From ${learn.outcomes} scored applications, ${learn.positives} of which led to an interview.</p><table><thead><tr><th>Part of the score</th><th>Standard</th><th>Yours</th></tr></thead><tbody>${learn.shifts.map((x) => `<tr><td>${esc(x.label)}</td><td>${Math.round(x.from * 100)}%</td><td><b>${Math.round(x.to * 100)}%</b></td></tr>`).join("")}</tbody></table>` : `<p class="muted">Every job is scored with the standard weights for now. ${esc(learn.need || "")}</p>`}</section>
    ${i.usage?.length ? `<section class="card"><h2>AI used this month</h2><table><thead><tr><th>AI</th><th>Calls</th><th>Tokens in and out</th></tr></thead><tbody>${i.usage.map((u) => `<tr><td>${esc(u.provider)} ${esc(u.model || "")}</td><td>${u.calls}</td><td>${u.input_tokens.toLocaleString()} and ${u.output_tokens.toLocaleString()}</td></tr>`).join("")}</tbody></table></section>` : ""}</div>`;
  $("#relearn").onclick = (e) => busy(e.currentTarget, "Updating", async () => { const r = await post("/api/learning"); toast(r.moved ? `${many(r.moved, "job score")} changed.` : "Nothing changed."); await progress(el); });
}
