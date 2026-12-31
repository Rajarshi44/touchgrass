// job.js: one job. Whether to apply comes first, then the posting, then the tools.
"use strict";

async function job(id) {
  const d = await api("/api/jobs/" + id);
  const j = d.job, ev = d.eval, x = d.rank;
  const undecided = ["new", "evaluated", "shortlisted"].includes(j.status), saved = j.status === "shortlisted";
  const blocked = (d.eligibility || []).some((f) => f.block);
  const flags = (j.flags || "").split(" ").filter((f) => flagText[f] && f !== "sponsors-visa" && f !== "no-visa" && !(f === "old-posting" && x.until));
  const talking = ["interview", "offer"].includes(j.status); // what matters now comes first
  const prep = `<section class="card" id="practice-box"><h2>Practise the interview</h2><p class="muted">Loading</p></section><section class="card" id="offer-box" hidden></section>`;
  main().innerHTML = `
    <p style="margin-bottom:14px"><a href="#/jobs" id="back">Back to the list</a></p>
    <header class="head top"><div class="grow"><h1>${esc(j.title)}</h1><p class="sub">${jobMeta(x)}</p>
      <p class="small muted" style="margin-top:4px">${j.source === "manual" ? "Added by you " + ago(j.first_seen) : `${j.open ? "Open" : '<b class="bad">Closed</b>'}, last seen ${ago(j.last_seen)}`}${j.source === "manual" ? "" : d.via ? ` on ${out(d.via.home, esc(d.via.label))}` : " on the company's own board"}</p></div>
      <div class="row">${undecided ? `<button id="save" aria-pressed="${saved}">${saved ? "Saved" : "Save"}</button><button id="pass">Not for me</button>` : `<span class="pill green">${esc(statusLabel(j.status))}</span>`}${/^http/.test(j.url) ? out(j.apply_url || j.url, "Open the posting", "btn") : ""}</div></header>
    ${(d.eligibility || []).map((f) => `<p class="banner ${f.block ? "stop" : "nudge"}" style="margin-bottom:12px"><b>${f.block ? "The posting rules you out" : "Check this first"}.</b> ${esc(f.why)}${f.quote ? ` <span class="small">It says: “${esc(f.quote)}”</span>` : ""}</p>`).join("")}
    <ol class="path" id="path" data-job="${esc(j.id)}" aria-label="Steps for this job"></ol>
    <div class="job"><div class="stack">
      ${ev ? evalCard(ev, d) : `<section class="card"><h2>How it fits</h2>
        ${x.why?.length || flags.length ? `<ul>${x.why.map((w) => `<li class="${w.tone === "warn" ? "care" : ""}">${esc(w.text)}</li>`).join("")}${flags.map((f) => `<li class="care">${esc(flagText[f])}</li>`).join("")}</ul>` : `<p>The posting says too little to compare it with your CV.</p>`}
        ${j.missing ? `<p style="margin-top:8px">Not on your CV: ${esc(j.missing)}</p>` : ""}
        <div class="row" style="margin-top:14px"><button id="eval-btn">Score it with AI</button>${blocked ? `<button id="force-btn" title="Uses an AI call even though a stated rule excludes you">Score it anyway</button>` : ""}<span class="small muted">Reads the posting against your CV and lists what is missing.</span></div></section>`}
      ${talking ? prep : ""}
      <div id="reach-msg"></div>
      <div id="docs" class="stack">${(d.docs || []).map((x) => docCard({ ...x, job_id: j.id, sent: !undecided })).join("")}</div>
      <section class="card"><h2>The posting</h2><div class="prose">${d.description_html || `<p>touchgrass has no text for this one. ${/^http/.test(j.url) ? out(j.url, "Read it on the site") + ", or paste" : "Paste"} it here, so it can be compared with your CV.</p>`}</div>${d.description_html ? "" : `<form id="text-form"><textarea name="text" aria-label="The posting" required style="min-height:120px;margin-top:8px"></textarea><div class="row" style="margin-top:8px"><button type="submit">Save the posting</button></div></form>`}</section>
    </div><div class="stack">
      <section class="card" id="apply-box" aria-live="polite"><h2>Apply through touchgrass</h2><p class="muted">Loading</p></section>
      <section class="card" id="company-box"><h2>What people say about ${esc(j.company)}</h2><p class="muted">Loading</p></section>
      <section class="card" id="reach-box"><h2>People to write to</h2><p class="muted">Loading</p></section>
      <section class="card" id="write-box"><h2>Write for this job</h2><p class="small muted">Uses only facts from your CV, and checks CVs and letters for anything that is not there.</p>
        <div class="row" style="margin-top:10px">${STATUS.kinds.filter((k) => !["referral", "outreach"].includes(k.Key)).map((k) => `<button data-kind="${esc(k.Key)}">${esc(k.Label)}</button>`).join("")}</div>
        <label for="w-notes">Guidance or questions to answer (optional)</label><textarea id="w-notes" style="min-height:64px"></textarea></section>
      ${talking ? "" : prep}
      <section class="card" id="track-box"><h2>Track it</h2><label for="st">Stage</label><select id="st" style="width:100%">${STATUS.statuses.map((s) => `<option value="${s}" ${s === j.status ? "selected" : ""}>${esc(statusLabel(s))}</option>`).join("")}</select>
        <label for="st-note">Note</label><input id="st-note" style="width:100%" placeholder="Recruiter's name, next step">
        ${undecided ? "" : `<label for="iv-at">Interview, in your own time (${esc(Intl.DateTimeFormat().resolvedOptions().timeZone.replace(/_/g, " "))})</label><div class="row"><input id="iv-at" type="datetime-local" class="grow" value="${d.interview ? localTime(d.interview.at) : ""}"><input id="iv-min" type="number" min="5" step="5" value="${d.interview?.minutes || 60}" style="width:84px" aria-label="Minutes"></div><input id="iv-where" style="width:100%;margin-top:8px" placeholder="Address or video link" aria-label="Where" value="${esc(d.interview?.where || "")}"><p class="small muted" style="margin-top:6px"><button class="link" id="iv-save">${d.interview ? "Change the interview" : "Add the interview"}</button>, then <a href="/calendar.ics" download>add it to your calendar</a>.</p>`}
        <div class="row" style="margin-top:12px"><button id="st-save">Save stage</button><button id="check-btn" class="link">Is it still open?</button><button id="del-btn" class="link danger">Delete</button></div>
        ${d.history?.length ? `<details style="margin-top:14px"><summary>History</summary><ul class="plain small">${d.history.map((h) => `<li>${esc(new Date(h.at).toLocaleDateString())}: ${esc(h.kind === "status" ? statusLabel(h.to) : h.kind)}${h.note ? ", " + esc(h.note) : ""}</li>`).join("")}</ul></details>` : ""}</section>
      <section class="card small"><h2>Visa</h2>${visaBlock(d)}</section>
      ${d.twins?.length ? `<section class="card small"><h2>The same role, listed again</h2><ul class="plain">${d.twins.slice(0, 12).map((t) => `<li><a href="#/jobs/${esc(t.id)}">${esc(t.location || "Place not stated")}</a> <span class="muted">${t.posted_at ? "posted " + ago(t.posted_at) : "found " + ago(t.first_seen)}</span></li>`).join("")}</ul></section>` : ""}
      ${costLine(d.cost, ev) ? `<p class="small muted">${costLine(d.cost, ev)}</p>` : ""}
    </div></div>`;

  if (history.length > 1) $("#back").onclick = (e) => { e.preventDefault(); history.back(); };
  wireDrafts(j.id);
  loadApply(j.id, talking);
  loadPath(j.id).catch(() => {});
  loadPractice(j.id, j.status).catch((e) => { if ($("#practice-box")) $("#practice-box").innerHTML = `<h2>Practise the interview</h2><p class="small bad">${esc(e.message)}</p>`; });
  loadCompanyBox(j.id, j.company).catch((e) => { if ($("#company-box")) $("#company-box").innerHTML = `<h2>What people say about ${esc(j.company)}</h2><p class="small bad">${esc(e.message)}</p>`; });
  loadReach(j.id).catch((e) => { if ($("#reach-box")) $("#reach-box").innerHTML = `<h2>People to write to</h2><p class="small bad">${esc(e.message)}</p>`; });
  const again = (label, fn) => (e) => busy(e.currentTarget, label, async (say) => { await fn(say); await job(j.id); });
  if (undecided) {
    $("#save").onclick = again("Saving", () => post(`/api/jobs/${j.id}/status`, { status: saved ? "new" : "shortlisted" }));
    $("#pass").onclick = (e) => busy(e.currentTarget, "Hiding", async () => {
      await post(`/api/jobs/${j.id}/pass`, {});
      toast("Won't be shown again.", false, { label: "Undo", run: async () => { await post(`/api/jobs/${j.id}/pass`, { undo: true }); location.hash = "#/jobs/" + j.id; route(); } });
      history.length > 1 ? history.back() : (location.hash = "#/jobs");
    });
  }
  const talkAt = $("#iv-at")?.value;
  const saveTalk = async () => { const at = $("#iv-at").value; await post(`/api/jobs/${j.id}/interview`, { at: at ? new Date(at).toISOString() : "0001-01-01T00:00:00Z", minutes: Number($("#iv-min").value) || 60, where: $("#iv-where").value }); return at; };
  $("#st-save").onclick = (e) => busy(e.currentTarget, "Saving", async () => {
    const talk = $("#iv-at")?.value && $("#iv-at").value !== talkAt; // a date typed above must not be lost
    const r = await post(`/api/jobs/${j.id}/status`, { status: $("#st").value, note: $("#st-note").value });
    if (talk) await saveTalk();
    toast(r.nudge || `Saved: ${statusLabel(r.job.status).toLowerCase()}${talk ? ", with the interview" : ""}`);
    await job(j.id);
  });
  if ($("#iv-save")) $("#iv-save").onclick = again("Saving", async () => {
    const at = $("#iv-at").value;
    if (!at && !d.interview) { $("#iv-at").focus(); throw new Error("Pick the day and time first."); }
    await saveTalk();
    toast(at ? "Saved. Home reminds you in the week before." : "Interview removed.");
  });
  if ($("#eval-btn")) $("#eval-btn").onclick = again("Scoring", (say) => runTask(post(`/api/jobs/${j.id}/evaluate`), say));
  if ($("#force-btn")) $("#force-btn").onclick = again("Scoring", (say) => runTask(post(`/api/jobs/${j.id}/evaluate`, { force: true }), say));
  if ($("#text-form")) $("#text-form").onsubmit = (e) => { e.preventDefault(); const text = e.target.text.value; busy(e.submitter, "Saving", async () => { await post(`/api/jobs/${j.id}/text`, { text }); await job(j.id); toast("Saved."); }); };
  $("#check-btn").onclick = again("Checking", async () => { const r = await post(`/api/jobs/${j.id}/check`); toast((r.result.open ? "Looks open: " : "Looks closed: ") + r.result.reason); });
  $("#del-btn").onclick = (e) => {
    const b = e.currentTarget;
    if (b.dataset.sure !== "1") { b.dataset.sure = "1"; b.textContent = "Delete for good?"; toast("This removes the job and its history. Files made for it stay in your output folder."); return; }
    busy(b, "Deleting", async () => { await post(`/api/jobs/${j.id}/delete`); location.hash = "#/jobs"; });
  };
  $$("[data-kind]").forEach((b) => (b.onclick = () => busy(b, "Writing", async (say) => {
    if (b.dataset.kind === "answers" && !$("#w-notes").value.trim()) { $("#w-notes").focus(); throw new Error("Paste the form's questions in the box below first."); }
    const r = await runTask(post(`/api/jobs/${j.id}/write`, { kind: b.dataset.kind, notes: $("#w-notes").value }), say);
    await job(j.id);
    toast(r.doc.warning || "Written.", !!r.doc.warning);
    $("#docs").scrollIntoView({ block: "start" });
  })));
}

