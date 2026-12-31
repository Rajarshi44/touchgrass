// practice.js: getting ready for an interview, and reading an offer before saying yes.
"use strict";

const practiceKinds = { technical: "Technical", behavioural: "How you work", behavioral: "How you work", gap: "Not on your CV", motivation: "Why them" };
const strengthText = ["", "Would lose them", "Weak", "Fair", "Good", "Strong"];
let practiceAt = { job: "", n: 0 };

async function loadPractice(jobId, status) {
  const box = $("#practice-box");
  if (!box) return;
  const d = await api(`/api/jobs/${jobId}/practice`);
  if (practiceAt.job !== jobId) practiceAt = { job: jobId, n: Math.max(0, (d.practice.questions || []).findIndex((q) => !q.answer)) };
  drawPractice(jobId, d, status);
  drawOffer(jobId, d.offer, status);
}

function drawPractice(jobId, d, status) {
  const box = $("#practice-box"), qs = d.practice.questions || [], q = qs[practiceAt.n];
  const real = d.asked.length ? `<details style="margin-top:12px"><summary>Asked in your real interviews (${d.asked.length})</summary><ul class="plain small">${d.asked.map((x) => `<li>${esc(x.q)} <span class="muted">${esc(x.company)}</span></li>`).join("")}</ul></details>` : "";
  box.innerHTML = `<h2>Practise the interview</h2>${!q ? `<p class="small muted">Seven questions this team is likely to ask, one at a time, with honest feedback on each answer.</p><button id="pr-start" style="margin-top:10px">Start practising</button>`
    : `<div class="row spread small muted"><span>Question ${practiceAt.n + 1} of ${qs.length}</span><span>${esc(q.real ? "Asked in a real interview, " + q.real : practiceKinds[q.kind] || "")}</span></div>
      <p style="margin:8px 0 4px"><b>${esc(q.q)}</b></p><p class="small muted">${esc(q.why || "")}</p>
      <form id="pr-form"><label for="pr-a">Your answer, as you would say it</label><textarea id="pr-a" style="min-height:110px" required>${esc(q.answer || "")}</textarea>
        <div class="row" style="margin-top:8px"><button type="submit" class="${q.answer ? "" : "primary"}">${q.answer ? "Try again" : "Check my answer"}</button></div></form>
      ${q.answer ? `<div style="margin-top:14px" id="pr-out" role="status"><p><b>${esc(strengthText[q.strength] || "")}</b></p>
        ${(q.good || []).length ? `<p class="small" style="margin-top:8px">What works</p><ul class="small">${q.good.map((x) => `<li>${esc(x)}</li>`).join("")}</ul>` : ""}
        ${(q.missing || []).length ? `<p class="small" style="margin-top:8px">What to change</p><ul class="small">${q.missing.map((x) => `<li>${esc(x)}</li>`).join("")}</ul>` : ""}
        ${q.better ? `<details style="margin-top:8px"><summary>A stronger version, from your own facts</summary><p class="small" style="margin-top:6px">${esc(q.better)}</p></details>` : ""}
        ${q.note ? `<p class="small muted" style="margin-top:8px">${esc(q.note)}</p>` : ""}</div>` : ""}
      <div class="row spread" style="margin-top:14px"><button id="pr-prev" ${practiceAt.n ? "" : "disabled"}>Previous</button><button id="pr-next" class="${q.answer && practiceAt.n < qs.length - 1 ? "primary" : ""}" ${practiceAt.n < qs.length - 1 ? "" : "disabled"}>Next question</button></div>
      <button id="pr-start" class="link" style="margin-top:10px">New questions</button>`}
    ${real}
    ${["interview", "offer", "hired", "rejected"].includes(status) ? `<details style="margin-top:12px"><summary>After the interview: what did they ask?</summary><label for="pr-real">One question per line. They come back in later practice.</label><textarea id="pr-real" style="min-height:80px"></textarea><button id="pr-keep" style="margin-top:8px">Keep these questions</button></details>` : ""}`;
  const again = async () => { await loadPractice(jobId, status); };
  $("#pr-start").onclick = (e) => busy(e.currentTarget, "Thinking of questions", async (say) => { await runTask(post(`/api/jobs/${jobId}/practice`), say); practiceAt.n = 0; await again(); $("#pr-a")?.focus(); });
  if (q) {
    $("#pr-form").onsubmit = (e) => { e.preventDefault(); busy(e.submitter, "Listening", async (say) => { await runTask(post(`/api/jobs/${jobId}/practice`, { question: practiceAt.n, answer: $("#pr-a").value }), say); await again(); }); };
    const go = (by) => () => { practiceAt.n += by; drawPractice(jobId, d, status); $("#pr-a").focus(); };
    $("#pr-prev").onclick = go(-1);
    $("#pr-next").onclick = go(1);
  }
  if ($("#pr-keep")) $("#pr-keep").onclick = (e) => busy(e.currentTarget, "Keeping", async () => { const r = await post(`/api/jobs/${jobId}/debrief`, { questions: $("#pr-real").value }); toast(`${r.saved} question${r.saved === 1 ? "" : "s"} kept.`); await again(); });
}

