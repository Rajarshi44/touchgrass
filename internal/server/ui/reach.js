// reach.js: people to write to about a job. touchgrass finds and drafts; the user reads, edits and sends.
"use strict";

const reachKind = { cold: "Introduce yourself", referral: "Ask for a referral" };
let REACH = null; // {job, data, kind, open}

async function loadReach(jobId) {
  const data = await api(`/api/jobs/${jobId}/reach`);
  if (!$("#reach-box")) return;
  const knows = data.people.some((p) => p.known);
  REACH = { job: jobId, data, kind: REACH?.job === jobId ? REACH.kind : knows ? "referral" : "cold", open: REACH?.job === jobId ? REACH.open : null };
  drawReach();
  if (REACH.open) drawMessage();
}

const hostOf = (u) => { try { return new URL(u).hostname.replace(/^www\./, ""); } catch { return u; } };
const firstName = (n) => n.split(" ")[0];
const reachDraft = (id) => REACH.data.drafts.find((d) => d.person === id && d.kind === REACH.kind);
const draftState = (d) => (d.replied ? "They replied" : d.bounced ? "Did not arrive" : d.accepted ? "Connected on LinkedIn" : d.again_at ? "Followed up" : d.sent_at ? `Sent ${ago(d.sent_at)}` : "Draft");

