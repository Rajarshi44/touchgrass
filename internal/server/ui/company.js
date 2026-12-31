// company.js: what people who work somewhere say about it, and the steps on the job page.
"use strict";

const companyLink = (name, text) => `<a href="#/companies/${encodeURIComponent(name)}">${text}</a>`;
const monthOf = (d) => { if (!d) return ""; const [y, m] = d.split("-"); return new Date(y, m - 1).toLocaleDateString([], { month: "short", year: "numeric" }); };
const sourceLine = (x) => `<span class="muted">${[out(x.url, esc(x.site)), x.role && esc(x.role), x.former && "no longer there", x.date && esc(monthOf(x.date))].filter(Boolean).join(", ")}</span>`;

async function companyPage(raw) {
  const name = decodeURIComponent(raw);
  drawCompany(await api("/api/company?name=" + encodeURIComponent(name)));
}

function drawCompany(v) {
  const x = v.insights;
  main().innerHTML = `
    <p style="margin-bottom:14px"><a href="#/companies" id="back">Back</a></p>
    <header class="head top"><div class="grow"><h1>${esc(v.name)}</h1><p class="sub">${x ? `What people who work there say. Read ${ago(x.at)}.` : "What people who work there say."}</p></div>
      ${x ? `<button id="co-read">Read again</button>` : ""}</header>
    ${!x ? `<section class="card empty"><h2>Not looked up yet</h2><p>touchgrass searches the web for reviews on Blind, Glassdoor, Indeed, Fishbowl and similar sites, for reported pay, interview reports, news, and people who offer referrals. Free, about half a minute.</p><button class="primary" id="co-read">Look up ${esc(v.name)}</button></section>` : companyBody(v, x)}`;
  if (history.length > 1) $("#back").onclick = (e) => { e.preventDefault(); history.back(); };
  $("#co-read").onclick = (e) => busy(e.currentTarget, "Reading", async (say) => { const r = await lookUp({ name: v.name }, say, v.insights ? "header.head .grow" : ".card.empty"); if (location.hash === "#/companies/" + encodeURIComponent(v.name)) drawCompany(r); });
  if ($("#co-sum")) $("#co-sum").onclick = (e) => busy(e.currentTarget, "Reading the reviews", async (say) => drawCompany(await runTask(post("/api/company/sum", { name: v.name }), say)));
}

