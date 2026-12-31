"use strict";
/* The way in and out: a CV file is read by touchgrass on this computer, and at the end the
   answers become the CV, the settings and the companies to leave out. */

// ---------- in
let cvFile = "";
const send = async (path, body, raw) => {
  const res = await fetch(path, body === undefined ? {} : { method: "POST", headers: { "X-Touchgrass": "1", "Content-Type": raw ? "application/octet-stream" : "application/json" }, body: raw ? body : JSON.stringify(body) }).catch(() => { throw new Error("touchgrass isn’t running. Start it again, then try once more. Your answers are kept."); });
  const data = await res.json().catch(() => ({})); if (!res.ok) throw new Error(data.error || "That didn’t work. Please try again."); return data;
};
async function fileText(file) {
  if (file.size > 12e6) throw new Error("That file is too large. Try one under 12 MB.");
  const read = await send(`/api/cv/import?name=${encodeURIComponent(file.name)}`, file, true); cvFile = read.markdown; return cv_plain(read.markdown);
}
/** Everything a CV shows. While it is as it was read, the file's own wording and order are kept. */
const shown = () => JSON.stringify([S.name, S.email, S.phone, S.linkedin, S.github, S.site, S.blog, S.city, S.country, S.about, S.work, S.projects, S.study, S.extras, S.skills.filter(s => s.on).map(s => s.name), S.cut]);