// localTime is a time as a datetime-local field wants it.
function localTime(iso) {
  const t = new Date(iso);
  return new Date(t - t.getTimezoneOffset() * 60000).toISOString().slice(0, 16);
}

// Past sponsorship from public registers. Worded as history, never as a promise.
function visaBlock(d) {
  if (!d.visa_data) return `<p>Need a visa? Download public sponsor data under <a href="#/settings/data">Settings</a> to see whether ${esc(d.job.company)} sponsored before.</p>`;
  if (!d.visa?.length) return `<p>${esc(d.job.company)} is not in the downloaded US/UK sponsor registers. It may be registered under another name.</p>`;
  return `<ul class="plain">${d.visa.map((m) => `<li><b>${esc(m.country)}</b>: ${esc(m.summary)}<div class="small muted">${esc(m.source.name)}, ${esc(m.source.period)}${m.source.url ? ` · <a href="${esc(safeURL(m.source.url))}" target="_blank" rel="noopener noreferrer">source</a>` : ""}</div></li>`).join("")}</ul><p class="small muted">Past sponsorship, not a promise for this job. Ask the recruiter.</p>`;
}

// ---------- applying ----------

const APP_STATE = {
  ready: ["Ready to send", "green", "Everything below is filled in. Check it, change anything, then send."],
  needs_you: ["Needs your answers", "amber", "Answer the highlighted questions, then send."],
  sign_in: ["Sign-in needed", "amber", "This site wants you to sign in or create an account. Open it in the touchgrass browser and sign in there. touchgrass then fills in each page as it appears; you check it and press the buttons."],
  captcha: ["Human check", "amber", "The site checks that you are a person, and touchgrass never gets around that. Open it in the touchgrass browser and pass the check. touchgrass fills in the form there; you press Submit."],
  in_browser: ["Open in the browser", "", "Finish it in the touchgrass browser window. Each new page is filled in for you; what you type yourself stays. touchgrass records it as soon as the site confirms."],
  unconfirmed: ["Did it arrive?", "amber", "touchgrass pressed Submit once, but the site never confirmed it. It will not send it again by itself. Look for an email from them, then say which it was."],
  submitted: ["Sent", "green", ""],
  failed: ["Didn't go through", "red", ""],
};

