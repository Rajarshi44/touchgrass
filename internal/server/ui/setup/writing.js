"use strict";
/* The letter and the message to someone at the company. Both are written beside the controls,
   and both change as the person chooses. */

// ---------- the letter
const styleOf = id => LETTER_STYLES.find(s => s.id === id), firstStyle = LETTER_STYLES[0], copyOf = o => JSON.parse(JSON.stringify(o));
/** Settings kept from an earlier visit are checked against the lists, so an old or damaged value can never break the letter. */
function letterSet() {
  const base = copyOf((styleOf(S.style) ?? firstStyle).settings), now = S.letter && typeof S.letter === "object" ? S.letter : {};
  for (const k in LETTER_CHOICES) if (LETTER_CHOICES[k].options.some(o => o.id === now[k])) base[k] = now[k];
  if (Array.isArray(now.parts)) { const good = now.parts.filter(p => p && LETTER_PARTS.some(x => x.id === p.id)).map(p => ({ id: p.id, on: p.on !== false })), rest = (base.parts ?? LETTER_PARTS.map(p => ({ id: p.id, on: true }))).filter(p => !good.some(g => g.id === p.id)); if (good.length) base.parts = [...good, ...rest]; }
  base.custom = {}; for (const p of LETTER_PARTS) if (typeof now.custom?.[p.id] === "string") base.custom[p.id] = now.custom[p.id]; base.avoid = typeof now.avoid === "string" ? now.avoid : ""; base.referrer = typeof now.referrer === "string" ? now.referrer : ""; return base;
}
const setLetter = change => { S.letter = { ...letterSet(), ...change }; };
const allStyles = () => [...LETTER_STYLES, ...S.saved.filter(s => s && typeof s === "object" && s.id && s.name && s.settings)], sameStyle = s => { const now = letterSet(); return Object.keys(LETTER_CHOICES).every(k => now[k] === s.settings[k]) && JSON.stringify(now.parts) === JSON.stringify(s.settings.parts ?? now.parts); };
const curl = t => String(t).replace(/(\w)'(\w)/g, "$1’$2");
const inked = (runs = []) => runs.map(r => r.mine ? `<span class="me">${esc(curl(r.t))}</span>` : esc(curl(r.t))).join("").replace(/\n/g, "<br>"), partName = id => LETTER_PARTS.find(p => p.id === id)?.name ?? id;
let changing = "", tab = "ready", outTab = "who";
const paraHtml = p => `${p.runs?.length ? `<p>${inked(p.runs)}</p>` : ""}${p.bullets?.length ? `<ul>${p.bullets.map(b => `<li>${inked(Array.isArray(b) ? b : b.runs)}</li>`).join("")}</ul>` : ""}`;
/** The letter as it stands. In its own sheet each part can be pressed and rewritten. */
const letterText2 = job => { const parts = writeLetter(letterSet(), person(), job); return `<div class="post">${parts.map(p => `<div>${paraHtml(p)}</div>`).join("") || gap("Your letter goes here")}</div>`; };
function letterSheet() {
  if (S.step === "outreach") return outreachSheet(); const set = letterSet(), parts = writeLetter(set, person(), null), edit = S.step === "letter"; if (edit && changing && !parts.some(p => p.id === changing)) { const order = set.parts.map(p => p.id), at = parts.findIndex(p => order.indexOf(p.id) > order.indexOf(changing)); parts.splice(at < 0 ? parts.length : at, 0, { id: changing, runs: [] }); }
  return `<div class="post">${edit ? `<p class="hint">Press any part to write it yourself.</p>` : ""}${parts.map(p => edit && changing === p.id ? `<div><label class="sr" for="own">${esc(p.name ?? partName(p.id))}</label><textarea class="line" id="own" data-own="${p.id}" rows="3" maxlength="1200">${esc(set.custom[p.id] ?? (typeof draftPart === "function" ? draftPart(set, person(), p.id) : undefined) ?? plainPart(p))}</textarea><p class="hint">Keep {job} and {company}. We put in the right ones each time. <button class="word" data-own-do="done">Done</button>${set.custom[p.id] !== undefined ? ` &nbsp; <button class="word" data-own-do="undo">Use ours again</button>` : ""}</p></div>` : edit ? `<div class="para" role="button" tabindex="0" data-own-open="${p.id}" aria-label="Rewrite: ${esc(p.name ?? partName(p.id))}">${paraHtml(p)}</div>` : `<div>${paraHtml(p)}</div>`).join("") || gap("Every part is left out. Put one back to see your letter.")}</div>`;
}
const REFERRED = set => Object.values(set).includes("referred");
const plainPart = p => [(p.runs ?? []).map(r => r.t).join(""), ...(p.bullets ?? []).map(b => (Array.isArray(b) ? b : b.runs).map(r => r.t).join(""))].filter(Boolean).join("\n");
const tabs = (now, list, key) => `<div class="tabs">${list.map(([id, name]) => `<button data-${key}="${id}" aria-pressed="${id === now}">${name}</button>`).join("")}</div>`;
const chooser = (choices, now, set, after = "") => Object.entries(choices).filter(([, c]) => c.options.length > 1).map(([k, c]) => `<div class="set"><h2>${esc(c.name)}</h2><div class="opts">${c.options.map(o => `<button class="opt" data-choose="${set}:${k}" data-v="${esc(o.id)}" aria-pressed="${now[k] === o.id}"><span>${esc(o.name)}</span></button>`).join("")}${k === "opening" ? openingNote(c.options.find(o => o.id === now[k])) : ""}</div></div>${after && now[k] === "referred" ? after : ""}`).join("");
/** Says what the first line needs, and where to give it when it is missing. */
const openingNote = o => !o ? "" : `<p class="hint">${/^(problem|story)$/.test(o.id) && !stories().some(s => s.hard) ? `It needs something that was hard. <button class="word" data-to="story">Add it to your story</button>` : esc(o.note ?? "")}</p>`;
VIEW.letter = () => ["How should your letters read?", "Start from a ready-made style, or set every part of it yourself."];
BODY.letter = () => {
  const set = letterSet(), mark = tabs(tab, [["ready", "Ready-made"], ["own", "Make your own"], ["order", small.matches ? "Parts" : "Order and parts"]], "tab");
  if (tab === "ready") return `${mark}${peek()}<div class="styles">${allStyles().map(s => `<button class="style" data-style="${esc(s.id)}" aria-pressed="${sameStyle(s)}"><b>${esc(s.name)}</b><span>${esc(s.for ?? "Your own style")}</span></button>${s.id.startsWith("own-") ? `<button class="word" data-unstyle="${esc(s.id)}">Remove ${esc(s.name)}</button>` : ""}`).join("")}</div>`;
  if (tab === "own") return `${mark}${peek()}${chooser(LETTER_CHOICES, set, "letter", REFERRED(set) ? `<label>Who referred you?<input class="line" id="referrer" maxlength="80" autocomplete="off" placeholder="Their full name" value="${esc(set.referrer)}"></label>` : "")}<label>Words you never use<input class="line" id="avoidWords" maxlength="300" autocomplete="off" placeholder="passionate, synergy, dynamic" value="${esc(set.avoid)}"></label><label>Keep this as a style<input class="line" id="styleName" maxlength="40" autocomplete="off" placeholder="Name it and press Enter"></label>`;
  const said = new Set(writeLetter(set, person(), null).map(p => p.id)); return `${mark}<p class="quiet">Drag to change the order, or focus a handle and use the arrow keys.</p><ul class="order">${set.parts.map(p => `<li class="${p.on ? "" : "off"}" data-part="${p.id}"><button class="grip" aria-label="Move ${esc(partName(p.id))}. Use the up and down arrow keys."></button><b>${esc(partName(p.id))}</b><button class="word" data-own-open="${p.id}">${said.has(p.id) ? "Rewrite" : "Write it"}</button><button class="word" data-part-flip="${p.id}">${p.on ? "Leave out" : "Put back"}</button></li>`).join("")}</ul>`;
};

// ---------- the message to a person there
const reachSet = () => { const now = S.reach && typeof S.reach === "object" ? S.reach : {}, out = { ...OUTREACH_DEFAULT, warmth: OUTREACH_CHOICES.warmth.options.at(-1).id }; if (OUTREACH_KINDS.some(k => k.id === now.kind)) out.kind = now.kind; for (const k in OUTREACH_CHOICES) if (OUTREACH_CHOICES[k].options.some(o => o.id === now[k])) out[k] = now[k]; return out; };
VIEW.outreach = () => ["Who should we help you reach?", "Pick a job, and touchgrass looks for people there and reads what they have published: a blog, a portfolio, a talk. Then it drafts a message about that work, for you to check and send."];
BODY.outreach = () => {
  const set = reachSet(), mark = tabs(outTab, [["who", "Who you write to"], ["how", "How it sounds"]], "out-tab");
  return outTab === "who" ? `${mark}${peek()}<div class="styles">${OUTREACH_KINDS.map(k => `<button class="style" data-choose="reach:kind" data-v="${esc(k.id)}" aria-pressed="${set.kind === k.id}"><b>${esc(k.name)}</b><span>${esc(k.for)}</span></button>`).join("")}</div>` : `${mark}${peek()}${chooser(OUTREACH_CHOICES, set, "reach")}`;
};
/** People like the ones this person would write to, when the letter writer knows their kind of work. */
const examples = () => { const list = typeof examplesFor === "function" ? examplesFor(S.roles[0] ?? "", S.work[0]?.title ?? "") : null; return list?.length ? list.slice(0, 3) : EXAMPLE_PEOPLE.slice(0, 3); };
const someone = () => { const list = examples(); return { ...(list[S.person] ?? list[0]), read: S.read }; };
function outreachNote(job, small = false) {
  const who = someone(), note = writeOutreach(reachSet(), person(), job, who), used = note.parts.map(p => p.from).filter(Boolean), src = who.sources.find(s => s.id === (used[0]?.source ?? note.readFirst?.[0]?.source)) ?? who.sources[0], opened = S.read.includes(src.id), from = i => used.some(f => f.source === src.id && f.line === i);
  return `<div class="post">${job ? `<p class="hint">${esc(who.name)} is an example. For a real job, we look for the right person there.</p>` : ""}${small ? "" : `<article class="source"><p class="who">${esc(who.name)}, ${esc(who.job)}</p><p class="where">${esc(title(src.kind))} on ${esc(curl(src.site))}: ${esc(src.title)}</p>${src.lines.map((x, i) => [x, i]).filter(([, i]) => i < 2 || from(i)).map(([x, i]) => `<p><span data-line="${i}" class="${from(i) ? "used" : ""}">${esc(x)}</span></p>`).join("")}<p class="where last"><button class="word" data-read="${esc(src.id)}">${opened ? "I haven’t read this" : `I’ve read this, ${src.minutes} ${src.minutes === 1 ? "minute" : "minutes"}`}</button>${small ? "" : "<span>Point at a sentence below to see where it came from.</span>"}</p></article>`}
    ${note.subject ? `<div><p class="hint">Subject</p><p><b>${esc(note.subject)}</b></p></div>` : ""}${note.parts.map((p, i) => `${p.join && i ? " " : `${i ? "</p>" : ""}<p>`}<span ${p.from ? `data-from="${p.from.line}"` : ""}>${inked(p.runs)}</span>`).join("")}${note.parts.length ? "</p>" : ""}${(note.notes ?? []).map(n => `<p class="hint">${esc(n)}</p>`).join("")}<p class="hint">${opened ? "You read it, so the message can say so." : "It says you read their work only after you have. That takes minutes, and they can tell."} You send every message yourself.</p>${note.followUp ? `<div><p class="hint">If there is no reply after a week</p><p>${esc(note.followUp)}</p></div>` : ""}</div>`;
}
const outreachSheet = () => `<div class="post"><div class="tabs people"><span class="hint">Example:</span>${examples().map((p, i) => `<button data-person="${i}" aria-pressed="${i === S.person}">${esc(p.name)}</button>`).join("")}</div>${outreachNote(null)}</div>`;
/** On a phone the letter lies under the page, so its first lines show here and open the rest. */
const peek = () => small.matches ? `<div class="peek"><div inert>${S.step === "outreach" ? outreachNote(null, true) : letterText2(null)}</div><button class="btn" data-open="2">${S.step === "outreach" ? "See the whole message" : "See the whole letter"}</button></div>` : "";

// ---------- hands
const showWriting = () => { save(); redraw(); drawLive(); if (open === 2) { const top = $(".page", sheets[2])?.scrollTop ?? 0; fill(2); $(".page", sheets[2]).scrollTop = top; } }, again = q => $$(q).find(n => n.offsetParent)?.focus({ preventScroll: true });
function writingClick(b) {
  const d = b.dataset;
  if (d.tab || d.outTab) { if (d.tab) tab = d.tab; else outTab = d.outTab; $(".body").scrollTop = 0; redraw(); again(d.tab ? `[data-tab="${tab}"]` : `[data-out-tab="${outTab}"]`); return true; }
  if (d.style) { const s = allStyles().find(x => x.id === d.style), own = letterSet(); S.style = LETTER_STYLES.includes(s) ? s.id : S.style; S.letter = { ...copyOf(s.settings), custom: { ...own.custom, ...(s.settings.custom ?? {}) }, avoid: s.settings.avoid || own.avoid, referrer: own.referrer }; changing = ""; showWriting(); again(`[data-style="${CSS.escape(d.style)}"]`); return true; }
  if (d.choose) { const [set, k] = d.choose.split(":"); if (set === "letter") setLetter({ [k]: d.v }); else S.reach = { ...reachSet(), [k]: d.v }; showWriting(); again(`[data-choose="${d.choose}"][data-v="${CSS.escape(d.v)}"]`); return true; }
  if (d.unstyle) { S.saved = S.saved.filter(x => x.id !== d.unstyle); showWriting(); $(".style")?.focus({ preventScroll: true }); return true; }
  if (d.partFlip) { const set = letterSet(); set.parts.find(p => p.id === d.partFlip).on ^= 1; set.parts = set.parts.map(p => ({ ...p, on: !!p.on })); setLetter({ parts: set.parts }); showWriting(); again(`[data-part-flip="${d.partFlip}"]`); return true; }
  if (d.ownOpen) return openOwn(d.ownOpen); if (d.ownDo) { const id = changing, set = letterSet(); if (d.ownDo === "undo" || !set.custom[id]?.trim()) { delete set.custom[id]; setLetter({ custom: set.custom }); } changing = ""; showWriting(); again(`.para[data-own-open="${id}"]`); return true; }
  if (d.person) { S.person = +d.person; showWriting(); again(`[data-person="${d.person}"]`); return true; } if (d.read) { flipIn("read", d.read); showWriting(); again(`[data-read="${CSS.escape(d.read)}"]`); return true; } return false;
}
function openOwn(id) { changing = id; const set = letterSet(); if (!set.parts.find(p => p.id === id)?.on) setLetter({ parts: set.parts.map(p => p.id === id ? { ...p, on: true } : p) }); if (small.matches && open !== 2) show(2); showWriting(); const box = $$("#own").find(n => n.offsetParent); box?.focus(); box?.setSelectionRange(box.value.length, box.value.length); return true; }
function writingInput(t) {
  if (t.dataset.own) { const set = letterSet(); set.custom[t.dataset.own] = t.value; setLetter({ custom: set.custom }); save(); return true; }
  if (t.id === "avoidWords" || t.id === "referrer") { setLetter(t.id === "referrer" ? { referrer: t.value } : { avoid: t.value }); save(); drawLive(); return true; } return t.id === "styleName";
}
function keepStyle(t) { const name = t.value.trim(); if (!name) return say("Give the style a name first."); S.saved = [...S.saved.filter(s => s.name !== name), { id: `own-${name}`, name, for: "Your own style", settings: letterSet() }].slice(-20); tab = "ready"; $(".body").scrollTop = 0; showWriting(); again(`[data-style="${CSS.escape(`own-${name}`)}"]`); $("#live").textContent = `${name} is saved`; }
function writingKey(event) {
  const t = event.target, grip = t.closest?.(".grip");
  if (grip && /^Arrow(Up|Down)$/.test(event.key)) { event.preventDefault(); const id = grip.parentElement.dataset.part, parts = letterSet().parts, i = parts.findIndex(p => p.id === id), j = i + (event.key === "ArrowUp" ? -1 : 1); if (parts[j]) { [parts[i], parts[j]] = [parts[j], parts[i]]; setLetter({ parts }); showWriting(); $(`[data-part="${id}"] .grip`).focus(); $("#live").textContent = `${partName(id)}, place ${j + 1} of ${parts.length}`; } return true; }
  if (t.classList?.contains("para") && /^(Enter| )$/.test(event.key)) { event.preventDefault(); return openOwn(t.dataset.ownOpen); } if (t.id === "own" && event.key === "Escape") { const id = changing; changing = ""; showWriting(); again(`.para[data-own-open="${id}"]`); return true; }
  if (/^(avoidWords|referrer)$/.test(t.id) && event.key === "Enter") return event.preventDefault(), true;
  if (t.id === "styleName" && event.key === "Enter") { event.preventDefault(); keepStyle(t); return true; }
  return false;
}
document.addEventListener("click", event => { const p = event.target.closest(".para"); if (p) openOwn(p.dataset.ownOpen); });
/** Point at a sentence in the message and the line it came from lights up. */
document.addEventListener("pointerover", event => { const from = event.target.closest?.("[data-from]"); $$("[data-line].lit, [data-from].lit").forEach(n => n.classList.remove("lit")); if (from) { from.classList.add("lit"); $$(`[data-line="${from.dataset.from}"]`).forEach(n => n.classList.add("lit")); } });
/** Parts of the letter are carried by the handle; the others move out of the way. */
document.addEventListener("pointerdown", event => {
  const grip = event.target.closest?.(".grip"); if (!grip || event.button) return; const li = grip.parentElement, list = li.parentElement, high = li.offsetHeight, rows = $$("li", list), from = rows.indexOf(li), y = event.clientY; let to = from; grip.setPointerCapture(event.pointerId); li.classList.add("held");
  const move = e => { const by = Math.max(-from * high, Math.min((rows.length - 1 - from) * high, e.clientY - y)); li.style.transform = `translateY(${by}px)`; to = from + Math.round(by / high); rows.forEach((r, i) => { if (r === li) return; const shift = i > from && i <= to ? -high : i < from && i >= to ? high : 0; r.style.transition = calm.matches ? "none" : "transform 0.2s cubic-bezier(0.23, 1, 0.32, 1)"; r.style.transform = shift ? `translateY(${shift}px)` : ""; }); };
  const drop = e => { grip.removeEventListener("pointermove", move); grip.removeEventListener("pointerup", drop); grip.removeEventListener("pointercancel", drop); if (e.type !== "pointercancel" && to !== from) { const parts = letterSet().parts, [p] = parts.splice(from, 1); parts.splice(to, 0, p); setLetter({ parts }); } showWriting(); $(`[data-part="${li.dataset.part}"] .grip`)?.focus({ preventScroll: true }); };
  grip.addEventListener("pointermove", move); grip.addEventListener("pointerup", drop); grip.addEventListener("pointercancel", drop);
});
