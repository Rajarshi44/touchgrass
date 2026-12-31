// app.js: which page to show, the frame around it, and start-up.
"use strict";

const routes = [
  [/^#?\/?$/, () => home()], [/^#\/jobs(?:\?(.*))?$/, jobs], [/^#\/jobs\/(\w+)$/, job], [/^#\/compare\/([\w,]+)$/, compare],
  [/^#\/internships$/, internships], [/^#\/applications(?:\/(\w+))?$/, applications], [/^#\/companies$/, companiesPage], [/^#\/companies\/(.+)$/, companyPage],
  [/^#\/start$/, welcome], [/^#\/cv$/, cvWithLook], [/^#\/settings(?:\/(\w+))?$/, settings],
];
const titles = { home: "Home", jobs: "Jobs", compare: "Compare", internships: "Internships", applications: "Applications", companies: "Companies", cv: "CV", settings: "Settings" };

async function route() {
  page++;
  const h = location.hash || "#/";
  for (const [re, fn] of routes) {
    const m = h.match(re);
    if (!m) continue;
    const at = h.slice(2).split(/[/?]/)[0] || "home";
    $$("[data-nav]").forEach((a) => { const on = a.dataset.nav === (at === "compare" ? "jobs" : at); a.classList.toggle("active", on); on ? a.setAttribute("aria-current", "page") : a.removeAttribute("aria-current"); });
    document.title = (titles[at] || "Home") + " | touchgrass";
    if (route.at !== at) main().innerHTML = `<p class="muted"><span class="spinner"></span> Loading</p>`;
    route.at = at;
    try { await fn(...m.slice(1)); } catch (e) { main().innerHTML = `<div class="card"><h2>This page could not be shown</h2><p>${esc(e.message)}</p></div>`; }
    return;
  }
  location.hash = "#/";
}

async function loadStatus() {
  STATUS = await api("/api/status");
  $("#engine-pill").innerHTML = STATUS.engine.ready ? `AI: ${esc(STATUS.engine.label)}` : `<a href="#/settings/ai">Connect an AI</a>`;
}

// ---------- the frame ----------

const themeName = () => ($("#theme-btn").textContent = document.documentElement.dataset.theme === "dark" ? "Light theme" : "Dark theme");
$("#theme-btn").onclick = () => { const t = document.documentElement.dataset.theme === "dark" ? "light" : "dark"; document.documentElement.dataset.theme = t; localStorage.setItem("theme", t); themeName(); };
themeName();

async function addJob(body, btn) {
  await busy(btn, "Reading", async (say) => {
    const r = await runTask(post("/api/jobs", body), say);
    $("#add-box").close(); $("#add-form").reset(); $("#add-text").reset();
    if (r.evaluate_error) toast("Added. Scoring did not work: " + r.evaluate_error, true); else if (r.job.open === false) toast("Added, but the posting no longer takes applications.", true); else toast("Added.");
    location.hash = "#/jobs/" + r.job.id;
  });
}
$("#add-open").onclick = () => $("#add-box").showModal();
$("#add-form").onsubmit = (e) => { e.preventDefault(); addJob({ url: $("#add-url").value, evaluate: $("#add-score").checked && STATUS.engine.ready }, e.submitter); };
$("#add-text").onsubmit = (e) => { e.preventDefault(); addJob({ text: $("#t-text").value, company: $("#t-company").value, title: $("#t-title").value, location: $("#t-place").value, evaluate: $("#t-score").checked && STATUS.engine.ready }, e.submitter); };

// Back from a job returns to the same place in the list.
const isJob = (h) => /^#\/jobs\/\w/.test(h), scrolls = {};
document.addEventListener("click", (e) => { if (e.target.closest("a[href^='#/jobs/']")) scrolls[location.hash || "#/"] = scrollY; }, true);
window.addEventListener("hashchange", async (e) => {
  const from = new URL(e.oldURL).hash, to = location.hash || "#/";
  await route();
  scrollTo(0, isJob(from) && !isJob(to) ? scrolls[to] || 0 : 0);
  main().focus({ preventScroll: true });
});
loadStatus().then(() => post("/api/scan/auto")).then(async (r) => { if (r.task) Scan.watch(r.task); await route(); return post("/api/mail/auto"); })
  .then(async (r) => {
    if (!r.task) return;
    const got = await runTask(Promise.resolve(r), () => {}).catch(() => null); // a mailbox that is out of reach is shown in Settings
    if (!got?.new) return;
    toast(`${many(got.new, "new reply", "new replies")}. See Applications.`);
    if (/^#?\/?$/.test(location.hash)) home().catch(() => {});
  })
  .catch((e) => { main().innerHTML = `<div class="card"><h2>touchgrass is not running</h2><p>${esc(e.message)}</p><p>Start it with <span class="kbd">touchgrass ui</span>.</p></div>`; });
// Time spent while the dashboard is visible, for the daily limit in Settings.
const ping = () => { if (document.visibilityState === "visible") post("/api/ping").catch(() => {}); };
setInterval(ping, 60000);
ping();