function companyBody(v, x) {
  const nothing = !x.ratings.length && !x.voices.length && !x.pay.length && !x.interviews.length && !x.news.length && !x.offers.length;
  const notes = (xs) => `<ul class="plain">${xs.map((n) => `<li><b>${out(n.url, esc(n.title))}</b>${n.text ? `<div>${esc(n.text)}</div>` : ""}<div class="small">${sourceLine(n)}</div></li>`).join("")}</ul>`;
  const fold = (xs, n, draw) => draw(xs.slice(0, n)) + (xs.length > n ? `<details><summary>${xs.length - n} more</summary>${draw(xs.slice(n))}</details>` : "");
  return `${(x.notes || []).map((n) => `<p class="banner nudge" style="margin-bottom:14px">${esc(n)}</p>`).join("")}
    ${nothing ? `<section class="card empty"><h2>Nobody seems to have written about it</h2><p>That is common for small or young companies. Ask somebody who works there instead: open one of your jobs there and look for People to write to.</p></section>` : ""}
    <div class="job"><div class="stack">
      ${x.offers.length || v.posts.length ? `<section class="card"><h2>People who offer referrals or hire</h2><ul class="plain">
        ${v.posts.map((p) => `<li><b>${esc(p.person)}</b>${p.role ? `, ${esc(p.role)}` : ""}<div>${p.post.refers ? "Offers referrals" : "Posted that they are hiring"}: ${out(p.post.url, esc(p.post.title))}</div><div class="small muted">${esc(p.post.site)}, ${esc(monthOf(p.post.date))}</div></li>`).join("")}
        ${x.offers.map((o) => `<li><b>${out(o.url, esc(o.title))}</b><div>${esc(o.text)}</div><div class="small">${sourceLine(o)}</div></li>`).join("")}</ul>
        <p class="small muted">${x.offers.length ? "Writers on Blind, Fishbowl and Reddit are anonymous. Answer under their post and ask whether the offer still stands. " : ""}${v.jobs.length && v.posts.length ? `To write to a named person, open ${v.jobs.length === 1 ? `<a href="#/jobs/${esc(v.jobs[0].id)}">your job there</a>` : "one of your jobs there"}.` : ""}</p></section>` : ""}
      ${x.summary ? `<section class="card"><h2>What the reviews agree on</h2>${[["They like", x.summary.like], ["They don't like", x.summary.dislike]].filter(([, ps]) => ps.length).map(([t, ps]) => `<h3>${t}</h3><ul>${ps.map((p) => `<li>${esc(p.text)} <span class="small muted">(${p.from.map((i) => out(x.voices[i].url, esc(x.voices[i].site))).join(", ")})</span></li>`).join("")}</ul>`).join("")}
        ${x.summary.ask.length ? `<h3>Ask in your interview</h3><ul>${x.summary.ask.map((q) => `<li>${esc(q)}</li>`).join("")}</ul>` : ""}<p class="small muted">Written by your AI from the reviews below.</p></section>` : ""}
      ${x.voices.length ? `<section class="card"><div class="row spread"><h2>Reviews</h2>${!x.summary && x.voices.length > 2 && STATUS.engine.ready ? `<button id="co-sum" title="Uses one AI call">Sum them up</button>` : ""}</div>${fold(x.voices, 6, (xs) => `<ul class="plain">${xs.map(voiceRow).join("")}</ul>`)}</section>` : ""}
      ${x.interviews.length ? `<section class="card"><h2>Interviews</h2>${notes(x.interviews)}<p class="small muted">“Interview prep” on a job there uses these.</p></section>` : ""}
    </div><div class="stack">
      ${x.ratings.length ? `<section class="card"><h2>Ratings</h2>${ratingTable(x.ratings)}</section>` : ""}
      ${v.jobs.length ? `<section class="card"><h2>Your jobs there</h2><ul class="plain">${v.jobs.slice(0, 12).map((j) => `<li><a href="#/jobs/${esc(j.id)}">${esc(j.title)}</a><div class="small muted">${esc([j.location, j.open ? "" : "closed", j.status === "new" ? "" : statusLabel(j.status)].filter(Boolean).join(", "))}</div></li>`).join("")}</ul></section>` : ""}
      ${x.pay.length ? `<section class="card"><h2>Pay</h2>${fold(x.pay, 2, notes)}</section>` : ""}
      ${x.news.length ? `<section class="card"><h2>In the news</h2>${notes(x.news)}</section>` : ""}
      <section class="card small"><h2>Look for yourself</h2><p>Each opens a search for ${esc(v.name)}: ${v.links.map((l) => out(l.url, esc(l.label))).join(", ")}.</p><p class="muted">Reviews are single opinions, often from people who were very happy or very unhappy. touchgrass shows short parts found by a web search and links to the rest.</p></section>
    </div></div>`;
}

function voiceRow(r) {
  return `<li><b>${esc(r.title)}</b>${r.stars ? ` <span class="pill ${r.stars >= 4 ? "green" : r.stars < 3 ? "red" : "amber"}">${r.stars} of 5</span>` : ""}
    ${r.good ? `<div><span class="muted">Good:</span> ${esc(r.good)}</div>` : ""}${r.bad ? `<div><span class="muted">Bad:</span> ${esc(r.bad)}</div>` : ""}${r.text ? `<div>${esc(r.text)}</div>` : ""}
    <div class="small">${sourceLine(r)}</div></li>`;
}

