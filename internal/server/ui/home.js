// home.js: what needs the user, what is new for them, what closes soon.
"use strict";

const homeSeen = new Set(); // jobs already shown on this visit, for "Show others"

async function home(skip = []) {
  const { home: h, demo } = await api("/api/home" + (skip.length ? "?skip=" + skip.join(",") : ""));
  if (h.setup.includes("cv") && !demo) return location.replace("/setup/");
  h.picks.forEach((x) => homeSeen.add(x.job.id));
  const hi = (new Date().getHours() < 12 ? "Good morning" : new Date().getHours() < 18 ? "Good afternoon" : "Good evening") + (h.name ? ", " + esc(h.name) : "") + ".";
  const first = !h.last_scan && Scan.task; // the first scan is running
  // Picks show up as sources come in. Once a page of them rests on the CV they stay put, so nothing moves under the pointer.
  const settled = h.picks.filter((x) => x.compared).length >= 6;
  Scan.first = !!first && !settled;
  if (Scan.first) setTimeout(() => { if (Scan.first && Scan.task && /^#?\/?$/.test(location.hash)) home().catch(() => {}); }, 4000);
  const news = first && h.unseen ? `${many(h.unseen, "job")} so far, and still looking. You can start with these or leave this page.`
    : first ? "Reading company job boards and job sites for you. The first jobs show up here in a moment."
    : !h.last_scan && !h.unseen && !Object.values(h.counts || {}).some(Boolean) ? "No jobs yet. Press Look for new jobs, or add one you found yourself."
    : h.new ? `${many(h.new, "new job")} fit you since ${esc(clock(h.since))}.`
    : h.unseen && !h.since ? `${many(h.unseen, "job")} that fit you so far. New ones are added with every scan.`
    : h.unseen ? `Nothing new since you were last here. ${many(h.unseen, "job")} still wait for a look.` : "Nothing new right now.";
  const c = h.counts || {}, stage = (label, n, to) => `<a href="#/applications/${to}"><span>${label}</span><b>${n || 0}</b></a>`;
  main().innerHTML = `
    ${demo ? `<p class="banner nudge" style="margin-bottom:20px"><b>This is sample data.</b> The person, companies and jobs are made up and nothing goes online. For your own: close this, then run <span class="kbd">touchgrass init</span> and <span class="kbd">touchgrass ui</span>.</p>` : ""}
    <header class="head"><div><h1>${hi}</h1><p class="sub">${news}</p></div></header>
    ${h.needs.length ? `<section class="needs"><h2>Needs you</h2><ul class="plain" id="needs">${h.needs.map(needRow).join("")}</ul>${h.more_needs ? `<p style="padding:6px 0 10px"><a href="#/applications">${h.more_needs} more under Applications</a></p>` : ""}</section>` : ""}
    <div class="home">
      <section><div class="row spread"><h2>${skip.length ? "More for you" : "Picked for you"}</h2>${h.picks.length ? `<a href="#/jobs">See all ${h.unseen.toLocaleString()}</a>` : ""}</div>
        ${h.picks.length ? `<ul class="jobs" id="picks">${h.picks.map((x) => jobRow(x)).join("")}</ul>
          <div class="row" style="margin-top:16px"><button id="others">Show others</button><span class="muted small">Best matches for your CV, level and places, one per company.${h.ruled_out ? ` ${many(h.ruled_out, "job")} left out because the posting's own rules exclude you.` : ""}</span></div>`
          : `<div class="empty"><h2>${first ? "Your picks appear here" : h.last_scan ? "You've been through the best of them" : "Let's find some jobs"}</h2><p>${first ? "The best matches for your CV, one per company, as they are found." : h.last_scan ? "New ones arrive with the next scan. You can also look through everything found so far." : "touchgrass reads thousands of company job boards and the open job sites, and keeps what fits you."}</p><div class="row" style="justify-content:center">${demo || first ? "" : scanButton(h.last_scan ? "" : "primary")}${h.unseen ? `<a class="btn" href="#/jobs">Browse all jobs</a>` : ""}</div></div>`}
      </section>
      <aside class="rail">
        <section><h2>Closing soon</h2>${h.closing.length ? `<ul class="plain">${h.closing.map((x) => `<li><a href="${x.job_id ? "#/jobs/" + esc(x.job_id) : "#/internships"}">${esc(x.name)}</a><div class="small muted">${esc(x.org)}, ${esc(x.place)}</div><div class="small"><span class="date ${x.days <= 7 ? "care" : ""}">${esc(shortDate(x.date))}</span>, ${leftText(x.days)}</div></li>`).join("")}</ul>` : `<p class="muted small">No stated deadlines in the next weeks. Most postings close without notice, so apply early to the ones you like.</p>`}
          <p class="small" style="margin-top:8px"><a href="#/internships">All internship programmes</a></p></section>
        <section><h2>Your applications</h2><div class="stages">${stage("Saved", c.shortlisted, "saved")}${stage("Applied", c.applied, "applied")}${stage("Interviewing", c.interview, "interview")}${stage("Offers", c.offer, "offer")}</div></section>
        ${h.last_scan ? `<section class="small muted">Last looked for jobs ${esc(clock(h.last_scan))}.<div style="margin-top:8px">${demo ? "" : scanButton()}</div>${h.rest ? `<p style="margin-top:14px">${esc(h.rest)}</p>` : ""}</section>` : ""}
        ${!demo && h.setup.filter((x) => x !== "cv").length ? `<section class="small muted">${h.setup.includes("about") ? `<p><a href="#/settings">Say where you live</a> so jobs you can take without a visa come first.</p>` : ""}${h.setup.includes("student") ? `<p style="margin-top:6px"><a href="#/settings">Add when you graduate</a>. Internships then come first, and the ones closed to your year are left out.</p>` : ""}${h.setup.includes("ai") ? `<p style="margin-top:6px">${STATUS.engine.offer ? `${esc(STATUS.engine.offer)} is on this computer. touchgrass can use it for scoring, CVs and letters, on your plan there. <button class="link" id="use-tool">Use it</button>, or <a href="#/settings/ai">choose another AI</a>.` : `<a href="#/settings/ai">Connect an AI</a> for full scoring and tailored CVs.`} Everything on this page works without one.</p>` : ""}</section>` : ""}
      </aside>
    </div>`;
  wireOffer(home);
  if ($("#picks")) wireRows($("#picks"));
  if ($("#others")) $("#others").onclick = (e) => busy(e.currentTarget, "Looking", async () => { await home([...homeSeen]); scrollTo(0, 0); });
  wireNeeds(h.needs);
}

function needRow(n, i) {
  let act = n.job_id ? `<a class="btn" href="#/jobs/${esc(n.job_id)}">Open</a>` : "";
  if (n.kind === "reply") act = `<button data-yes="${i}">Mark ${esc(statusLabel(n.mail.suggested_status).toLowerCase())}</button><button class="link" data-no="${i}">Not this</button>`;
  if (n.kind === "answer") act += `<button class="link" data-seen="${i}">Done</button>`;
  if (n.kind === "followup" || n.kind === "interview") act += `<button class="link" data-done="${i}">Done</button>`;
  return `<li><div><b>${esc(n.text)}</b>${n.note ? `<div class="small">${esc(n.note)}</div>` : ""}</div><div class="row">${act}</div></li>`;
}

function wireNeeds(needs) {
  const gone = (b) => b.closest("li").remove();
  $$("[data-yes]").forEach((b) => (b.onclick = () => busy(b, "Saving", async () => { await acceptMail(needs[b.dataset.yes].mail); gone(b); })));
  $$("[data-no]").forEach((b) => (b.onclick = async () => { await post("/api/mail/dismiss", { key: needs[b.dataset.no].mail.key }); gone(b); }));
  $$("[data-seen]").forEach((b) => (b.onclick = async () => { await post("/api/mail/dismiss", { key: needs[b.dataset.seen].key }); gone(b); }));
  $$("[data-done]").forEach((b) => (b.onclick = async () => { await post(`/api/jobs/${needs[b.dataset.done].job_id}/followed-up`); gone(b); }));
}

async function acceptMail(x) {
  await post(`/api/jobs/${x.job_id}/status`, { status: x.suggested_status, note: "email: " + x.subject });
  await post("/api/mail/dismiss", { key: x.key });
  let said = `${x.company} marked ${statusLabel(x.suggested_status).toLowerCase()}.`;
  if (x.interview_at && !x.interview_zone) {
    await post(`/api/jobs/${x.job_id}/interview`, { at: x.interview_at, minutes: x.interview_minutes || 60, where: "" });
    said += ` Interview: ${new Date(x.interview_at).toLocaleString([], { weekday: "short", day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" })}, as their email says. Correct it on the job's page if it is in another time zone.`;
  } else if (x.interview_at) said += ` Their email gives the time in ${x.interview_zone}: add it to the job in your own time.`;
  toast(said, false, { label: "Open the job", run: () => (location.hash = "#/jobs/" + x.job_id) });
}

// ---------- the first visit: a CV and four answers ----------

async function welcome() {
  const { settings: s } = await getSettings();
  const levels = ["intern", "entry", "mid", "senior"];
  main().innerHTML = `<div class="start"><h1>Start with your CV.</h1><p class="sub">touchgrass reads it on this computer, finds jobs that match it, and never sends it anywhere without you.</p>
    <form class="card" id="start">
      <label class="drop"><b id="cv-name">Choose your CV</b><span class="muted" id="cv-note">PDF, Word, text or Markdown</span><br><input type="file" id="cv-file" accept=".pdf,.docx,.txt,.md,.markdown" required></label>
      <label for="w-roles">Jobs you want</label><input id="w-roles" style="width:100%" placeholder="Software Engineer, Data Analyst" value="${esc(list(s.search.roles))}" required>
      <label id="w-lv">Level</label><div class="row" role="group" aria-labelledby="w-lv">${levels.map((l) => `<label class="tick" style="margin:0 10px 0 0"><input type="checkbox" name="lv" value="${l}" ${(s.search.levels || []).includes(l) ? "checked" : ""}> ${levelLabel(l)}</label>`).join("")}</div>
      <div class="fields"><div class="field"><label for="w-live">Where you live</label><input id="w-live" placeholder="City, country" value="${esc(s.candidate.location)}"></div>
        <div class="field"><label for="w-want">Where you'd work</label><input id="w-want" placeholder="Empty = anywhere" value="${esc(list(s.search.locations))}"></div></div>
      <div class="field"><label for="w-grad">If you study: when you graduate</label><input id="w-grad" type="month" value="${esc(s.candidate.graduation_date)}"></div>
      <button class="primary" style="margin-top:22px" type="submit">Find my jobs</button></form></div>`;
  let markdown = "";
  $("#cv-file").onchange = async (e) => {
    const f = e.target.files[0];
    if (!f) return;
    $("#cv-note").textContent = "Reading it";
    try {
      const r = await api("/api/cv/import?name=" + encodeURIComponent(f.name), { body: f, raw: true, type: "application/octet-stream" });
      markdown = r.markdown;
      $("#cv-name").textContent = f.name;
      $("#cv-note").textContent = r.warnings?.length ? r.warnings.join(" ") : "Read. You can check the text later under CV.";
    } catch (err) { markdown = ""; e.target.value = ""; $("#cv-note").textContent = err.message; }
  };
  $("#start").onsubmit = (e) => { e.preventDefault(); busy(e.submitter, "Saving", async () => {
    if (!markdown) throw new Error("Choose your CV first.");
    const before = list(s.search.roles);
    s.search.roles = unlist($("#w-roles").value);
    if (list(s.search.roles) !== before) s.search.include_keywords = []; // the titles to look for follow the roles
    s.search.levels = $$("[name=lv]:checked").map((x) => x.value);
    s.search.locations = unlist($("#w-want").value);
    s.candidate.location = $("#w-live").value.trim();
    s.candidate.graduation_date = $("#w-grad").value;
    if (!s.candidate.name) s.candidate.name = (markdown.match(/^#\s+(.+)$/m) || [])[1]?.trim() || "";
    await post("/api/cv", { markdown });
    await saveSettings(s);
    await loadStatus();
    Scan.watch((await post("/api/scan")).task);
    location.hash = "#/";
  }); };
}
