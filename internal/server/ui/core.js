// touchgrass dashboard. Plain JavaScript, no build step, no third-party code.
// core.js: helpers every page uses, and the background scan.
"use strict";

const $ = (sel, el = document) => el.querySelector(sel);
const $$ = (sel, el = document) => [...el.querySelectorAll(sel)];
const main = () => $("#main");
const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const safeURL = (u) => (/^https?:\/\//i.test(u || "") ? u : "#");
const out = (u, text, cls = "") => `<a ${cls ? `class="${cls}"` : ""} href="${esc(safeURL(u))}" target="_blank" rel="noopener noreferrer">${text}</a>`;
const many = (n, one, more = one + "s") => `${Number(n).toLocaleString()} ${n === 1 ? one : more}`;
const list = (v) => (v || []).join(", ");
const unlist = (s) => s.split(",").map((x) => x.trim()).filter(Boolean);

let STATUS = { statuses: [], kinds: [], engine: {} };

let page = 0; // counts the pages opened; what a page left behind asked for must not draw over the next one
async function api(path, opts = {}) {
  const at = page;
  const init = { method: opts.method || "GET", headers: { "X-Touchgrass": "1" } };
  if (opts.body !== undefined) {
    if (opts.raw) { init.body = opts.body; init.headers["Content-Type"] = opts.type || "text/csv"; }
    else { init.body = JSON.stringify(opts.body); init.headers["Content-Type"] = "application/json"; }
    init.method = opts.method || "POST";
  }
  const res = await fetch(path, init);
  const type = res.headers.get("Content-Type") || "";
  const data = type.includes("json") ? await res.json() : await res.text();
  if (at !== page && init.method === "GET" && !/^\/api\/(tasks|status)/.test(path)) return new Promise(() => {});
  if (!res.ok) throw new Error((data && data.error) || res.statusText);
  return data;
}
const post = (path, body = {}) => api(path, { body });
// Settings are sent with what they were, so that only the user's own changes are saved.
let settingsWere = null;
async function getSettings() { const d = await api("/api/settings"); settingsWere = structuredClone(d.settings); return d; }
async function saveSettings(s) { await post("/api/settings", { base: settingsWere, settings: s }); settingsWere = structuredClone(s); }

async function follow(task, onProgress) {
  for (;;) {
    await new Promise((r) => setTimeout(r, 900));
    const t = await api("/api/tasks/" + task);
    if (onProgress && t.progress) onProgress(t.progress);
    if (t.state === "done") return t.result;
    if (t.state === "error") throw new Error(t.error);
  }
}
async function runTask(start, onProgress) { return follow((await start).task, onProgress); }

// toast shows a message; act = {label, run} adds one button, such as Undo.
function toast(msg, isError, act) {
  const t = $("#toast");
  t.innerHTML = `<span>${esc(msg)}</span>${act ? `<button>${esc(act.label)}</button>` : ""}`;
  t.className = "show" + (isError ? " error" : "");
  if (act) $("button", t).onclick = () => { t.className = ""; act.run(); };
  clearTimeout(toast.timer);
  toast.timer = setTimeout(() => (t.className = ""), act || isError ? 9000 : 4500);
}

async function busy(btn, label, fn) {
  const old = btn.innerHTML;
  const say = (p) => (btn.innerHTML = `<span class="spinner" aria-hidden="true"></span> ${esc(p)}`);
  btn.disabled = true;
  say(label);
  try { return await fn(say); }
  catch (e) { toast(e.message, true); }
  finally { btn.disabled = false; btn.innerHTML = old; }
}

const verdictText = (v) => ({ apply: "Worth applying", consider: "Maybe: read the gaps", skip: "Probably skip" }[v] || "");
const scoreChip = (j) => j.score == null ? "" : `<span class="score ${esc(j.verdict)}" title="${esc(verdictText(j.verdict))}, out of 5">${Number(j.score).toFixed(1)}</span>`;
const statusLabel = (s) => ({ new: "New", shortlisted: "Saved", evaluated: "Scored", applied: "Applied", interview: "Interviewing", offer: "Offer", hired: "Hired", rejected: "Rejected", withdrawn: "Withdrawn", skipped: "Not for me", closed: "Closed" }[s] || s);
const levelLabel = (l) => ({ intern: "Internship", entry: "Entry level", mid: "Mid level", senior: "Senior", staff: "Staff", principal: "Principal", manager: "Manager", director: "Director" }[l] || l || "");
const ago = (iso) => {
  if (!iso) return "";
  const at = new Date(iso), day = (d) => new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
  const d = Math.round((day(new Date()) - day(at)) / 864e5);
  if (d <= 0) return "today"; if (d === 1) return "yesterday"; if (d < 31) return d + " days ago";
  return at.toLocaleDateString(undefined, { day: "numeric", month: "short", year: d > 300 ? "numeric" : undefined });
};
const clock = (iso) => { const d = new Date(iso); return ago(iso) + (Date.now() - d < 2 * 864e5 ? " at " + d.toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" }) : ""); };
const shortDate = (ymd) => new Date(ymd + "T12:00:00").toLocaleDateString(undefined, { day: "numeric", month: "short", year: ymd.slice(0, 4) !== String(new Date().getFullYear()) && Date.parse(ymd) - Date.now() > 300 * 864e5 ? "numeric" : undefined });
const daysLeft = (ymd) => Math.round((new Date(ymd + "T12:00:00") - new Date(new Date().toDateString()).getTime() - 432e5) / 864e5);
const leftText = (n) => n <= 0 ? "today" : n === 1 ? "tomorrow" : `in ${n} days`;
const flagText = { reposted: "Posted again and again", "old-posting": "Old posting", "no-visa": "Does not sponsor visas", "ai-bait": "Contains text aimed at AI", "sponsors-visa": "Helps with the visa" };

// ---------- the scan, wherever the user is ----------

// What automatic mode did after a scan, in one line.
function autoSaid(r) {
  if (r.auto_apply_error) return " Nothing was sent by itself: " + r.auto_apply_error + ".";
  const a = r.auto_apply;
  if (!a) return "";
  const said = [a.sent.length ? `Applied to ${many(a.sent.length, "job")} for you.` : "", a.waiting.length ? `${many(a.waiting.length, "application")} ${a.waiting.length === 1 ? "needs" : "need"} you.` : "", a.failed.length ? `${a.failed.length} did not go through.` : ""].filter(Boolean).join(" ");
  return " " + (said || "Nothing sent by itself: " + ((a.skipped || [])[0] || "no job fits well enough") + ".");
}

const Scan = {
  task: "",
  async start() { const { task } = await post("/api/scan"); return Scan.watch(task); },
  async watch(task) {
    if (Scan.task) return;
    Scan.task = task;
    const el = $("#scan-state");
    const say = (t) => (el.innerHTML = `<span class="spinner" aria-hidden="true"></span> ${esc(t)}`);
    say("Looking for new jobs");
    $$("[data-scan]").forEach((b) => (b.disabled = true));
    try {
      const r = await follow(task, say);
      const n = (r.result?.added || 0) + (r.result?.alert_jobs || 0), auto = autoSaid(r);
      Scan.last = r;
      const back = { label: "Show", run: () => route() };
      const applied = r.auto_apply && (r.auto_apply.sent.length || r.auto_apply.waiting.length);
      toast((r.scan_error || (n ? `${many(n, "new job")} found.` : "No new jobs this time.")) + auto, !!r.scan_error && !applied, applied ? { label: "Show", run: () => (location.hash = "#/applications/applied") } : n ? back : undefined);
      Scan.task = "";
      const at = location.hash;
      if ((!n || Scan.first) && /^#?\/?$/.test(at) || at === "#/settings/sources") route(); // elsewhere it could wipe what is being typed
    } catch (e) { toast(e.message, true); }
    Scan.task = "";
    el.textContent = "";
    $$("[data-scan]").forEach((b) => (b.disabled = false));
  },
};
document.addEventListener("click", (e) => { if (e.target.closest("[data-scan]")) Scan.start().catch((x) => toast(x.message, true)); });
const scanButton = (cls = "") => `<button data-scan class="${cls}" ${Scan.task ? "disabled" : ""}>Look for new jobs</button>`;

// ---------- a job in a list ----------

// Where, how old, until when: the facts people scan for. What is unknown is left out here
// and said on the job's own page.
function jobMeta(x) {
  const j = x.job;
  return [`<b>${esc(j.company)}</b>`, esc(j.location || (j.remote ? "Remote" : "Place not stated")) + (j.remote && !/remote/i.test(j.location || "") && j.location ? " or remote" : ""),
    esc(levelLabel(j.level)), esc((j.salary || "").replace(/(\d+)–\1(?!\d)/, "$1")), x.posted ? "posted " + ago(x.posted) : "found " + ago(j.first_seen),
    x.more ? `${many(x.more, "more opening")} like it` : "", x.until ? `<b>apply by ${esc(shortDate(x.until))}</b>` : ""].filter(Boolean).join(" · ");
}

function jobRow(x, pick) {
  const j = x.job;
  const saved = j.status === "shortlisted";
  return `<li data-id="${esc(j.id)}">${pick ? `<input type="checkbox" class="pick" value="${esc(j.id)}" aria-label="Select ${esc(j.title)}">` : ""}
    <div><div class="row" style="gap:10px;flex-wrap:nowrap"><a class="t" href="#/jobs/${esc(j.id)}">${esc(j.title)}</a>${scoreChip(j)}</div>
      <div class="meta">${jobMeta(x)}</div>
      ${x.why?.length ? `<div class="why">${x.why.slice(0, 3).map((w) => `<span class="${esc(w.tone || "")}">${esc(w.text)}</span>`).join("")}</div>` : ""}</div>
    <div class="acts">${["new", "evaluated", "shortlisted"].includes(j.status) ? `<button data-save aria-pressed="${saved}">${saved ? "Saved" : "Save"}</button><button data-pass aria-label="Not for me: ${esc(j.title)}">Not for me</button>` : `<span class="pill">${esc(statusLabel(j.status))}</span>`}</div></li>`;
}

const REASONS = [["level", "Wrong level"], ["place", "Wrong place"], ["field", "Not my kind of work"], ["company", "Not this company"], ["pay", "Pays too little"], ["closed", "Already closed"]];

// Wires Save and Not for me on a list. A job turned down leaves at once; the row stays a
// moment to ask why, which is optional and changes what is shown next.
function wireRows(ul) {
  ul.onclick = async (e) => {
    const li = e.target.closest("li[data-id]"), id = li?.dataset.id;
    if (!li) return;
    try {
      if (e.target.closest("[data-save]")) {
        const b = e.target.closest("[data-save]"), on = b.getAttribute("aria-pressed") !== "true";
        await post(`/api/jobs/${id}/status`, { status: on ? "shortlisted" : "new" });
        b.setAttribute("aria-pressed", on); b.textContent = on ? "Saved" : "Save";
        if (on) toast("Saved. Find it under Applications.");
      } else if (e.target.closest("[data-pass]")) {
        await post(`/api/jobs/${id}/pass`, {});
        const title = $(".t", li).textContent;
        li.dataset.was = li.innerHTML;
        li.className = "gone";
        li.innerHTML = `<span>Won't be shown again: ${esc(title)}. Why?</span><span class="chips">${REASONS.map(([k, l]) => `<button data-why="${k}">${l}</button>`).join("")}</span><button class="link" data-undo>Undo</button>`;
        $("[data-why]", li).focus();
      } else if (e.target.closest("[data-why]")) {
        const why = e.target.closest("[data-why]").dataset.why;
        const r = await post(`/api/jobs/${id}/pass`, { reason: why });
        $(".chips", li).outerHTML = `<b>${esc(REASONS.find((r) => r[0] === why)[1])}</b>${r.lowered?.length ? `<span class="small">Titles with ${esc(r.lowered.join(", "))} go lower. <a href="#/settings/you">Change</a></span>` : ""}`;
        $("span", li).textContent = $("span", li).textContent.replace(/ Why\?$/, "");
      } else if (e.target.closest("[data-undo]")) {
        await post(`/api/jobs/${id}/pass`, { undo: true });
        li.className = ""; li.innerHTML = li.dataset.was;
      }
    } catch (err) { toast(err.message, true); }
  };
}