async function loadApply(jobId, talking = false) {
  const box = $("#apply-box");
  if (!box) return;
  const r = await api("/api/applications?job=" + jobId);
  const x = (r.applications || []).find((a) => a.state !== "discarded");
  const sent = (r.applications || []).filter((a) => a.state === "submitted");
  const head = `<div class="row spread"><h2>Apply through touchgrass</h2>${x ? `<span class="pill ${APP_STATE[x.state]?.[1] || ""}">${esc(APP_STATE[x.state]?.[0] || x.state)}</span>` : ""}</div>`;
  if (!x || x.state === "failed" && !x.answers?.length) {
    box.innerHTML = head + (x ? `<p class="small bad">${esc(x.reason)}</p>` : "") + `<p class="muted small">touchgrass opens the application form in its own browser, fills it from your profile and CV, attaches your CV, and shows you every answer before anything is sent. Questions it can't answer truthfully come back to you. ${r.mode === "auto" ? (r.auto_locked ? esc(r.auto_locked) : "Automatic mode is on") : r.mode === "batch" ? "You approve several at a time" : "You approve each one"}: <a href="#/settings/applying">change</a>.</p>
      <div class="row"><button class="${talking ? "" : "primary"}" id="ap-prep">Prepare application</button></div>`;
    if (talking && !x) box.innerHTML = head + `<p class="muted small">You are already in touch with them, so nothing is left to send here.</p><details class="small"><summary>Apply again anyway</summary><div class="row" style="margin-top:8px"><button id="ap-prep">Prepare application</button></div></details>`;
    const prep = (force) => (e) => busy(e.currentTarget, "Filling the form", async (p) => {
      const out = await runTask(post(`/api/jobs/${jobId}/apply${force ? "?force=1" : ""}`), p);
      if (out.blocked) return blockedBox(box, head, out, prep(true));
      loadApply(jobId);
    });
    $("#ap-prep").onclick = prep(false);
    return;
  }
  if (x.state === "submitted") {
    box.innerHTML = head + `<p>Sent ${esc(new Date(x.submitted_at).toLocaleString())} by ${x.submitted_by === "you" ? "you, in the touchgrass browser" : "touchgrass"}. ${x.email_confirmed_at ? "The company's confirmation email arrived." : "No confirmation email seen yet."}</p>
      ${x.confirmation ? `<p class="small muted">The site said: “${esc(x.confirmation.slice(0, 200))}”</p>` : ""}
      <details><summary>What was sent</summary>${answersTable(x, false)}</details>
      ${x.sent_cv_url ? `<p class="small"><a href="${esc(x.sent_cv_url)}" target="_blank" rel="noopener">The CV they have</a> (${x.sent_tailored ? "the one written for this job" : "your general CV"})</p>` : ""}
      ${x.screenshot_url ? `<p class="small"><a href="${esc(x.screenshot_url)}" target="_blank" rel="noopener">Picture of the page after sending</a></p>` : ""}`;
    return;
  }
  box.innerHTML = head + `<p class="small">${esc(APP_STATE[x.state]?.[2] || "")} ${x.reason && x.state !== "ready" ? `<span class="muted">(${esc(x.reason)})</span>` : ""}</p>
    ${x.cv_note ? `<div class="banner nudge">${esc(x.cv_note)} Read it on this page: change it, or say that it is true.</div>` : ""}
    ${x.state === "ready" && x.reason ? `<div class="banner nudge">${esc(x.reason[0].toUpperCase() + x.reason.slice(1))}.</div>` : ""}
    ${x.answers?.length ? answersTable(x, true) : ""}
    <div class="row" style="margin-top:12px">
      ${x.state === "in_browser" || x.state === "unconfirmed" ? `<button class="primary" id="ap-done">${x.state === "unconfirmed" ? "Yes, it arrived" : "I submitted it"}</button>` : `<button class="primary" id="ap-send" ${x.state === "sign_in" || x.state === "captcha" ? "disabled" : ""}>Send application</button>`}
      ${x.answers?.length && x.state !== "in_browser" && x.state !== "unconfirmed" ? `<button id="ap-save">Save for later</button>` : ""}
      <button id="ap-open">${x.state === "in_browser" ? "Show the window again" : "Open in the browser to finish"}</button>
      <button id="ap-drop">${x.state === "unconfirmed" ? "No, start again" : "Discard"}</button>
      ${x.screenshot_url ? `<a class="btn" href="${esc(x.screenshot_url)}" target="_blank" rel="noopener">See the form page</a>` : ""}
    </div>`;
  const collect = () => { const m = {}; $$("[data-ans]").forEach((i) => { if (i.value !== i.dataset.was) m[i.dataset.ans] = i.value; }); return m; };
  const save = async () => { const m = collect(); if (Object.keys(m).length) await post(`/api/applications/${x.id}/answers`, { answers: m }); };
  if ($("#ap-save")) $("#ap-save").onclick = (e) => busy(e.currentTarget, "Saving", async () => { await save(); toast("Saved."); loadApply(jobId); });
  // The first highlighted question that has no answer yet.
  const open = () => $$("tr.need [data-ans]", box).find((i) => !i.value.trim());
  const send = (force) => (e) => open() ? (open().scrollIntoView({ block: "center" }), open().focus({ preventScroll: true }), toast("This question still needs your answer.", true)) : busy(e.currentTarget, "Sending", async (p) => {
    await save();
    const r = await runTask(post(`/api/applications/${x.id}/submit${force ? "?force=1" : ""}`), p);
    if (r.blocked) return blockedBox(box, head, r, send(true));
    const y = r.application;
    toast(y.state === "submitted" ? `Sent to ${y.company}. Marked as applied.` : y.state === "ready" ? "Not sent yet: the form had more questions. Read the new answers, then send." : APP_STATE[y.state]?.[0] + ": " + (y.reason || ""), y.state !== "submitted");
    await route();
    $("#apply-box")?.scrollIntoView({ block: "center" });
  });
  if ($("#ap-send")) $("#ap-send").onclick = send(false);
  if ($("#ap-done")) $("#ap-done").onclick = (e) => busy(e.currentTarget, "", async () => { await post(`/api/applications/${x.id}/done`); toast("Recorded as applied."); await route(); $("#apply-box")?.scrollIntoView({ block: "center" }); });
  $("#ap-open").onclick = (e) => busy(e.currentTarget, "Opening", async (p) => { await save(); await runTask(post(`/api/applications/${x.id}/open`), p); toast("Opened in the touchgrass browser window."); loadApply(jobId); });
  $("#ap-drop").onclick = async () => { await post(`/api/applications/${x.id}/discard`); loadApply(jobId); };
}

