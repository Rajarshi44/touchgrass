// jobs.js: everything found, with filters that stay in the address so Back works.
"use strict";

const PAGE = 50;

async function jobs(query = "") {
  const q = new URLSearchParams(query);
  const view = q.get("view") === "all" ? "all" : "open";
  let shown = 0, picking = false;
  main().innerHTML = `<header class="head"><div><h1>Jobs</h1><p class="sub" id="count">Loading</p></div><div class="row"><select name="sort" form="filters" aria-label="Sort"><option value="">Best fit first</option><option value="new">Newest first</option><option value="deadline">Closing soonest</option><option value="score">Best AI score</option><option value="company">Company A to Z</option></select><button id="score-top" hidden></button><button id="pick-btn" aria-pressed="false">Select several</button></div></header>
    <form class="filters" id="filters">
      <input type="search" name="q" placeholder="Company, title or place" aria-label="Search" value="${esc(q.get("q") || "")}">
      <select name="level" aria-label="Level"></select><select name="country" aria-label="Place"></select>
      <select name="days" aria-label="Posted"><option value="">Posted any time</option><option value="1">Last 24 hours</option><option value="3">Last 3 days</option><option value="7">Last week</option><option value="30">Last month</option></select>
      <label class="tick"><input type="checkbox" name="visa" value="1"> No visa trouble</label>
      <label class="tick"><input type="checkbox" name="deadline" value="1"> Has a deadline</label>
      <button type="button" class="link" id="clear" hidden>Clear filters</button>
    </form>
    <ul class="jobs" id="list"></ul><div class="row" style="justify-content:center;margin-top:20px"><button id="more" hidden>Show more</button></div><div id="bar"></div>`;
  const f = $("#filters");
  f.visa.title = f.visa.parentElement.title = "Places where you may work already, or companies that help with the visa";
  f.days.value = q.get("days") || ""; f.sort.value = q.get("sort") || ""; f.visa.checked = q.has("visa"); f.deadline.checked = q.has("deadline");
  wireRows($("#list"));

  const load = async (more) => {
    if (!more) shown = 0;
    const p = new URLSearchParams(q);
    p.delete("view");
    p.set("status", view === "all" ? "" : "new,evaluated,shortlisted"); p.set("offset", shown); p.set("limit", more || jobs.query !== query ? PAGE : Math.min(200, Math.max(PAGE, jobs.shown || 0)));
    const { page } = await api("/api/search?" + p);
    const levels = ["intern", "entry", "mid", "senior", "staff", "principal", "manager", "director"].filter((l) => page.levels[l] || q.get("level") === l);
    f.level.innerHTML = `<option value="">Any level</option>` + levels.map((l) => `<option value="${l}">${esc(levelLabel(l))} (${page.levels[l] || 0})</option>`).join("");
    f.level.value = q.get("level") || "";
    f.country.innerHTML = `<option value="">Any place</option>` + page.countries.map((c) => `<option value="${esc(c.name)}">${esc(c.label)} (${c.n})</option>`).join("");
    if (q.get("country") && !page.countries.some((c) => c.name === q.get("country"))) f.country.add(new Option(q.get("country") + " (0)", q.get("country")));
    f.country.value = q.get("country") || "";
    const narrowed = ["q", "level", "country", "days", "visa", "deadline", "all"].some((k) => q.get(k));
    $("#clear").hidden = !narrowed;
    $("#count").innerHTML = `${many(page.total, "open job")}${narrowed ? " match" + (page.total === 1 ? "es" : "") : " for your roles"}.${page.hidden ? ` ${page.hidden} hidden: signs of a fake posting, closed, or a company you said no to.` : ""}${page.outside ? ` ${page.outside.toLocaleString()} found earlier ${page.outside === 1 ? "is" : "are"} outside your <a href="#/settings/you">settings</a> (places, levels, words in the title). <button type="button" class="link" id="outside">Show ${page.outside === 1 ? "it" : "them"}</button>` : ""}`;
    if ($("#outside")) $("#outside").onclick = () => { q.set("all", "1"); apply(); };
    const html = page.jobs.map((x) => jobRow(x, picking)).join("");
    $("#list").classList.toggle("picking", picking);
    if (more) $("#list").insertAdjacentHTML("beforeend", html); else $("#list").innerHTML = html;
    shown += page.jobs.length;
    jobs.shown = shown; jobs.query = q.toString();
    $("#more").hidden = shown >= page.total;
    $("#more").textContent = `Show ${Math.min(PAGE, page.total - shown)} more`;
    if (!page.total) $("#list").innerHTML = `<li class="gone" style="border:0"><div class="empty" style="width:100%"><h2>${narrowed ? "Nothing matches all of that" : "No jobs yet"}</h2><p>${narrowed ? "Take one filter away and try again." : "Look for new jobs, or add one you found yourself."}</p>${narrowed ? "" : scanButton("primary")}</div></li>`;
    bar();
  };
  const apply = () => {
    for (const el of [f.q, f.level, f.country, f.days, f.sort]) el.value ? q.set(el.name, el.value) : q.delete(el.name);
    for (const el of [f.visa, f.deadline]) el.checked ? q.set(el.name, "1") : q.delete(el.name);
    history.replaceState(null, "", "#/jobs" + (q.size ? "?" + q : ""));
    load().catch((e) => toast(e.message, true));
  };
  let timer;
  f.onsubmit = (e) => { e.preventDefault(); apply(); };
  f.onchange = (e) => { if (e.target !== f.q) apply(); };
  f.sort.onchange = apply; // it sits outside the form
  f.q.oninput = () => { clearTimeout(timer); timer = setTimeout(apply, 250); };
  $("#clear").onclick = () => { f.reset(); f.q.value = ""; for (const k of [...q.keys()]) q.delete(k); f.level.value = f.country.value = f.days.value = f.sort.value = ""; f.visa.checked = f.deadline.checked = false; apply(); };
  $("#more").onclick = (e) => busy(e.currentTarget, "Loading", () => load(true)).then(() => { $("#more").textContent = "Show more"; });

  // Several at once: score, compare, apply.
  const picked = () => $$(".pick:checked").map((c) => c.value);
  const bar = () => {
    const n = picking ? picked().length : 0;
    $("#bar").innerHTML = n ? `<div class="bar" role="group" aria-label="Selected jobs"><b>${n} selected</b><button data-do="save">Save</button><button data-do="score">Score with AI</button><button data-do="compare" ${n < 2 ? "disabled" : ""}>Compare</button><button data-do="pass">Not for me</button><button class="primary" data-do="apply">Apply through touchgrass</button></div>` : "";
    $$("[data-do]").forEach((b) => (b.onclick = () => bulk(b)));
  };
  const bulk = (b) => {
    if (b.dataset.do === "apply" && b.dataset.sure !== "1") { const n = picked().length; b.dataset.sure = "1"; b.textContent = n === 1 ? "Send this application now?" : `Send these ${n} applications now?`; return; }
    return busy(b, "Working", (say) => act(b, say));
  };
  const act = async (b, say) => {
    const ids = picked();
    if (b.dataset.do === "compare") return void (location.hash = "#/compare/" + ids.join(","));
    if (b.dataset.do === "apply") {
      const r = await runTask(post("/api/apply/batch", { ids }), say);
      toast(`${r.sent.length} sent. ${r.waiting.length ? `${r.waiting.length} need you: see Applications. ` : ""}${r.failed.length ? `${r.failed.length} did not go through.` : ""}`, r.failed.length > 0);
    } else for (const [i, id] of ids.entries()) {
      say(`${i + 1} of ${ids.length}`);
      if (b.dataset.do === "save") await post(`/api/jobs/${id}/status`, { status: "shortlisted" });
      if (b.dataset.do === "pass") await post(`/api/jobs/${id}/pass`, {});
      if (b.dataset.do === "score") await runTask(post(`/api/jobs/${id}/evaluate`));
    }
    await load();
  };
  $("#pick-btn").onclick = (e) => { picking = !picking; e.currentTarget.setAttribute("aria-pressed", picking); e.currentTarget.textContent = picking ? "Stop selecting" : "Select several"; load(); };
  $("#list").onchange = bar;
  api("/api/score/unscored").then((u) => {
    const b = $("#score-top");
    if (!b || !u.unscored || !STATUS.engine.ready) return;
    const n = Math.min(10, u.unscored);
    b.hidden = false;
    b.textContent = `Score the best ${n} with AI`;
    b.title = "Uses your AI. Jobs whose own rules exclude you are marked without an AI call.";
    b.onclick = (e) => busy(e.currentTarget, "Scoring", async (say) => {
      const { run } = await runTask(post("/api/score/batch", { n }), say);
      toast(`${run.scored} scored, ${run.ruled_out} ruled out without AI${run.quick ? `, ${run.quick} weak on a quick look` : ""}${run.failed ? `, ${run.failed} failed` : ""}.${run.cost_usd != null ? ` About $${run.cost_usd.toFixed(4)}.` : ""}`, run.failed > 0);
      await load();
    });
  }).catch(() => {});
  await load();
}
