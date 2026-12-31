// internships.js: programmes with their own application page, which no job board lists.
"use strict";

const KINDS = { company: "Companies", research: "Research", "open-source": "Open source", government: "Government", fellowship: "Fellowships" };
const progPick = { kind: "", place: "", gives: new Set(), closed: false, fits: true };

async function internships() {
  const [{ programmes: all }, { page }] = await Promise.all([api("/api/programmes"), api("/api/search?status=new,evaluated,shortlisted&level=intern&limit=1")]);
  const rest = all.filter((p) => !p.fits && !p.job_id).length, mine = all.length - rest;
  const draw = () => {
    const base = all.filter((p) => (!progPick.fits || p.fits || p.job_id) && (!progPick.kind || p.kind === progPick.kind) && (!progPick.place || p.place === progPick.place) && [...progPick.gives].every((g) => (p.gives || []).includes(g)));
    const now = base.filter((p) => p.state !== "closed"), over = base.filter((p) => p.state === "closed");
    $("#progs").innerHTML = now.map(progCard).join("") || `<p class="muted">Nothing matches all of that. Take one filter away.</p>`;
    $("#over").hidden = !over.length;
    $("#over-n").textContent = `Closed for now (${over.length})`;
    $("#over-list").innerHTML = over.map(progCard).join("");
    $$("[data-kind-pick]").forEach((b) => b.setAttribute("aria-pressed", b.dataset.kindPick === progPick.kind));
    $$("[data-gives]").forEach((b) => b.setAttribute("aria-pressed", progPick.gives.has(b.dataset.gives)));
    wire();
  };
  const open = all.filter((p) => p.state === "open" && (p.fits || p.job_id)).length;
  const places = [...new Set(all.map((p) => p.place))].sort();
  main().innerHTML = `
    <header class="head"><div><h1>Internships</h1><p class="sub">${open === 1 ? "1 programme takes" : open + " programmes take"} applications now. These run on the organiser's own page, so job boards miss them. Each was read from that page on the date shown.${rest ? ` The list holds mostly software, data and research: ${mine} of ${all.length} fit your field.` : ""}</p></div>
      <a class="btn primary" href="#/jobs?level=intern">${many(page.total, "internship posting")}</a></header>
    <div class="filters"><div class="chips" role="group" aria-label="Kind"><button data-kind-pick="">All</button>${Object.entries(KINDS).filter(([k]) => all.some((p) => p.kind === k)).map(([k, l]) => `<button data-kind-pick="${k}">${l}</button>`).join("")}</div>
      <select id="p-place" aria-label="Place"><option value="">Any place</option>${places.map((p) => `<option ${p === progPick.place ? "selected" : ""}>${esc(p)}</option>`).join("")}</select>
      <div class="chips" role="group" aria-label="Must give">${["visa", "housing", "flights"].map((g) => `<button data-gives="${g}">${{ visa: "Visa help", housing: "Housing", flights: "Flights" }[g]}</button>`).join("")}</div>${rest ? `<label class="tick"><input type="checkbox" id="p-fits" ${progPick.fits ? "checked" : ""}> Only my field</label>` : ""}</div>
    <div class="progs" id="progs" style="margin-top:16px"></div>
    <details id="over" style="margin-top:28px"><summary id="over-n"></summary><div class="progs" id="over-list" style="margin-top:14px"></div></details>
    <p class="small muted" style="margin-top:26px">touchgrass reads these pages again every few days and marks the ones that changed. Know one that is missing? Add it to <code>internal/programmes/programmes.yml</code> and send it in. <button class="link" id="p-check">Read the pages now</button></p>`;
  $$("[data-kind-pick]").forEach((b) => (b.onclick = () => { progPick.kind = b.dataset.kindPick; draw(); }));
  $$("[data-gives]").forEach((b) => (b.onclick = () => { const g = b.dataset.gives; progPick.gives.has(g) ? progPick.gives.delete(g) : progPick.gives.add(g); draw(); }));
  if ($("#p-fits")) $("#p-fits").onchange = (e) => { progPick.fits = e.target.checked; draw(); };
  $("#p-place").onchange = (e) => { progPick.place = e.target.value; draw(); };
  $("#p-check").onclick = (e) => busy(e.currentTarget, "Reading", async (say) => { const r = await runTask(post("/api/programmes/check"), say); toast(r.read || r.failed ? `${many(r.read, "page")} read, ${r.changed} changed${r.failed ? `. ${many(r.failed, "page")} did not open` : ""}.` : "All of them were read in the last three days."); await internships(); });
  const wire = () => {
    $$("[data-track]").forEach((b) => (b.onclick = () => busy(b, "Saving", async () => {
      const r = await post("/api/programmes", { url: b.dataset.track, do: "track" });
      const p = all.find((x) => x.url === b.dataset.track); p.job_id = r.job.id; p.stage = r.job.status;
      toast("Saved. Its stage and deadline are kept under Applications."); draw();
    })));
    $$("[data-hide]").forEach((b) => (b.onclick = async () => {
      const url = b.dataset.hide, i = all.findIndex((x) => x.url === url), [p] = all.splice(i, 1);
      await post("/api/programmes", { url, do: "pass" }); draw();
      toast("Hidden.", false, { label: "Undo", run: async () => { await post("/api/programmes", { url, do: "unpass" }); all.splice(i, 0, p); draw(); } });
    }));
    $$("[data-looked]").forEach((a) => a.addEventListener("click", () => post("/api/programmes", { url: a.dataset.looked, do: "looked" })));
  };
  draw();
}