// A check stopped the application before anything was opened or sent. The user may go on.
function blockedBox(box, head, out, goOn) {
  const what = { applied: "You already applied", repost: "Same role, posted again", closed: "The posting has closed", unconfirmed: "It may have arrived already" }[out.blocked] || "Stopped";
  box.innerHTML = head + `<div class="banner nudge"><b>${esc(what)}.</b> ${esc(out.why)} Nothing was sent.</div>
    <div class="row"><button id="ap-anyway">Apply anyway</button><button id="ap-back">Leave it</button></div>`;
  $("#ap-anyway").onclick = goOn;
  $("#ap-back").onclick = () => loadApply(location.hash.split("/").pop());
}

function answersTable(x, editable) {
  const field = (a) => {
    if (!editable || a.kind === "file") return esc(a.kind === "file" ? (a.answer || "").split(/[\\/]/).pop() : a.answer || "Left empty");
    const attrs = `data-ans="${esc(a.id)}" data-was="${esc(a.answer || "")}" aria-label="${esc(a.label)}"`;
    if (a.kind === "checkbox") return `<select ${attrs}><option value="">Leave unticked</option><option value="yes" ${a.answer ? "selected" : ""}>Tick it</option></select>`;
    if (a.options?.length && a.kind !== "checkboxes") return `<select ${attrs}><option value="">Choose</option>${a.options.map((o) => `<option ${o === a.answer ? "selected" : ""}>${esc(o)}</option>`).join("")}</select>`;
    if (a.kind === "textarea") return `<textarea ${attrs} style="min-height:60px">${esc(a.answer || "")}</textarea>${a.max ? `<div class="small muted">At most ${a.max} characters</div>` : a.hint && /\d/.test(a.hint) ? `<div class="small muted">${esc(a.hint)}</div>` : ""}`;
    return `<input ${attrs} value="${esc(a.answer || "")}">`;
  };
  return `<table class="answers"><thead><tr><th>Question</th><th>Answer</th><th>From</th></tr></thead><tbody>${(x.answers || []).filter((a) => a.source !== "skipped" || a.required || a.need).map((a) => `
    <tr class="${a.need || a.failed || editable && a.new ? "need" : ""}"><td>${editable && a.new ? `<span class="pill amber">New</span> ` : ""}${esc(a.label.replace(/\s*\*+\s*$/, ""))}${a.nth ? ` (${a.nth + 1})` : ""}${a.required ? " *" : ""}${a.need ? `<div class="small care">${esc(a.need)}</div>` : ""}${a.failed ? `<div class="small bad">${esc(a.failed)}</div>` : ""}</td>
    <td>${field(a)}${a.source === "cv (AI)" ? (a.evidence ? `<div class="small muted">From your CV: “${esc(a.evidence)}”</div>` : `<div class="small care">Drafted by AI, and no single CV line backs it. Read it before sending.</div>`) + (a.worded && a.evidence ? `<div class="small care">The AI chose this answer. Is it right?</div>` : "") : ""}</td><td class="small muted">${esc(a.source === "remembered" ? "your answer on an earlier form" : a.source || "")}</td></tr>`).join("")}</tbody></table>`;
}

