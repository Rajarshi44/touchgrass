// The toolbar popup. It talks only to touchgrass on this computer (127.0.0.1).
"use strict";

const TG = globalThis.TG;
const DEFAULT_PORT = 7777;
const SCAN_PORTS = 12; // the dashboard takes the next free port when 7777 is busy

const view = document.getElementById("view");
const conn = document.getElementById("conn");
const openDash = document.getElementById("open-dash");
const disconnect = document.getElementById("disconnect");

const state = { port: DEFAULT_PORT, token: "", evaluate: true, hello: null, tab: null, page: null, job: null, saved: null, details: null, form: null };

// ---------- tiny DOM helper: page text only ever goes in as textContent ----------

function h(tag, attrs, ...kids) {
  const el = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (v === undefined || v === null || v === false) continue;
    if (k === "class") el.className = v;
    else if (k.startsWith("on")) el.addEventListener(k.slice(2), v);
    else if (k === "text") el.textContent = v;
    else el.setAttribute(k, v === true ? "" : v);
  }
  for (const k of kids.flat(Infinity)) if (k !== null && k !== undefined && k !== false) el.append(k.nodeType ? k : document.createTextNode(String(k)));
  return el;
}

function show(...nodes) {
  view.replaceChildren(...nodes.flat(Infinity).filter(Boolean));
}

function busy(msg) {
  return h("p", { class: "muted" }, h("span", { class: "spin", "aria-hidden": "true" }), msg);
}

// ---------- talking to touchgrass ----------

class APIError extends Error {
  constructor(msg, code) {
    super(msg);
    this.code = code;
  }
}

async function api(path, { method = "GET", body, port = state.port, timeout = 60000 } = {}) {
  let res;
  try {
    res = await fetch(`http://127.0.0.1:${port}/api/ext/v1${path}`, {
      method,
      headers: { Authorization: `Bearer ${state.token}`, ...(body ? { "Content-Type": "application/json" } : {}) },
      body: body ? JSON.stringify(body) : undefined,
      signal: AbortSignal.timeout(timeout),
      credentials: "omit",
      cache: "no-store",
    });
  } catch (e) {
    throw new APIError(e && e.name === "TimeoutError" ? "touchgrass took too long to answer." : "touchgrass isn't running.", "offline");
  }
  let data = null;
  try {
    data = await res.json();
  } catch (_) {
    /* empty or non-JSON answer */
  }
  if (res.status === 401) throw new APIError((data && data.error) || "The connection code was not accepted.", "auth");
  if (res.status === 404 && !data) throw new APIError("This touchgrass is too old for the extension. Update it.", "old");
  if (!res.ok) throw new APIError((data && data.error) || `touchgrass answered ${res.status}.`, "http");
  return data || {};
}

// connect finds the running dashboard: the saved port first, then the next few.
async function connect() {
  const ports = [state.port, ...Array.from({ length: SCAN_PORTS }, (_, i) => DEFAULT_PORT + i)].filter((p, i, a) => a.indexOf(p) === i);
  let lastAuth = null;
  for (const port of ports) {
    try {
      const hello = await api("/hello", { port, timeout: port === state.port ? 2500 : 700 });
      if (port !== state.port) {
        state.port = port;
        await chrome.storage.local.set({ port });
      }
      return hello;
    } catch (e) {
      if (e.code === "auth") lastAuth = e;
      else if (e.code !== "offline") throw e;
    }
  }
  throw lastAuth || new APIError("touchgrass isn't running.", "offline");
}