// ---------- out
function cvText() {
  if (S.source && S.asRead === shown()) return S.source;
  const out = [`# ${S.name}`, "", [S.email, S.phone, [S.city, S.country].filter(Boolean).join(", "), ...LINKS.map(([, k]) => S[k])].map(x => x.trim()).filter(Boolean).join(" | ")], part = (name, lines) => { if (lines.length) out.push("", `## ${name}`, ...lines); };
  const list = points => kept(points).map(x => `- ${x}`), dash = (...x) => x.filter(Boolean).join(" — ");
  if (about()) out.push("", about());
  part("Experience", S.work.flatMap(w => ["", `### ${dash(w.company || w.title, w.place)}`, "", ...(w.company && (w.title || w.when) ? [dash(w.title, w.when), ""] : w.when ? [w.when, ""] : []), ...list(w.points)]));
  part("Projects", S.projects.flatMap(w => ["", `### ${dash(w.name, w.link)}`, "", ...list(w.points)]));
  part("Education", S.study.flatMap(x => ["", `### ${x.place || x.name}`, "", dash(x.place && x.name, x.when)]));
  const on = S.skills.filter(s => s.on); part("Skills", on.length ? ["", ...once(on.map(s => s.group)).map(g => `- ${g}: ${on.filter(s => s.group === g).map(s => s.name).join(", ")}`)] : []);
  part("Awards, courses and languages", kept(S.extras).length ? ["", ...list(S.extras)] : []);
  return `${out.join("\n").replace(/\n{3,}/g, "\n\n").trim()}\n`;
}
const LEVELS = [["intern"], ["entry"], ["entry", "mid"], ["mid"], ["senior", "staff"], ["staff", "principal", "manager", "director"]], MOST = [1, 1, 3, 5, 9, 0];
/** Months of work, from the dates that were typed when no CV gave them. */
const worked = () => S.months >= 0 ? S.months : cv_months(S.work.map(w => { const d = cv_dates(w.when.replace(/\s+to\s+/i, " – "), true); return d ? { from: cv_say(d.from), to: cv_say(d.to) } : {}; })) ?? -1;
const choice = (set, id, v) => set[id].options.find(o => o.id === v)?.name ?? "";
function letterWish() {
  const set = letterSet(), own = id => set.custom[id]?.trim(), named = list => and(list.map(p => p.id === "ps" ? "a postscript" : low(partName(p.id))));
  return [...["tone", "length", "opening", "layout", "greeting", "signoff"].map(k => { const o = LETTER_CHOICES[k].options.find(o => o.id === set[k]); return `${LETTER_CHOICES[k].name}: ${o.name}. ${o.note}`; }),
    `Parts, in this order: ${named(set.parts.filter(p => p.on))}.`, set.parts.some(p => !p.on) ? `Leave out: ${named(set.parts.filter(p => !p.on))}.` : "", set.opening === "referred" && set.referrer.trim() ? `Referred by ${set.referrer.trim()}.` : "",
    ...set.parts.filter(p => p.on && own(p.id)).map(p => `Use the candidate's own words for the ${low(partName(p.id))}, with the job and company filled in: "${own(p.id)}"`)].filter(Boolean).join("\n");
}
const messageWish = () => { const set = reachSet(), kind = OUTREACH_KINDS.find(k => k.id === set.kind); return [`Usually written to: ${kind.name}.`, ...["warmth", "mention", "ask", "length"].map(k => `${OUTREACH_CHOICES[k].name}: ${choice(OUTREACH_CHOICES, k, set[k])}.`)].join("\n"); };
function wishes() {
  const say = (name, list) => list.length ? `${name}: ${and(list.map(low))}.` : "";
  return [say("Contract", S.types), say("Way of working", S.modes), say("Won't accept", S.never), say("Would like", S.kinds), S.sponsor.startsWith("Only") ? "Where they need a visa, only jobs that offer to sponsor one." : "", S.move ? `Would they move: ${low(S.move)}.` : ""].filter(Boolean).join(" ");
}
function fillIn(s) {
  const c = s.candidate, q = s.search, a = s.apply, m = worked(), code = coin();
  Object.assign(c, { name: S.name, email: S.email.trim(), phone: S.phone.trim(), location: [S.city, S.country].filter(Boolean).join(", "), links: LINKS.map(([, k]) => S[k].trim()).filter(Boolean).map(x => /^https?:/i.test(x) ? x : `https://${x}`), graduation_date: S.grad, needs_visa_sponsorship_abroad: Object.values(S.permit).includes("visa") });
  if (S.headline && !c.headline) c.headline = S.headline; if (m >= 0) c.years_experience = Math.round(m / 6) / 2;
  q.roles = S.roles; q.include_keywords = []; const software = S.roles.every(r => /engineer|developer|programmer|architect|devops|data scientist/i.test(r)); // the words an engineer does not want in a title are somebody else's work
  q.exclude_keywords = (q.exclude_keywords ?? []).filter(x => (software || !/^(?:sales|marketing|customer|support)$/i.test(x)) && !S.roles.some(r => r.toLowerCase().includes(x.toLowerCase())) && !(/^(senior|sr\.?|staff|lead|principal|manager|director|head|vp)$/i.test(x) && S.bands.some(b => b > 3)));
  q.levels = once([...S.bands].sort().flatMap(b => LEVELS[b])); q.max_years_required = !S.bands.length || S.bands.includes(5) ? 0 : Math.max(...S.bands.map(b => MOST[b]));
  const away = !S.modes.length || S.modes.includes("Remote"), here = S.modes.length !== 1 || !S.modes.includes("Remote");
  q.locations = S.places.length ? once([...(here ? S.places.map(p => cityOf(p) || landOf(p)) : []), ...(away ? S.places.filter(p => !here || cityOf(p)).map(p => `Remote in ${landOf(p)}`) : [])]) : here ? [] : [S.country ? `Remote in ${S.country}` : "Remote"]; q.wishes = wishes();
  s.compensation.currency = code; s.compensation.floors = Object.entries(S.pays).filter(([, p]) => p.low).flatMap(([money, p]) => { const at = lands().filter(l => LAND[l]?.money === money), only = S.bands.length === 1 && S.bands[0] === 0; return (at.length ? at : ["Anywhere"]).map(where => ({ where, currency: money, intern_monthly: only ? Math.round(p.low / 12) : 0, fulltime_yearly: only ? 0 : p.low })); });
  const aims = Object.entries(S.pays).filter(([, p]) => p.aim); a.salary_expectation = aims.map(([money, p]) => `${pay(p.aim, money, S.per)} a ${S.per}${aims.length > 1 ? ` in ${and(lands().filter(l => LAND[l]?.money === money).map(theCountry), "or") || money}` : ""}`).join(", ");
  a.authorized_countries = Object.keys(S.permit).filter(k => S.permit[k] === "yes"); a.available_from = startText(); a.willing_to_relocate = S.move === "Yes, anywhere"; a.relocate_to_chosen_places = S.move === "To the places I chose"; if (S.move === "No") a.answers = { ...a.answers, relocate: "No" }; if (S.study[0]) { a.school = S.study[0].place; a.degree = S.study[0].name; }
  if (S.gap.trim()) a.answers = { ...a.answers, "career break": S.gap.trim(), "employment gap": S.gap.trim() };
  s.writing = { letters: letterWish(), messages: messageWish(), avoid: letterSet().avoid.trim(), stories: stories() }; return s;
}
let ending = false;
async function finish() {
  if (ending) return; const back = (step, words) => { go(step); say(words); };
  if (!S.name) return back("name", "Write your name first."); if (!S.roles.length) return back("roles", "Choose at least one job, so we know what to look for."); if (!S.work.length && !S.study.length && !S.projects.length && !S.skills.some(s => s.on)) return back("work", "Add a job, a course or a project first. Your CV starts from it.");
  ending = true; const go1 = $(".foot .go"); go1.textContent = "Setting up"; go1.disabled = true;
  try {
    const { settings } = await send("/api/settings"), base = structuredClone(settings); await send("/api/settings", { base, settings: fillIn(settings) });
    await send("/api/taste/never", { companies: S.avoid.split(/,|;|\n/) }); await send("/api/cv", { markdown: cvText() }); // the CV last: with it, setting up is over
    await send("/api/scan", {}).catch(() => {}); // the dashboard joins it
  } catch (error) { ending = false; bars(); return say(error.message); }
  try { localStorage.removeItem(KEY); } catch {} if (calm.matches) return location.replace("/");
  const sheet = pad.cloneNode(true); sheet.className = "torn"; sheet.setAttribute("aria-hidden", "true"); sheet.inert = true; document.body.append(sheet); pad.style.visibility = "hidden";
  sheet.animate([{ transform: "none" }, { transform: "translateY(14px) rotate(0.3deg)", offset: 0.2, easing: "cubic-bezier(0.7, 0, 0.3, 1)" }, { transform: `translate(${-W * 0.08}px, ${-H * 1.3}px) rotate(-9deg)` }], { duration: 900, easing: "ease-out", fill: "forwards" }).finished.finally(() => location.replace("/"));
}