function costLine(c, ev) {
  if (!c || !c.calls) return ev ? "No AI call was spent on this job." : "";
  const tokens = (c.input_tokens || 0) + (c.output_tokens || 0);
  if (!tokens) return `${c.calls} AI call${c.calls === 1 ? "" : "s"} on this job (your AI tool does not report tokens).`;
  return `AI used on this job: ${tokens.toLocaleString()} tokens in ${c.calls} call${c.calls === 1 ? "" : "s"}${c.usd != null ? `, about $${c.usd.toFixed(4)}` : " (set your model's price in Settings to see the cost)"}.`;
}

function evalCard(ev, d) {
  const dims = d.dimensions.map((dim) => {
    const s = ev.scores?.[dim.Key];
    if (!s) return "";
    return `<div class="dim"><b>${esc(dim.Label)}</b><span class="dots" role="img" aria-label="${s.score} of 5">${[1, 2, 3, 4, 5].map((i) => `<i class="${i <= s.score ? "on" : ""}"></i>`).join("")}</span><span class="muted">${esc(s.why)}</span></div>`;
  }).join("");
  return `<section class="card">
    <h2>${esc(verdictText(d.job.verdict))}: ${Number(d.job.score).toFixed(1)} out of 5</h2>
    <p>${esc(ev.summary)}</p>
    <div class="dims">${dims}</div>
    <details style="margin-top:14px"><summary>Full report</summary><div class="prose">${d.report_html}</div></details>
    <button id="eval-btn" class="link" style="margin-top:12px">Score again</button></section>`;
}

