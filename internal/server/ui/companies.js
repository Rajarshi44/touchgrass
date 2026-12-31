// companies.js: which companies give the most, with proof.
"use strict";

const offerPick = { must: new Set(), place: "" };

async function companiesPage() {
  const d = await api(`/api/offers?must=${[...offerPick.must].join(",")}&place=${encodeURIComponent(offerPick.place)}`);
  const cs = (d.companies || []).sort((a, b) => !!b.job_count - !!a.job_count); // those with a job for you first
  main().innerHTML = `
    <header class="head"><div><h1>Companies worth the move</h1><p class="sub">Ranked by what they give beyond the job: visa, housing, the move, pay and care. Every tick is backed by a sentence from the company's own posting.</p></div></header>
    <form id="co-find" class="row" style="margin-bottom:16px"><input id="co-name" class="grow" required placeholder="Any company, e.g. Mercari" aria-label="Company name"><button type="submit">See what people say</button></form>
    <section class="card">
      <form id="of-form" class="row"><input id="of-place" class="grow" value="${esc(offerPick.place)}" placeholder="Country or region, e.g. Japan or Europe (empty = everywhere)" aria-label="Country or region"><button type="submit">Show</button>
        <button type="button" class="primary" id="of-dig">Search for more</button></form>
      <div class="chips" style="margin:14px 0 10px;align-items:center" role="group" aria-label="Must offer"><span class="muted">Must offer</span>
        ${d.factors.map((f) => `<button type="button" data-must="${esc(f.Key)}" aria-pressed="${offerPick.must.has(f.Key)}">${esc(f.Label)}</button>`).join("")}</div>
      <p class="small muted" style="margin-bottom:0">“Not stated” does not mean no: many companies leave it out, so ask. Pay is compared by what it buys in that country, using World Bank prices.</p></section>
    ${cs.length ? cs.map(offerCard).join("") : `<section class="card empty" style="margin-top:16px"><h2>No companies ${offerPick.must.size || offerPick.place ? "match this yet" : "yet"}</h2><p>Press <b>Search for more</b> to search postings that state visa help, housing or relocation for your roles. Free, no key, about a minute.</p></section>`}`;
  $$("[data-must]").forEach((b) => (b.onclick = () => { const k = b.dataset.must; offerPick.must.has(k) ? offerPick.must.delete(k) : offerPick.must.add(k); companiesPage(); }));
  $("#co-find").onsubmit = (e) => { e.preventDefault(); location.hash = "#/companies/" + encodeURIComponent($("#co-name").value.trim()); };
  $("#of-form").onsubmit = (e) => { e.preventDefault(); offerPick.place = $("#of-place").value.trim(); companiesPage(); };
  $("#of-dig").onclick = (e) => { offerPick.place = $("#of-place").value.trim(); busy(e.currentTarget, "Searching", async (p) => {
    const r = await runTask(post("/api/offers/dig", { place: offerPick.place }), p);
    toast(`Read ${r.read} postings. ${r.added} new job${r.added === 1 ? "" : "s"} matched your search.`); if (location.hash === "#/companies") companiesPage(); }); };
}

function offerCard(c) {
  const mark = { yes: ["green", "Yes"], no: ["red", "No"], "": ["", "Not stated"] };
  return `<section class="card" style="margin-top:16px">
    <div class="row spread"><div><h2 style="margin:0">${companyLink(c.name, esc(c.name))}</h2><p class="small muted" style="margin:2px 0 0">${esc((c.places || []).join(" · "))}</p></div>
      <div class="big" title="Out of 100">${c.score}</div></div>
    ${c.warnings?.length ? `<div class="banner stop" style="margin:10px 0"><b>Check this one carefully.</b> It ${esc(c.warnings.join("; it "))}.</div>` : ""}
    <div class="row" style="margin-top:10px">${c.factors.map((f) => `<span class="pill ${mark[f.state][0]}" title="${f.state === "yes" ? "Stated" : f.state === "no" ? "The posting says no" : "Not stated"}">${esc(f.label)}: ${mark[f.state][1].toLowerCase()}</span>`).join("")}
      ${c.agency ? `<span class="pill amber" title="Posted by a recruiter: these are its client's perks">Recruiter</span>` : ""}</div>
    <details style="margin-top:10px"><summary>Proof</summary><ul class="small">${c.factors.filter((f) => f.state).map((f) => `<li><b>${esc(f.label)}</b>${f.note ? `: ${esc(f.note)}` : ""}${(f.proof || []).map((p) => `<div>“${esc(p.quote)}” <a href="${esc(safeURL(p.url))}" target="_blank" rel="noopener noreferrer">${esc(p.title)}</a></div>`).join("")}</li>`).join("")}</ul></details>
    ${c.job_count ? `<p class="small" style="margin-bottom:0"><b>${c.job_count} open job${c.job_count === 1 ? "" : "s"} for you:</b> ${c.jobs.map((j) => `<a href="#/jobs/${esc(j.id)}">${esc(j.title)}</a>`).join(" · ")}${c.job_count > c.jobs.length ? ` <a href="#/jobs">and more</a>` : ""}</p>` : `<p class="small muted" style="margin-bottom:0">No open job there matches your search right now.</p>`}
  </section>`;
}