function dashURL(path) {
  const base = (state.hello && state.hello.dashboard) || `http://127.0.0.1:${state.port}/`;
  if (!path) return base;
  if (/^https?:\/\//.test(path)) return path;
  return base.replace(/\/$/, "") + (path.startsWith("/") ? path : "/" + path);
}

function openTab(url) {
  chrome.tabs.create({ url });
  window.close();
}

// ---------- reading the page ----------

async function readPage() {
  const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
  state.tab = tab;
  if (!tab || tab.id === undefined) throw new Error("No tab is open.");
  const [res] = await chrome.scripting.executeScript({ target: { tabId: tab.id }, files: ["lib.js", "extract.js"] });
  if (!res || !res.result) throw new Error("This page could not be read.");
  return res.result;
}

// ---------- the form on the page ----------
// form.js is the reader and filler touchgrass uses in its own browser. Here it runs only when
// you press the button. It enters answers; nothing in this extension presses Next or Submit.

function run(target, func, ...args) {
  return chrome.scripting.executeScript({ target, func, args });
}

async function readForm() {
  const tabId = state.tab.id;
  await chrome.scripting.executeScript({ target: { tabId, allFrames: true }, files: ["form.js"] });
  const found = await run({ tabId, allFrames: true }, () => {
    const p = window.__tg.scan();
    return { fields: p.fields, login: p.login, frames: [...document.querySelectorAll("iframe")].map((f) => f.src) };
  });
  const pages = found.filter((r) => r.result).sort((a, b) => b.result.fields.length - a.result.fields.length);
  if (!pages.length) throw new Error("This page could not be read.");
  const frames = pages.flatMap((r) => r.result.frames);
  return { frameId: pages[0].frameId, ...pages[0].result, elsewhere: TG.formFrame(frames) };
}

async function fillForm(ai) {
  const job = (state.saved && state.saved.job) || state.job;
  const before = state.form;
  state.form = { busy: ai ? "Drafting answers from your CV. Keep this window open…" : "Filling in what touchgrass knows…" };
  mainView();
  try {
    const page = await readForm();
    if (page.fields.length < 2 && page.elsewhere) {
      state.form = { elsewhere: page.elsewhere };
      return mainView();
    }
    const plan = await api("/answers", { method: "POST", body: { job_id: job ? job.id : "", location: state.page.location, page: { url: state.page.url, fields: page.fields }, ai }, timeout: 130000 });
    const target = { tabId: state.tab.id, frameIds: [page.frameId] };
    const values = {};
    const failed = {};
    for (const a of plan.answers) {
      if (a.file) {
        try {
          const f = await api(`/file/${a.file}?job=${encodeURIComponent(job ? job.id : "")}`);
          const [r] = await run(target, attach, a.id, f.name, f.data);
          if (r.result) failed[a.id] = r.result;
          else a.answer = f.name;
        } catch (e) {
          failed[a.id] = e.message;
        }
      } else if (a.answer && !a.need) values[a.id] = a.kind === "checkboxes" ? a.answer.split(";").map((s) => s.trim()).filter(Boolean) : a.answer;
    }
    const [r] = await run(target, (v) => window.__tg.fill(v), values);
    Object.assign(failed, r.result);
    state.form = TG.formReport(plan, failed, (before && before.done) || []);
  } catch (e) {
    state.form = { error: e.message };
  }
  mainView();
}

// attach runs in the page: it puts a file from touchgrass into a file field.
function attach(id, name, base64) {
  const el = document.querySelector(`[data-tg="${id}"]`);
  if (!el || el.type !== "file") return "the file field is gone";
  const bytes = Uint8Array.from(atob(base64), (c) => c.charCodeAt(0));
  const box = new DataTransfer();
  box.items.add(new File([bytes], name, { type: name.endsWith(".pdf") ? "application/pdf" : "application/octet-stream" }));
  el.files = box.files;
  el.dispatchEvent(new Event("input", { bubbles: true }));
  el.dispatchEvent(new Event("change", { bubbles: true }));
  return el.files.length ? "" : "attach it yourself";
}

function formCard(f, job) {
  if (f.busy) return h("section", { class: "card" }, busy(f.busy));
  if (f.error) return h("p", { class: "note red", role: "alert" }, "Not filled in: ", f.error);
  if (f.elsewhere) return h("section", { class: "note amber" }, "This form is on another site, shown inside the page. ", h("button", { class: "link", type: "button", onclick: () => openTab(f.elsewhere) }, "Open it in its own tab"), " and press the touchgrass button there.");
  const line = (a) => h("li", {}, h("strong", {}, a.label || "Unnamed field"), ": ", a.text, a.why ? h("span", { class: "small muted" }, ` (${a.why})`) : null);
  return h(
    "section",
    { class: "card", role: "status" },
    h("h2", {}, f.done.length ? `Filled in ${f.done.length}. Check them, then send the form yourself.` : "Nothing to fill in here."),
    f.left.length ? [h("div", {}, `Left for you: ${f.left.length}`), h("ul", { class: "plain small" }, f.left.map(line))] : null,
    f.drafts ? h("button", { class: "wide", onclick: () => fillForm(true) }, "Draft the open questions from my CV") : null,
    f.saveFirst && !job ? h("p", { class: "small muted" }, "Save the job and touchgrass can draft the open questions from your CV.") : null,
    f.done.length ? h("details", {}, h("summary", { class: "small" }, "What it filled in, and where from"), h("ul", { class: "plain small" }, f.done.map(line))) : null,
    h("p", { class: "small muted" }, "touchgrass never presses Submit here, ticks nothing you haven't allowed, and leaves passwords and CAPTCHAs to you."),
  );
}

// ---------- views ----------

function setupView(message) {
  conn.hidden = true;
  openDash.hidden = true;
  disconnect.hidden = true;
  const code = h("input", { type: "password", id: "code", autocomplete: "off", spellcheck: "false", placeholder: "Paste the connection code", "aria-describedby": "code-help" });
  const err = message ? h("p", { class: "note red", role: "alert" }, message) : null;
  const submit = async (ev) => {
    ev.preventDefault();
    const parsed = TG.parsePairing(code.value);
    if (!parsed.token) {
      show(setupView("That doesn't look like a connection code. It is 64 letters and numbers."));
      return;
    }
    state.token = parsed.token;
    if (parsed.port) state.port = parsed.port;
    await chrome.storage.local.set({ token: state.token, port: state.port });
    start();
  };
  return [
    h(
      "section",
      { class: "card" },
      h("h1", {}, "Connect to touchgrass"),
      h("p", { class: "sub" }, "Save jobs from any site, see how well they fit your CV, and keep your details one click away. Everything stays on your computer."),
      h(
        "ol",
        { class: "steps" },
        h("li", {}, "Start the dashboard: ", h("code", {}, "touchgrass ui")),
        h("li", {}, "Get a connection code: ", h("code", {}, "touchgrass extension pair"), " (or Settings → Browser extension)"),
        h("li", {}, "Paste it here."),
      ),
    ),
    err,
    h(
      "form",
      { class: "card", onsubmit: submit },
      h("label", { for: "code", class: "small muted", id: "code-help" }, "Connection code"),
      code,
      h("button", { class: "primary wide", type: "submit" }, "Connect"),
    ),
  ];
}

function offlineView(e) {
  conn.hidden = false;
  conn.className = "conn off";
  conn.textContent = "not running";
  return [
    h(
      "section",
      { class: "card" },
      h("h1", {}, e.code === "old" ? "Update touchgrass" : "Start touchgrass first"),
      e.code === "old" ? h("p", { class: "sub" }, e.message) : h("p", { class: "sub" }, "Open a terminal and run ", h("code", {}, "touchgrass ui"), ", then click Try again."),
      h("button", { class: "primary wide", onclick: start }, "Try again"),
    ),
  ];
}

function pageCard(p) {
  const howText = { structured: "the job details the site publishes", site: "this job board's layout", selection: "the text you selected", page: "the page text" }[p.how] || "the page";
  const where = [p.company, p.location].filter(Boolean).join(" · ");
  return h(
    "section",
    { class: "card" },
    h("h1", {}, p.title || "Untitled page"),
    where ? h("div", { class: "sub" }, where) : null,
    p.salary ? h("div", { class: "sub" }, p.salary) : null,
    h("div", { class: "small muted" }, `Read from ${howText} · ${Math.round((p.text || "").length / 100) / 10}k characters`),
  );
}

function scoreLine(job) {
  if (!job) return null;
  const bits = [];
  if (typeof job.score === "number") bits.push(h("span", { class: "score" }, job.score.toFixed(1)), h("span", { class: "muted" }, " / 5 "), h("span", {}, TG.verdictLabel(job.verdict)));
  const row = bits.length ? h("div", {}, ...bits) : null;
  const match = typeof job.match === "number" ? h("div", { class: "sub" }, `Tech match with your CV: ${job.match}%`, job.missing ? ` · missing ${job.missing}` : "") : null;
  return [row, match];
}

function mainView() {
  const p = state.page;
  const job = (state.saved && state.saved.job) || state.job;
  const nodes = [pageCard(p)];

  if (!p.looks_like_job && !job) {
    nodes.push(h("p", { class: "note amber" }, "This page doesn't look like a job posting. If it is, select the job description on the page and click the touchgrass button again."));
  }

  if (job) {
    const tracked = h(
      "section",
      { class: "card" },
      h("div", { class: "row" }, h("span", { class: "pill green" }, TG.statusLabel(job.status) || "Saved"), h("span", { class: "small muted" }, state.saved && state.saved.created ? "Just saved" : "Already in touchgrass")),
      scoreLine(job),
      state.scoring ? busy(state.scoring) : null,
      state.scoreError ? h("p", { class: "note amber" }, "Couldn't score it: ", state.scoreError) : null,
    );
    nodes.push(tracked);
    const extras = state.saved || {};
    if (extras.referrals && extras.referrals.length) {
      nodes.push(
        h(
          "section",
          { class: "note blue" },
          h("strong", {}, `You know ${extras.referrals.length} ${extras.referrals.length === 1 ? "person" : "people"} at ${job.company}. `),
          "Ask for a referral before you apply: ",
          extras.referrals.slice(0, 3).map((r) => [r.name, r.position].filter(Boolean).join(", ")).join("; "),
          extras.referrals.length > 3 ? "…" : "",
        ),
      );
    }
    if (extras.visa && extras.visa.length) {
      nodes.push(h("section", { class: "note green" }, h("strong", {}, "Visa sponsor: "), extras.visa.join(" · "), extras.visa_source ? h("div", { class: "small" }, extras.visa_source) : null));
    }
  } else {
    const ev = h("input", { type: "checkbox", id: "eval", checked: state.evaluate ? true : null });
    ev.addEventListener("change", () => {
      state.evaluate = ev.checked;
      chrome.storage.local.set({ evaluate: ev.checked });
    });
    nodes.push(
      h(
        "section",
        { class: "card" },
        h("button", { class: "primary wide", id: "save", onclick: save }, "Save to touchgrass"),
        h("label", { class: "check", for: "eval" }, ev, h("span", {}, "Also score it against my CV with AI (takes about a minute)")),
      ),
    );
  }

  if (state.form) nodes.push(formCard(state.form, job));
  if (!state.form || !state.form.busy) nodes.push(h("button", { class: p.has_form ? "wide primary-soft" : "wide", onclick: () => fillForm(false) }, state.form ? "Fill in again (next page of the form)" : "Fill in this form"));
  if (state.details) nodes.push(detailsCard(state.details));
  else nodes.push(h("button", { class: "link", type: "button", onclick: loadDetails }, "Copy my details instead"));

  if (job && !["applied", "interview", "offer", "hired"].includes(job.status)) {
    nodes.push(h("button", { class: "wide", onclick: () => setStatus("applied") }, "I submitted it — mark as Applied"));
  }
  if (job) nodes.push(h("button", { class: "wide", onclick: () => openTab(dashURL((state.saved && state.saved.dashboard_url) || state.dashboard_url || "")) }, "Open in touchgrass"));
  show(nodes);
}

// detailsCard shows your profile with a Copy button per value, for forms the filler can't read.
function detailsCard(d) {
  if (d.error) return h("p", { class: "note red" }, d.error);
  if (!d.rows.length) return h("p", { class: "note amber" }, "Your profile is empty. Add your name, email and links in touchgrass Settings.");
  const copy = async (btn, value) => {
    try {
      await navigator.clipboard.writeText(value);
      btn.textContent = "Copied";
      setTimeout(() => (btn.textContent = "Copy"), 1200);
    } catch (_) {
      btn.textContent = "Select it";
    }
  };
  return h(
    "section",
    { class: "card" },
    h("h2", {}, "Your details — copy, then paste into the form"),
    h(
      "div",
      { class: "details" },
      d.rows.map((r) => {
        const btn = h("button", { class: "copy", type: "button", "aria-label": `Copy ${r.label}` }, "Copy");
        btn.addEventListener("click", () => copy(btn, r.value));
        return [h("span", { class: "small muted" }, r.label), h("span", { class: "val", title: r.value }, r.value), btn];
      }),
    ),
    h("p", { class: "small muted" }, "touchgrass never submits a form from here."),
  );
}

// ---------- actions ----------

async function save() {
  const btn = document.getElementById("save");
  if (btn) {
    btn.disabled = true;
    btn.textContent = "Saving…";
  }
  const p = state.page;
  try {
    const out = await api("/save", { method: "POST", body: { url: p.url, title: p.title, company: p.company, location: p.location, text: p.text, salary: p.salary, posted_at: p.posted_at, evaluate: state.evaluate }, timeout: 90000 });
    state.saved = out;
    if (out.task) pollScore(out.task);
    mainView();
  } catch (e) {
    if (btn) {
      btn.disabled = false;
      btn.textContent = "Save to touchgrass";
    }
    view.prepend(h("p", { class: "note red", role: "alert" }, "Not saved: ", e.message));
  }
}

async function pollScore(taskID) {
  state.scoring = "Scoring against your CV…";
  state.scoreError = "";
  mainView();
  const until = Date.now() + 5 * 60 * 1000;
  while (Date.now() < until) {
    await new Promise((r) => setTimeout(r, 1500));
    let t;
    try {
      t = await api(`/tasks/${encodeURIComponent(taskID)}`, { timeout: 5000 });
    } catch (_) {
      continue;
    }
    if (t.state === "running") {
      if (t.progress && t.progress !== state.scoring) {
        state.scoring = t.progress;
        mainView();
      }
      continue;
    }
    state.scoring = "";
    const res = t.result || {};
    if (t.state === "error" || res.evaluate_error) state.scoreError = t.error || res.evaluate_error;
    if (res.job) state.saved.job = { ...state.saved.job, ...res.job };
    if (res.score && typeof res.score.overall === "number") state.saved.job = { ...state.saved.job, score: res.score.overall, verdict: res.score.verdict };
    mainView();
    return;
  }
  state.scoring = "";
  state.scoreError = "it is still running — check the dashboard in a minute.";
  mainView();
}

async function loadDetails() {
  try {
    state.details = { rows: TG.detailRows(await api("/profile", { timeout: 5000 })) };
  } catch (e) {
    state.details = { error: "Couldn't load your details: " + e.message };
  }
  mainView();
}

async function setStatus(status) {
  const job = (state.saved && state.saved.job) || state.job;
  try {
    const id = job && job.id;
    if (!id) return;
    const out = await api("/status", { method: "POST", body: { id, status }, timeout: 10000 });
    const updated = out.job || { ...job, status };
    if (state.saved) state.saved.job = updated;
    else state.job = updated;
    mainView();
    view.prepend(h("p", { class: "note green", role: "status" }, `Marked ${TG.statusLabel(status)}.`, out.nudge ? " " + out.nudge : ""));
  } catch (e) {
    view.prepend(h("p", { class: "note red", role: "alert" }, e.message));
  }
}

// ---------- start ----------

async function start() {
  show(busy("Connecting to touchgrass…"));
  const saved = await chrome.storage.local.get(["port", "token", "evaluate"]);
  state.port = Number(saved.port) || DEFAULT_PORT;
  state.token = saved.token || "";
  state.evaluate = saved.evaluate !== false;
  if (!state.token) return show(setupView());

  try {
    state.hello = await connect();
  } catch (e) {
    if (e.code === "auth") return show(setupView("touchgrass didn't accept the saved code. Make a new one with touchgrass extension pair."));
    return show(offlineView(e));
  }
  conn.hidden = false;
  conn.className = "conn";
  conn.textContent = state.hello.name ? `connected · ${state.hello.name.split(" ")[0]}` : "connected";
  openDash.hidden = false;
  disconnect.hidden = false;

  show(busy("Reading this page…"));
  try {
    state.page = await readPage();
  } catch (e) {
    return show(h("section", { class: "card" }, h("h1", {}, "Can't read this page"), h("p", { class: "sub" }, "Browser pages, the extension store and PDFs can't be read. Open a job posting and click the button again.")));
  }
  try {
    const look = await api("/lookup", { method: "POST", body: { url: state.page.url, company: state.page.company, title: state.page.title }, timeout: 5000 });
    if (look.tracked && look.job) {
      state.job = look.job;
      state.dashboard_url = look.dashboard_url;
    }
  } catch (_) {
    /* lookup is a nicety; saving still works */
  }
  mainView();
}

openDash.addEventListener("click", () => openTab(dashURL()));
disconnect.addEventListener("click", async () => {
  await chrome.storage.local.remove(["token"]);
  state.token = "";
  show(setupView());
});

start();