// How a text came about, and what touchgrass took out of it.
const madeLine = (doc) => ({
  own: ["ok", "Your own words.", doc.kind === "cv" ? "Every line comes from your CV; the AI only chose which ones and in what order." : "Every sentence about you comes from your CV. The rest quotes the posting, or is a greeting or a wish to talk."],
  worded: ["nudge", "The AI chose the words.", "touchgrass cannot prove a text like this. Read every sentence."],
  typed: ["", "You wrote or changed this.", ""],
}[["cv", "cover", "outreach", "followup", "referral", "answers"].includes(doc.kind) ? doc.made : ""]);
const leftOut = (list, open) => list?.length ? `<details class="small" ${open ? "open" : ""} style="margin:8px 0"><summary>${list.length} thing${list.length === 1 ? "" : "s"} the AI wrote ${list.length === 1 ? "was" : "were"} left out</summary><p class="muted">None of this is in your own words, so it is not in the text. If something here is true, add it to your CV and write again.</p><ul>${list.map((x) => `<li>${esc(x)}</li>`).join("")}</ul></details>` : "";
const without = (list) => list?.length ? `<details class="small" style="margin:8px 0"><summary>${list.length} line${list.length === 1 ? "" : "s"} of your CV ${list.length === 1 ? "is" : "are"} not in this version</summary><p class="muted">The AI chose the lines that answer this posting. To have one back, ask for it below.</p><ul>${list.map((x) => `<li>${esc(x)}</li>`).join("")}</ul></details>` : "";