function drawReach() {
  const { data: v, kind } = REACH, box = $("#reach-box");
  const byId = new Map(v.people.map((p) => [p.id, p]));
  const people = kind === "referral" ? v.referral.map((id) => byId.get(id)).filter(Boolean) : v.people;
  const mails = people.filter((p) => p.email && p.email_from !== "you").length;
  const wrongSite = `<form data-reach-site class="row" style="margin-top:8px"><input class="grow" name="site" placeholder="company.com" aria-label="The company's website" required><button>Read this site</button></form>`;
  box.innerHTML = `<h2>People to write to</h2>
    ${v.done || people.length ? `<div class="chips" role="group" aria-label="What to write">${Object.entries(reachKind).map(([k, l]) => `<button data-reach-kind="${k}" aria-pressed="${k === kind}">${l}</button>`).join("")}</div>` : ""}
    ${!v.done ? `<p class="small muted">Reads ${esc(v.company)}'s own site and blog, searches the web for the people who work there, and helps you write to one of them about their work.</p><button data-reach-find>Find people</button>` : ""}
    ${people.length && v.done ? `<p class="small muted">${mails ? `${mails} of ${people.length} show an email address in public.` : "None of them shows an email address in public. Write on LinkedIn, or add an address you have."}</p>` : ""}
    ${people.length ? `<ul class="plain people">${people.slice(0, 5).map(personRow).join("")}</ul>${people.length > 5 ? `<details><summary>${many(people.length - 5, "more person", "more people")}</summary><ul class="plain people">${people.slice(5).map(personRow).join("")}</ul></details>` : ""}`
      : v.done ? `<p>Their pages name nobody. Look on LinkedIn below, then add the person here.</p>` : ""}
    ${v.inboxes.length ? `<p class="small">Shared inbox: ${v.inboxes.map((i) => `<b>${esc(i.email)}</b>, shown on ${out(i.from, esc(hostOf(i.from)))}`).join("; ")}</p>` : ""}
    <details class="small"><summary>Look on LinkedIn, or add someone</summary>
      <p style="margin-top:8px">touchgrass does not open LinkedIn itself. These searches open there:</p>
      <ul>${v.searches.map((s) => `<li>${out(s.url, esc(s.label))}</li>`).join("")}</ul>
      <form id="reach-add"><label for="ra-name">Name</label><input id="ra-name" required style="width:100%">
        <label for="ra-role">Job title</label><input id="ra-role" style="width:100%">
        <label for="ra-link">LinkedIn, GitHub or their own site</label><input id="ra-link" style="width:100%">
        <label for="ra-email">Email, if you have it</label><input id="ra-email" type="email" style="width:100%">
        <label for="ra-about">What they do or wrote about</label><textarea id="ra-about" style="min-height:64px" placeholder="Paste a post or their profile summary"></textarea>
        <button style="margin-top:10px">Add this person</button></form></details>
    ${v.done ? `<div class="small muted reach-from">${v.site ? `<p>${v.site_sure ? "Read from" : `<b class="care">Check that this is them:</b>`} ${out(v.site, esc(hostOf(v.site)))}, ${ago(v.at)}. <button class="link" data-reach-find>Read again</button></p>` : ""}${v.notes.map((n) => `<p>${esc(n)}</p>`).join("")}
      ${v.site_sure ? `<details><summary>Wrong company?</summary>${wrongSite}</details>` : wrongSite}</div>` : ""}`;

  $$("[data-reach-kind]", box).forEach((b) => (b.onclick = () => { REACH.kind = b.dataset.reachKind; drawReach(); if (REACH.open) drawMessage(); }));
  const find = (btn, site) => busy(btn, "Reading", async (say) => {
    try { await runTask(post(`/api/jobs/${REACH.job}/reach/find`, { site }), say); } catch (e) {
      if ($("#reach-box") === box && !$("[data-reach-site]", box)) box.insertAdjacentHTML("beforeend", wrongSite), wireSite();
      throw e;
    }
    await loadReach(REACH.job);
    loadPath(REACH.job);
  });
  const wireSite = () => $$("[data-reach-site]", box).forEach((f) => (f.onsubmit = (e) => { e.preventDefault(); find(e.submitter, f.elements.site.value); }));
  $$("[data-reach-find]", box).forEach((b) => (b.onclick = () => find(b, "")));
  wireSite();
  $("#reach-add").onsubmit = (e) => { e.preventDefault(); busy(e.submitter, "Adding", async () => {
    await post(`/api/jobs/${REACH.job}/reach/person`, { name: $("#ra-name").value, role: $("#ra-role").value, link: $("#ra-link").value, email: $("#ra-email").value, about: $("#ra-about").value });
    await loadReach(REACH.job); toast("Added.");
  }); };
  const contact = (btn, person, text) => busy(btn, "Looking", async (say) => {
    const v = await runTask(post(`/api/jobs/${REACH.job}/reach/contact`, { person, text }), say), p = v.people.find((x) => x.id === person);
    await loadReach(REACH.job);
    toast(p?.email ? `Found ${p.email}.` : p?.contact || p?.form || p?.site ? "No address, but there is another way to write to them." : "Nothing public found.");
  });
  $$("[data-reach-look]", box).forEach((b) => (b.onclick = () => contact(b, b.dataset.reachLook)));
  $$("[data-reach-paste]", box).forEach((f) => (f.onsubmit = (e) => { e.preventDefault(); contact(e.submitter, f.dataset.reachPaste, f.elements.text.value); }));
  $$("[data-reach-open]", box).forEach((b) => (b.onclick = () => { REACH.open = b.dataset.reachOpen; drawMessage(); $("#reach-msg").scrollIntoView({ block: "start" }); $("#reach-msg h2").focus({ preventScroll: true }); }));
}

function reachLinks(p) {
  return [p.linkedin && out(p.linkedin, "LinkedIn"), p.github && out(p.github, "GitHub"), p.site && out(p.site, esc(hostOf(p.site))), p.x && out(p.x, "X")].filter(Boolean).join(" ");
}

const timeThere = (m) => (m >= 12 ? many(Math.floor(m / 12), "year") : many(m, "month")) + " there";

// What helps when nobody published an address: look again, or take it from their contact info.
function findAddress(p) {
  if (p.email) return "";
  const slug = p.linkedin && p.linkedin.replace(/\/+$/, "");
  return `<details class="small find-address"><summary>Find their address</summary>
    ${p.looked ? `<p>touchgrass looked at their public profile and own site and found no address.</p>` : `<p>touchgrass can look at their public profile, their own site and the site on their GitHub profile.</p>`}<button data-reach-look="${esc(p.id)}">${p.looked ? "Look again" : "Look for it"}</button>
    <form data-reach-paste="${esc(p.id)}">${slug ? `<p>People you are connected with often show it to you: ${out(slug + "/overlay/contact-info/", "open their contact info")}, copy everything, and paste it here.</p>` : `<p>Paste an address or website you found.</p>`}
      <textarea name="text" required aria-label="Contact details of ${esc(p.name)}" style="min-height:56px"></textarea><button>Keep this</button></form></details>`;
}

function reachAddress(p) {
  if (p.email && REACH.data.drafts.some((d) => d.person === p.id && d.bounced === p.email)) return `<div class="care">${esc(p.email)} no longer works: your message came back.</div>`;
  if (p.email) return `<div><b>${esc(p.email)}</b> <span class="muted">${p.email_from === "you" ? "added by you" : /^http/.test(p.email_from) ? "shown on " + out(p.email_from, esc(hostOf(p.email_from))) : "from " + esc(p.email_from)}</span></div>`;
  return `<div class="muted">No public email</div>`;
}

function personRow(p) {
  const d = reachDraft(p.id);
  return `<li><div class="row spread top"><div class="grow"><b>${esc(p.name)}</b>${p.role || p.place || p.months ? `<div class="small">${esc([p.role, p.place, p.months ? timeThere(p.months) : ""].filter(Boolean).join(" · "))}</div>` : ""}</div><button data-reach-open="${esc(p.id)}" aria-label="${d ? "Open the message to" : "Write to"} ${esc(p.name)}">${d ? "Open" : "Write"}</button></div>
    ${p.why ? `<div class="small muted">${esc(p.why)}</div>` : ""}${p.offer ? `<div class="small">${p.offer.refers ? "Offers referrals" : "Hiring"}: ${out(p.offer.url, esc(p.offer.title))}, ${esc(monthOf(p.offer.date))}</div>` : ""}<div class="small links-row">${reachAddress(p)}${!p.email && p.contact ? `<div>They write: “${esc(p.contact)}”</div>` : ""}${reachLinks(p)}${!p.email && p.form ? out(p.form, "Contact form") : ""}</div>${findAddress(p)}${d ? `<span class="pill ${d.bounced && !d.replied ? "red" : d.sent_at || d.replied ? "green" : ""}">${esc(draftState(d))}</span>` : ""}</li>`;
}

// ---------- the message ----------

function drawMessage() {
  const el = $("#reach-msg"), p = REACH.data.people.find((x) => x.id === REACH.open);
  if (!el) return;
  if (!p) { el.innerHTML = ""; return; }
  const d = reachDraft(p.id), referral = REACH.kind === "referral";
  const head = `<div class="row spread top"><div><h2 tabindex="-1">${referral ? "Ask" : "Write to"} ${esc(p.name)}${referral ? " for a referral" : ""}</h2>${p.role ? `<p class="small muted">${esc(p.role)}</p>` : ""}</div><button class="link" id="rm-close">Close</button></div>`;
  const note = `<label for="rm-note">What do you think about their work? (optional)</label><textarea id="rm-note" style="min-height:64px" placeholder="One honest thought in your own words. It makes the message yours."></textarea>`;
  const write = (label) => STATUS.engine.ready ? `<button id="rm-write" class="${d ? "" : "primary"}">${label}</button>` : `<p class="small"><a href="#/settings/ai">Connect an AI</a> to draft it, or run <span class="kbd">touchgrass message ${esc(REACH.job.slice(0, 6))} "${esc(p.name)}"${referral ? " --referral" : ""} --prompt</span> and paste the result into any chat.</p>`;
  if (!d) {
    const mine = REACH.data.pages.filter((x) => x.kind === "post" && (x.author === p.name || !x.author)).slice(0, 3);
    el.innerHTML = `<section class="card">${head}
      ${p.offer?.refers ? `<p class="banner ok">They offered referrals ${out(p.offer.url, "in a public post")}, so you may ask directly. Check that the post still stands.</p>` : referral && !p.known ? `<p class="banner nudge">You don't know them yet, so this asks about their work or for ten minutes, not straight for a referral.</p>` : ""}
      ${mine.length ? `<p class="small">Have a look first:</p><ul class="small">${mine.map((x) => `<li>${out(x.url, esc(x.title))}${x.author ? `, by ${esc(x.author)}` : ""}</li>`).join("")}</ul>` : ""}
      ${note}<div class="row">${write("Read their pages and draft it")}<span class="small muted">Uses one or two AI calls. Nothing is sent.</span></div></section>`;
  } else {
    const mail = p.email !== d.bounced && p.email || "";
    el.innerHTML = `<section class="card reach-msg">${head}
      ${d.replied && d.answer ? `<div class="banner ok"><b>${esc(firstName(p.name))} answered</b><p>${esc(d.answer)}</p><p class="small">The whole message is in your mailbox. Answer there, within a day if you can.</p></div>`
        : d.bounced ? `<div class="banner nudge">${esc(d.bounced)} could not be reached. Use the LinkedIn note, or write to somebody else here.</div>`
        : d.away ? `<div class="banner nudge"><b>${esc(firstName(p.name))} is away</b><p>${esc(d.away)}</p></div>` : ""}
      ${d.angle ? `<p>${esc(d.angle)}</p>` : ""}
      ${d.read_first?.length ? `<div class="banner ok"><b>Read ${d.read_first.length === 1 ? "this" : "these"} before you send it</b><ul>${d.read_first.map((r) => `<li>${out(r.url, esc(r.title))}<div class="small">${esc(r.why)}</div></li>`).join("")}</ul></div>` : ""}
      <div id="rm-problems">${reachProblems(d)}</div>
      <label for="rm-subject">Email subject</label><input id="rm-subject" style="width:100%" value="${esc(d.subject)}">
      <label for="rm-email">Email <span class="muted" data-words="rm-email"></span></label><textarea id="rm-email" class="tall">${esc(d.email)}</textarea>
      <div class="row"><button class="${mail ? "primary" : ""}" id="rm-mail">Open in your mail app</button><button data-reach-copy="rm-email">Copy email</button></div>
      <p class="small ${mail ? "muted" : "care"}">${mail ? `To ${esc(mail)}.` : "No address found. Use the LinkedIn note, or add their address."}</p>
      <label for="rm-li">LinkedIn note <span class="muted" data-chars="rm-li"></span></label><textarea id="rm-li" style="min-height:96px">${esc(d.linkedin)}</textarea>
      <div class="row"><button class="${mail ? "" : "primary"}" data-reach-copy="rm-li">Copy note</button>${p.linkedin ? out(p.linkedin, "Open their LinkedIn", "btn") : ""}</div>
      ${d.blurb ? `<h3 style="margin-top:18px">If they say yes, they can paste this</h3><p id="rm-blurb">${esc(d.blurb)}</p><button data-reach-copy="rm-blurb">Copy</button>` : ""}
      <label for="rm-fu">One follow-up, a week later</label><textarea id="rm-fu" style="min-height:84px">${esc(d.follow_up)}</textarea>
      <div class="row"><button data-reach-copy="rm-fu">Copy follow-up</button></div>
      ${d.claims?.length ? `<details><summary>Where each statement comes from</summary><ul class="plain small">${d.claims.map((c) => `<li>${c.ok ? "" : `<b class="care">Not found: </b>`}“${esc(c.text)}”<div class="muted">${c.url ? out(c.url, esc(hostOf(c.url))) : { CV: "Your CV", POSTING: "The posting", NOTE: "Your note" }[c.source] || "Their profile"}: “${esc(c.quote)}”</div></li>`).join("")}</ul></details>` : ""}
      <div class="row spread reach-state"><div class="row">${d.replied ? `<span class="pill green">They replied</span>` : d.sent_at ? `<span class="pill green">${esc(draftState(d))}</span><button data-reach-state="replied">They replied</button>${d.again_at ? "" : `<button data-reach-state="again">I sent the follow-up</button>`}` : `<button data-reach-state="sent">I sent it</button>`}${d.sent_at ? `<button class="link" data-reach-state="unsent">Not sent</button>` : ""}</div><button class="link" data-reach-state="drop">Delete draft</button></div>
      <details><summary>Draft it again</summary>${note}<div class="row" style="margin-top:10px">${write("Write a new draft")}</div></details></section>`;
    wireDraft(p, d, mail);
  }
  $("#rm-close").onclick = () => { REACH.open = null; el.innerHTML = ""; };
  if ($("#rm-write")) $("#rm-write").onclick = (e) => busy(e.currentTarget, "Reading", async (say) => {
    await runTask(post(`/api/jobs/${REACH.job}/reach/draft`, { person: p.id, kind: REACH.kind, note: $("#rm-note").value }), say);
    await loadReach(REACH.job);
  });
}

const reachProblems = (d) => (d.left_out?.length ? `<details class="small" style="margin:8px 0"><summary>${d.left_out.length} sentence${d.left_out.length === 1 ? "" : "s"} about you left out</summary><p class="muted">Neither your CV nor your note says this:</p><ul>${d.left_out.map((x) => `<li>${esc(x)}</li>`).join("")}</ul></details>` : "") + (d.problems?.length ? `<div class="banner nudge"><b>Check before sending</b><ul class="small">${d.problems.map((x) => `<li>${esc(x)}</li>`).join("")}</ul></div>` : "");

function wireDraft(p, d, mail) {
  const el = $("#reach-msg"), at = (id) => $("#" + id);
  const count = () => {
    $$("[data-words]", el).forEach((s) => (s.textContent = many(at(s.dataset.words).value.split(/\s+/).filter(Boolean).length, "word")));
    $$("[data-chars]", el).forEach((s) => { const n = [...at(s.dataset.chars).value].length; s.textContent = `${n} of 300 characters`; s.classList.toggle("bad", n > 300); });
  };
  count();
  const save = async (state) => {
    const r = await post(`/api/jobs/${REACH.job}/reach/edit`, { person: d.person, kind: d.kind, subject: at("rm-subject").value, email: at("rm-email").value, linkedin: at("rm-li").value, follow_up: at("rm-fu").value, state });
    Object.assign(d, r);
    if (at("rm-problems")) at("rm-problems").innerHTML = reachProblems(d);
  };
  $$("textarea, input", el).forEach((i) => { if (i.id === "rm-note") return; i.oninput = count; i.onchange = () => save().catch((e) => toast(e.message, true)); });
  $$("[data-reach-copy]", el).forEach((b) => (b.onclick = () => { const s = at(b.dataset.reachCopy); navigator.clipboard.writeText(s.value ?? s.textContent).then(() => toast("Copied."), () => toast("Copy failed: select the text by hand.", true)); }));
  at("rm-mail").onclick = () => { location.href = `mailto:${encodeURIComponent(mail).replace("%40", "@")}?subject=${encodeURIComponent(at("rm-subject").value)}&body=${encodeURIComponent(at("rm-email").value.replace(/\n/g, "\r\n"))}`; };
  $$("[data-reach-state]", el).forEach((b) => (b.onclick = () => busy(b, "Saving", async () => {
    const s = b.dataset.reachState;
    await save(s);
    if (s === "drop") REACH.open = null, (el.innerHTML = "");
    await loadReach(REACH.job);
    loadPath(REACH.job);
    if (s === "sent") toast("Noted. touchgrass reminds you once, in a week, if they haven't replied.");
  })));
}