function progCard(p) {
  const d = p.closes ? daysLeft(p.closes) : null;
  const when = p.state === "open" ? (p.closes ? `<span class="pill ${d <= 14 ? "amber" : "green"}">Open until ${esc(shortDate(p.closes))}</span>` : `<span class="pill green">Open</span>`)
    : p.state === "upcoming" ? `<span class="pill">${p.opens ? "Opens " + esc(shortDate(p.opens)) : "Opens later"}</span>` : p.state === "closed" ? `<span class="pill">Closed</span>` : `<span class="pill">Check the page</span>`;
  const gives = (p.gives || []).map((g) => ({ visa: "visa help", housing: "housing", flights: "flights", meals: "meals", insurance: "insurance" }[g] || g));
  return `<article class="card prog"><div class="row spread">${when}<b class="small">${esc(p.place)}</b></div>
    <div><h2>${out(p.url, esc(p.name))}</h2><div class="muted">${esc(p.org)}</div></div>
    ${p.changed ? `<p class="banner nudge small"><b>Their page changed.</b> It now says: “${esc(p.changed)}”</p>` : ""}
    <p class="small">${esc(p.who || "Who can apply: not stated")}</p>
    <p class="small"><b>${{ paid: "Paid", stipend: "Stipend", unpaid: "Unpaid" }[p.pay] || "Pay not stated"}</b>${gives.length ? `, with ${esc(gives.join(", "))}` : ""}.${p.usual_window && p.state !== "open" ? ` Usually: ${esc(p.usual_window)}.` : ""}${p.language && !/^english$/i.test(p.language) ? ` Language: ${esc(p.language)}.` : ""}</p>
    ${p.proof ? `<details class="small"><summary>From their page, read ${esc(shortDate((p.seen_at || p.checked).slice(0, 10)))}</summary><p style="margin-top:6px">${esc(p.proof)}</p></details>` : ""}
    <div class="row">${p.job_id ? `<a class="btn" href="#/jobs/${esc(p.job_id)}">${esc(statusLabel(p.stage))}</a>` : `<button data-track="${esc(p.url)}">Save</button>`}<a class="btn" data-looked="${esc(p.url)}" href="${esc(safeURL(p.url))}" target="_blank" rel="noopener noreferrer">Their page</a><button class="link" data-hide="${esc(p.url)}">Not for me</button></div></article>`;
}