function docCard(doc) {
  const made = madeLine(doc);
  const kind = (STATUS.kinds.find((k) => k.Key === doc.kind) || {}).Label || doc.kind;
  const probs = (doc.problems || []);
  return `<section class="card">
    <div class="row spread"><h2>${esc(kind)}</h2><div class="row">
      ${doc.pdf_url ? `<a class="btn primary" href="${esc(doc.pdf_url)}" target="_blank" rel="noopener">Open PDF</a>` : ""}
      ${doc.html_url ? `<a class="btn" href="${esc(doc.html_url)}" target="_blank" rel="noopener">Print view</a>` : ""}
      ${["cv", "cover"].includes(doc.kind) ? `<a class="btn" href="/api/jobs/${esc(doc.job_id)}/word/${esc(doc.kind)}">Word</a>` : ""}
      <button data-copy="${esc(doc.kind)}">Copy text</button></div></div>
    ${made ? `<p class="${made[0] ? "banner " + made[0] : "small muted"}"><b>${made[1]}</b> ${made[2]}</p>` : ""}
    ${leftOut(doc.left_out)}${without(doc.without)}
    ${(doc.dropped || []).length ? `<p class="banner nudge">Your own CV shows ${esc(doc.dropped.join(", "))} and the posting asks for ${doc.dropped.length > 1 ? "them" : "it"}, but this version leaves ${doc.dropped.length > 1 ? "them" : "it"} out.</p>` : ""}
    ${probs.length && !doc.held && ["cv", "cover"].includes(doc.kind) && probs.some((p) => p.hard) ? `<p class="banner ok">You said that ${esc(probs.filter((p) => p.hard).map((p) => "“" + p.token + "”").join(", "))} is true, so this goes with your application. Consider adding it to your own CV.</p>`
      : probs.length ? `<div class="banner nudge"><b>${doc.sent ? "Not in your CV" : "Check these before sending"}.</b> ${doc.sent ? "Know them before an interview:" : "These are not your CV's own words:"}<ul class="problems">${probs.map((p) => `<li class="${p.hard ? "hard" : ""}">${esc(p.token)}${(p.line || "").trim() && !p.line.trim().startsWith(p.token.replace(/…$/, "")) ? ` <span class="muted small">in “${esc(p.line.trim().slice(0, 110))}”</span>` : ""}${p.why ? `<div class="small">${esc((p.why[0].toUpperCase() + p.why.slice(1)).replace(/[.\s]*$/, "."))}</div>` : ""}</li>`).join("")}</ul>${doc.held && !doc.sent ? `<p style="margin:10px 0">Until this is settled, ${doc.kind === "cover" ? "this letter stays out of your application" : "your general CV goes with your application"}. Change the text, or say that it is true.</p><button data-vouch="${esc(doc.kind)}">It is true, use it</button>` : ""}</div>` : ""}
    ${doc.unread ? `<p class="banner nudge">This is in ${esc(doc.unread)}. There touchgrass checks only numbers and names against your CV, so read every sentence yourself.</p>` : ""}
    ${doc.ats ? `<div class="banner ${doc.ats.ok ? "ok" : "nudge"}"><b>${doc.ats.ok ? "Readable by tracking systems" : "Check the PDF"}.</b> ${esc(doc.ats.note)}
      <span class="small muted">touchgrass read its own PDF back as plain text, the way an applicant tracking system does${doc.ats.samples?.length ? `; words that did not come back: ${esc(doc.ats.samples.join(", "))}` : ""}.</span></div>` : ""}
    <details ${doc.kind === "cv" ? "" : "open"}><summary>Preview</summary><div class="prose">${doc.html}</div></details>
    <form class="row" data-revise="${esc(doc.kind)}" style="margin-top:14px;flex-wrap:nowrap"><input name="ask" class="grow" aria-label="What to change in the ${esc(kind)}" placeholder="Ask for a change: make it shorter, start with my last job" required><button type="submit">Change it</button></form>
    <div class="row" style="margin-top:8px"><button class="link" data-edit="${esc(doc.kind)}">Edit the text</button><button class="link" data-versions="${esc(doc.kind)}">Earlier versions</button></div>
    <div data-more="${esc(doc.kind)}"></div>
    <textarea hidden data-src="${esc(doc.kind)}">${esc(doc.markdown)}</textarea></section>`;
}