const concernText = { careful: ["Careful", "red"], ask: ["Ask about it", "amber"], fine: ["Fine", "green"] };

function drawOffer(jobId, o, status) {
  const box = $("#offer-box");
  if (!box) return;
  box.hidden = !o && !["interview", "offer", "hired"].includes(status);
  const rank = { careful: 0, ask: 1, fine: 2 };
  box.innerHTML = `<h2>Read the offer</h2>
    ${o ? `${[["Pay", o.pay], ["Start", o.start], ["Answer by", o.deadline]].filter((x) => x[1]).map((x) => `<p><span class="muted">${x[0]}:</span> ${esc(x[1])}</p>`).join("")}
      ${o.points.length ? `<ul class="plain" style="margin-top:10px">${[...o.points].sort((a, b) => (rank[a.concern] ?? 1) - (rank[b.concern] ?? 1)).map((p) => { const c = concernText[p.concern] || concernText.ask; return `<li style="margin-bottom:12px"><span class="pill ${c[1]}">${c[0]}</span> ${esc(p.plain)}<div class="small muted">“${esc(p.quote)}”</div></li>`; }).join("")}</ul>` : `<p>Nothing in it stands out.</p>`}
      ${o.differs?.length ? `<h3>Not as advertised</h3><ul>${o.differs.map((x) => `<li>${esc(x)}</li>`).join("")}</ul>` : ""}
      ${o.ask?.length ? `<h3>Ask before you sign</h3><ul>${o.ask.map((x) => `<li>${esc(x)}</li>`).join("")}</ul>` : ""}
      ${o.reply ? `<h3>A reply you could send</h3><textarea data-src="offer-reply" aria-label="Reply" style="min-height:140px">${esc(o.reply)}</textarea><button data-copy="offer-reply" style="margin-top:8px">Copy text</button>` : ""}
      ${o.notes?.length ? `<details style="margin-top:10px"><summary>What touchgrass took out of the AI's answer (${o.notes.length})</summary><ul class="small">${o.notes.map((x) => `<li>${esc(x)}</li>`).join("")}</ul></details>` : ""}
      <p class="small muted" style="margin-top:10px">A careful reading, not legal advice. Every point quotes the offer.</p>` : `<p class="small muted">Paste the letter or email. touchgrass shows what it really says, what differs from the posting, and what to ask before you sign.</p>`}
    <details ${o ? "" : "open"} style="margin-top:10px">${o ? "<summary>Read another version</summary>" : `<summary>The offer's text</summary>`}<label for="of-text" class="sr">The offer</label><textarea id="of-text" style="min-height:120px"></textarea><button id="of-go" style="margin-top:8px">Read it</button></details>`;
  $("#of-go").onclick = (e) => busy(e.currentTarget, "Reading", async (say) => { const r = await runTask(post(`/api/jobs/${jobId}/offer`, { text: $("#of-text").value }), say); drawOffer(jobId, r.offer, status); });
}