function ratingTable(rs) {
  const parts = ["Work-life balance", "Pay", "Career growth", "Culture", "Management"].filter((p) => rs.some((r) => (r.parts || []).some((x) => x.name === p)));
  const cell = (r, p) => (r.parts || []).find((x) => x.name === p)?.score.toFixed(1) || "";
  const cols = rs.slice(0, 4);
  return `<div class="scrollx"><table class="rates"><thead><tr><th></th>${cols.map((r) => `<th scope="col">${out(r.url, esc(r.site))}</th>`).join("")}</tr></thead><tbody>
    <tr><th scope="row">Overall, of 5</th>${cols.map((r) => `<td><b>${r.score.toFixed(1)}</b></td>`).join("")}</tr>
    ${parts.map((p) => `<tr><th scope="row">${p}</th>${cols.map((r) => `<td>${cell(r, p)}</td>`).join("")}</tr>`).join("")}
    <tr class="muted"><th scope="row">Reviews</th>${cols.map((r) => `<td>${r.count.toLocaleString()}</td>`).join("")}</tr></tbody></table></div>
    ${cols.filter((r) => r.of).map((r) => `<p class="small muted">${esc(r.site)} lists it as “${esc(r.of)}”: check that it is the same company.</p>`).join("")}`;
}

// ---------- on the job page ----------

async function loadCompanyBox(jobId, name) {
  const v = await api("/api/company?name=" + encodeURIComponent(name)), box = $("#company-box"), x = v.insights;
  if (!box) return;
  const offers = x ? x.offers.length + v.posts.filter((p) => p.post.refers).length : 0;
  const good = x?.voices.find((r) => r.good), bad = x?.voices.find((r) => r.bad);
  box.innerHTML = `<h2>What people say about ${esc(name)}</h2>` + (!x
    ? `<p class="small muted">Ratings, reviews, pay, interview reports and referral offers from Blind, Glassdoor, Indeed, Fishbowl and similar sites.</p><button id="cb-read">Look it up</button>`
    : `${x.ratings.length ? `<ul class="plain rate-list">${x.ratings.slice(0, 3).map((r) => `<li><b>${r.score.toFixed(1)}</b> of 5 on ${out(r.url, esc(r.site))} <span class="small muted">${many(r.count, "review")}</span></li>`).join("")}</ul>` : `<p class="small">No ratings found.</p>`}
      ${x.summary ? `<ul class="small">${x.summary.like.slice(0, 1).concat(x.summary.dislike.slice(0, 2)).map((p) => `<li>${esc(p.text)}</li>`).join("")}</ul>` : `${good ? `<p class="small"><span class="muted">Good:</span> ${esc(good.good)}</p>` : ""}${bad ? `<p class="small"><span class="muted">Bad:</span> ${esc(bad.bad)}</p>` : ""}`}
      ${offers ? `<p><b>${many(offers, "person offers", "people offer")} referrals in public.</b></p>` : ""}
      <p>${companyLink(name, "Reviews, pay, interviews and news")}</p>`);
  if ($("#cb-read")) $("#cb-read").onclick = (e) => busy(e.currentTarget, "Reading", async (say) => { await lookUp({ name, job: jobId }, say, "#company-box"); await loadCompanyBox(jobId, name); loadPath(jobId); });
}

// A lookup that failed says so where the user looked, not only in a message that goes away.
async function lookUp(body, say, at) {
  try { return await runTask(post("/api/company/read", body), say); } catch (e) {
    const box = $(at); $(".look-failed", box)?.remove();
    box.insertAdjacentHTML("beforeend", `<p class="small care look-failed" role="status">Not looked up: ${esc(e.message.replace(/\.$/, ""))}.</p>`);
    throw e;
  }
}

const pathTo = { company: "#company-box", people: "#reach-box", papers: "#write-box", apply: "#apply-box", answer: "#track-box" };

async function loadPath(jobId) {
  const steps = await api(`/api/jobs/${jobId}/path`), el = $("#path");
  if (!el || el.dataset.job !== jobId) return;
  el.innerHTML = steps.map((s) => `<li class="${s.done ? "done" : ""}"><button data-step="${esc(s.key)}"><b>${esc(s.text)}${s.done ? `<span class="sr"> (done)</span>` : ""}</b><span>${esc(s.note || "")}</span></button></li>`).join("");
  $$("[data-step]", el).forEach((b) => (b.onclick = () => { const to = $(pathTo[b.dataset.step]); to.scrollIntoView({ block: "start" }); to.tabIndex = -1; to.focus({ preventScroll: true }); }));
}