// Changing a draft: ask the AI, edit by hand, or put an earlier version back. Each one adds
// a version, so nothing is lost.
function wireDrafts(jobId) {
  const save = (b, label, kind, body) => busy(b, label, async (say) => {
    const r = await runTask(post(`/api/jobs/${jobId}/drafts/${kind}`, body), say);
    await job(jobId);
    toast(r.doc.warning || "Done. The version before it is under Earlier versions.", !!r.doc.warning);
  });
  $$("[data-revise]").forEach((f) => (f.onsubmit = (e) => { e.preventDefault(); save(e.submitter, "Changing", f.dataset.revise, { ask: f.ask.value }); }));
  $$("[data-vouch]").forEach((b) => (b.onclick = () => busy(b, "", async () => { await post(`/api/jobs/${jobId}/drafts/${b.dataset.vouch}`, { vouch: true }); await job(jobId); })));
  $$("[data-edit]").forEach((b) => (b.onclick = () => {
    const kind = b.dataset.edit, box = $(`[data-more="${kind}"]`);
    box.innerHTML = `<label for="ed-${esc(kind)}">Text (Markdown)</label><textarea id="ed-${esc(kind)}" style="min-height:50vh;font-family:ui-monospace,Consolas,monospace"></textarea><div class="row" style="margin-top:8px"><button class="primary" data-ok>Save this version</button><button data-no>Cancel</button></div>`;
    const t = $("textarea", box);
    t.value = $(`textarea[data-src="${kind}"]`).value;
    t.focus();
    $("[data-ok]", box).onclick = (e) => save(e.currentTarget, "Saving", kind, { markdown: t.value });
    $("[data-no]", box).onclick = () => { box.innerHTML = ""; b.focus(); };
  }));
  $$("[data-versions]").forEach((b) => (b.onclick = () => busy(b, "Loading", async () => {
    const kind = b.dataset.versions, box = $(`[data-more="${kind}"]`);
    if ($(".versions", box)) { box.innerHTML = ""; return; }
    const { drafts } = await api(`/api/jobs/${jobId}/drafts/${kind}`);
    box.innerHTML = drafts.length < 2 ? `<p class="small muted versions" style="margin-top:8px">No earlier version yet. Each change you make adds one.</p>`
      : `<div class="versions" style="margin-top:8px">${drafts.map((d, i) => `<details><summary>${esc(new Date(d.at).toLocaleString([], { dateStyle: "medium", timeStyle: "short" }))}: ${esc(d.how)}${i ? "" : " (this one)"}</summary><div class="prose">${d.html}</div>${i ? `<button data-back="${d.id}">Put this version back</button>` : ""}</details>`).join("")}</div>`;
    $$("[data-back]", box).forEach((x) => (x.onclick = () => save(x, "Putting it back", kind, { restore: Number(x.dataset.back) })));
  })));
}

document.addEventListener("click", (e) => {
  const b = e.target.closest("[data-copy]");
  if (!b) return;
  const src = $(`textarea[data-src="${b.dataset.copy}"]`);
  navigator.clipboard.writeText(src.value).then(() => toast("Copied."), () => toast("Copy failed: select the text by hand.", true));
});

// ---------- Compare ----------

async function compare(ids) {
  const c = await api("/api/compare?ids=" + encodeURIComponent(ids));
  main().innerHTML = `<p><a href="#/jobs">Back to jobs</a></p><h1>Side by side</h1><p class="sub" style="margin-bottom:20px">Higher is better; 5 is the most.</p>
    <div class="card scrollx"><table>
      <thead><tr><th></th>${c.jobs.map((x) => `<th><a href="#/jobs/${esc(x.job.id)}">${esc(x.job.company)}</a><div class="muted small">${esc(x.job.title)}</div></th>`).join("")}</tr></thead>
      <tbody>
        <tr><td><b>Overall</b></td>${c.jobs.map((x) => `<td>${scoreChip(x.job) || "Not scored"}</td>`).join("")}</tr>
        ${c.rows.map((r) => `<tr><td>${esc(r)}</td>${c.jobs.map((x) => `<td>${x.scores[r] || "No score"}</td>`).join("")}</tr>`).join("")}
        <tr><td>Pay</td>${c.jobs.map((x) => `<td class="small">${esc(x.pay || "Not stated")}</td>`).join("")}</tr>
        <tr><td>Visa sponsorship</td>${c.jobs.map((x) => `<td>${{ yes: "Yes", no: "No", not_needed: "Not needed" }[x.visa] || "Not stated"}</td>`).join("")}</tr>
        <tr><td>Gaps listed</td>${c.jobs.map((x) => `<td>${x.gaps}</td>`).join("")}</tr>
        <tr><td>Location</td>${c.jobs.map((x) => `<td class="small">${esc(x.job.location)}</td>`).join("")}</tr>
      </tbody></table></div>`;
}
