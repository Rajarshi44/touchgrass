"use strict";
/* A pad of fine paper. The person writes once on the white sheet; what they write is already on
   the four coloured sheets under it: CV, letter, forms and job search. */
const $ = (q, from = document) => from.querySelector(q), $$ = (q, from = document) => [...from.querySelectorAll(q)];
const esc = text => String(text ?? "").replace(/[&<>"]/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c]);
const num = n => n.toLocaleString("en-GB"), once = list => [...new Set(list)], wait = ms => new Promise(done => setTimeout(done, ms));
const calm = matchMedia("(prefers-reduced-motion: reduce)"), small = matchMedia("(max-width: 860px)");
const and = (list, word = "and") => list.length < 2 ? list.join("") : `${list.slice(0, -1).join(", ")} ${word} ${list.at(-1)}`;
const low = text => /^(\p{Lu}{2}|I\b)/u.test(text) ? text : text ? text[0].toLowerCase() + text.slice(1) : "";
const flat = text => String(text).normalize("NFKD").replace(/\p{M}/gu, "").toLowerCase().trim();
/** Is this skill named in this text? Short names such as Go and R must match their capitals. */
const names = (word, text) => new RegExp(`(^|[^\\p{L}\\d])${word.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}(?![\\p{L}\\d])`, word.length < 4 ? "u" : "iu").test(text);
const pad = $(".pad"), ask = $(".ask"), foot = $(".foot"), bands = $(".bands"), live = $(".live"), sheets = $$(".sheet").sort((a, b) => a.dataset.sheet - b.dataset.sheet);

// ---------- what is kept
const STEPS = ["name", "cv", "reach", "home", "work", "skills", "roles", "level", "where", "permit", "pay", "never", "story", "letter", "outreach", "check"];
const PARTS = [["You", "name"], ["History", "work"], ["Jobs", "roles"], ["Places", "where"], ["Terms", "pay"], ["Writing", "story"], ["Check", "check"]], COPY = ["", "Your CV", "Your letter", "Your forms", "Your job search"], SHORT = ["", "CV", "Letter", "Forms", "Search"];
/** The sheet each question goes to. Chosen answers wear its colour. */
const TO = { work: 1, skills: 1, roles: 4, level: 4, home: 3, where: 4, permit: 3, pay: 3, never: 4, story: 2, letter: 2, outreach: 2, check: 1 };
const LEVEL = ["Internship", "New graduate", "1 to 2 years", "3 to 5 years", "6 to 9 years", "10 or more"], KEY = "touchgrass-setup-5";
const TYPES = ["Full-time", "Part-time", "Contract", "Freelance"], MODES = ["In the office", "Hybrid", "Remote"], MOVES = ["Yes, anywhere", "Within my country", "To the places I chose", "No"];
const STARTS = ["Straight away", "In 15 days", "In 30 days", "In 60 days", "In 90 days", "After I graduate", "On a date"];
const NEVERS = ["Night shifts", "Weekend work", "Unpaid trial work", "A service bond", "Travel every week", "Five days in the office", "Recruitment agencies", "Contracts under six months", "Commission-only pay"];
const KINDS = ["A small startup", "A growing company", "A large company", "Makes its own product", "Works for clients", "Works for the public good", "Good mentoring", "Room to lead", "Research work", "Steady hours", "Few meetings"];
const LINKS = [["LinkedIn", "linkedin", "linkedin.com/in/…"], ["GitHub", "github", "github.com/…"], ["Portfolio or website", "site", "yourname.com"], ["Blog or other link", "blog", "Anything you have written or made"]];
const fresh = () => ({ step: "name", far: 0, name: "", email: "", phone: "", linkedin: "", github: "", site: "", blog: "", country: "", city: "", cv: false, headline: "", about: "", months: -1, grad: "", work: [], projects: [], study: [], extras: [], skills: [], roles: [], bands: [], types: [], modes: [], places: [], permit: {}, move: "", start: "", date: "", money: "", per: "year", pays: {}, never: [], avoid: "", kinds: [], stories: [{ did: "", hard: "", result: "" }], at: 0, style: "", letter: {}, saved: [], reach: {}, person: 0, read: [], cut: [], gap: "", hand: {}, unread: [], sponsor: "", source: "", asRead: "", last: "" });
let S = fresh(), trouble = "", busy = 0;
const save = () => { try { localStorage.setItem(KEY, JSON.stringify(S)); } catch {} };
function restore() {
  try {
    const kept = JSON.parse(localStorage.getItem(KEY)), clean = fresh(); if (kept?.step === "kind") kept.step = "never"; if (!kept || !STEPS.includes(kept.step)) return;
    for (const k in clean) if (kept[k] !== null && typeof kept[k] === typeof clean[k] && Array.isArray(kept[k]) === Array.isArray(clean[k])) clean[k] = kept[k];
    const text = v => typeof v === "string", thing = v => !!v && typeof v === "object" && !Array.isArray(v), texts = (o, ...keys) => { for (const k of keys) o[k] = text(o[k]) ? o[k] : ""; return o; };
    for (const k of ["roles", "types", "modes", "places", "never", "kinds", "cut", "extras", "read", "unread"]) clean[k] = clean[k].filter(text); for (const [k, list] of [["types", TYPES], ["never", NEVERS], ["kinds", KINDS]]) clean[k] = clean[k].filter(x => list.includes(x)); if (clean.country && !PLACES.some(p => p.name === clean.country)) clean.country = clean.city = ""; clean.bands = clean.bands.filter(n => LEVEL[n]);
    for (const k of ["work", "projects"]) clean[k] = clean[k].filter(thing).map(o => ({ ...texts(o, "title", "name", "company", "place", "when", "link"), points: Array.isArray(o.points) ? o.points.filter(text) : [] }));
    clean.study = clean.study.filter(thing).map(o => texts(o, "name", "place", "when")); clean.skills = clean.skills.filter(o => thing(o) && text(o.name) && o.name).map(o => ({ name: o.name, group: text(o.group) ? o.group : "More", on: o.on !== false, cv: !!o.cv }));
    clean.stories = clean.stories.filter(thing).map(o => texts(o, "did", "hard", "result")); if (!clean.stories.length) clean.stories = fresh().stories; if (!clean.stories[clean.at]) clean.at = 0; if (!clean.places.every(isPlace)) clean.places = clean.places.filter(isPlace);
    for (const k in clean.pays) if (!thing(clean.pays[k])) delete clean.pays[k]; S = clean;
  } catch {}
}
/** What the person typed or chose is never replaced by something read from a CV. */
const mine = (...keys) => { for (const k of keys) S.hand[k] = true; };

// ---------- places: "land:India" or "city:Pune|India"
const LAND = Object.fromEntries(PLACES.map(p => [p.name, p])), isPlace = p => p.startsWith("land:") ? !!LAND[p.slice(5)] : /^city:.+\|.+/.test(p) && !!LAND[p.split("|")[1]];
const landOf = p => p.startsWith("land:") ? p.slice(5) : p.split("|")[1], cityOf = p => p.startsWith("city:") ? p.slice(5).split("|")[0] : "", placeName = p => cityOf(p) || `Anywhere in ${theCountry(landOf(p))}`;
const clockLand = () => { const zone = Intl.DateTimeFormat().resolvedOptions().timeZone ?? ""; const hit = [[/Kolkata|Calcutta/, "India"], [/London/, "United Kingdom"], [/New_York|Chicago|Denver|Los_Angeles|Phoenix/, "United States"], [/Berlin/, "Germany"], [/Dublin/, "Ireland"], [/Singapore/, "Singapore"], [/Toronto|Vancouver/, "Canada"], [/Sydney|Melbourne/, "Australia"], [/Dubai/, "United Arab Emirates"], [/Paris/, "France"], [/Amsterdam/, "Netherlands"], [/Dhaka/, "Bangladesh"], [/Karachi/, "Pakistan"], [/Kathmandu/, "Nepal"], [/Colombo/, "Sri Lanka"]].find(([test]) => test.test(zone)); return hit && LAND[hit[1]] ? hit[1] : ""; };
const lands = () => once([S.country, ...S.places.map(landOf)].filter(Boolean));

/** The places page says in a sentence what will be looked for, so two answers together never surprise anyone. */
function whereLine() {
  const p = and(S.places.map(x => cityOf(x) || theCountry(landOf(x))), "or"), only = S.modes.length === 1 && S.modes[0] === "Remote", away = !S.modes.length || S.modes.includes("Remote"), ways = S.modes.filter(m => m !== "Remote").map(m => m === "Hybrid" ? "hybrid" : "office");
  const text = only ? `Remote jobs open to people in ${p || (S.country ? theCountry(S.country) : "any country")}` : `${ways.length ? title(and(ways, "and")) : "All"} jobs ${p ? `in ${p}` : "anywhere"}${away && p ? ", and remote jobs open to people there" : ""}`; return S.places.length || S.modes.length ? `${text}.` : "";
}

// ---------- pay is kept as money a year, in the currency it was typed in
const COINS = { INR: ["₹", 60, 1e5, 10], USD: ["$", 300, 1e3, 50], GBP: ["£", 200, 1e3, 25], EUR: ["€", 200, 1e3, 25], SGD: ["S$", 300, 1e3, 50], CAD: ["C$", 300, 1e3, 50], AUD: ["A$", 300, 1e3, 50], AED: ["AED ", 800, 1e3, 100], CHF: ["CHF ", 300, 1e3, 50] };
const coins = () => { const list = once([...lands().map(c => LAND[c]?.money).filter(Boolean), ...Object.keys(S.pays).filter(k => S.pays[k].aim || S.pays[k].low)]); return list.length ? list : [LAND[clockLand()]?.money ?? "USD"]; };
const coin = () => coins().includes(S.money) ? S.money : coins()[0], sum = () => S.pays[coin()] ?? { low: 0, aim: 0 };
function pay(n, code = coin(), per = S.per) {
  if (!n) return ""; const sign = COINS[code]?.[0] ?? `${code} `, x = per === "month" ? n / 12 : n; if (code !== "INR") return `${sign}${num(Math.round(x))}`;
  return x >= 1e7 ? `₹${+(x / 1e7).toFixed(2)} crore` : x >= 1e5 ? `₹${+(x / 1e5).toFixed(2)} lakh` : `₹${Math.round(x).toLocaleString("en-IN")}`;
}
/** "12 LPA", "80-100k", "1 crore 5 lakh", "Rs. 25,000 a month". Returns yearly money, or words saying what is wrong. */
function amount(text, code, side) {
  const t = text.toLowerCase().replace(/(\d)[,_](?=\d)/g, "$1").trim(); if (!t) return 0; if (/^[-–−]\s*\d/.test(t)) return "Pay can’t be below zero.";
  const signs = [[/₹|\brs\b|\binr\b/, ["INR"]], [/\$|\busd\b/, ["USD", "SGD", "CAD", "AUD", "HKD", "NZD"]], [/£|\bgbp\b/, ["GBP"]], [/€|\beur\b/, ["EUR"]]], sign = signs.find(([test]) => test.test(t)); if (sign && !sign[1].includes(code)) return `That looks like ${sign[1][0]}. This figure is in ${code}.`;
  const per = /month|\bp\.?m\b|\/\s*mo\b/.test(t) ? "month" : /year|annum|\bp\.?a\b|lpa/.test(t) ? "year" : S.per, UNIT = "crores?|cr|lakhs?|lacs?|lpa|l|k|thousand|million|m", ends = t.split(/\s*(?:-|–|—|\bto\b)\s*(?=[^\d]*\d)/), last = ends.at(-1).match(new RegExp(`\\d\\s*(${UNIT})\\b`))?.[1] ?? "";
  const value = part => { const all = [...part.matchAll(new RegExp(`(\\d+(?:\\.\\d+)?)\\s*(${UNIT})?\\b`, "g"))]; if (!all.length) return NaN; return all.reduce((total, [, n, unit = all.length === 1 ? last : ""]) => total + n * (/^cr/.test(unit) ? 1e7 : /^l/.test(unit) ? 1e5 : /^(k|th)/.test(unit) ? 1e3 : /^m/.test(unit) ? 1e6 : code === "INR" && per === "year" ? +n <= 300 ? 1e5 : 1 : +n < 1000 ? 1e3 : 1), 0); };
  const n = value(side === "low" ? ends[0] : ends.at(-1)); return Number.isFinite(n) ? Math.round(n * (per === "month" ? 12 : 1)) : "Write a number, such as 12 lakh or 80,000.";
}
const EGS = { INR: [12e5, 8e5], USD: [9e4, 7e4], GBP: [45e3, 36e3], EUR: [55e3, 45e3], SGD: [7e4, 55e3], CAD: [8e4, 65e3], AUD: [85e3, 7e4], AED: [18e4, 14e4], CHF: [1e5, 85e3] };
const odd = n => { const floor = { INR: 6e4, USD: 5e3, GBP: 5e3, EUR: 5e3, SGD: 5e3, CAD: 5e3, AUD: 5e3 }[coin()] ?? 0; return n && n < floor ? `${pay(n, coin(), "year")} a year is very low. If you meant a month, choose “A month”.` : n > (floor || 5e3) * 1500 ? `${pay(n, coin(), "year")} a year is very high. Is that right?` : ""; };

// ---------- lists to look through: a column of kinds, the things in it, and a tray of what is chosen
const flipIn = (key, v) => { S[key] = S[key].includes(v) ? S[key].filter(x => x !== v) : [...S[key], v]; mine(key); };
const az = [...PLACES].map(p => p.name).sort((a, b) => a.localeCompare(b)), split = (q, both) => q.split(both ? /,|;|\s+or\s+|\s+and\s+/i : /,|;|\s+or\s+/i).map(x => x.trim()).filter(Boolean), title = text => text.trim().replace(/\s+/g, " ").slice(0, 60).replace(/^\p{L}/u, c => c.toUpperCase());
const cvRoles = () => suggestRoles({ titles: S.work.map(w => w.title), skills: S.skills.filter(s => s.on).map(s => s.name), headline: S.headline });
const GROUP_OF = new Map(SKILL_GROUPS.flatMap(g => g.skills.map(s => [flat(s.name), g.name]))), nearGroup = label => SKILL_GROUPS.find(g => flat(g.name).split(" ")[0] === flat(label ?? "").split(" ")[0])?.name ?? label, skillGroup = name => GROUP_OF.get(flat(name)) ?? "More", hasSkill = name => S.skills.find(s => flat(s.name) === flat(name));
/** What is chosen and what the CV gave are two numbers, so neither is ever claimed for the other. */
const skillHead = () => { const on = S.skills.filter(s => s.on).length, read = S.skills.filter(s => s.cv).length; return `${on} ${on === 1 ? "skill" : "skills"} ${S.cv && read ? on === read && S.skills.every(s => s.cv) ? "found on your CV" : `chosen, ${read} found on your CV` : "so far"}`; };
const fieldOf = role => ROLE_FIELDS.find(f => f.roles.includes(role))?.name, homeField = () => fieldOf(S.roles[0]) ?? S.work.map(w => w.title && findRoles(w.title)[0]?.field).find(Boolean) ?? "";
const KNACK = { Software: "Programming languages", "Data and AI": "Data and analytics", "Cloud and infrastructure": "Cloud and DevOps", "Hardware and electronics": "Embedded and hardware", "Product and project": "Product and project management", Marketing: "Marketing and content", "Content and media": "Marketing and content", Sales: "Sales and customer care", "Customer support": "Sales and customer care", "Banking and insurance": "Finance and accounting", Engineering: "Mechanical and electrical", "Manufacturing and quality": "Mechanical and electrical", "Software testing": "Testing and quality", "Science and research": "Science and laboratory", Education: "Education and training", "Law and policy": "Legal and compliance", "Government and non-profit": "Soft skills", "Hospitality and travel": "Hospitality, travel and services", Retail: "Sales and customer care", "Trades and logistics": "Mechanical and electrical", "Real estate and construction": "Civil and building" };
const homeSkills = () => { const f = homeField(), g = KNACK[f] ?? f; return SKILL_GROUPS.some(x => x.name === g) ? g : f ? "Soft skills" : SKILL_GROUPS[0].name; };
let group = "", query = "";
const sureLand = t => pl_LAND.get(pl_plain(t)) ?? "", WIDER = /^(remote|hybrid|anywhere|everywhere|worldwide|global|europe|the eu|eu|asia|africa|apac|emea|middle east|gulf|scandinavia|nordics|north america|south america|latin america)$/i;
/** "Berlin, Germany" is one place, and so is "Austin, TX". "Pune, Mumbai" is two. */
function placeParts(q) {
  if (sureLand(q)) return [q]; const out = []; for (const t of split(q, true)) { const land = sureLand(t), last = out.at(-1), before = last && !sureLand(last) && !last.startsWith("city:") ? findCities(last, land || undefined).find(c => flat(c.city) === flat(last)) : null; if (land && before) out[out.length - 1] = `city:${before.city}|${before.country}`; else if (!land && last && /^[A-Z]{2}$/.test(t)) continue; else out.push(t); } return out;
}
const findPlaces = q => { const typed = flat(q), found = findCountry(q).map(p => p.name), cities = findCities(q).map(c => `city:${c.city}|${c.country}`), sure = typed.length > 1 && pl_LAND.get(typed), near = found.filter(c => flat(c).startsWith(typed)), whole = cities.some(c => flat(cityOf(c)) === typed); return once([...(sure ? [sure] : []).map(c => `land:${c}`), ...(whole ? [] : near.map(c => `land:${c}`)), ...cities, ...near.map(c => `land:${c}`), ...(cities.length < 4 ? found.map(c => `land:${c}`) : [])]); };
const LOOK = {
  home: {
    hint: "Find your country or city", groups: () => once([S.country, clockLand(), ...az].filter(Boolean)).map(c => [c, c]), first: () => S.country || clockLand(), none: "Not on the list. Choose your country, then write your city.",
    open(c) { if (S.country !== c) { S.country = c; S.city = ""; mine("country", "city"); } }, shelf: c => [c === S.country ? `Your city in ${theCountry(c)}` : `Cities in ${theCountry(c)}`, once([...(S.country === c && S.city ? [S.city] : []), ...LAND[c].cities]).map(x => `city:${x}|${c}`)],
    search: findPlaces, name: v => query ? cityOf(v) ? `${cityOf(v)}, ${landOf(v)}` : landOf(v) : cityOf(v), on: v => v === `city:${S.city}|${S.country}`, own: q => group ? [`city:${title(q)}|${group}`, `${title(q)}, ${group}`] : null,
    flip(v) { const same = this.on(v); S.country = landOf(v); S.city = same ? "" : cityOf(v); mine("country", "city"); if (!cityOf(v)) group = S.country; }, tray: () => [],
  },
  where: {
    hint: "Find a country or city", first: () => S.places[0] ? landOf(S.places[0]) : S.country || clockLand() || "India", none: "Not on the list. Choose the country, then write the city.",
    groups: () => once([S.country, ...S.places.map(landOf), ...az].filter(Boolean)).map(c => [c, c, S.places.filter(p => landOf(p) === c).length ? "Chosen" : ""]),
    shelf: c => [`In ${theCountry(c)}`, once([`land:${c}`, ...S.places.filter(p => landOf(p) === c), ...LAND[c].cities.map(x => `city:${x}|${c}`)])],
    search: findPlaces, name: v => query && cityOf(v) ? `${cityOf(v)}, ${landOf(v)}` : placeName(v), on: v => S.places.includes(v), own: q => group ? [`city:${title(q)}|${group}`, `${title(q)}, ${group}`] : null,
    flip(v) { flipIn("places", v); if (S.places.includes(v)) S.places = S.places.filter(p => p === v || landOf(p) !== landOf(v) || !!cityOf(p) === !!cityOf(v)); }, tray: () => S.places.map(p => [p, cityOf(p) ? cityOf(p) : `All of ${theCountry(landOf(p))}`]),
  },
  roles: {
    hint: "Find any job title", first: () => S.cv && cvRoles().length ? "*" : homeField() || ROLE_FIELDS[0].name, none: "Type at least two letters.",
    groups: () => [...(S.cv && cvRoles().length ? [["*", "From your CV"]] : []), ...ROLE_FIELDS.map(f => { const n = f.roles.filter(r => S.roles.includes(r)).length; return [f.name, f.name, n ? `${n} chosen` : ""]; })],
    shelf: g => g === "*" ? ["Jobs your CV points to", cvRoles().map(r => r.name)] : [g, ROLE_FIELDS.find(f => f.name === g).roles], search: q => findRoles(q).slice(0, 30).map(r => r.name), name: v => v, note: v => group === "*" && !query ? cvRoles().find(r => r.name === v)?.why : "", on: v => S.roles.includes(v),
    own: q => flat(q).length > 1 ? [title(q), title(q)] : null, flip: v => flipIn("roles", v), tray: () => S.roles.map(r => [r, r]),
  },
  skills: {
    hint: "Add any skill", first: () => S.skills.length ? "*" : homeSkills(), none: "Type at least one letter.", groups: () => [...(S.skills.length ? [["*", "Yours", String(S.skills.filter(s => s.on).length)]] : []), ...SKILL_GROUPS.map(g => { const n = S.skills.filter(s => s.on && s.group === g.name).length; return [g.name, g.name, n ? String(n) : ""]; })],
    shelf: g => [g, once([...S.skills.filter(s => s.group === g).map(s => s.name), ...SKILL_GROUPS.find(x => x.name === g).skills.map(s => s.name)])], search: q => findSkills(q, 30).map(s => s.name), name: v => v, on: v => !!hasSkill(v)?.on, own: q => [title(q).slice(0, 40), title(q).slice(0, 40)],
    flip(v) { const s = hasSkill(v); if (s) s.on = !s.on; else S.skills.push({ name: v, group: skillGroup(v), on: true, cv: false }); }, tray: () => [],
  },
};
const browse = () => { const L = LOOK[S.step]; return `<div class="browse"><div class="rail"><input class="line find" placeholder="${L.hint}" aria-label="${L.hint}" autocomplete="off" maxlength="80" spellcheck="false"><div class="groups roll"></div></div><div class="shelf"><h2></h2><div class="opts roll" id="list"></div><div class="chosen roll" aria-label="Chosen"></div><p class="sum" role="status"></p></div></div>`; };
function rail() { const L = LOOK[S.step], box = $(".groups"); if (!L || !box) return; const top = box.scrollTop; box.innerHTML = L.groups().map(([id, name, note = ""]) => `<button class="group" data-group="${esc(id)}" ${id === group && !query.trim() ? 'aria-current="true"' : ""}><span>${esc(name)}</span><small>${esc(note)}</small></button>`).join(""); box.scrollTop = top; if (small.matches) { const now = $("[aria-current]", box); if (now) box.scrollLeft = now.offsetLeft - 30; } }
function shelf() {
  const L = LOOK[S.step], box = $("#list"), q = query.trim(), isLand = /^(home|where)$/.test(S.step); if (!L || !box) return; const one = v => opt("look", v, L.on(v), L.name(v), L.note?.(v)); box.className = `opts roll ${isLand ? "ruled" : S.step === "roles" ? "ruled wideset" : ""}`; let head = "", html = "";
  if (q) { const parts = isLand ? placeParts(q) : split(q), found = once(parts.length > 1 ? parts.map(x => isPlace(x) ? x : L.search(x)[0]).filter(Boolean) : L.search(q)), own = parts.length < 2 && !(isLand && (sureLand(q) || WIDER.test(q.trim()))) && !found.some(v => flat(cityOf(v) || v.replace(/^land:/, "")) === flat(q)) ? L.own(q) : null; head = found.length || own ? `Matches for “${esc(q)}”` : ""; html = found.map(one).join("") + (own ? opt("look", own[0], L.on(own[0]), `Add “${own[1]}”`) : ""); say(found.length || own ? "" : L.none); $("#live").textContent = found.length ? `${found.length} found` : "Nothing found"; }
  else if (group === "*" && S.step === "skills") { box.className = "skillset roll"; head = skillHead(); const kinds = once([...SKILL_GROUPS.map(g => g.name), ...S.skills.map(s => s.group)]).filter(g => S.skills.some(s => s.group === g)); html = kinds.map(g => `<section><h2>${esc(g)}</h2><div class="opts">${S.skills.filter(s => s.group === g).map(s => one(s.name)).join("")}</div></section>`).join(""); }
  else { const [name, all] = L.shelf(group); head = esc(name); html = all.map(one).join(""); }
  $(".shelf h2").innerHTML = head; box.innerHTML = html; tray();
}
const tray = () => { const box = $(".chosen"); if (box) box.innerHTML = LOOK[S.step].tray().map(([v, name]) => `<button data-set="look" data-v="${esc(v)}" aria-label="Remove ${esc(name)}">${esc(name)}</button>`).join(""); const sum = $(".sum"); if (sum) sum.textContent = S.step === "where" ? whereLine() : ""; };
function clearFind() { query = ""; const box = $(".find"); if (box) box.value = ""; }
/** Adds what is typed, several at once too: "Pune, Mumbai". Says which ones it could not find. */
function addTyped() {
  const L = LOOK[S.step], q = query.trim(), isLand = /^(home|where)$/.test(S.step); if (!L || !q) return true; const exact = L.search(q)[0], parts = isLand ? placeParts(q) : exact && flat(cityOf(exact) || exact.replace(/^land:/, "")) === flat(q) ? [q] : split(q), lost = []; let wide = "";
  for (const part of S.step === "home" ? parts.slice(0, 1) : parts) { if (isLand && WIDER.test(part)) { if (S.step === "where" && /^(remote|hybrid)$/i.test(part)) { if (!S.modes.includes(title(part))) flipIn("modes", title(part)); press(); } else wide = part; continue; } const all = isPlace(part) ? [part] : L.search(part), v = isPlace(part) ? part : isLand && sureLand(part) ? `land:${sureLand(part)}` : all.find(x => flat(cityOf(x) || x.replace(/^land:/, "")) === flat(part)) ?? (/^(home|where)$/.test(S.step) ? all.find(x => cityOf(x) || flat(landOf(x)).startsWith(flat(part))) ?? (parts.length < 2 ? L.own(part)?.[0] : undefined) : L.own(part)?.[0]); if (!v) lost.push(part); else if (!L.on(v)) L.flip(v); if (v && /^(home|where)$/.test(S.step)) group = landOf(v); }
  clearFind(); if (S.step === "skills") group = "*"; rail(); shelf(); changed(); if (lost.length) say(`We couldn’t find ${and(lost.map(x => `“${x}”`))}. ${isLand ? "Choose the country first, then write it." : "Type at least two letters."}`); else if (wide) say(`“${wide}” is more than one country. Choose the ones you’d accept.`); return !lost.length && !wide;
}

// ---------- small pieces
const opt = (set, v, on, name = v, note = "", cut = "") => `<button class="opt ${cut}" data-set="${set}" data-v="${esc(v)}" aria-pressed="${!!on}"><span>${esc(name)}</span>${note ? `<small>${esc(note)}</small>` : ""}</button>`;
const opts = (set, values, { few = values.length < 7, cut = "", name = v => v } = {}) => `<div class="opts ${few ? "few" : ""}">${values.map(v => opt(set, v, isOn(set, v), name(v), "", cut)).join("")}</div>`;
const isOn = (set, v) => set === "look" ? LOOK[S.step].on(v) : set.startsWith("permit:") ? S.permit[set.slice(7)] === v : set === "bands" ? S.bands.includes(+v) : set === "claim" ? isCut(v) : Array.isArray(S[set]) ? S[set].includes(v) : S[set] === v;
function flip(set, v) {
  if (set === "look") LOOK[S.step].flip(v); else if (set.startsWith("permit:")) { const c = set.slice(7); S.permit[c] = S.permit[c] === v ? "" : v; } else if (set === "bands") flipIn("bands", +v); else if (set === "claim") strike(v); else if (Array.isArray(S[set])) flipIn(set, v); else { S[set] = S[set] === v ? "" : v; mine(set); }
}
const field = (key, label, auto = "off", type = "text", hint = "") => `<label>${label}<input class="line" data-key="${key}" type="${type}" autocomplete="${auto}" maxlength="200" placeholder="${esc(hint)}" value="${esc(S[key])}" spellcheck="false"></label>`;
const say = text => { trouble = text; const node = $(".say"); if (node && node.textContent !== text) node.textContent = text; };

// ---------- what may be said. A line goes if it is struck out, or if it names a skill that was turned off.
const offSkills = () => S.skills.filter(s => !s.on).map(s => s.name), offIn = text => offSkills().find(s => names(s, text)), isCut = text => { const s = hasSkill(text); return s ? !s.on : S.cut.includes(text) || !!offIn(text); }, kept = list => list.filter(x => !isCut(x));
/** The words about the person, one sentence at a time, so that a struck skill takes its own sentence and not all of them. */
const aboutLines = () => S.about.trim().split(/(?<=[.!?])\s+(?=\p{Lu})/u).filter(Boolean), about = () => kept(aboutLines()).join(" ");
const points = () => [...S.work, ...S.projects].flatMap(w => w.points), claims = () => once([...S.skills.map(s => s.name), ...aboutLines(), ...points(), ...S.extras, ...S.stories.flatMap(s => [s.did, s.result]).map(x => x.trim()).filter(Boolean)]);
function strike(v) {
  const s = hasSkill(v);
  if (s) { const before = claims().filter(isCut).length; s.on = !s.on; const n = claims().filter(isCut).length - before - 1; return say(!s.on && n > 0 ? `${n === 1 ? "One line names" : `${n} lines name`} ${s.name}, so ${n === 1 ? "it is" : "they are"} left out too. Put ${s.name} back to use ${n === 1 ? "it" : "them"}.` : ""); }
  if (S.cut.includes(v)) S.cut = S.cut.filter(x => x !== v); else if (offIn(v)) return say(`That line names ${offIn(v)}, which you struck out. Put ${offIn(v)} back to use it.`); else S.cut.push(v); }
const stories = () => S.stories.filter(s => s.did.trim() && !isCut(s.did.trim())).map(s => ({ did: s.did.trim(), hard: isCut(s.hard.trim()) ? "" : s.hard.trim(), result: isCut(s.result.trim()) ? "" : s.result.trim() }));
const today = () => new Date(Date.now() - new Date().getTimezoneOffset() * 6e4).toISOString().slice(0, 10), goodDate = () => /^\d{4}-\d\d-\d\d$/.test(S.date) && !isNaN(new Date(S.date)) && S.date >= today();
const startText = () => S.start === "On a date" ? goodDate() ? new Date(`${S.date}T12:00`).toLocaleDateString("en-GB", { day: "numeric", month: "long", year: "numeric" }) : "" : S.start;
const person = () => ({ name: S.name, email: S.email, phone: S.phone, links: LINKS.map(([kind, key]) => ({ kind, url: S[key] })).filter(l => l.url), city: S.city, country: S.country, role: S.roles[0] ?? "", skills: S.skills.filter(s => s.on).map(s => s.name), work: S.work.map(w => ({ ...w, points: kept(w.points) })), stories: stories(), start: startText(), kinds: S.kinds, gap: S.gap });

// ---------- the questions
const span = m => { const y = Math.floor(m / 12), r = m % 12; return and([y ? `${y} ${y === 1 ? "year" : "years"}` : "", r ? `${r} ${r === 1 ? "month" : "months"}` : ""].filter(Boolean)); };
const VIEW = {
  name: () => ["Do this once.", `Write your name on the line, then answer ${STEPS.length - 1} short questions. Everything you write copies through to your CV, letters, forms and job search. After today, you only check and send.`],
  cv: () => S.cv ? ["We read your CV.", "This is what we found. Anything missing or wrong, you can fix on the next pages."] : ["Now add your CV.", "It answers most of the questions for you. It is read on this computer, and never sent anywhere without you."],
  reach: () => ["How can employers reach you?", S.cv ? "Copied from your CV. Fix anything that is wrong." : "Nearly every application form asks for these."],
  home: () => ["Where do you live now?", "Choose your country, then your city."],
  work: () => ["What have you done so far?", S.cv ? "Copied from your CV. Press one to fix it, or add one we missed." : "Your last job or your studies is enough. This writes your CV."],
  skills: () => ["What can you do?", S.cv ? "Press a skill to leave it out, or open a list to add more." : "Choose from the lists, or write your own."],
  roles: () => ["Which jobs would you take?", "Choose as many as you like. If a title is missing, write it in."],
  level: () => ["Which levels suit you?", S.cv && S.months > 0 ? `Your CV shows ${span(S.months)} of work. Choose every level you’d accept.` : "Choose every one you’d accept."],
  where: () => ["Where do you want to work?", "Choose countries, cities, or both. As many as you like."],
  permit: () => ["Where can you work without a visa?", "Most forms ask this and we never guess. If you leave one out, we leave it for you on the form."],
  pay: () => ["What should it pay?", "Employers see only the figure you’re aiming for. Your lowest is private. We use it when we score a job for you."],
  never: () => ["What matters to you at work?", "Strike out what you won’t accept, and choose what you’d like."],
  story: () => ["What work are you proud of?", "Rough notes are fine. Letters, messages and interview answers start from here."],
  check: () => ["Strike out anything we shouldn’t say.", "Only what is left can go in a CV, a letter or a message. Questions about age, gender, race, disability and health are always left for you."],
};
const cvLines = () => kept(points()).filter(x => x.length < 190).sort((a, b) => /\d/.test(b) - /\d/.test(a)).slice(0, innerHeight < 760 ? 3 : 5);
let skillsOpen = false, editing = -1, studying = -1, making = -1;
const jobBox = (list, i, w) => list === "work" ? `<div class="job" data-list="work" data-i="${i}"><label>Job title<input class="line" data-w="title" maxlength="120" value="${esc(w.title)}"></label><label>Company<input class="line" data-w="company" maxlength="120" value="${esc(w.company)}"></label><label>When<input class="line" data-w="when" maxlength="60" placeholder="Jan 2024 to now" value="${esc(w.when)}"></label><label>Place<input class="line" data-w="place" maxlength="80" value="${esc(w.place)}"></label><label class="wide">What you did, one thing on each line<textarea class="line" data-w="points" rows="2" maxlength="3000">${esc(w.points.join("\n"))}</textarea></label><p class="wide"><button class="word" data-do="closeJob">Done</button><button class="word" data-do="dropJob">Remove</button></p></div>`
  : list === "projects" ? `<div class="job" data-list="projects" data-i="${i}"><label>Project<input class="line" data-w="name" maxlength="120" value="${esc(w.name)}"></label><label>Link<input class="line" data-w="link" maxlength="200" value="${esc(w.link)}"></label><label class="wide">What it does, one thing on each line<textarea class="line" data-w="points" rows="2" maxlength="3000">${esc(w.points.join("\n"))}</textarea></label><p class="wide"><button class="word" data-do="closeJob">Done</button><button class="word" data-do="dropProject">Remove</button></p></div>`
  : `<div class="job" data-list="study" data-i="${i}"><label>What you studied<input class="line" data-w="name" maxlength="160" value="${esc(w.name)}"></label><label>Where<input class="line" data-w="place" maxlength="160" value="${esc(w.place)}"></label><label>When<input class="line" data-w="when" maxlength="60" placeholder="2021 to 2025" value="${esc(w.when)}"></label><p class="wide"><button class="word" data-do="closeJob">Done</button><button class="word" data-do="dropStudy">Remove</button></p></div>`;
const jobRow = (list, i, a, b, c) => `<button class="row" data-edit="${list}" data-i="${i}"><b>${esc(a)}</b><span>${esc([b, c].filter(Boolean).join(", "))}</span></button>`;
const BODY = {
  name: () => "",
  cv: () => {
    const count = (n, one, many = `${one}s`) => n ? `${n} ${n === 1 ? one : many}` : "", more = (list, name) => list.length ? `${name(list[0])}${list.length > 1 ? ` and ${list.length - 1} more` : ""}` : "", LIST = ["Contact details", "Where you live", "Skills", "Jobs", "Projects", "Education", "Lines about your work", "Awards, courses, languages"];
    if (!S.cv) return `${small.matches ? dropSheet() : ""}<ul class="found waiting">${LIST.map(x => `<li><b>${x}</b><span></span></li>`).join("")}</ul>`;
    const found = [and([S.email && "email", S.phone && "phone", ...LINKS.map(([k, key]) => S[key] && k.split(" ")[0])].filter(Boolean)), [S.city, S.country].filter(Boolean).join(", "), count(S.skills.length, "skill"), more(S.work, w => w.title || w.company), more(S.projects, w => w.name), more(S.study, w => w.name || w.place), count(points().length, "line"), more(S.extras, x => x)];
    return `<ul class="found">${LIST.map((x, i) => `<li><b>${x}</b>${found[i] ? `<span class="me">${esc(found[i])}</span>` : `<span class="quiet">None found</span>`}</li>`).join("")}</ul>${S.unread.length ? `<details class="unread" ${S.work.length ? "" : "open"}><summary>${count(S.unread.length, "line")} we couldn’t place</summary>${S.unread.map((x, i) => `<p><span class="me">${esc(x)}</span><button class="word" data-keep="${i}">Add to my CV</button></p>`).join("")}</details>` : ""}${small.matches ? `<p><button class="word" data-do="file">Use another CV</button></p>` : ""}`;
  },
  reach: () => `<div class="facts">${field("email", "Email", "email", "email")}${field("phone", "Phone, with country code", "tel", "tel")}${LINKS.map(([name, key, hint]) => field(key, name, "url", "text", hint)).join("")}</div>`,
  home: browse, roles: browse, skills: browse,
  where: () => `<div>${opts("modes", MODES, { few: false })}</div>${browse()}`,
  work: () => `<div class="past">${S.work.map((w, i) => editing === i ? jobBox("work", i, w) : jobRow("work", i, w.title || "Untitled job", w.company, w.when)).join("")}<p><button class="word" data-do="addJob">Add a job</button></p></div><div class="past"><h2>Education</h2>${S.study.map((w, i) => studying === i ? jobBox("study", i, w) : jobRow("study", i, w.name || "Untitled course", w.place, w.when)).join("")}<p><button class="word" data-do="addStudy">Add education</button></p></div><div class="past"><h2>Projects</h2>${S.projects.map((w, i) => making === i ? jobBox("projects", i, w) : jobRow("projects", i, w.name || "Untitled project", w.points[0] ?? "", "")).join("")}<p><button class="word" data-do="addProject">Add a project</button></p></div><label style="max-width:760px">A few lines about you, for the top of your CV<textarea class="line" data-key="about" rows="1" maxlength="1200" placeholder="You can leave this empty">${esc(S.about)}</textarea></label><label style="max-width:760px">A career break, if you’d like us to explain it<input class="line" data-key="gap" maxlength="200" placeholder="For example, two years caring for family" value="${esc(S.gap)}"></label>`,
  level: () => `<div class="years">${LEVEL.map((name, i) => `<button class="year" data-set="bands" data-v="${i}" aria-pressed="${S.bands.includes(i)}"><span>${name}</span><i></i></button>`).join("")}</div><div><h2>What kind of contract?</h2>${opts("types", TYPES, { few: false })}</div><label style="max-width:300px">If you study, when do you graduate?<input class="line" type="month" data-key="grad" value="${esc(S.grad)}">${gradHint()}</label>`,
  permit: () => { const list = once([...lands(), ...Object.keys(S.permit)]); return `<div class="asked">${list.map(c => `<div><span>${esc(c)}</span><div class="opts">${opt(`permit:${c}`, "yes", S.permit[c] === "yes", "I can work there")}${opt(`permit:${c}`, "visa", S.permit[c] === "visa", "I need a visa")}${lands().includes(c) ? "" : `<button class="word" data-unland="${esc(c)}" aria-label="Remove ${esc(c)}">Remove</button>`}</div></div>`).join("")}<div><label for="land">Another country</label><input class="line" id="land" list="lands" autocomplete="off" maxlength="60" placeholder="Write it and press Enter"><datalist id="lands">${az.filter(c => !list.includes(c)).map(c => `<option>${esc(c)}</option>`).join("")}</datalist></div></div>${Object.values(S.permit).includes("visa") ? `<div><h2>Where you need a visa, look for</h2>${opts("sponsor", ["Every job", "Only jobs that offer to sponsor one"], { few: false })}</div>` : ""}<div><h2>Would you move for a job?</h2>${opts("move", MOVES, { name: v => v === "Within my country" && S.country ? `Within ${theCountry(S.country)}` : v })}</div>`; },
  pay() {
    const code = coin(), [, all, , step] = COINS[code] ?? [], junior = S.bands.length && Math.max(...S.bands) < 3, max = all && (junior ? all / 2 : all), tick = junior ? step === 25 ? 20 : step / 2 : step, unit = code === "INR" ? " lakh" : "k", p = sum();
    return `<div class="pay"><div class="tabs">${coins().map(c => `<button data-money="${c}" aria-pressed="${c === code}">${c}</button>`).join("")}<span class="gap"></span>${[["year", "A year"], ["month", "A month"]].map(([v, name]) => `<button data-per="${v}" aria-pressed="${S.per === v}">${name}</button>`).join("")}</div><div class="pair">${[["aim", "I’m aiming for"], ["low", "I won’t go below"]].map(([k, name]) => `<label>${name}<input class="line" data-pay="${k}" inputmode="text" autocomplete="off" maxlength="30" placeholder="${EGS[code] ? `For example ${pay(EGS[code][k === "aim" ? 0 : 1])}` : `In ${code}, ${S.per === "year" ? "a year" : "a month"}`}" value="${esc(pay(p[k]))}"></label>`).join("")}</div>
      ${max ? `<div class="scale" data-max="${max}"><span class="span"></span><i class="rule"></i>${Array.from({ length: Math.floor(max / tick) + 1 }, (_, i) => `<i class="tick" style="left:${i * tick / max * 100}%"><b>${i * tick}${i && (!small.matches || (i + 1) * tick > max) ? unit : ""}</b></i>`).join("")}<input type="range" data-slide="low" min="0" max="${max}" step="${code === "INR" ? 0.5 : 2}" aria-label="Lowest pay a year"><input type="range" data-slide="aim" min="0" max="${max}" step="${code === "INR" ? 0.5 : 2}" aria-label="Pay you are aiming for a year"></div>${S.per === "month" ? `<p class="quiet">The line shows pay for a whole year.</p>` : ""}` : ""}</div><div><h2>How soon could you start?</h2>${opts("start", STARTS, { few: false })}${S.start === "On a date" ? `<label class="sr" for="date">Start date</label><input class="line" id="date" type="date" min="${today()}" data-key="date" value="${esc(S.date)}">` : ""}</div>`;
  },
  never: () => `<div class="two matters"><section><h2>I won’t accept</h2><p class="quiet">We check every job we score for these.</p>${opts("never", NEVERS, { few: false, cut: "cut" })}</section><section data-pick="2"><h2>I’d like</h2><p class="quiet">Jobs that offer these score higher.</p>${opts("kinds", KINDS, { few: false })}</section></div><label style="max-width:860px">Companies you never want to see<input class="line" data-key="avoid" autocomplete="off" maxlength="300" placeholder="For example, where you work now" value="${esc(S.avoid)}" spellcheck="false"></label>`,
  story() { const s = S.stories[S.at], lines = cvLines(), area = (k, label, hint) => `<label>${label}<textarea class="line" data-story="${k}" rows="1" maxlength="600" placeholder="${hint}">${esc(s[k])}</textarea></label>`; return `<div class="write">${area("did", "What did you do?", "I built, fixed, organised, taught…")}${lines.length ? `<div><p class="quiet">Or start from a line in your CV</p><div class="picks">${lines.map(x => `<button class="pick" data-pick-line="${esc(x)}" aria-pressed="${s.did === x}">${esc(x)}</button>`).join("")}</div></div>` : ""}<div class="two">${area("hard", "What was hard about it?", "You can leave this empty")}${area("result", "What changed because of it?", "Numbers help, if you have them")}</div><p>${S.stories.length > 1 ? S.stories.map((_, i) => i === S.at ? `<b>Story ${i + 1}</b>` : `<button class="word" data-story-at="${i}">Story ${i + 1}</button>`).join(" &nbsp; ") + " &nbsp; " : ""}${S.stories.length < 4 ? `<button class="word" data-do="more">Add another story</button>` : ""}</p></div>`; },
  check: () => {
    const line = v => opt("claim", v, isCut(v), v, "", "cut say-line"), part = (name, list) => list.length ? `<section><h2>${esc(name)}</h2>${once(list).map(line).join("")}</section>` : "", told = S.stories.flatMap(s => [s.did, s.result]).map(x => x.trim()).filter(x => x && !points().includes(x)), on = S.skills.filter(s => s.on).length;
    return `<label>Something true that is missing<input class="line" id="extra" maxlength="240" placeholder="Write it and press Enter"></label>${claims().length ? `<div class="sayings">${S.skills.length ? `<details ${skillsOpen ? "open" : ""}><summary>${on} ${on === 1 ? "skill" : "skills"}${on < S.skills.length ? `, ${S.skills.length - on} struck out` : ""}</summary><div class="opts">${S.skills.map(s => opt("claim", s.name, !s.on, s.name, "", "cut")).join("")}</div></details>` : ""}${part("About you", aboutLines())}${S.work.map(w => part([w.title, w.company].filter(Boolean).join(", ") || "Your work", w.points)).join("")}${S.projects.map(w => part(w.name || "Your project", w.points)).join("")}${part("What you’re proud of", told)}${part("Awards, courses and languages", S.extras)}</div>` : `<p>There is nothing to say about you yet. <button class="word" data-to="cv">Add your CV</button> or <button class="word" data-to="work">write your history</button>.</p>`}`;
  },
};
const HAS = { name: () => S.name, cv: () => S.cv, reach: () => S.email || S.phone, home: () => S.country, work: () => S.work.length || S.study.length || S.gap, skills: () => S.skills.length, roles: () => S.roles.length, level: () => S.bands.length || S.types.length, where: () => S.places.length || S.modes.length, permit: () => Object.values(S.permit).some(Boolean) || S.move, pay: () => Object.values(S.pays).some(p => p.aim || p.low) || S.start, never: () => S.never.length || S.avoid || S.kinds.length, story: () => stories().length, letter: () => true, outreach: () => true, check: () => true };
const LANDS = { name: [], cv: [[1, "your history"], [3, "contact"]], reach: [[1, "contact"], [3, "contact"]], home: [[1, "city"], [3, "address"]], work: [[1, "history"]], skills: [[1, "skills"]], roles: [[1, "title"], [2, "title"], [4, ""]], level: [[4, ""]], where: [[4, ""]], permit: [[3, "visa answers"]], pay: [[3, "pay and start"], [4, ""]], never: [[2, "what you like"], [4, ""]], story: [[2, "story"]], letter: [[2, "your style"]], outreach: [], check: [] };

const liveOn = () => S.step === "cv" ? 1 : /^(letter|outreach|check)$/.test(S.step) ? 2 : 0;
/** The empty CV sheet waits for the file, then holds what was read. */
const dropSheet = () => `<button class="drop" data-do="file"><b>${busy ? "Reading your CV" : small.matches ? "Add your CV" : "Drop your CV here"}</b><span>${small.matches ? "PDF, Word or text" : "or press to choose a file. PDF, Word or text."}</span></button>`;
function drawLive(anim) {
  const on = liveOn(), was = live.dataset.on; live.hidden = !on; bands.inert = !!on && !small.matches; if (on) { if (small.matches) delete pad.dataset.live; else pad.dataset.live = on; live.dataset.on = on; live.className = `live ${on === 1 ? "cv" : "letter"}`; const page = $(".page", live), top = page?.scrollTop ?? 0; live.innerHTML = `<div class="page">${on === 1 ? !S.cv ? dropSheet() : `${S.name ? `<p class="name">${esc(S.name)}</p>` : ""}${resume(null)}` : letterSheet()}</div>`; if (was === String(on)) $(".page", live).scrollTop = top; } else { delete pad.dataset.live; delete live.dataset.on; live.innerHTML = ""; }
  if (anim && on && !calm.matches && was !== String(on)) live.animate([{ transform: "translateX(100%)" }, { transform: "none" }], { duration: 620, easing: "cubic-bezier(0.32, 0.72, 0, 1)" });
}
function draw(anim) {
  const [head, text] = VIEW[S.step](), start = S.step === "name"; pad.dataset.step = S.step; pad.classList.toggle("start", start); pad.classList.toggle("stack", start || S.step === "cv" && !S.cv); query = ""; if (LOOK[S.step]) group = LOOK[S.step].first();
  ask.innerHTML = `${start ? `<input class="bigname" data-key="name" aria-label="Your name" placeholder="Your name" autocomplete="name" maxlength="60" spellcheck="false" value="${esc(S.name)}">` : ""}<div class="head"><h1 tabindex="-1">${head}</h1><p>${text}</p><p class="say" role="status"></p></div><div class="body ${LOOK[S.step] ? "" : "roll"}" data-pick="${TO[S.step] ?? 4}">${BODY[S.step]()}</div>`;
  if (LOOK[S.step]) { rail(); shelf(); } if (S.step === "pay") scale(); bars(); drawLive(anim);
}
/** Rewrites the answers but keeps the place on the page. */
const redraw = () => { const body = $(".body"), top = body.scrollTop; body.innerHTML = BODY[S.step](); body.scrollTop = top; if (LOOK[S.step]) { rail(); shelf(); } if (S.step === "pay") scale(); };
function bars() {
  const at = STEPS.indexOf(S.step), part = PARTS.findLastIndex(([, step]) => STEPS.indexOf(step) <= at); pad.classList.toggle("copying", open > 0); if (open) pad.dataset.open = open; else delete pad.dataset.open;
  $(".parts").innerHTML = open ? SHORT.slice(1).map((name, i) => `<button data-open="${i + 1}" ${open === i + 1 ? 'aria-current="true"' : ""}>${name}</button>`).join("") : small.matches ? `<p>${at ? `${PARTS[part][0]}, ${at} of ${STEPS.length - 1}` : ""}</p>` : PARTS.map(([name, step], i) => `<button data-to="${step}" ${i === part ? 'aria-current="step"' : ""} ${STEPS.indexOf(step) > S.far ? "disabled" : ""}>${name}</button>`).join("");
  foot.innerHTML = open ? `<button class="btn go" data-do="shut">Back to writing</button>` : S.step === "name" ? `<button class="btn go" data-do="next">Start</button><button class="btn plain" data-do="file" ${busy ? "disabled" : ""}>${busy ? "Reading your CV" : "Or start from your CV"}</button><button class="btn plain" data-do="short">Use one short form</button>`
    : S.step === "cv" && !S.cv ? `<button class="btn go" data-do="file" ${busy ? "disabled" : ""}>${busy ? "Reading" : "Choose your CV"}</button><button class="btn plain" data-do="next">I don’t have one</button>`
    : `<button class="btn go" data-do="next">${S.step === "check" ? "Finish" : S.step === "roles" || HAS[S.step]() || query.trim() ? "Next" : "Skip"}</button><button class="btn plain" data-do="back">Back</button>${S.step === "cv" ? small.matches ? "" : `<button class="btn plain" data-do="file">Use another CV</button>` : `<span class="count">Question ${at} of ${STEPS.length - 1}</span>`}`;
}
function changed() { S.last = S.step; save(); const go = $(".foot .go"); if (go && !open && !["name", "cv", "check"].includes(S.step)) go.textContent = S.step === "roles" || HAS[S.step]() || query.trim() ? "Next" : "Skip"; }
function scale() { const box = $(".scale"); if (!box) return; const max = +box.dataset.max, unit = COINS[coin()][2], p = sum(), a = Math.min(p.low / unit, max), b = Math.min(p.aim / unit, max), from = b ? Math.min(a, b) : a; $('[data-slide="low"]').value = a; $('[data-slide="aim"]').value = b; const span = $(".span", box); span.style.left = `${from / max * 100}%`; span.style.width = `${Math.max(0, (b || a) - from) / max * 100}%`; }
/** The CV names the year only: the month is asked, never made up. */
const gradHint = () => { const y = S.grad ? 0 : Math.max(0, ...S.study.map(x => { const to = cv_dates(x.when, true)?.to; return Array.isArray(to) && !to[1] ? to[0] : 0; })); return y >= new Date().getFullYear() ? `<small class="quiet">Your CV says ${y}. Choose the month.</small>` : ""; };
function setPay(k, n) {
  const p = S.pays[coin()] ??= { low: 0, aim: 0 };
  if (k === "low" && p.was?.to === p.aim) p.aim = p.was.aim; delete p.was; // an aim that was only raised for the lowest comes back with it
  if (k === "low" && p.aim && n > p.aim) p.was = { aim: p.aim, to: n };
  p[k] = n; if (p.low && p.aim && p.low > p.aim) p[k === "low" ? "aim" : "low"] = n; }

// ---------- the copies: only true words, in ink when the person said them
const me = (text, from = "") => `<span class="me ${from && from === S.last ? "new" : ""}">${esc(text)}</span>`, gap = text => `<span class="blank">${text}</span>`, nameLine = () => `<p class="name">${S.name ? esc(S.name) : ""}</p>`;
const contact = () => [S.email, S.phone, [S.city, S.country].filter(Boolean).join(", ")].filter(Boolean).map(x => `<span class="whole">${me(x, S.last === "home" ? "home" : "reach")}</span>`).join(", "), links = () => LINKS.map(([, k]) => S[k]).filter(Boolean).map(x => `<span class="whole">${me(x.replace(/^https?:\/\/(www\.)?/, "").replace(/\/$/, ""), "reach")}</span>`).join(", ");
function resume(job) {
  const on = S.skills.filter(s => s.on), groups = once(on.map(s => s.group)), stint = (w, name) => `<div class="stint"><h3 class="me">${esc([name, w.company].filter(Boolean).join(", "))}</h3><p>${esc([w.when, w.place].filter(Boolean).join(", "))}</p>${kept(w.points).length ? `<ul>${kept(w.points).map(x => `<li>${me(x, "work")}</li>`).join("")}</ul>` : ""}</div>`;
  return `<div class="resume"><section><h3>${S.headline ? me(S.headline) : S.roles.length ? me(S.roles[0], "roles") : gap("The job title goes here")}</h3><p>${contact() || gap("Your contact details go here")}</p>${links() ? `<p>${links()}</p>` : ""}${about() ? `<p style="margin-top:10px">${me(about(), "work")}</p>` : ""}</section><div class="side"><div class="resume"><section><h2>Experience</h2>${S.work.length ? S.work.map(w => stint(w, w.title)).join("") : gap("Your jobs go here")}</section>${S.projects.length ? `<section><h2>Projects</h2>${S.projects.map(w => stint(w, w.name)).join("")}</section>` : ""}</div>
    <div class="resume"><section><h2>Skills</h2>${on.length ? groups.map(g => `<p>${me(on.filter(s => s.group === g).map(s => s.name).join(", "), "skills")}</p>`).join("") : gap("Your skills go here")}</section><section><h2>Education</h2>${S.study.length ? S.study.map(x => `<p>${me(x.name)}<br>${esc([x.place, x.when].filter(Boolean).join(", "))}</p>`).join("") : gap("Your studies go here")}</section>${kept(S.extras).length ? `<section><h2>Awards, courses and languages</h2><ul>${kept(S.extras).map(x => `<li>${me(x)}</li>`).join("")}</ul></section>` : ""}${job ? "" : `<section><h2>Never on your CV</h2><p>Your pay, your start date and your visa answers.</p></section>`}</div></div></div>`;
}
/** Work permission follows the job's country, never one answer for all of them. */
function visa(job) {
  const said = Object.entries(S.permit).filter(([, v]) => v); if (!said.length) return gap("Left for you, until you tell us"); if (!job) return said.map(([c, v]) => `<span class="whole">${me(`${c}: ${v === "yes" ? "no visa needed" : "visa needed"}`, "permit")}</span>`).join("<br>");
  if (!job[3].length) return gap("Left for you: the job gives no country"); const says = once(job[3].map(c => S.permit[c] || "")); return says.length > 1 ? gap("Left for you: open in several countries") : says[0] === "yes" ? me("No", "permit") : says[0] === "visa" ? me("Yes, I need a visa", "permit") : gap(`Left for you: you haven’t told us about ${esc(theCountry(job[3][0]))}`);
}
const moveText = () => ({ "Yes, anywhere": "Yes", "Within my country": S.country ? `Yes, within ${theCountry(S.country)}` : "Yes, within my country", "To the places I chose": S.places.length ? `Yes, to ${and(S.places.slice(0, 4).map(p => cityOf(p) || theCountry(landOf(p))), "or")}` : "", No: "No" })[S.move] ?? "";
function form(job) {
  const row = (a, b, from, none = "Left for you") => `<div><dt>${a}</dt><dd>${b ? me(b, from) : gap(none)}</dd></div>`, code = job ? job[3].map(c => LAND[c]?.money).find(c => S.pays[c]?.aim) : "", aims = job ? code ? [pay(S.pays[code].aim, code, "year")] : [] : Object.entries(S.pays).filter(([, p]) => p.aim).map(([c, p]) => pay(p.aim, c, "year"));
  return `${job ? row("Full name", S.name) : ""}${row("Email", S.email, "reach")}${row("Phone", S.phone, "reach")}${row("Where do you live?", [S.city, S.country].filter(Boolean).join(", "), "home")}${row("LinkedIn", S.linkedin, "reach")}${row("Website or portfolio", S.site || S.github || S.blog, "reach")}<div><dt>Do you need a visa to work here?</dt><dd>${visa(job)}</dd></div>${row("Would you move?", moveText(), "permit")}${row("When can you start?", startText(), "pay")}${row("What pay do you expect?", aims.length ? `${and(aims, "or")} a year` : "", "pay", job && !code && Object.keys(S.pays).length ? "Left for you: you gave no figure for this country" : "Left for you")}${S.gap ? row("Can you explain any gaps?", S.gap, "work") : ""}<div><dt>Age, gender, race, disability, health</dt><dd>Always left for you</dd></div>`;
}
const COPIES = [null,
  () => `${nameLine()}<div class="under">${resume(null)}</div>`,
  () => `${nameLine()}<div class="under">${letterSheet()}</div>`,
  () => `${nameLine()}<dl class="under rows">${form(null)}</dl>`,
  () => { const row = (a, b, from, none = "Any") => `<div><dt>${a}</dt><dd>${b ? me(b, from) : gap(none)}</dd></div>`, lows = Object.entries(S.pays).filter(([, p]) => p.low).map(([c, p]) => pay(p.low, c, "year")); return `${nameLine()}<dl class="under rows">${row("Jobs", and(S.roles), "roles")}${row("Levels", and([...S.bands].sort().map(i => LEVEL[i])), "level")}${row("Contract", and(S.types), "level")}${row("Places", and(S.places.map(placeName)), "where", "Anywhere")}${row("How", and(S.modes), "where", "Any way of working")}${row("Not below", lows.length ? `${and(lows, "or")} a year` : "", "pay", "Not set")}${row("Won’t accept", and(S.never.map(low)), "never", "Nothing yet")}${row("Never show", S.avoid.trim(), "never", "No company yet")}${row("Prefer", and(S.kinds.map(low)), "never", "No preference")}${S.sponsor.startsWith("Only") ? row("Where you need a visa", "Only jobs that offer to sponsor one", "permit") : ""}</dl>`; },
];
const fill = k => { if (COPIES[k]) { const text = COPIES[k](); sheets[k].innerHTML = `<div class="page" tabindex="-1">${text}</div>`; sheets[k].firstElementChild.dataset.was = text; } };

// ---------- folding. Every sheet is cut by a slanted line; f is how far that line is from the top left.
let open = 0, W = 0, H = 0, C = 0, nx = 0, ny = 0, R = [], f = [], v = [0, 0, 0, 0], pop = [0, 0, 0, 0, 0], drag = null, running = 0, before = 0;
let lastBand = 0;
const OFF = -40, LIP = () => small.matches ? innerHeight < 480 ? { turn: 40, band: 11, corner: 26 } : { turn: 40, band: 25, corner: 60 } : { turn: 30, band: 44 * Math.min(1, innerWidth / 1240), corner: 108 * Math.min(1, innerWidth / 1240) };
function measure() {
  W = innerWidth; H = innerHeight; const lip = LIP(), turn = lip.turn * Math.PI / 180, was = R; nx = Math.sin(turn); ny = Math.cos(turn); C = nx * W + ny * H; R = [3, 2, 1, 0].map(n => C - lip.corner - lip.band * n);
  f = R.map((r, i) => was.length ? f[i] <= OFF ? OFF : r : r); const wedge = (C - R[0]) / ny; pad.style.setProperty("--room", `${Math.round((R[0] - ny * (H - 96)) / nx - parseFloat(getComputedStyle(sheets[0]).paddingLeft) - 22)}px`); pad.style.setProperty("--wedge", `${Math.max(small.matches ? 78 : 0, Math.round(wedge + 6))}px`); pad.style.setProperty("--band-type", small.matches ? "15px" : "19px"); fitName(); fold();
}
let pen; function fitName() {
  pen ??= document.createElement("canvas").getContext("2d"); const side = parseFloat(getComputedStyle(sheets[0]).paddingLeft), room = (small.matches ? W - side * 2 : Math.min(1000, W * 0.66)) - 16, full = S.step === "name", size = full ? Math.min(small.matches ? 62 : 124, W * 0.15, H * 0.19) : small.matches ? 44 : Math.min(66, W * 0.05); pen.font = "500 100px Newsreader";
  const long = pen.measureText(S.name || "Your name").width * 0.965; document.documentElement.style.setProperty("--name", `${Math.max(24, Math.min(size, room / long * 100)).toFixed(1)}px`);
}
const at = (x, y) => nx * x + ny * y, poly = pts => pts.length ? `polygon(${pts.map(([x, y]) => `${x.toFixed(1)}px ${y.toFixed(1)}px`).join(",")})` : "polygon(0 0,0 0,0 0)";
/** The part of a shape on one side of a line: side 1 keeps what is before it, -1 what is after. */
function half(pts, d, side) { const out = []; pts.forEach((p, i) => { const q = pts[(i + 1) % pts.length], a = (d - at(...p)) * side, b = (d - at(...q)) * side; if (a >= 0) out.push(p); if (a >= 0 !== b >= 0) { const u = a / (a - b); out.push([p[0] + (q[0] - p[0]) * u, p[1] + (q[1] - p[1]) * u]); } }); return out; }
function fold() {
  const page = [[0, 0], [W, 0], [W, H], [0, H]], moving = running || drag; let last = -1;
  for (let i = 0; i < 4; i++) { const gone = f[i] <= 0; sheets[i].toggleAttribute("data-off", gone); if (!gone) sheets[i].style.clipPath = poly(half(page, f[i], 1)); if (!gone && f[i] < R[i] - 22) last = i; }
  for (let k = 1; k < 5; k++) { const node = $(".page", sheets[k]); if (node) node.style.visibility = moving || k === open || S.step === "name" && !small.matches ? "" : "hidden"; }
  const deg = Math.atan2(nx, ny) * 180 / Math.PI, flap = $(".flap"), cast = $(".cast"), edge = f.filter(d => d > 0).map(d => `linear-gradient(${180 - deg}deg, transparent ${d}px, rgb(var(--shadow) / 0.24) ${d}px, transparent ${d + 13}px)`);
  if (last >= 0) { const d = f[last], back = half(half(page, d, -1), R[last], 1).map(([x, y]) => { const s = 2 * (at(x, y) - d); return [x - s * nx, y - s * ny]; }), deep = R[last] - d, from = C - d; flap.hidden = false; flap.style.clipPath = poly(back); flap.style.background = `linear-gradient(${-deg}deg, rgb(var(--shadow) / 0.3) ${from}px, rgb(var(--shadow) / 0.02) ${from + Math.min(46, deep * 0.4)}px, rgb(255 255 255 / 0.12) ${from + Math.min(90, deep * 0.6)}px, rgb(var(--shadow) / 0.05) ${from + deep}px), var(--b${last})`; edge.unshift(`linear-gradient(${-deg}deg, transparent ${from + deep}px, rgb(var(--shadow) / 0.2) ${from + deep}px, transparent ${from + deep + 26}px)`, `linear-gradient(${180 - deg}deg, transparent ${d}px, rgb(var(--shadow) / 0.26) ${d}px, transparent ${d + Math.min(130, deep * 0.5)}px)`); } else flap.hidden = true;
  cast.style.background = edge.join(",") || "none";
  $$(".band").forEach(node => { const k = +node.dataset.band, a = f[k - 1], b = k < 4 ? f[k] : C; node.hidden = k <= open && !drag || a <= 0; if (node.hidden) return; node.style.clipPath = poly(half(half(page, a, -1), b, 1)); const mid = k < 4 ? (R[k - 1] + b) / 2 : R[3] + (C - R[3]) * 0.4, x = (mid - ny * H) / nx, px = (Math.max(x, 0) + W) / 2, py = (mid - nx * px) / ny; $("span", node).style.transform = `translate(${px.toFixed(1)}px, ${py.toFixed(1)}px) translate(-50%, -50%) rotate(${-deg}deg)`; });
}
/** The sheets are written while the name is being typed, so the first lift has nothing left to prepare. */
let getting = 0; const ready = () => { clearTimeout(getting); getting = setTimeout(() => { if (S.step === "name" && !open) { for (let k = 1; k < 5; k++) fill(k); fold(); } }, 120); };
const goal = i => i < open ? OFF : R[i] - pop.reduce((sum, p, k) => sum + (k > i ? p : 0), 0);
function run() { if (calm.matches) { f = f.map((_, i) => goal(i)); v.fill(0); running = 0; return fold(); } if (!running) { before = performance.now(); running = requestAnimationFrame(tick); } }
function tick(now) {
  let dt = Math.min(0.034, (now - before) / 1000), rest = true; before = now;
  if (!drag) for (let n = 0; n < 2; n++) for (let i = 0; i < 4; i++) { const to = goal(i); v[i] += (-118 * (f[i] - to) - 21.5 * v[i]) * dt / 2; f[i] += v[i] * dt / 2; if (Math.abs(f[i] - to) > 0.4 || Math.abs(v[i]) > 6) rest = false; else { f[i] = to; v[i] = 0; } }
  running = drag || rest ? 0 : requestAnimationFrame(tick); fold();
}
function show(k, quiet) {
  const was = open; open = k; if (k) lastBand = k; if (k) { fill(k); for (let i = Math.min(was || k, k); i <= Math.max(was, k); i++) if (i && i !== k) fill(i); } sheets.forEach((s, i) => { s.inert = i !== k; }); bars(); run(); if (quiet) return;
  if (k) { const page = $(".page", sheets[k]), fresh = $(".new", page); $$(".new", page).forEach(n => n.classList.add("wet")); page.focus({ preventScroll: true }); if (page) { page.scrollTop = 0; if (fresh) { const low = fresh.getBoundingClientRect().bottom - page.getBoundingClientRect().bottom; if (low > -20) page.scrollTop = low + page.clientHeight / 3; } } settle(() => $(".page", sheets[k])); $("#live").textContent = `${COPY[k]}. Press Escape to go back to writing.`; } else if (was) settle(() => $(`[data-band="${lastBand}"]`) ?? $("h1"));
}
/** A sheet that is still folded away cannot take the keyboard, so try again until it can. Stops if the person has moved on. */
function settle(find, tries = 14) { const node = find(), now = document.activeElement; if (now !== document.body && now !== null && now !== node && !now.closest("[inert], [hidden]") && tries < 14) return; node?.focus({ preventScroll: true }); if (document.activeElement !== node && tries) setTimeout(() => settle(find, tries - 1), 90); }
function drawBands() { bands.innerHTML = [1, 2, 3, 4].map(k => `<button class="band" data-band="${k}" aria-label="See ${COPY[k].toLowerCase()}"><span>${small.matches ? SHORT[k] : COPY[k]}</span></button>`).join(""); for (const k of [1, 2, 3]) $(`[data-band="${k}"] span`).insertAdjacentHTML("beforeend", "<em></em>"); }
let landing = 0;
/** The strip an answer goes to lifts as it is pressed and says what it took. */
async function touch(text) {
  const k = TO[S.step], mine = ++landing; if (!k || liveOn() || open) return; pop.fill(0); $$(".band em").forEach(n => { n.textContent = ""; }); pop[k] = small.matches ? 6 : 13; const em = $(`[data-band="${k}"] em`); if (em && !small.matches) em.textContent = text.length > 26 ? `${text.slice(0, 25).trim()}…` : text; run(); await wait(1500); if (mine !== landing) return; pop.fill(0); if (em) em.textContent = ""; run();
}
/** After an answer, the sheets it reached stick out for a moment and say what they took. */
async function land(step) {
  const mine = ++landing; pop.fill(0); $$(".band em").forEach(n => { n.textContent = ""; }); if (!HAS[step]() || liveOn()) return run();
  for (const [k, text] of LANDS[step]) { pop[k] = small.matches ? 7 : 16; const em = $(`[data-band="${k}"] em`); if (!small.matches && k < 4 && em) em.textContent = text && `+ ${text}`; } run(); await wait(2600); if (mine !== landing) return; pop.fill(0); $$(".band em").forEach(n => { n.textContent = ""; }); run();
}

// ---------- moving on
let turn = 0;
function go(step, keep) {
  ++turn; const was = S.step; S.step = step; S.far = Math.max(S.far, STEPS.indexOf(step)); trouble = ""; editing = studying = making = -1; if (step === "work" && !S.work.length && !S.study.length) DO.addJob(true); save(); if (!keep) try { history.pushState({ step }, ""); } catch {}
  if (open) show(0, true); draw(was !== step); enter(STEPS.indexOf(step) >= STEPS.indexOf(was)); if (step === "name" && !small.matches) $(".bigname").focus({ preventScroll: true }); else $("h1").focus({ preventScroll: true }); setTimeout(fitName, was === "name" && !calm.matches ? 800 : 0);
}
function enter(on) { if (!calm.matches) $$(".head, .body", ask).forEach((n, i) => n.animate([{ opacity: 0, transform: `translateY(${on ? 14 : -14}px)` }, { opacity: 1, transform: "none" }], { duration: 320, delay: i * 45, easing: "cubic-bezier(0.23, 1, 0.32, 1)", fill: "backwards" })); }
/** The first lift: the name just written is already on every sheet, in the same place. */
async function riffle(then) {
  const now = ++turn; S.last = "name"; fitName(); clearTimeout(getting); for (let k = 1; k < 5; k++) { const page = $(".page", sheets[k]), text = COPIES[k](); if (!page || page.dataset.was !== text) fill(k); }
  if (!calm.matches) for (const k of [1, 2, 3, 4]) { open = k; pad.dataset.open = k; pad.classList.add("copying"); foot.innerHTML = ""; run(); await wait(k === 1 ? 640 : 430); if (now !== turn) return; } open = 0; go(then); run(); settle(() => $("h1"));
}
function next() {
  if (!addTyped()) return $(".find").focus(); const step = S.step, to = STEPS[STEPS.indexOf(step) + 1]; for (const id of ["land", "extra"]) if ($(`#${id}`)?.value.trim() && !ENTER[id]($(`#${id}`))) return;
  if (step === "roles" && !S.roles.length) { say("Choose at least one job, so we know what to look for."); return $(".find").focus(); }
  if (step === "name") { S.name = S.name.trim().replace(/\s+/g, " "); if (!S.name) { say("Write your name first, or start from your CV."); return $(".bigname").focus(); } S.far = Math.max(S.far, 1); return riffle("cv"); }
  if (step === "pay") { for (const box of $$("[data-pay]")) { const n = amount(box.value, coin(), box.dataset.pay); if (typeof n === "string") { say(n); return box.focus(); } } if (S.start === "On a date" && !goodDate()) { say(S.date ? "That date has passed. Choose one from today on." : "Choose the date, or pick another answer."); return $("#date").focus(); } }
  if (step === "letter" && $("#styleName")?.value.trim()) keepStyle($("#styleName"));
  if (step === "reach" && S.email && !/^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/.test(S.email.trim())) { say("That email address looks incomplete."); return $('[data-key="email"]').focus(); }
  S.work = S.work.filter(w => w.title || w.company || w.points.length); S.study = S.study.filter(w => w.name || w.place); S.last = step; if (step === "check") return finish(); go(to); land(step);
}

// ---------- the CV
/** Puts a line the reader could not place where it belongs: a job with the jobs, a grade beside the degree, the rest with awards and courses. */
function place(x) {
  const job = readCv(`Experience\n${x}`).work[0];
  if (job?.title && job.when) { S.work.push({ title: job.title, company: job.company, place: job.place, when: job.when.replace(/\s+[-–—]\s+/, " to "), points: job.points }); return mine("work"); }
  if (/\b(?:c?gpa|grade|marks|percentage|first class|distinction)\b|\d\s*%/i.test(x) && x.length < 40 && S.study.length) { S.study[0].name += `, ${x}`; return mine("study"); }
  S.extras = once([...S.extras, x]); S.hand[`+${x}`] = true;
}
/** Fills in only what the person has not answered. A second CV replaces what the first one gave, never what was typed. */
async function take(getText) {
  const now = ++busy, step = S.step; say(""); bars(); if (step === "cv" && !S.cv) { drawLive(); redraw(); } let read = null, wrong = "That file couldn’t be opened. Try a PDF, Word or text file.";
  try { const text = await getText(); read = readCv(text); if (read && !read.looksLikeCv) { read = null; wrong = String(text).trim().length > 40 ? "That doesn’t look like a CV. We found no name, email or work in it." : "There is no text in that file. If it’s a scan, try the original document."; } } catch (error) { if (error.message) wrong = error.message; }
  if (now !== busy) return; busy = 0; if (!read) { bars(); if (S.step === "cv" && !S.cv) { drawLive(); redraw(); } if (S.step === step) say(wrong); return; }
  const put = (k, v) => { if (!S.hand[k]) S[k] = v ?? fresh()[k]; }, link = kind => read.links.filter(l => l.kind === kind).map(l => l.url.replace(/^https?:\/\/(www\.)?/, "").replace(/\/$/, "")), cap = list => (list ?? []).map(x => x.replace(/^\p{Ll}(?=\p{L}* )/u, c => c.toUpperCase())), years = x => (x ?? "").replace(/\s+[-–—]\s+/, " to "), old = new Set([...points(), ...S.extras]), at = readPlace(read.homeText || "") ?? {};
  S.cv = true; put("name", read.name || S.name); put("email", read.email); put("phone", read.phone); put("linkedin", link("LinkedIn")[0]); put("github", link("GitHub")[0]); put("site", link("Portfolio")[0] ?? link("Other")[0]); put("blog", link("Blog")[0]); if (!S.hand.country) { S.country = at.country ?? ""; S.city = at.city ?? ""; }
  S.headline = read.headline || ""; put("about", read.summary ?? ""); S.months = read.months ?? -1; put("work", read.work.map(w => ({ title: w.title ?? "", company: w.company ?? "", place: w.place ?? "", when: years(w.when), points: cap(w.points) }))); put("study", read.study.map(x => ({ name: x.name ?? "", place: x.place ?? "", when: years(x.when) }))); put("projects", read.projects.map(x => ({ name: x.name ?? "", link: x.link ?? "", points: cap(x.points) }))); S.unread = (read.unread ?? []).filter(x => typeof x === "string" && x.trim().length > 2).slice(0, 40);
  S.extras = once([...S.extras.filter(x => S.hand[`+${x}`]), ...read.certs, ...read.awards, ...(read.languages.length ? [`Languages: ${(read.spoken ?? read.languages).join(", ")}`] : [])]); const own = S.skills.filter(s => !s.cv); S.skills = [...read.skills.filter(s => !own.some(o => flat(o.name) === flat(s.name))).map(s => { const known = skillGroup(s.name); return { name: s.name, group: known === "More" ? nearGroup(s.group) || known : known, on: true, cv: true }; }), ...own];
  S.stories = S.stories.filter(s => !old.has(s.did)); if (!S.stories.length) S.stories = fresh().stories; S.at = 0; S.cut = S.cut.filter(x => claims().includes(x));
  if (!S.hand.roles) S.roles = cvRoles().slice(0, 3).map(r => r.name); if (!S.hand.bands) { const y = S.months / 12; S.bands = read.student ? [0, 1] : S.months < 0 ? [] : y < 1 ? [1, 2] : y < 3 ? [2] : y < 6 ? [3] : y < 10 ? [4] : [5]; } if (!S.hand.types) S.types = read.student ? ["Full-time"] : [];
  const ends = S.study.map(x => cv_dates(x.when, true)?.to).find(d => Array.isArray(d) && d[1] && d[0] * 12 + d[1] > new Date().getFullYear() * 12 + new Date().getMonth()); if (!S.hand.grad && ends) S.grad = `${ends[0]}-${String(ends[1]).padStart(2, "0")}`;
  S.source = cvFile; S.asRead = shown(); S.last = "cv"; save(); $("#live").textContent = `Your CV is in. ${S.skills.length} skills and ${S.work.length} jobs found.`;
  if (S.step === "name") return S.name ? (S.far = Math.max(S.far, 1), riffle("cv")) : (draw(), say("We couldn’t find your name in it. Please write it on the line.")); draw(true); enter(true); $(".found")?.classList.add("fill"); $("h1").focus({ preventScroll: true });
}

// ---------- hands
const DO = {
  next, back() { if (S.step !== "cv" && !addTyped()) return; go(STEPS[Math.max(0, STEPS.indexOf(S.step) - 1)]); }, file() { $("#file").click(); }, shut() { show(0); }, short() { location.href = "/#/start"; },
  more() { if (!S.stories[S.at].did.trim()) { say("Write this one first."); return $('[data-story="did"]').focus(); } S.stories.push({ did: "", hard: "", result: "" }); S.at = S.stories.length - 1; changed(); redraw(); $('[data-story="did"]').focus(); },
  addJob(quiet) { S.work.push({ title: "", company: "", place: "", when: "", points: [] }); editing = S.work.length - 1; studying = making = -1; if (quiet) return; mine("work"); redraw(); $('[data-w="title"]').focus(); }, addStudy() { S.study.push({ name: "", place: "", when: "" }); studying = S.study.length - 1; editing = making = -1; mine("study"); redraw(); $('[data-w="name"]').focus(); },
  addProject() { S.projects.push({ name: "", link: "", points: [] }); making = S.projects.length - 1; editing = studying = -1; mine("projects"); redraw(); $('[data-w="name"]').focus(); }, dropProject() { S.projects.splice(making, 1); mine("projects"); making = -1; changed(); redraw(); $('[data-do="addProject"]').focus(); },
  closeJob() { const list = making >= 0 ? "projects" : editing < 0 ? "study" : "work", i = Math.max(editing, studying, making); editing = studying = making = -1; redraw(); $(`[data-edit="${list}"][data-i="${i}"]`)?.focus(); }, dropJob() { S.work.splice(editing, 1); mine("work"); editing = -1; changed(); redraw(); $('[data-do="addJob"]').focus(); }, dropStudy() { S.study.splice(studying, 1); mine("study"); studying = -1; changed(); redraw(); $('[data-do="addStudy"]').focus(); },
};
const ENTER = {
  land(t) { const name = findCountry(t.value)[0]?.name; if (!name) { say(`We couldn’t find “${t.value.trim()}”. Check the spelling.`); return false; } S.permit[name] ??= ""; say(""); redraw(); $("#land").focus(); return true; },
  extra(t) { const v = t.value.trim().replace(/\s+/g, " "); if (!v) return true; const s = findSkills(v).find(s => flat(s.name) === flat(v)); if (s) { if (!hasSkill(s.name)) S.skills.push({ name: s.name, group: s.group, on: true, cv: false }); } else { S.extras = once([...S.extras, v]); S.hand[`+${v}`] = true; } changed(); redraw(); $("#extra").focus(); $("#live").textContent = "Added"; return true; },
};
const press = () => $$("[data-set]").forEach(n => { if (n.hasAttribute("aria-pressed")) n.setAttribute("aria-pressed", isOn(n.dataset.set, n.dataset.v)); });
document.addEventListener("click", event => {
  const b = event.target.closest("button"); if (!b || b.disabled || b.dataset.band) return; if (b.classList.contains("theme")) { const night = document.documentElement.classList.toggle("dark"); try { localStorage.setItem("theme", night ? "dark" : "light"); } catch {} return; } const twice = event.detail > 1, d = b.dataset; // a double click is one press
  if (writingClick(b)) return; if (d.do) return twice && !/more|add/.test(d.do) ? undefined : DO[d.do](); if (d.open) return show(+d.open); if (d.to) return twice || S.step !== d.to && !addTyped() ? undefined : go(d.to); if (d.unland) { delete S.permit[d.unland]; save(); redraw(); return $("#land").focus(); }
  if (d.keep) { const [x] = S.unread.splice(+d.keep, 1); place(x); changed(); redraw(); const box = $(".unread"); if (box) box.open = true; drawLive(); $("#live").textContent = "Added to your CV"; return $(".unread summary")?.focus(); }
  if (d.group !== undefined) { clearFind(); group = d.group; LOOK[S.step].open?.(group); say(""); if (S.step === "where" && landOf(`land:${group}`) && !S.places.some(p => landOf(p) === group)) { flipIn("places", `land:${group}`); say(`All of ${theCountry(group)} is chosen. Press a city to narrow it.`); } rail(); shelf(); $("#list").scrollTop = 0; $(`[data-group="${CSS.escape(group)}"]`)?.focus({ preventScroll: true }); return changed(); }
  if (d.edit) { editing = d.edit === "work" ? +d.i : -1; studying = d.edit === "study" ? +d.i : -1; making = d.edit === "projects" ? +d.i : -1; redraw(); return $(".job input").focus(); }
  if (d.storyAt) { S.at = +d.storyAt; save(); redraw(); return $('[data-story="did"]').focus(); } if (d.pickLine) { const s = S.stories[S.at]; s.did = s.did === d.pickLine ? "" : d.pickLine; $('[data-story="did"]').value = s.did; $$(".pick").forEach(n => n.setAttribute("aria-pressed", n.dataset.pickLine === s.did)); return changed(); }
  if (d.money) { S.money = d.money; save(); redraw(); return $(`[data-money="${d.money}"]`).focus(); } if (d.per) { S.per = d.per; save(); redraw(); return $(`[data-per="${d.per}"]`).focus(); }
  if (d.set) {
    say(""); const { set, v } = d, find = set === "look" && query.trim(); flip(set, v);
    if (set === "look") { if (find) { clearFind(); if (S.step === "skills") group = "*"; else if (/^(home|where)$/.test(S.step)) group = landOf(v); else group = fieldOf(v) ?? group; rail(); shelf(); $(".find").focus({ preventScroll: true }); } else { rail(); tray(); if (S.step === "skills" && group === "*") $(".shelf h2").textContent = skillHead(); } }
    if (set === "start" && (v === "On a date" || $("#date"))) { redraw(); if (S.start === "On a date") $("#date").focus(); else $(`[data-set="start"][data-v="${CSS.escape(v)}"]`)?.focus(); } if (set === "claim") { skillsOpen = !!$(".sayings details")?.open; redraw(); drawLive(); $(`[data-set="claim"][data-v="${CSS.escape(v)}"]`)?.focus({ preventScroll: true }); } else if (set.startsWith("permit:")) { redraw(); $(`[data-set="${CSS.escape(set)}"][data-v="${v}"]`)?.focus({ preventScroll: true }); } if (set === "modes") { rail(); tray(); } press(); changed(); if (set !== "claim" && isOn(set, v)) touch(set === "look" ? LOOK[S.step].name(v) : set.startsWith("permit:") ? set.slice(7) : set === "bands" ? LEVEL[v] : v); if ((!b.isConnected && document.activeElement === document.body) || b.closest(".chosen")) $(".find")?.focus({ preventScroll: true });
  }
});
document.addEventListener("input", event => {
  const t = event.target, d = t.dataset; if (writingInput(t)) return; if (t.classList.contains("find")) { query = t.value; rail(); shelf(); if (!query.trim()) say(""); return changed(); }
  if (d.key) { S[d.key] = t.value; mine(d.key); if (d.key === "name") { fitName(); ready(); } if (trouble) say(""); return changed(); }
  if (d.w) { const box = t.closest(".job"), w = S[box.dataset.list][+box.dataset.i]; w[d.w] = d.w === "points" ? t.value.split("\n").map(x => x.replace(/^\s*[•*-]\s*/, "").trim()).filter(Boolean) : t.value; mine(box.dataset.list); return changed(); }
  if (d.story) { S.stories[S.at][d.story] = t.value; if (d.story === "did") $$(".pick").forEach(n => n.setAttribute("aria-pressed", n.dataset.pickLine === t.value)); return changed(); }
  if (d.pay) { const n = amount(t.value, coin(), d.pay); if (typeof n === "number") { (S.pays[coin()] ??= { low: 0, aim: 0 })[d.pay] = n; if (trouble) say(""); scale(); } return changed(); }
  if (d.slide) { setPay(d.slide, Math.round(+t.value * COINS[coin()][2])); for (const k of ["aim", "low"]) $(`[data-pay="${k}"]`).value = pay(sum()[k]); say(""); scale(); changed(); }
});
document.addEventListener("change", event => { const t = event.target, k = t.dataset.pay; if (!k) return; const n = amount(t.value, coin(), k); if (typeof n === "string") return say(n); const other = sum()[k === "low" ? "aim" : "low"], crossed = n && other && (k === "low" ? n > other : n < other); setPay(k, n); for (const x of ["aim", "low"]) $(`[data-pay="${x}"]`).value = pay(sum()[x]); say(odd(n) || (crossed ? k === "low" ? "Your lowest was above your aim, so we raised the aim to match." : "Your aim was below your lowest, so we lowered the lowest to match." : "")); scale(); save(); });
document.addEventListener("keydown", event => {
  const t = event.target; if (event.isComposing || event.ctrlKey || event.metaKey || event.altKey) return; if (writingKey(event)) return; if (event.repeat) return;
  if (event.key === "Escape") { if (open && !riffling()) return show(0); if (t.classList?.contains("find")) { clearFind(); say(""); rail(); shelf(); changed(); } return; }
  if (event.key === "Enter" && !/^(BUTTON|A|TEXTAREA|SELECT)$/.test(t.tagName) && !open) { event.preventDefault(); if (ENTER[t.id]) return t.value.trim() ? ENTER[t.id](t) : next(); if (t.classList.contains("find") && query.trim()) return addTyped(); const all = $$(".ask input.line, .bigname"), after = t.type !== "range" && all[all.indexOf(t) + 1]; if (all.includes(t) && after && !after.classList.contains("find")) after.focus(); else if (S.step === "cv" && !S.cv) DO.file(); else next(); }
});
const riffling = () => open > 0 && !foot.firstElementChild;
let hold = null, dragged = false;
bands.addEventListener("pointerdown", event => { const b = event.target.closest(".band"); if (!b || event.button || riffling()) return; const d = at(event.clientX, event.clientY), k = +b.dataset.band; b.setPointerCapture(event.pointerId); drag = null; hold = { k, d, from: R[k - 1], x: event.clientX, y: event.clientY, t: event.timeStamp, speed: 0, was: d }; });
bands.addEventListener("pointermove", event => {
  if (!hold) return; const d = at(event.clientX, event.clientY); if (!drag && Math.hypot(event.clientX - hold.x, event.clientY - hold.y) < 9) return; if (!drag) { drag = hold; for (let i = 1; i <= hold.k; i++) fill(i); }
  hold.speed = (d - hold.was) / Math.max(1, event.timeStamp - hold.t); hold.was = d; hold.t = event.timeStamp; const to = Math.min(R[hold.k - 1], Math.max(20, hold.from + d - hold.d)); for (let i = open; i < hold.k; i++) { f[i] = Math.min(R[i], to + (i - hold.k + 1) * 9); v[i] = 0; } fold();
});
const letGo = event => { if (!hold) return; const { k, speed, from, d, was } = hold, moved = drag; hold = drag = null; if (!moved) return; dragged = true; setTimeout(() => { dragged = false; }, 60); if (event.type === "pointercancel" || (speed > -0.35 && from + was - d > C * 0.72)) return show(open); show(k); };
bands.addEventListener("pointerup", letGo); bands.addEventListener("pointercancel", letGo);
bands.addEventListener("click", event => { const b = event.target.closest(".band"); if (b && !dragged && !riffling()) show(+b.dataset.band); });
$("#file").addEventListener("change", event => { const file = event.target.files[0]; event.target.value = ""; if (file) take(() => fileText(file)); });
const dropping = on => pad.classList.toggle("dropping", on && !open && S.step === "cv");
addEventListener("dragover", event => { event.preventDefault(); dropping(true); }); addEventListener("dragleave", event => { if (!event.relatedTarget) dropping(false); }); addEventListener("drop", event => { event.preventDefault(); dropping(false); const file = event.dataTransfer?.files[0]; if (file && !open && (S.step === "name" || S.step === "cv")) take(() => fileText(file)); });
addEventListener("popstate", event => { const step = event.state?.step; go(STEPS.includes(step) ? step : "name", true); });
let sized = 0; small.addEventListener("change", () => { if (S.step !== "name") redraw(); });
addEventListener("resize", () => { cancelAnimationFrame(sized); sized = requestAnimationFrame(() => { drawBands(); measure(); bars(); drawLive(); run(); }); });

