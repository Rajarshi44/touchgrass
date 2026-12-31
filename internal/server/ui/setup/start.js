"use strict";
restore();
// Someone who already has a CV here does not need this page.
fetch("/api/home").then(r => r.json()).then(d => { if (!d.demo && !d.home.setup.includes("cv")) location.replace("/"); }).catch(() => {});
try { history.replaceState({ step: S.step }, ""); } catch {}
drawBands(); measure(); try { go(S.step, true); } catch (error) { console.warn(error); S = fresh(); go("name", true); } sheets.forEach((s, i) => { s.inert = i > 0; }); document.fonts.ready.then(() => { fitName(); if (S.step === "name" && !calm.matches) practice(); });
/** The graphics card is slow the first time it draws a fold. Do that once, unseen, while the page is still opening. */
async function practice() {
  for (let k = 1; k < 5; k++) fill(k); pad.style.opacity = "0.004"; const real = [...f], since = performance.now(), frame = () => new Promise(requestAnimationFrame); setTimeout(() => { pad.style.opacity = ""; }, 200);
  for (const [i, part] of [[0, 0.75], [0, 0.45], [0, 0.18], [1, 0.45], [2, 0.45], [3, 0.45]]) { f = real.map((d, n) => n < i ? OFF : n === i ? C * part : d); fold(); await frame(); if (performance.now() - since > 150) break; } f = R.map((d, i) => goal(i)); fold(); pad.style.opacity = ""; if (open || running) run(); if (S.step === "name" && !small.matches) settle(() => $(".bigname"));
}
