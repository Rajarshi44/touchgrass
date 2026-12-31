"use strict";
/* Letters and first messages. Every fact about the user comes from what they entered; every fact
   about another person comes from a line of one of their pages. Classic script, no dependencies.
   A run is { t, mine }: mine is true for the user’s own words. "\n" inside a run is a line break. */

const LETTER_PARTS = [
  { id: "greeting", name: "Greeting", note: "Who it is addressed to." },
  { id: "opening", name: "Opening", note: "The first lines, and the job you want." },
  { id: "proof", name: "Best example", note: "One thing you did, and what came of it." },
  { id: "second", name: "Another example", note: "A second piece of work, from elsewhere if possible." },
  { id: "skills", name: "Skills", note: "A few, in one sentence." },
  { id: "why", name: "Why this company", note: "In your own words only. It stays out until you write it." },
  { id: "gap", name: "A gap or change", note: "The break you told us about, or a move into other work." },
  { id: "logistics", name: "Start and place", note: "Where you are and when you could start." },
  { id: "close", name: "Closing lines", note: "What you would like to happen next." },
  { id: "signoff", name: "Sign-off", note: "Your name and how to reach you." },
  { id: "ps", name: "P.S.", note: "One last thing. People do read these." }
];

const LETTER_CHOICES = {
  tone: { name: "Tone", options: [
    { id: "plain", name: "Plain", note: "Says it and stops." },
    { id: "warm", name: "Warm", note: "Kind, never gushing." },
    { id: "confident", name: "Confident", note: "Sure of the work behind you." },
    { id: "formal", name: "Formal", note: "No contractions, more distance." },
    { id: "friendly", name: "Friendly", note: "The way you would talk to a colleague." },
    { id: "bold", name: "Bold", note: "Short sentences. Not for everyone." }] },
  length: { name: "Length", options: [
    { id: "short", name: "Short", note: "About 90 words." },
    { id: "medium", name: "Medium", note: "About 170 words." },
    { id: "full", name: "Full", note: "Up to 260 words, if there is enough to say." }] },
  opening: { name: "First line", options: [
    { id: "straight", name: "To the point", note: "Names the job in the first line." },
    { id: "result", name: "A result", note: "Your best piece of work comes first." },
    { id: "problem", name: "Their problem", note: "Uses the hard part of one of your stories." },
    { id: "story", name: "A short story", note: "What you did, what was hard, how it ended." },
    { id: "referred", name: "Who referred me", note: "Needs their name. Without it, the letter starts to the point." }] },
  layout: { name: "Layout", options: [
    { id: "paragraphs", name: "Paragraphs", note: "A classic letter." },
    { id: "bullets", name: "Bullet points", note: "Your examples as a short list." },
    { id: "email", name: "Three-line email", note: "Three small blocks, easy to read on a phone." }] },
  greeting: { name: "Greeting", options: [
    { id: "manager", name: "Dear hiring manager", note: "Safe anywhere." },
    { id: "team", name: "Dear team", note: "Uses the company’s name." },
    { id: "hello", name: "Hello", note: "Relaxed and polite." },
    { id: "hi", name: "Hi there", note: "For an email to a small company." },
    { id: "sir", name: "Sir or Madam", note: "Traditional." },
    { id: "none", name: "No greeting", note: "For a box on a form." }] },
  signoff: { name: "Sign-off", options: [
    { id: "kind", name: "Kind regards", note: "Fits everything." },
    { id: "best", name: "Best wishes", note: "A little warmer." },
    { id: "thanks", name: "Many thanks", note: "Short and polite." },
    { id: "sincerely", name: "Yours sincerely", note: "When you know their name." },
    { id: "faithfully", name: "Yours faithfully", note: "Goes with Dear Sir or Madam." },
    { id: "name", name: "Just my name", note: "No closing words." }] }
};

// The parts a style uses, in its order, followed in their usual place by the ones it leaves off.
function lt_parts(chosen) {
  const out = chosen.map(id => ({ id, on: true }));
  LETTER_PARTS.forEach((part, i) => {
    if (chosen.includes(part.id)) return;
    let at = 0; for (let j = i - 1; j >= 0 && !at; j--) at = out.findIndex(x => x.id === LETTER_PARTS[j].id) + 1;
    out.splice(at, 0, { id: part.id, on: false });
  });
  return out;
}
const lt_style = (id, name, whom, tone, length, opening, layout, greeting, signoff, parts) => ({ id, name, for: whom,
  settings: { tone, length, opening, layout, greeting, signoff, parts: lt_parts(parts.split(" ")), custom: {}, avoid: "" } });
const LETTER_STYLES = [
  lt_style("straight", "Straight to the point", "Anyone who wants it read in a minute.", "plain", "medium", "straight", "paragraphs", "manager", "kind", "greeting opening proof skills logistics close signoff"),
  lt_style("results", "Results first", "People whose work can be counted.", "confident", "medium", "result", "bullets", "team", "kind", "greeting opening proof skills close signoff"),
  lt_style("email", "Short email", "Small companies and direct contacts.", "friendly", "short", "straight", "email", "hi", "thanks", "greeting opening proof close signoff"),
  lt_style("story", "Story", "One piece of work that explains you well.", "warm", "full", "story", "paragraphs", "hello", "best", "greeting opening why second skills logistics close signoff"),
  lt_style("problem", "Problem and answer", "People who are hired to fix things.", "bold", "medium", "problem", "paragraphs", "team", "name", "greeting opening second why close signoff ps"),
  lt_style("first", "First job", "Students and people with little paid work.", "friendly", "medium", "straight", "paragraphs", "manager", "thanks", "greeting opening skills proof why logistics close signoff"),
  lt_style("change", "Career change", "Moving into a different kind of work.", "confident", "medium", "straight", "paragraphs", "manager", "kind", "greeting opening gap proof skills why close signoff"),
  lt_style("back", "Back from a break", "Returning after time away.", "warm", "medium", "straight", "paragraphs", "hello", "best", "greeting opening gap proof skills logistics close signoff"),
  lt_style("senior", "Senior and calm", "Long experience, nothing to prove.", "plain", "full", "result", "paragraphs", "manager", "name", "greeting opening proof second why close signoff"),
  lt_style("formal", "Classic formal", "Law, government, schools, older firms.", "formal", "full", "straight", "paragraphs", "sir", "faithfully", "greeting opening skills proof second why logistics close signoff")
];

/* ---------- words ---------- */

const lt_set = text => new Set(text.trim().split(/\s+/));
const lt_BASE = lt_set(`achieve act adapt add address administer advise analyse analyze answer arrange assess assist attend audit author automate bake balance book brief bring build buy calculate care carry catalogue chair change check clean clear close coach collaborate collect communicate compile complete conduct configure connect consolidate construct consult contribute control convert cook coordinate co-ordinate counsel cover create curate cut debug define deliver demonstrate deploy design develop devise diagnose direct discover document double draft draw drive earn edit educate eliminate enable encourage engineer enhance ensure establish evaluate examine execute expand explain facilitate feed file finish fix follow forecast form foster found fundraise gather generate get give grow guide halve handle head help hire host identify illustrate implement improve increase initiate inspect install instruct integrate interpret interview introduce investigate invoice keep launch lead learn liaise look lower maintain make manage map mark measure mediate meet mentor merge migrate model moderate modernise modernize monitor motivate move negotiate nurse observe open operate order organise organize overhaul oversee own participate perform pilot plan plate prepare present prevent process produce program programme promote protect prototype provide publish raise reach rebuild receive reconcile record recruit redesign reduce refactor rehearse remove renew reorganise repair replace report represent research resolve restore restructure review revise rewrite run save scale schedule secure sell serve set shape ship shorten simplify solve sort source speak standardise standardize start steer stock store streamline strengthen study submit supervise supply support take teach test track train transform translate treat trim triple turn tutor update upgrade use validate visit volunteer welcome win work write pay greet respond reply pack pick load unload count log issue approve sign escalate onboard optimise optimize dispense escort reassure weld rewire assemble dispatch transport contact call pitch collate wash tidy replenish restock invigilate mark-up translate`);
const lt_IRREG = lt_set(`brought built bought caught chose came cut dealt did drew drove fed felt fell found fought gave got grew had held hit kept knew laid led learnt left lent let lost made meant met oversaw paid put quit ran read rebuilt rewrote rose sat saw sent set shot showed sold sought spent split spoke spread stood stuck struck swam taught thought told took undertook went won wore wound withdrew wrote`);
const lt_PAST = Object.fromEntries("bring brought,build built,buy bought,choose chose chosen,cut cut,do did done,draw drew drawn,drive drove driven,feed fed,find found,get got,give gave given,go went gone,grow grew grown,have had,hold held,keep kept,lead led,learn learnt,make made,meet met,oversee oversaw overseen,rebuild rebuilt,rewrite rewrote rewritten,run ran run,see saw seen,sell sold,set set,shoot shot,show showed shown,speak spoke spoken,take took taken,teach taught,win won,write wrote written".split(",").map(x => { const [base, past, done] = x.split(" "); return [base, [past, done || past]]; }));
const lt_past = (base, done) => lt_PAST[base] ? lt_PAST[base][done ? 1 : 0] : /e$/.test(base) ? base + "d" : /[^aeiou]y$/.test(base) ? base.slice(0, -1) + "ied" : /^(map|plan|ship|trim|stop|step|control|submit|model|program|refer|transfer|travel|label|commit|counsel)$/.test(base) ? base + base.slice(-1) + "ed" : base + "ed";
const lt_NOTVERB = lt_set(`need speed seed feed bed red shared advanced detailed limited mixed outdated unlimited hundred based related united increased-risk hard-pressed`);
const lt_ADJ = lt_set(`responsible experienced skilled qualified certified registered accredited licensed fluent familiar proficient able comfortable confident competent accountable`);
const lt_THIRD = (() => { const map = {}; for (const v of lt_BASE) map[/(s|x|ch|sh)$/.test(v) ? v + "es" : /[^aeiou]y$/.test(v) ? v.slice(0, -1) + "ies" : v + "s"] = v; map.does = "do"; map.goes = "go"; return map; })();
const lt_PROPER = lt_set(`python excel java javascript typescript react angular vue django figma sketch photoshop illustrator indesign wordpress word powerpoint outlook sage xero quickbooks salesforce hubspot tableau docker kubernetes terraform ansible linux windows android swift kotlin rust go ruby rails laravel spring node postgres mysql redis kafka git github jira slack notion shopify google microsoft adobe oracle azure amazon linkedin autocad revit matlab tally zendesk canva
 english french german spanish italian hindi bengali tamil telugu marathi urdu arabic mandarin cantonese japanese korean portuguese dutch polish russian welsh irish scottish gaelic turkish swedish norwegian danish greek british european american indian african asian london paris berlin india britain england scotland wales ireland europe
 monday tuesday wednesday thursday friday saturday sunday january february march april june july august september october november december christmas easter ramadan diwali montessori
 st saint dr mr mrs ms prof`);
const lt_DULL = lt_set(`with that this from they them their then than when what where which while were have been into over under after before about every more most some each only your yours just also made make like very took take give gave used using work worked working team teams people person week weeks month months year years role senior junior lead manager head assistant there would could should other being because between across within without minute minutes hour hours morning evening night nights three four five seven eight nine eleven twelve first second last next still real same another line time times went took began started stopped done made need needed half left never whole part place able good better best`);
let lt_names = new Set();

const lt_words = text => (String(text).match(/\S+/g) || []).length;
const lt_bare = word => String(word || "").toLowerCase().replace(/^[^\p{L}\p{N}]+|[^\p{L}\p{N}]+$/gu, "").replace(/['’]s$/, "");
const lt_stem = w => { for (let i = 0; i < 3; i++) w = w.replace(/^(.{4,}?)(?:ations?|ments?|ings?|ies|ers?|ed|es|s|y|e)$/, "$1"); return w; };
const lt_stems = text => [...new Set((String(text).toLowerCase().match(/\p{L}{4,}/gu) || []).filter(w => !lt_DULL.has(w)).map(lt_stem))];
const lt_overlap = (a, b) => { const other = new Set(lt_stems(b)); return lt_stems(a).filter(w => other.has(w)).length; };

// Tidies whatever was typed: bullets, brackets, long dashes, doubled words, stray punctuation.
function lt_clean(value) {
  if (value === null || value === undefined || typeof value === "object") return "";
  let s = String(value).normalize("NFC").replace(/[\u0000-\u001f\u00a0\u2000-\u200f\u2028-\u202f\ufeff]+/g, " ").replace(/[\[\]{}<>|*_~`]+/g, " ").replace(/^[\s•·▪●◦‣>+\-–—.,;:]+/, "")
    .replace(/(\d)\s*[–—]\s*(\d)/g, "$1 to $2").replace(/\s*[–—―]+\s*|\s+-+\s+/g, ", ").replace(/\(\s*\)/g, "").replace(/\.{2,}|…/g, ".").replace(/([!?])[!?]+/g, "$1");
  s = s.replace(/\s+([,.;:!?])/g, "$1").replace(/([,;:])[,;:.]+/g, "$1").replace(/([,;])(?=\p{L})/gu, "$1 ").replace(/\s{2,}/g, " ").replace(/(^|[\s(])(\p{L}+)(?:\s+\2)+(?=$|[\s,.;:!?)])/giu, (m, a, w) => /^(had|that)$/i.test(w) ? m : a + w);
  if ((s.match(/"/g) || []).length % 2) s = s.replace(/"/g, "");
  if ((s.match(/\(/g) || []).length !== (s.match(/\)/g) || []).length) s = s.replace(/[()]/g, "");
  s = s.trim().replace(/[\s.,;:!?\-]+$/, "").trim();
  if (/^(undefined|null|nan|n\/?a|none|nil|tbc|tbd|false|true)?$/i.test(s) || !/[\p{L}\p{N}]/u.test(s)) return "";
  if (lt_words(s) > 2 && s === s.toUpperCase() && /[A-Z]{4}/.test(s)) s = s[0] + s.slice(1).toLowerCase();
  return s;
}
// A company keeps the full stop that belongs to it ("Inc.", "o.o."), and nobody's name or title is left in capitals.
const lt_firm = value => { const s = lt_clean(value); return s && /(?:\b(?:Inc|Ltd|Co|Corp|Bros|Pvt|Jr|Sr)|\p{L}\.\p{L})\.\s*$/u.test(String(value)) ? s + "." : s; };
const lt_calm = s => s && s === s.toUpperCase() && /\p{Lu}{4}/u.test(s) ? s.split(" ").map(w => /^(AND|OF|THE|FOR|IN|AT)$/.test(w) ? w.toLowerCase() : /^(HR|IT|UX|UI|QA|ICU|SEO|AI|ML|PR|PA|CNC)$/.test(w) ? w : w.toLowerCase().replace(/(^|['’-])\p{L}/gu, c => c.toUpperCase())).join(" ") : s;
const lt_ABBR = /(?:\b(?:St|Dr|Mr|Mrs|Ms|Prof|vs|approx|e\.g|i\.e|etc|No|Inc|Ltd|Co)|\b[A-Z])\.$/;
function lt_sentences(value) {
  const out = [];
  for (const bit of String(value ?? "").split(/\n+|(?<=[.!?;])\s+(?=[A-Z])/)) { if (out.length && lt_ABBR.test(out[out.length - 1].trim())) out[out.length - 1] += " " + bit; else out.push(bit); }
  return out.map(lt_clean).filter(Boolean);
}
// Shortens a very long line at a natural break.
function lt_trim(text, most = 26) {
  if (lt_words(text) <= most) return text;
  const cuts = [...text.matchAll(/(?:,|;|:|\s\()\s*|\s(?=(?:while|which|so that|by|through|using|including|resulting|with|and)\s)/g)].map(m => m.index).filter(i => lt_words(text.slice(0, i)) >= 7 && lt_words(text.slice(0, i)) <= most);
  const cut = cuts.length ? text.slice(0, cuts[cuts.length - 1]) : text.split(" ").slice(0, most).join(" ");
  return cut.replace(/[\s,;:(]+$/, "").replace(/\s+(?:and|or|the|a|an|to|of|for|in|on|at|with|by|from|as|that|which|my|our|their)$/i, "");
}
function lt_low(text) {
  const first = text.split(" ")[0], second = text.split(" ")[1] || "", bare = lt_bare(first);
  if (/^I(['’]|$)/.test(first) || /\d/.test(first) || /\p{Lu}.*\p{Lu}/u.test(first.replace(/-/g, "")) || lt_PROPER.has(bare) || lt_names.has(bare)) return text;
  if (/^\p{Lu}\p{Ll}/u.test(second) && !lt_kind(first).verb && !/^(the|a|an|my|our|no|all|every|each|some|most|more|night|new|many|few)$/.test(bare)) return text;
  return text[0].toLowerCase() + text.slice(1);
}
const lt_cap = text => text.replace(/^(["“(]?)(\p{Ll})/u, (m, q, c) => /^(["“(]?)i(OS|Pad|Phone)/.test(text) ? m : q + c.toUpperCase());
function lt_an(text) {
  const word = String(text).trim().split(/[\s,]/)[0].replace(/^["“(]/, "");
  if (/^\d/.test(word)) return /^(8|11(?!\d)|18(?!\d))/.test(word) ? "an" : "a";
  if (/^[A-Z][A-Z0-9&/+.]*$/.test(word) && word.length > 1 || /^[A-Z]-/.test(word)) return /^[AEFHILMNORSX]/.test(word) ? "an" : "a";
  if (/^(uni(?!n|m)|use|usa|usu|uti|eu|ewe|one\b|once|ux|ui\b|ukr)/i.test(word)) return "a";
  return /^(hour|honest|heir|honou?r)/i.test(word) || /^[aeiou]/i.test(word) ? "an" : "a";
}
function lt_kind(word) {
  const w = lt_bare(word);
  if (!w || lt_NOTVERB.has(w)) return {};
  if (lt_ADJ.has(w)) return { adj: true };
  if (lt_IRREG.has(w) || /ed$/.test(w) && w.length > 4) return { verb: "past" };
  if (lt_BASE.has(w)) return { verb: "base" };
  if (lt_THIRD[w]) return { verb: "third", base: lt_THIRD[w] };
  if (/ing$/.test(w) && w.length > 5 && !/^(during|morning|evening|nothing|something|everything|anything|spring|string)$/.test(w)) return { ing: true };
  return {};
}

/* ---------- runs ---------- */

const lt_mine = text => text ? { t: text, mine: true } : null;
// A sentence with something missing in it is no sentence: the result is null and it is left out.
function lt_t(strings, ...values) {
  const out = [];
  for (let i = 0; i < strings.length; i++) {
    if (strings[i]) out.push({ t: strings[i], mine: false });
    if (i === values.length) break;
    const v = values[i];
    if (v === null || v === undefined || v === "" || v === false || Array.isArray(v) && !v.length) return null;
    for (const run of Array.isArray(v) ? v : [v]) out.push(typeof run === "string" ? { t: run, mine: false } : run);
  }
  return out;
}
const lt_curl = text => String(text).replace(/(^|[\s(\[“])'(?=\S)/g, "$1‘").replace(/'/g, "’").replace(/(^|[\s(\[‘])"(?=\S)/g, "$1“").replace(/"/g, "”");
const lt_plainText = runs => runs.map(run => run.t).join("");
const lt_LONG = [[/\b(I)'m\b/g, "$1 am"], [/\b(I|[Yy]ou|[Ww]e|[Tt]hey)'ve\b/g, "$1 have"], [/\b(I|[Yy]ou|[Ww]e|[Tt]hey)'d\b/g, "$1 would"], [/\b(I|[Yy]ou|[Ww]e|[Tt]hey|[Ii]t)'ll\b/g, "$1 will"], [/\b([Yy]ou|[Ww]e|[Tt]hey)'re\b/g, "$1 are"], [/\b([Cc])an't\b/g, "$1annot"], [/\b([Ww])on't\b/g, "$1ill not"], [/n't\b/g, " not"], [/\b([Ii]t|[Tt]hat|[Tt]here|[Ww]hat|[Hh]ere)'s\b/g, "$1 is"]];
function lt_tidy(runs, formal) {
  const out = [];
  for (const run of runs) {
    let t = run.t; if (!t) continue;
    if (formal && !run.mine) for (const [from, to] of lt_LONG) t = t.replace(from, to);
    const last = out[out.length - 1];
    if (last && /\s$/.test(last.t)) t = t.replace(/^ +/, "");
    if (last && /\.$/.test(last.t)) t = t.replace(/^\./, "");
    if (last && last.mine === !!run.mine) last.t += t; else if (t) out.push({ t, mine: !!run.mine });
  }
  if (out.length) out[0].t = lt_cap(out[0].t);
  for (const run of out) run.t = lt_curl(run.t);
  return out;
}
function lt_list(items, word = "and") {
  const out = [];
  items.forEach((item, i) => { if (i) out.push({ t: i === items.length - 1 ? ` ${word} ` : ", ", mine: false }); out.push(item); });
  return out;
}

/* ---------- what the user entered ---------- */

const lt_MONTHS = "January February March April May June July August September October November December".split(" ");
const lt_NOW = /(?<!\p{L})(?:present|current(?:ly)?|now|today|ongoing|continuing|(?:to|till?|until)\s*date|heute|jetzt|laufend|aujourd['’]hui|présent|en cours|presente|actualidad|actualmente|attuale|oggi|atual|hoje|hoy|obecnie|heden)(?!\p{L})/iu;
const lt_TO = "(?<!\\p{L})(?:to|till?|until|bis)(?!\\p{L})", lt_RANGE = new RegExp(`^(.+?)\\s*(?:–|—|-|${lt_TO})\\s*((?:(?!19\\d\\d|20\\d\\d).)*)((?:19|20)\\d\\d)\\D*$`, "iu");
const lt_isNow = text => typeof isCurrent === "function" && !!isCurrent(text) || lt_NOW.test(text) || /\bonwards?\b/i.test(text) || new RegExp(`(?:[-–—]|${lt_TO})\\s*$`, "iu").test(text)
  || /^(?:since|from|seit|depuis|desde|ab)(?!\p{L})/iu.test(text) && (text.match(/\d{4}/g) || []).length === 1 && !new RegExp(`${lt_TO}|\\s[-–—]\\s*\\S`, "iu").test(text);
// now: still there. ended: an end date that has passed. Neither: nobody knows, so nothing is claimed.
function lt_when(when) {
  const text = String(when ?? "").trim(), years = (text.match(/(?<!\d)(?:19|20)\d\d(?!\d)/g) || []).map(Number), today = new Date(), year = today.getFullYear(), first = years[0] || 0;
  let now = !!text && lt_isNow(text), ended = false, end = "";
  const range = !now && text.match(lt_RANGE);
  if (range && /\p{L}{3}|\d{4}/u.test(range[1])) {
    const named = lt_MONTHS.findIndex(x => new RegExp(`(?<!\\p{L})${x.slice(0, 3)}`, "iu").test(range[2])) + 1, month = named || +(range[2].match(/(?<!\d)(0?[1-9]|1[0-2])[./-]\s*$/) || [])[1] || 0, at = +range[3];
    if (at > year || at === year && month > today.getMonth() + 1) now = true;
    else if (!(at === year && month === today.getMonth() + 1)) { ended = true; end = (month ? lt_MONTHS[month - 1] + " " : "") + at; }
  }
  return { now, ended, first, since: now && first && first <= year ? String(first) : "", last: ended ? years[years.length - 1] : 0, end };
}
const lt_plainTitle = value => String(value ?? "").replace(/\s*\((?:m|f|w|d|x|h)(?:\s*\/\s*(?:m|f|w|d|x|h))+\)/gi, "");
const lt_title = value => lt_trim(lt_clean(lt_plainTitle(value).replace(/\s+[-–—|]\s+.*$/, "").replace(/\([^)]*\)?/g, "")), 7);
// "a Senior Nurse", but "Head of Operations".
const lt_asTitle = (title, mine) => !title ? null : /^(head of\b|director\b|chief\b|c[a-z]o$|vice|vp\b|president|captain|chair|deputy head|acting|co-?founder|founder|owner|treasurer|secretary)/i.test(title) ? [{ t: title, mine }] : [{ t: lt_an(title) + " ", mine: false }, { t: title, mine }];
// "Learning designer" reads as "learning designer" in a sentence; "Head Chef" and "UX designer" stay.
const lt_role = role => role && !/\s\S*\p{Lu}/u.test(role) ? lt_low(role) : role;

// The kind of work a job title belongs to. A title that fits none says nothing.
const lt_FAMILIES = Object.entries({
  tech: "software|programmer|(?:web|app|mobile|java|javascript|python|php|react|node|salesforce|wordpress|game|full.?stack|back.?end|front.?end|android|ios|platform|cloud|devops|network|systems|security|site reliability|machine learning|ml|ai|data|qa|test|integration) (?:developer|engineer|architect|administrator|lead|tester)|developer|devops|full.?stack|back.?end|front.?end|cyber\\S*|penetration tester|engineering (?:lead|manager)|tech(?:nical)? lead|data (?:analyst|scientist|engineer|architect)|head of data|statistician|business intelligence|it support|sysadmin|help ?desk",
  design: "designer|ux|ui|illustrator|animator|art director|creative director", marketing: "marketing|marketer|seo|brand|content|copywriter|social media|communications|public relations|journalist|editor|writer",
  sales: "sales|business development|account (?:manager|executive)|partnerships|telecaller", support: "customer (?:service|support|success|experience)|call cent(?:re|er)|complaints",
  finance: "accountant|accounts|accounting|bookkeeper|finance|financial|auditor|tax|payroll|treasury|bank\\S*|credit|actuary|insurance|underwriter|economist",
  people: "hr|human resources|recruiter|recruitment|talent", health: "nurse|nursing|doctor|pharmac\\S*|physio\\S*|carer|caregiver|care assistant|healthcare|dentist|paramedic|therapist|radiograph\\S*|medical|clinical|midwife|matron|ward|surgeon",
  teaching: "teacher|teaching|tutor|lecturer|professor|school|principal|instructional|learning|academic|education|headteacher|trainer", kitchen: "café|cafe|coffee|chef|cook|kitchen|baker|barista|waiter|waitress|bartender|restaurant|hotel|catering|housekeep\\S*|front of house",
  stock: "warehouse|logistics|supply chain|driver|forklift|inventory|procurement|fleet|picker|packer", trades: "electrician|plumber|welder|carpenter|joiner|mechanic|maintenance|fitter|roofer|mason|painter|plasterer|gardener",
  shop: "retail|store|shop|cashier|merchandis\\S*", law: "lawyer|legal|solicitor|paralegal|counsel|barrister", building: "surveyor|construction|civil engineer|site engineer|site manager", office: "administrator|administrative|secretary|receptionist|office (?:manager|assistant)|executive assistant|clerk|data entry"
}).map(([id, words]) => [id, new RegExp(`(?<![\\p{L}])(?:${words})(?![\\p{L}])`, "iu")]);
const lt_family = text => lt_FAMILIES.filter(([, find]) => find.test(text || "")).map(([id]) => id);

// One line of a CV may be two sentences: "Rebuilt the booking screen. It opens in half the time." They stay together.
function lt_example(value, job) {
  const [text, ...rest] = lt_sentences(value);
  return text ? { text: lt_trim(text), rest: rest.slice(0, 2).map(t => lt_trim(t, 18)), job, hard: "", result: "" } : null;
}
const lt_rest = (item, f) => (item.rest || []).flatMap(text => {
  const said = lt_say({ text, job: item.job }, f), runs = said.pred ? [{ t: said.have ? "I’ve also " : "I also ", mine: false }, lt_mine(said.pred)] : said.loose ? [lt_mine(lt_cap(text))] : said.runs.map((run, i) => i ? run : { ...run, t: lt_cap(run.t) });
  return [{ t: " ", mine: false }, ...runs, { t: ".", mine: false }];
});
const lt_whole = item => [item.text, item.hard, item.result, ...(item.rest || [])].join(" ");
const lt_figures = text => new Set((text.match(/\d[\d.,]*\d|\d(?=%)/g) || []).filter(x => !/^(19|20)\d\d$/.test(x)));
// Do two notes tell the same piece of work? A shared figure and a shared word, or mostly the same words.
function lt_twins(a, b, strict) {
  const other = lt_figures(b), figure = [...lt_figures(a)].some(x => other.has(x)), n = Math.min(lt_stems(a).length, lt_stems(b).length), same = lt_overlap(a, b);
  return n > 0 && (strict ? n > 1 && same >= Math.max(2, n * (figure ? .6 : .8)) : figure && same > 0 || n > 1 && same >= Math.max(2, n * .6));
}
// A change that was measured, and not a headcount.
const lt_measured = item => { const t = lt_whole(item); return /\bfrom\b.{0,40}\d.{0,30}\bto\b.{0,20}\d|\b(?:doubl|tripl|halv)(?:e|ed|ing)\b|\b(?:by|in) half\b/i.test(t) || /\d/.test(t) && /\b(?:cut|reduc\w*|rais\w*|increas\w*|improv\w*|grew|grow\w*|fell|rose|drop\w*|down|up|faster|slower|quicker|shorter|fewer|less|more|sav\w*|lower\w*|shorten\w*|went)\b/i.test(t) && /\d[\d.,]*\s*(?:%|per ?cent|minutes?|mins?|hours?|days?|weeks?|seconds?|points?)|[£$€₹]\s?\d|\bto \d|\bby \d/i.test(t); };

function lt_facts(me, job) {
  me = me && typeof me === "object" ? me : {};
  // A job may be a row [company, title, ...]; an object with the same two names works too.
  const general = !job || typeof job !== "object"; job = general ? {} : Array.isArray(job) ? { company: job[0], title: job[1] } : job;
  const list = x => Array.isArray(x) ? x : x ? [x] : [];
  const f = { general, name: lt_calm(lt_clean(me.name)), email: String(me.email ?? "").trim(), phone: lt_clean(me.phone), city: lt_clean(me.city), country: lt_clean(me.country), role: lt_role(lt_title(me.role)), title: lt_title(job.title), company: lt_firm(job.company), whole: lt_clean(job.title) };
  if (/^\+/.test(String(me.phone ?? "").trim()) && f.phone) f.phone = "+" + f.phone;
  if (!/^\S+@\S+$/.test(f.email)) f.email = "";
  f.links = list(me.links).map(x => String(x && x.url || x || "").trim().replace(/^https?:\/\/(www\.)?/, "").replace(/\/$/, "")).filter(x => /^\S+\.\S+$/.test(x));
  // Their own job titles are used as they wrote them, all of the words.
  f.work = list(me.work).filter(w => w && typeof w === "object").map(w => ({ title: lt_trim(lt_calm(lt_clean(lt_plainTitle(w.title))), 14), company: lt_firm(w.company), when: lt_when(w.when), points: list(w.points).flatMap(x => String(x ?? "").split(/\n+/)).filter(x => lt_clean(x)) })).filter(w => w.title || w.company || w.points.length);
  // The job they are in comes first; if all have ended, the last to end does.
  f.work = f.work.map((w, i) => ({ w, i })).sort((a, b) => b.w.when.now - a.w.when.now || (f.work.every(x => x.when.ended) ? b.w.when.last - a.w.when.last : 0) || a.i - b.i).map(x => x.w);
  const seen = new Set();
  f.skills = list(me.skills).map(s => lt_clean(s && s.name || s)).filter(s => s && lt_words(s) <= 5 && !seen.has(s.toLowerCase()) && seen.add(s.toLowerCase()));
  f.gap = lt_sentences(me.gap).slice(0, 2).map(x => lt_trim(x, 30));
  f.start = lt_start(me.start);
  lt_names = new Set([f.name, f.city, f.country, f.company, ...f.work.map(w => w.company)].flatMap(x => x.split(/\s+/)).filter(w => /^\p{Lu}/u.test(w)).map(lt_bare).filter(w => w.length > 2 && !/^(the|and|for|house|school|hospital|kitchen|centre|center|group|studio|night|care)$/.test(w)));

  f.items = [];
  let work = [];
  f.work.forEach((w, job) => w.points.forEach(text => { const item = lt_example(text, job); if (item && !work.some(x => lt_twins(lt_whole(x), lt_whole(item), true))) work.push(item); }));
  for (const s of list(me.stories)) {
    if (!s || typeof s !== "object") continue;
    const did = lt_example(s.did, -1), item = { text: did ? did.text : "", rest: did ? did.rest : [], hard: lt_trim(lt_sentences(s.hard)[0] || ""), result: lt_trim(lt_sentences(s.result)[0] || ""), job: -1, story: true };
    if (!item.text) { if (!item.result) continue; item.text = item.result; item.result = ""; }
    if (f.items.some(x => lt_twins(lt_whole(x), lt_whole(item), true))) continue;
    // The same piece of work as a line of the CV: told once, with the place it happened.
    const same = work.filter(p => lt_twins(lt_whole(p), lt_whole(item))), twin = same[0];
    if (twin) {
      work = work.filter(p => !same.includes(p)); item.job = twin.job;
      if (!lt_say(twin, f).loose && (lt_say({ ...item, job: -1 }, f).loose || lt_measured(twin) && !lt_measured(item))) { const told = lt_figures(lt_whole(twin)); item.text = twin.text; item.rest = twin.rest; if ([...lt_figures(item.result)].some(x => told.has(x))) item.result = ""; }
    }
    f.items.push(item);
  }
  f.items.push(...work);
  const aim = f.title + " " + f.role;
  for (const item of f.items) item.score = (lt_measured(item) ? 4 : /\d/.test(lt_whole(item)) ? 1 : 0) + (item.result ? 3 : item.story ? 1 : 0) + Math.min(2, lt_overlap(aim, item.text)) + (item.job === 0 ? 1 : 0) + (lt_say(item, f).loose ? 0 : 2);
  f.items = f.items.map((item, i) => ({ item, i })).sort((a, b) => b.item.score - a.item.score || a.i - b.i).map(x => x.item);

  const T = f.title && { t: f.title, mine: false }, R = f.role && { t: f.role, mine: true }, C = f.company && { t: f.company, mine: false };
  const suffix = T && /\b(role|job|position|post)$/i.test(f.title) ? [] : [{ t: " role", mine: false }];
  f.has = !!C; f.C = C || "your company";
  f.shortX = T && f.title.includes(",") ? lt_t`the role of ${T}` : T ? [...lt_t`the ${T}`, ...suffix] : R ? lt_t`the ${R} role` : lt_t`the role`;
  f.X = T ? [...f.shortX, ...(C ? lt_t` at ${C}` : [])] : R ? (C ? lt_t`${lt_an(f.role)} ${R} role at ${C}` : lt_t`${lt_an(f.role)} ${R} role`) : C ? lt_t`a role at ${C}` : lt_t`a role on your team`;
  f.A = T ? lt_asTitle(f.title, false) : R ? lt_asTitle(f.role, true) : null;
  return f;
}
function lt_start(value) {
  const iso = String(value ?? "").trim().match(/^(\d{4})-(\d\d)-(\d\d)/);
  if (iso && lt_MONTHS[+iso[2] - 1]) return { t: `on ${+iso[3]} ${lt_MONTHS[+iso[2] - 1]} ${iso[1]}` };
  let s = lt_clean(value).replace(/^(?:i can start|can start|available|starting|start)\s+(?:from\s+)?/i, ""); if (!s) return null;
  if (/^(immediate|now|asap|as soon as|straight|right away|at once|any ?time|today)/i.test(s)) return { t: "straight away" };
  if (/^(soon|as agreed|whenever)$/i.test(s)) return { t: s.toLowerCase() };
  const notice = s.match(/^(.*?)(?:['’]s?)?\s*notice(?: period)?(?: of (.*))?$/i);
  if (notice) { const n = (notice[2] || notice[1]).replace(/^(?:my|a|an|with|i have|after|on)\s+/i, "").trim(); return n ? { t: lt_low(n), notice: true } : null; }
  if (/^\d{1,2}(?:st|nd|rd|th)?\s+\p{L}{3}/u.test(s) && lt_MONTHS.some(m => new RegExp(`^\\d+\\w*\\s+${m.slice(0, 3)}`, "i").test(s))) return { t: "on " + s };
  if (/^(?:\d+|a|one|two|three|four|six|eight)\s+(?:\w+\s+)?(day|week|month)/i.test(s)) return { t: "in " + lt_low(s) };
  if (lt_MONTHS.some(m => new RegExp(`^${m.slice(0, 3)}`, "i").test(s))) return { t: (/^\p{L}+\s+\d{1,2}(?!\d)/u.test(s) ? "on " : "in ") + s };
  if (/^(in|on|from|after|by|within|next|once|when|early|mid|late)\b/i.test(s)) return { t: (/^(early|mid|late)/i.test(s) ? "in " : "") + lt_low(s) };
  return { t: s, odd: true };
}

/* ---------- turning CV lines into sentences ---------- */

// Words that are as often a thing as an act: "Report on stock" is an act, "Report writing" is a thing.
const lt_EITHER = /^(work|support|design|research|study|report|record|order|plan|stock|test|care|program|programme|model|process|cover|book|change|form|file|control|review|audit|project|store|start|set|cut|lead|pack|pick|load|count|log|issue|sign|call|contact|transport|wash|pitch|respond|reply)$/;
const lt_BEFORE = /^(a|an|the|with|on|all|our|my|to|for|closely|daily|weekly|new|every|each|\d.*)$/;
const lt_isAct = (w, next, text = "") => !lt_EITHER.test(w) || (text.match(/\band \p{L}+/gu) || []).some(x => { const v = x.slice(4); return lt_kind(v).verb === "base" && !lt_EITHER.test(v); }) || w === "order" && /^(stock|food|equipment)$/.test(next) || lt_BEFORE.test(next) || w === "lead" && /^team|[^s]s$/.test(next) || /^(process|plan|review|order|record|audit|control|cover)$/.test(w) && /[^s]s$/.test(next) && !/^(forms|levels|results|systems|plans|points|notes|books|reports|sales)$/.test(next);
const lt_JOINS = /^(of|for|at|on|to|in|with|from|by|and|or|as|about|across|within|during|under|over|is|are|was|were|has|have)$/, lt_NOUNISH = /^(a|an|the|all|our|my|their|new|each|every|other|more|\d.*|\p{L}+(?:al|ic|ive|ous|tion|ment|ness|ity|ing|ful|ary))$/u;
// Puts "plan lessons and mark work" into another form, every verb of it. null: it is not clear which words are the verbs.
function lt_shift(text, from, how) {
  const words = text.split(" "); let chain = true, sure = true;
  const out = words.map((word, i) => {
    const [, a, core, z] = word.match(/^([^\p{L}]*)([\p{L}-]*)(.*)$/su), w = core.toLowerCase(), kind = lt_kind(w), base = from === "third" ? kind.base : w, prev = words[i - 1] || "", next = lt_bare(words[i + 1]);
    if (/^(and|or|&)$/.test(w || word)) return word;
    if (i && !/^(and|or|&)$/.test(prev) && !/,$/.test(prev)) { chain = false; return word; }
    if (kind.verb !== from) {
      // A word we don't know, in the place of a verb ("and pay suppliers"): in the plain form it could be either.
      if (i && w && next && !z && !kind.verb && !lt_NOUNISH.test(w) && !lt_JOINS.test(next)) { if (from === "base") sure = false; else if (/[^s]s$/.test(w)) return a + how(w.replace(/ies$/, "y").replace(/(x|ch|sh|ss)es$/, "$1").replace(/([^s])s$/, "$1")) + z; }
      chain = false; return word;
    }
    if (i && !chain) {
      const strong = /^(liaise|assist|communicate|collaborate|participate|contribute|respond)$/.test(base) || /^(work with|report to|report on|care for|look after)$/.test(base + " " + next);
      if (!strong) { if (!next || z || lt_JOINS.test(next)) return word; if (from === "base" && lt_EITHER.test(w) && !lt_BEFORE.test(next)) { sure = false; return word; } }
    }
    return a + how(base) + z;
  });
  return sure ? out.join(" ") : null;
}
// "Wrote the billing service" becomes "I wrote the billing service". loose: no verb to build on. clause: a sentence already.
function lt_say(item, f, lead = null) {
  const text = item.text, first = text.split(" ")[0], rest = text.slice(first.length), next = lt_bare(rest.trim().split(" ")[0]), w = lt_bare(first), job = item.job >= 0 ? f.work[item.job] : null;
  // A job whose dates are unclear gets "I've ...", which is true either way.
  const state = !job || job.when.ended ? "past" : job.when.now ? "now" : "have", be = { now: "I'm ", past: "I was ", have: "I've been " }[state];
  const own = lt_mine, start = lead ? (Array.isArray(lead) ? lead : [{ t: lead, mine: false }]) : [];
  const out = (before, t, extra = {}) => ({ runs: [...start, ...(before ? [{ t: before, mine: false }] : []), own(t)], pred: before === "I " || before === "I've " ? t : "", have: before === "I've ", ...extra });
  if (/^(I|I['’]\w+|My|We|Our|We['’]\w+)$/.test(first)) return out("", /^I/.test(first) || !start.length ? text : text[0].toLowerCase() + text.slice(1));
  if (first === "i") return out("", "I" + rest);
  if (/^(successfully|single-?handedly|personally|jointly|also|quickly|regularly|consistently|independently|actively|effectively|directly|initially)$/.test(w) && rest.trim()) {
    const inner = lt_say({ ...item, text: lt_cap(rest.trim()) }, f, lead);
    if (inner.pred) return /^(successfully|effectively|also|actively)$/.test(w) ? inner : out(inner.have ? "I've " : "I ", w + " " + inner.pred, { tense: inner.tense });
  }
  if (/^co-?ordinated|^co-?founded|^co-?wrote|^co-?led/.test(w)) return out("I ", lt_low(text), { tense: "past" });
  const kind = lt_kind(first);
  // "Picking accuracy went from 97% to 99%" stands as it is.
  if (kind.verb !== "past" && !kind.adj && !(kind.verb && (lt_BEFORE.test(next) || kind.verb === "base" && !lt_EITHER.test(w))) && lt_clause(text)) return { runs: start.length ? [...start, ...lt_inside(text)] : [own(lt_cap(text))], pred: "", clause: true, flat: true };
  const noun = /^(member|volunteer|mentor|tutor|intern|coach|assistant|organiser|organizer|editor|representative|ambassador|governor|trustee)$/.test(w), chief = /^(head|captain|president|treasurer|secretary|chair|founder|director|manager|supervisor|lead)$/.test(w);
  if ((noun || chief) && (/^(of|for|at|on|to|in)$/.test(next) || !next) || /^(team|shift) lead(er)?\b/i.test(text)) return out(be + (noun || /^(team|shift)$/.test(w) ? lt_an(text) + " " : ""), lt_low(text), { flat: true });
  if (kind.adj) return out(/^(responsible|accountable)$/.test(w) ? be : "I'm ", lt_low(text), { flat: true });
  if (/^(awarded|promoted|nominated|selected|elected|invited|chosen|recognised|recognized|named|appointed|commended|seconded|shortlisted)$/.test(w) && (w === "awarded" ? !/\bto\b/.test(text) : /^(to|for|as|by|from|within|after|twice|one|employee|best|top|student|head|into|onto|)$/.test(next))) return out("I was ", lt_low(text), { flat: true });
  if (/^(laid off|made redundant|let go|furloughed|signed off|diagnosed|injured|hospitalised|on)\b/i.test(text)) return out("I was ", lt_low(text), { flat: true });
  if (kind.verb === "past") return out("I ", first.toLowerCase() + rest, { tense: "past" });
  if (kind.verb === "base" && lt_isAct(w, next, text) || kind.verb === "third" && !/^(of|for|from|and|in|at)$/.test(next)) {
    const low = first.toLowerCase() + rest;
    if (state === "now") return out("I ", kind.verb === "base" ? low : lt_shift(low, "third", v => v) || kind.base + rest, { tense: "now" });
    const told = lt_shift(low, kind.verb, v => lt_past(v, state === "have"));
    if (told) return out(state === "have" ? "I've " : "I ", told, { tense: state });
    return out(state === "have" ? "my job has been to " : "my job was to ", low, { flat: true });
  }
  const includes = { now: "my work includes ", past: "my work included ", have: "my work has included " }[state];
  if (kind.ing && (!/^(training|building|marketing|engineering|pricing|onboarding|nursing|catering|accounting|picking|packing|booking|meeting|learning|parking|housing|banking|clothing|fundraising)$/.test(w) || lt_BEFORE.test(next) || /^(and|up|of|in)$/.test(next))) return out(includes, lt_low(text), { flat: true });
  if (job && !kind.ing && /[^s]s$/.test(w) && w.length > 4 && !/^(various|business|always|campus|series|sales|sports|operations|previous|serious|analysis)$/.test(w)) return out(includes, lt_low(text), { flat: true });
  // A note without a verb is given as a note, and never as coming from a CV if it was typed as a story.
  const low = own(lt_low(text)), said = start.length ? lt_plainText(start) : "";
  if (job && job.company) return { runs: [...(start.length ? lt_t`From my work at ${own(job.company)}: ` : lt_t`My work at ${own(job.company)}: `), low], pred: "", loose: true };
  return { runs: [...(/: $/.test(said) ? start : item.story || !job ? lt_t`One piece of work: ` : lt_t`From my CV: `), low], pred: "", loose: true };
}
const lt_end = said => said ? [...said.runs, { t: ".", mine: false }] : null;
// Does this read as a clause of its own ("the night staff had no time") or as a thing ("no budget")?
function lt_clause(text) {
  const words = text.split(/\s+/), w = words.map(lt_bare);
  if (/^(i|we|he|she|they|it|nobody|everyone|everybody|there|someone)$/.test(w[0]) && w.length > 1) return true;
  for (let i = 1; i < w.length; i++) {
    if (/^(that|which|who|where|when|because|if|how|what)$/.test(w[i]) || /[,;:]$/.test(words[i - 1])) return false;
    if (/^(is|are|was|were|has|have|had|did|does|do|could|can|would|will|won't|didn't|wasn't|weren't|couldn't|hadn't|don't|doesn't|isn't|aren't|can't|wouldn't|went|fell|rose|grew|dropped|came|got|took|became|stayed|kept|said|wanted|needed|knew|thought|believed|stopped|started|expected|refused|disagreed|changed|passed|doubled|tripled|halved|finished|opened|ran|left|made|gave|saw|used|cancelled|canceled)$/.test(w[i].replace("’", "'")) && !/^(a|an|the|no|our|their|its|his|her|my|more|fewer|less|than|to|of|and|by|for|with)$/.test(w[i - 1])) return true;
    // "The partners now use it", "owners rarely called", "the devices sent three formats".
    if (/^(now|always|often|never|rarely|still|usually|sometimes)$/.test(w[i - 1]) && i > 1 && lt_kind(w[i]).verb) return true;
    if (/^(sent|caught|held|paid|lost|found|felt|told|met|broke|brought|bought|sold|spent|taught)$/.test(w[i]) && !/^(by|for|with|from|in|on|at|to|)$/.test(w[i + 1] || "") && !/^(a|an|the|and)$/.test(w[i - 1])) return true;
    if (/^(use|need|want|come|get)$/.test(w[i]) && /[^s]s$/.test(w[i - 1]) && w[i + 1]) return true;
    if (/ed$/.test(w[i]) && w[i].length > 4 && !lt_NOTVERB.has(w[i]) && /^(by|to|from|in|on|within|for|a|the|their|our|its|over|after|down|up|when|it|them|us|every|each|)$/.test(w[i + 1] || "") && !/^(a|an|the|no|our|and|more|fewer|less|than|of|for|with)$/.test(w[i - 1])) return true;
  }
  return false;
}
// "Pass rate rose" needs an article in the middle of a sentence; "Attendance doubled" does not.
const lt_THING = /^(queue|team|till|rota|backlog|system|kitchen|ward|school|shop|office|manager|boss|owner|client|customer|supplier|landlord|budget|deadline|website|server|machine|oven|van)$/;
const lt_inside = text => { const w = text.split(" "); return lt_clause(text) && lt_THING.test(lt_bare(w[0])) && (lt_kind(w[1]).verb || /^(is|was|has|had|did|could|would)$/i.test(w[1])) ? [{ t: "the ", mine: false }, lt_mine(lt_low(text))] : lt_clause(text) && !/^(the|a|an|our|my|their|no|each|every|one|all)$/i.test(w[0]) && !/\d/.test(w[0]) && /^(rate|score|number|average|wait|bill|total|queue|process|system|team|time|cost|level|backlog|shop|school|kitchen|ward|office)$/.test(lt_bare(w[1])) && lt_clause("the " + w.slice(1, 3).join(" ")) ? [{ t: "the ", mine: false }, lt_mine(lt_low(text))] : [lt_mine(lt_low(text))]; };
function lt_hard(text, f, formal) {
  if (!text) return [];
  const first = text.split(" ")[0], w = lt_bare(first), low = lt_inside(text), kind = lt_kind(first);
  if (w === "to") return [lt_t`The hard part was ${low}.`];
  // "Could not stop payments", "had no budget": the person is left out, so they are put back.
  if (/^(could|couldn['’]t|cannot|can['’]t|had|did|didn['’]t|was|wasn['’]t)$/i.test(first)) return formal ? [lt_t`The main difficulty was that I ${lt_mine(lt_low(text))}.`] : [lt_t`What made it hard was that I ${lt_mine(lt_low(text))}.`, lt_t`The difficulty was that I ${lt_mine(lt_low(text))}.`];
  if (lt_clause(text) && /^it (was|is)\b|\b(hard|difficult|tricky)\b/i.test(text)) return [[lt_mine(lt_cap(text)), { t: ".", mine: false }]];
  if (lt_clause(text)) return formal ? [lt_t`The main difficulty was that ${low}.`, lt_t`What made it difficult was that ${low}.`] : [lt_t`What made it hard was that ${low}.`, lt_t`The difficulty was that ${low}.`];
  if (kind.ing) return [lt_t`The hard part was ${low}.`, lt_t`What made it difficult was ${low}.`];
  if (kind.verb) { const said = lt_say({ text, job: -1 }, f, "To get there, "); if (!said.loose) return [lt_end(said)]; }
  if (/^(a|an|the|our|my|their|having)$/.test(w)) return [lt_t`The hard part was ${low}.`, lt_t`The difficulty was ${low}.`];
  return [lt_t`The hard part: ${low}.`, lt_t`The difficulty: ${low}.`];
}
// The end of a story, as a sentence of its own, and as something that can follow "and".
function lt_result(text, f, formal) {
  if (!text) return { v: [], tail: null };
  const first = text.split(" ")[0], w = lt_bare(first), low = lt_inside(text), kind = lt_kind(first);
  if (/^(went|dropped|fell|rose|grew|stayed|became|lasted|doubled|tripled|halved|increased|decreased|improved)$/.test(w) && /^(from|by|to|in|on|at|for|within|)$/.test(lt_bare(text.split(" ")[1] || ""))) return { v: [lt_t`It ${low}.`], tail: lt_t`, and it ${low}` };
  if (/^(i|we|nobody|everyone|everybody)$/.test(w) && lt_words(text) > 1 && !/\bnow\b/i.test(text)) return { v: [lt_t`In the end, ${low}.`], tail: lt_t`, and ${low}` };
  if (kind.verb !== "past" && lt_clause(text) && /\bnow\b/i.test(text)) return { v: [[lt_mine(lt_cap(text)), { t: ".", mine: false }]], tail: lt_t`, and ${low}` };
  if (kind.verb !== "past" && lt_clause(text)) return { v: formal ? [lt_t`As a result, ${low}.`, lt_t`By the end, ${low}.`] : [lt_t`By the end, ${low}.`, lt_t`In the end, ${low}.`], tail: lt_t`, and ${low}` };
  if (kind.verb === "past") { const said = lt_say({ text, job: -1 }, f, "In the end, "); if (!said.loose && !said.clause) return { v: [lt_end(said)], tail: said.tense === "past" ? lt_t` and ${lt_mine(said.pred)}` : null }; }
  if (/^(a|an|the|our|my|their)$/.test(w)) return { v: formal ? [lt_t`The outcome was ${low}.`, lt_t`The result was ${low}.`] : [lt_t`The result was ${low}.`, lt_t`What came out of it was ${low}.`], tail: null };
  return { v: formal ? [lt_t`The outcome: ${low}.`, lt_t`The result: ${low}.`] : [lt_t`The result: ${low}.`, lt_t`How it ended: ${low}.`], tail: null };
}
const lt_lead = (item, f, first) => {
  const w = item.job >= 0 ? f.work[item.job] : null, main = f.work[0];
  if (!w || !w.company) return w && w.title && first ? [lt_t`As ${lt_asTitle(w.title, true)}, `] : [null];
  const at = lt_mine(w.company), out = [lt_t`At ${at}, `];
  if (item.job > 0 && w.when.ended && (main.when.now || main.when.last > w.when.last)) out.unshift(lt_t`Earlier, at ${at}, `);
  if (w.title && first) out.push(lt_t`As ${lt_asTitle(w.title, true)} at ${at}, `);
  return out;
};
// "As a nurse at X, my work included" hangs loose, so "As ..." is only used before "I".
const lt_said = (item, f, leads, tail = null) => {
  const out = leads.map(lead => { const said = lt_say(item, f, lead); return Array.isArray(lead) && /^As /.test(lead[0].t) && !said.pred && !said.loose ? null : [...said.runs, ...(tail && !said.loose ? tail : []), { t: ".", mine: false }, ...lt_rest(item, f)]; }).filter(Boolean);
  return out.length || !leads.length ? out : lt_said(item, f, [null], tail);
};

/* ---------- choosing sentences ---------- */

const lt_escape = text => text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
function lt_avoider(avoid) {
  const words = (Array.isArray(avoid) ? avoid : String(avoid || "").split(/[,;\n]/)).map(x => String(x ?? "").trim().toLowerCase()).filter(Boolean);
  if (!words.length) return () => true;
  const find = new RegExp(`(?<![\\p{L}\\p{N}])(?:${words.map(w => lt_escape(w).replace(/['’]/g, "['’]").replace(/\s+/g, "\\s+")).join("|")})(?:s|es)?(?![\\p{L}\\p{N}])`, "iu");
  return runs => !find.test(runs.map(run => run.mine ? " \u0001 " : run.t).join(""));
}
const lt_heads = text => text.split(/(?<=[.!?:])\s+/).map(s => (s.match(/[\p{L}\p{N}'’]+/gu) || []).slice(0, 2).join(" ").toLowerCase()).filter(Boolean);

// Picks sentences up to a target. need: must be there. pri: lower comes first. after: only with that one.
// tight: the same thing in fewer words, for when there is no room.
function lt_pick(units, target, ok, { size = lt_words, formal = false, hard = 0 } = {}) {
  let list = units.filter(Boolean).map(u => { const v = u.v.filter(Boolean).map(runs => u.custom ? runs : lt_tidy(runs, formal)), good = u.custom ? v : v.filter(ok), spare = good.length || !u.spare ? [] : u.spare.filter(Boolean).map(runs => lt_tidy(runs, formal)).filter(ok); return { u, v: good.length ? good : spare.slice(0, 1), at: 0 }; });
  for (let again = true; again;) { const left = new Set(list.filter(x => x.v.length).map(x => x.u)), next = list.filter(x => x.v.length && (!x.u.after || left.has(x.u.after))); again = next.length !== list.length; list = next; }
  const len = x => size(lt_plainText(x.v[x.at])) + (size === lt_words ? 0 : 1);
  const chosen = new Set(list.filter(x => x.u.need)), sum = () => [...chosen].reduce((n, x) => n + len(x), 0), has = u => [...chosen].some(x => x.u === u);
  const shortest = x => x.v.reduce((best, v, i) => size(lt_plainText(v)) < size(lt_plainText(x.v[best])) ? i : best, 0);
  const rest = list.filter(x => !x.u.need).sort((a, b) => a.u.pri - b.u.pri);
  if (sum() > target) for (const x of [...chosen].sort((a, b) => len(b) - len(a))) { if (sum() <= target) break; x.at = shortest(x); x.fixed = true; }
  if (sum() > target) for (const x of [...chosen].sort((a, b) => len(b) - len(a))) { if (sum() <= target) break; const tight = (x.u.tight || []).filter(Boolean).map(runs => lt_tidy(runs, formal)).filter(ok)[0]; if (tight && size(lt_plainText(tight)) < size(lt_plainText(x.v[x.at]))) { x.v = [tight]; x.at = 0; x.fixed = true; } }
  for (const most of hard ? [hard] : [target * 1.03, target * 1.12]) for (const x of rest) { if (hard) { const room = hard - sum(), i = x.v.findIndex(v => size(lt_plainText(v)) + 1 <= room); if (i >= 0) { x.at = i; x.fixed = true; } } if (!chosen.has(x) && sum() < (hard || target * .97) && sum() + len(x) <= most && (!x.u.after || has(x.u.after))) chosen.add(x); }
  const order = list.filter(x => chosen.has(x));
  // Vary how sentences begin, without going far over.
  const used = new Map(); let last = "";
  for (const x of order) {
    const cost = i => { const heads = lt_heads(lt_plainText(x.v[i])); let n = i * .3, before = last; for (const h of heads) { const w = h.split(" ")[0]; if (w === before) n += 4; n += (used.get(h) || 0) * 3; before = w; } return n + Math.max(0, size(lt_plainText(x.v[i])) - len(x)) * (hard ? 9 : .15); };
    if (!x.fixed) x.at = x.v.reduce((best, v, i) => cost(i) < cost(best) ? i : best, 0);
    for (const h of lt_heads(lt_plainText(x.v[x.at]))) { used.set(h, (used.get(h) || 0) + 1); last = h.split(" ")[0]; }
  }
  return order.map(x => ({ u: x.u, runs: x.v[x.at] }));
}

/* ---------- the letter ---------- */

const lt_AIM = { short: 90, medium: 170, full: 260 };
const lt_by = (tone, table) => table[tone] || table.plain;
const lt_spare = table => Object.values(table).flat();

const lt_TEXT = {
  straight: f => ({
    plain: [lt_t`I'd like to apply for ${f.X}.`, lt_t`Please consider me for ${f.X}.`],
    warm: [lt_t`I'd be glad to be considered for ${f.X}.`],
    confident: [lt_t`I'm applying for ${f.X}, and I'd like to show you what I'd bring to it.`],
    formal: [lt_t`Please accept this letter as my application for ${f.X}.`, lt_t`I wish to be considered for ${f.X}.`],
    friendly: [f.title && lt_t`You're looking for ${f.A}${f.has ? lt_t` at ${f.C}` : " to join you"}, and I'd like to put my name forward.`, lt_t`I'd like to put my name forward for ${f.X}.`],
    bold: [f.title && lt_t`You need ${f.A}${f.has ? lt_t` at ${f.C}` : " on the team"}. I'd like it to be me.`, lt_t`I want ${f.X}, and I'd like a chance to earn it.`] }),
  email: f => ({
    plain: [lt_t`A short note about ${f.X}: I'd like to be considered.`],
    warm: [lt_t`A quick hello about ${f.X}, which I'd be glad to be considered for.`],
    confident: [lt_t`The short version: I'd like ${f.X}, and I can show you why.`],
    formal: [lt_t`I would like to be considered for ${f.X}, and set out the main points here.`],
    friendly: [lt_t`Quick note about ${f.X}: I'd like to put my name forward.`],
    bold: [lt_t`Here's why we should talk about ${f.X}.`] }),
  link: f => ({
    plain: [lt_t`I'd like to do more of that kind of work, in ${f.X}.`, lt_t`That's the kind of work I'd like to do in ${f.X}.`],
    warm: [lt_t`I'd be glad to bring the same care to ${f.X}.`],
    confident: [lt_t`That's the standard I'd bring to ${f.X}.`],
    formal: [lt_t`I would bring the same approach to ${f.X}, for which I am applying.`],
    friendly: [lt_t`I'd like to do that sort of thing with you, in ${f.X}.`],
    bold: [lt_t`Now I want to do it for you, in ${f.X}.`] }),
  linkEmail: f => ({
    plain: [lt_t`That's my short case for ${f.X}.`],
    warm: [lt_t`It's also why I'm sending this quick note about ${f.X}.`],
    confident: [lt_t`Short version: that's what I'd bring to ${f.X}.`],
    formal: [lt_t`On that basis, I would like to be considered for ${f.X}.`],
    friendly: [lt_t`That's the quick pitch, and the job I'm after is ${f.X}.`],
    bold: [lt_t`That's the pitch. The job I want is ${f.X}.`] }),
  problem: hard => ({
    plain: [lt_t`Here's a problem you may recognise: ${hard}.`],
    warm: [lt_t`I wonder if this sounds familiar: ${hard}.`],
    confident: [lt_t`Here's a problem I've had to work through: ${hard}.`],
    formal: [lt_t`One difficulty that you may recognise is this: ${hard}.`],
    friendly: [lt_t`Tell me if this sounds familiar: ${hard}.`],
    bold: [lt_t`You've probably met this one: ${hard}.`] }),
  faced: { plain: "Faced with that, ", warm: "When it happened to us, ", confident: "Faced with that, ", formal: "In response, ", friendly: "So here's what I did: ", bold: "So " },
  intro: {
    plain: [lt_t`I'll start with one piece of work.`],
    warm: [lt_t`I'd like to begin with a story and not a list.`],
    confident: [lt_t`One piece of work says more about me than a list would.`],
    formal: [lt_t`Allow me to begin with an example from my own work.`],
    friendly: [lt_t`Can I start with a story?`],
    bold: [lt_t`No adjectives, just something I did.`] },
  referred: (f, who) => ({
    plain: [lt_t`${who} suggested that I apply for ${f.X}.`],
    warm: [lt_t`${who} told me about ${f.X} and suggested that I write to you.`],
    confident: [lt_t`${who} thought you should hear from me about ${f.X}.`],
    formal: [lt_t`I am applying for ${f.X} at the suggestion of ${who}.`],
    friendly: [lt_t`${who} pointed me your way about ${f.X}.`],
    bold: [lt_t`${who} said we should talk about ${f.X}. So here I am.`] }),
  one: { plain: "One example: ", warm: "One piece of work I'd like to tell you about: ", confident: "Take one example: ", formal: "By way of example, ", friendly: "Here's an example: ", bold: "Proof beats promises: " },
  two: { plain: "A second example: ", warm: "There's another I'd like to mention: ", confident: "It wasn't a one-off: ", formal: "To give a further example, ", friendly: "And here's another: ", bold: "Another one: " },
  bullets: {
    plain: [lt_t`Here's some of my work:`], warm: [lt_t`A few things from my work that I'd like you to see:`], confident: [lt_t`Work I can point to:`],
    formal: [lt_t`Selected examples of my work:`], friendly: [lt_t`A few things from my work so far:`], bold: [lt_t`The evidence:`] },
  skills: list => ({
    plain: [lt_t`The skills I'd bring are ${list}.`],
    warm: [lt_t`Alongside that, I'd bring ${list}.`, lt_t`You'd also have my help with ${list}.`],
    confident: [lt_t`You'd be getting ${list}.`],
    formal: [lt_t`My skills include ${list}.`],
    friendly: [lt_t`On the practical side, I can offer ${list}.`],
    bold: [lt_t`What you'd get: ${list}.`] }),
  close: {
    plain: [lt_t`If this looks useful, I'd be glad to talk it through.`],
    warm: [lt_t`Thank you for reading this. It would be a pleasure to meet you and hear more about the team.`],
    confident: [lt_t`Let's talk about where I could help first.`],
    formal: [lt_t`Thank you for considering my application. I would welcome the opportunity to discuss it with you.`],
    friendly: [lt_t`If you'd like a chat, just say when and I'll make it work.`],
    bold: [lt_t`If that sounds useful, let's talk.`] },
  closeEmail: {
    plain: [lt_t`A one-line reply is enough, and I can work around your diary.`],
    warm: [lt_t`Even a one-line reply would be welcome, and thank you for reading.`],
    confident: [lt_t`Send me a time that suits you and I'll be there.`],
    formal: [lt_t`A brief reply would be most welcome. Thank you for your time.`],
    friendly: [lt_t`If a quick chat suits you, name a time and I'll make it work.`],
    bold: [lt_t`Pick a time. I'll be there.`] },
  closeMore: {
    plain: [lt_t`My CV covers the rest, and I can send anything else you need.`],
    warm: [lt_t`My CV covers the rest, and please do ask if anything in it is unclear.`],
    confident: [lt_t`There's more on my CV, and I can go into any of it.`],
    formal: [lt_t`My CV sets out the remaining details, and I can supply any further information on request.`],
    friendly: [lt_t`My CV has the rest, and I'm happy to answer anything about it.`],
    bold: [lt_t`The rest is on my CV.`] },
  closeThanks: {
    plain: [lt_t`Thank you for taking the time to read this.`], warm: [lt_t`Please get in touch in whatever way is easiest for you.`], confident: [lt_t`Thank you for reading this far.`],
    formal: [lt_t`Please contact me in whatever way is most convenient.`], friendly: [lt_t`Thanks for reading all of this.`], bold: [lt_t`Thanks for reading to the end.`] }
};
// For a short letter with many parts in it.
const lt_TIGHT = {
  straight: f => ({ plain: [lt_t`Please consider me for ${f.shortX}.`], warm: [lt_t`I'd be glad to be considered for ${f.shortX}.`], confident: [lt_t`I'm applying for ${f.shortX}, and I can do it well.`], formal: [lt_t`I wish to be considered for ${f.shortX}.`], friendly: [lt_t`I'd like to put my name forward for ${f.shortX}.`], bold: [f.A && lt_t`You need ${f.A}. Consider me.`, lt_t`Consider me for ${f.shortX}.`] }),
  link: f => ({ plain: [lt_t`I'd like to do that in ${f.shortX}.`], warm: [lt_t`I'd be glad to do the same in ${f.shortX}.`], confident: [lt_t`I'd bring that to ${f.shortX}.`], formal: [lt_t`I would bring the same to ${f.shortX}.`], friendly: [lt_t`I'd like to do that with you, in ${f.shortX}.`], bold: [lt_t`I want ${f.shortX} next.`] }),
  intro: { plain: [lt_t`One piece of work first.`], warm: [lt_t`A story first.`], confident: [lt_t`This says it best.`], formal: [lt_t`An example first.`], friendly: [lt_t`Story first.`], bold: [lt_t`Here's what I did.`] },
  skills: list => ({ plain: [lt_t`I'd bring ${list}.`], warm: [lt_t`I'd also bring ${list}.`], confident: [lt_t`You'd get ${list}.`], formal: [lt_t`I offer ${list}.`], friendly: [lt_t`I can offer ${list}.`], bold: [lt_t`You'd get ${list}.`] }),
  close: { plain: [lt_t`I'd be glad to talk.`], warm: [lt_t`Thank you for reading.`], confident: [lt_t`Let's talk.`], formal: [lt_t`Thank you for your time.`], friendly: [lt_t`Happy to talk.`], bold: [lt_t`Pick a time.`] }
};
const lt_SKILL_COMMON = /(?:ing|tion|sion|ment|ship|ness|ance|ence|ity|ure|ology|graphy|ics|ery|roll|care|work|service|skills|craft|safety|hygiene|admin|sales|logistics|leadership|empathy|control|design|research|analysis|support|finance|accounts|therapy|treatment|assessment|management|modelling|planning)$|^(triage|pastry|payroll|carpentry|joinery|butchery|typing|numeracy|literacy|spreadsheets|presentations|recipes|budgets|contracts|audit|rotas?|menus|roadmaps?|wireframes?|prototypes?|dashboards?|interviews?|campaigns?|newsletters?|deliveries|models?|testing|sewing|horticulture|stock|invoices|tax|forklift)$/i;
// "name": stays as typed (Excel, SQL). "word": an ordinary word, small in a sentence. "": cannot be told.
function lt_skillKind(skill) {
  const words = skill.split(" "), odd = x => /\p{Lu}.*\p{Lu}|\d/u.test(x) || lt_PROPER.has(lt_bare(x)) || lt_names.has(lt_bare(x));
  if (skill === skill.toLowerCase()) return lt_PROPER.has(lt_bare(words[0])) ? "name" : "word";
  if (/^\p{L}$/u.test(skill) || odd(words[0]) || words.some(odd)) return "name";
  return words.length > 1 && words.slice(1).every(x => x === x.toLowerCase()) || lt_SKILL_COMMON.test(skill) ? "word" : "";
}
const lt_skill = skill => lt_skillKind(skill) === "word" ? skill.toLowerCase() : skill;
function lt_skills(f, n) {
  // The ones the job title names come first, then the ones close to it.
  const near = f.title + " " + f.role, named = s => new RegExp(`(?<![\\p{L}\\p{N}])${lt_escape(s)}(?![\\p{L}\\p{N}+#])`, "iu").test(f.whole || f.role) ? 100 : 0;
  const some = f.skills.map((s, i) => ({ s, i, near: named(s) + lt_overlap(near, s) })).sort((a, b) => b.near - a.near || a.i - b.i).slice(0, n).map(x => x.s).sort((a, b) => / and |&/i.test(b) - / and |&/i.test(a));
  // One style of capitals in a sentence: small letters only if it is known which ones are ordinary words.
  const small = some.every(lt_skillKind);
  return lt_list(some.map(s => lt_mine(small ? lt_skill(s) : lt_cap(s))));
}

function lt_who(f) {
  const w = f.work[0]; if (!w || !w.title && !w.company) return [];
  const as = lt_asTitle(w.title, true), at = lt_mine(w.company), co = at ? lt_t` at ${at}` : [];
  const put = (a, b = "") => as ? [{ t: a, mine: false }, ...as, ...co, { t: b + ".", mine: false }] : null;
  if (w.when.now) return [w.when.since && put("I've been ", ` since ${w.when.since}`), put("At the moment I'm "), !as && lt_t`I currently work at ${at}.`];
  if (w.when.ended && f.work.every(x => x.when.ended)) return [put("Most recently, I was "), put("My last job was as "), !as && lt_t`Most recently, I worked at ${at}.`];
  return [put("I've worked as "), put("My experience includes working as "), !as && lt_t`I've worked at ${at}.`];
}
const lt_before = f => { const a = f.work[0], w = f.work[1]; return w && w.title && w.company && w.when.ended && (a.when.now || a.when.ended) && a.when.first >= w.when.last ? [lt_t`Before that, I was ${lt_asTitle(w.title, true)} at ${lt_mine(w.company)}.`] : []; };

// A break is mentioned only if the person told us of one, and in their words. A move into other work only if it is one.
function lt_gap(f, tone) {
  const out = [], w = f.work[0], target = f.title || f.role;
  if (f.gap.length) {
    const [text, ...rest] = f.gap, first = text.split(" ")[0], kind = lt_kind(first), said = /^(I|I['’]\w+|My|We)$/i.test(first) || kind.verb === "past" ? lt_say({ text, job: -1 }, f) : null, more = rest.length ? lt_rest({ rest, job: -1 }, f) : [];
    const own = said ? lt_end(said) : lt_clause(text) && !kind.verb ? [lt_mine(lt_cap(text)), { t: ".", mine: false }] : null, low = lt_mine(lt_low(text));
    const v = own ? { plain: lt_t`I've had a career break. ${own}`, warm: lt_t`You'll see a break on my CV. ${own}`, confident: lt_t`About the break on my CV: ${own[0].mine ? [{ ...own[0], t: own[0].t }, ...own.slice(1)] : own}`, formal: lt_t`My CV includes a career break. ${own}`, friendly: lt_t`You may spot a break on my CV. ${own}`, bold: lt_t`There's a break on my CV. ${own}` }
      : { plain: lt_t`I've had a career break: ${low}.`, warm: lt_t`You'll see a break on my CV: ${low}.`, confident: lt_t`The break on my CV: ${low}.`, formal: lt_t`My CV includes a career break: ${low}.`, friendly: lt_t`You may spot a break on my CV: ${low}.`, bold: lt_t`There's a break on my CV: ${low}.` };
    out.push({ lead: [[...lt_by(tone, v), ...more]], spare: own ? [own] : [lt_t`In between: ${low}.`], tight: own ? [own] : [] });
    if (w && f.work.every(x => x.when.ended)) out.push({ lead: lt_by(tone, { plain: [lt_t`I'm ready to go back to work.`], warm: [lt_t`I'm looking forward to being back at work.`], confident: [lt_t`I'm ready to start again.`], formal: [lt_t`I am now ready to return to work.`], friendly: [lt_t`Now I'm ready to be back.`], bold: [lt_t`I'm ready to be back.`] }), pri: 3 });
  }
  const from = lt_family(w && w.title), to = lt_family(target), head = lt_family(target.replace(/\s+(?:of|for|in)\s.*$/i, "").split(" ").pop()), aim = head.length ? head : to, high = /\b(manager|head|lead|leader|director|supervisor|principal|chief)\b/i;
  if (w && w.title && from.length && aim.length) {
    const a = lt_mine(w.title), b = { t: target, mine: !f.title }, same = aim.some(x => from.includes(x));
    if (!same) out.push({ lead: lt_by(tone, {
      plain: [lt_t`This would be a change of direction for me, from ${a} to ${b}.`], warm: [lt_t`You'll see that this is a change of direction, from ${a} to ${b}, and I'd be glad to talk about why.`],
      confident: [lt_t`Moving from ${a} to ${b} is a deliberate choice.`], formal: [lt_t`This application represents a change of direction, from ${a} to ${b}.`],
      friendly: [lt_t`Yes, it's a change of direction: from ${a} to ${b}.`], bold: [lt_t`From ${a} to ${b} is a jump. I'm ready to make it.`] }),
      more: [f.skills.length > 1 && lt_t`What comes with me is ${lt_skills(f, 2)}, and I'm ready to learn the rest.`, lt_t`I know there's a lot to learn, and I'm ready to learn it.`], skills: true, spare: [lt_t`I'm changing direction.`], tight: [lt_t`I'm changing direction, from ${a}.`] });
    else if (high.test(target) && !high.test(w.title)) out.push({ lead: lt_by(tone, {
      plain: [lt_t`This would be a step up for me, from ${a} to ${b}.`], warm: [lt_t`You'll see that this would be a step up for me, from ${a} to ${b}, and I'd be glad to talk about it.`],
      confident: [lt_t`Going from ${a} to ${b} is a step I'm ready for.`], formal: [lt_t`This appointment would be a step forward for me, from ${a} to ${b}.`],
      friendly: [lt_t`Yes, it's a step up: from ${a} to ${b}.`], bold: [lt_t`From ${a} to ${b} is a step up. I'm ready for it.`] }),
      spare: [lt_t`This would be a step up for me.`], tight: lt_by(tone, { plain: [lt_t`This would be a step up for me.`], bold: [lt_t`It's a step up. I'm ready.`], friendly: [lt_t`Yes, it's a step up.`], confident: [lt_t`I'm ready for this step up.`], formal: [lt_t`This would be a step forward for me.`], warm: [lt_t`It would be a step up for me.`] }) });
  }
  return out;
}

function lt_logistics(f, tone) {
  const place = lt_mine(f.city ? f.city + (f.country && f.country.toLowerCase() !== f.city.toLowerCase() ? ", " + f.country : "") : f.country), s = f.start;
  const start = s && !s.odd ? lt_mine(s.t) : null, notice = s && s.notice, comma = notice || place && place.t.includes(",") ? "," : "";
  const can = verb => !start ? null : notice ? lt_t`my notice period is ${start}` : lt_t`${verb} ${start}`;
  const line = (where, verb) => place && start ? [{ t: where, mine: false }, place, { t: comma + " and ", mine: false }, ...can(verb), { t: ".", mine: false }] : null;
  const both = { plain: line("I'm based in ", "could start"), warm: line("I live in ", "would be able to start"), confident: line("I'm in ", "can start"), formal: line("I am based in ", "would be available to start"),
    friendly: line("The practical bits: I'm in ", "could start"), bold: notice ? lt_t`Where: ${place}. Notice: ${start}.` : lt_t`Where: ${place}. Start: ${start}.` };
  const one = place ? [lt_t`I'm based in ${place}.`] : start ? [notice ? lt_t`My notice period is ${start}.` : lt_t`I could start ${start}.`] : [];
  const odd = s && s.odd ? lt_t`On my start date: ${lt_mine(lt_low(s.t))}.` : null;
  if (!place && !s) return { lead: [lt_t`We can settle the start date and place when we talk.`] };
  return { lead: [lt_by(tone, both), ...one, odd].filter(Boolean).slice(0, 2), more: odd && place ? [odd] : null, spare: [...Object.values(both), ...one], tight: [lt_t`I'm in ${lt_mine(f.city || f.country)}${start ? notice ? "" : [{ t: " and can start ", mine: false }, start] : ""}.`, ...one] };
}

// The user's own text, exactly as typed. Only {job}, {company}, {name}, {city}, {skill} (and {role}, {story}) are filled in;
// a word in braces that is none of these stays as it is.
function lt_custom(text, f) {
  const story = f.items[0], said = story && lt_say(story, f), role = f.title || f.role;
  const value = { company: f.company || "your company", job: role || "this role", role: role || "this role", name: f.name, city: f.city, skill: f.skills[0] ? lt_skill(f.skills[0]) : "", story: said && !said.loose ? lt_plainText(said.runs) : "" };
  let s = String(text ?? "").replace(/\r/g, "").trim(), at = 0;
  for (let i = 0; i < 60; i++) {
    const m = /\{\s*([a-z]+)\s*\}/gi; m.lastIndex = at; const hit = m.exec(s); if (!hit) break;
    const key = hit[1].toLowerCase(); if (!(key in value)) { at = hit.index + hit[0].length; continue; }
    let v = value[key], before = s.slice(0, hit.index), after = s.slice(hit.index + hit[0].length);
    if (v) {
      if (key === "story") {
        if (/\bI\s+$/.test(before)) v = said.pred ? (said.have ? "have " : "") + said.pred : v.replace(/^I\s+/, "");
        else if (/\b(about|of|by|for|from|on|like|with)\s+$/i.test(before) && /^I\b/.test(v)) v = "the time " + v;
      } else if (/^(your company|this role)$/.test(v)) {
        before = before.replace(/\b(the|a|an|your|this)\s+$/i, ""); if (v === "this role") after = after.replace(/^\s+(role|job|position|post)\b/i, "");
      } else before = before.replace(/\b(an?)\s+$/i, (x, a) => (a[0] === "A" ? lt_cap(lt_an(v)) : lt_an(v)) + " ");
      if (!before || /[.!?]\s+$|\n\s*$/.test(before)) v = lt_cap(v);
      s = before + v + after; at = before.length + v.length; continue;
    }
    // They have not told us this one. Leave out the smallest piece that keeps that sentence whole.
    const open = Math.max(...[...before.matchAll(/[.!?]\s+|\n\s*/g)].map(x => x.index + x[0].length), 0), close = after.search(/[.!?](?=\s|$)|\n/), tail = close < 0 ? "" : after.slice(after[close] === "\n" ? close : close + 1);
    const kept = lt_without(s.slice(open, s.length - tail.length), hit.index - open, hit[0]);
    s = (s.slice(0, open) + kept + (kept ? tail : tail.replace(/^ +/, ""))).trimEnd(); at = Math.min(open, s.length);
  }
  return s.trim();
}
function lt_without(s, index, token) {
  const before = s.slice(0, index), after = s.slice(index + token.length);
  const list = before.match(/(,\s*|\s+and\s+|\s+or\s+)$/i), prep = !/\b(want|like|love|hope|need|able|try|plan|going|ready|happy|keen|used|here)\s+to\s+$/i.test(before) && before.match(/[\s,]*\b(?:at|for|as|in|with|to|from|about|like|of|on|by|near)\s+(?:(?:the|a|an|my|your|this)\s+)?$/i);
  if (/^\s*(,|and\b|or\b)\s*/i.test(after) && !/^\s*,\s*(so|but|and|because|which)\b/i.test(after) && (list || /\b(with|at|in|of|for|about|include|includes|are|bring|offer|have|and)\s+$/i.test(before)) && !(list && /,\s*$/.test(list[0]) && /^\s*(and|or)\b/i.test(after))) return before + after.replace(/^\s*(,|and\b|or\b)\s*/i, "");
  if (list && (/,\s*$/.test(list[0]) && /^\s*(and|or)\b/i.test(after) || /^\s*([.!?]|$)/.test(after) && !/,\s*$/.test(before.slice(0, -list[0].length)))) return before.slice(0, -list[0].length) + after;
  const reason = before.search(/\s+because\s/i); if (reason > 0 && /^\s*([.!?]|$)/.test(after)) return before.slice(0, reason) + after;
  if (prep && lt_words(before.slice(0, -prep[0].length)) > 2) return before.slice(0, -prep[0].length) + after.replace(/^\s*(role|job|position|post|team|office)\b/i, "");
  const clause = s.match(/^(.*?)(,\s*(?:and|but|so)\s+|;\s*)(.*)$/s);
  if (clause && clause[1].includes(token) && !clause[3].includes(token)) return lt_cap(clause[3]);
  return clause && !clause[1].includes(token) ? clause[1] + (/[.!?]$/.test(s) ? "." : "") : "";
}

// settings.referrer (optional) is the name of the person who referred the user.
function writeLetter(settings, me, job) {
  const given = settings && typeof settings === "object" ? settings : {}, f = lt_facts(me, job), ok = lt_avoider(given.avoid);
  const pick = id => { const options = LETTER_CHOICES[id].options; return options.some(o => o.id === given[id]) ? given[id] : options[0].id; };
  const tone = pick("tone"), length = lt_AIM[given.length] ? given.length : "medium", layout = pick("layout"), greeting = pick("greeting"), signoff = pick("signoff"), formal = tone === "formal", short = length === "short", T = lt_TEXT;
  const parts = (Array.isArray(given.parts) ? given.parts : LETTER_STYLES[0].settings.parts).filter(p => p && p.on !== false).map(p => p.id || p).filter((id, i, all) => LETTER_PARTS.some(p => p.id === id) && all.indexOf(id) === i);
  const custom = {}; for (const id of parts) { const own = given.custom && typeof given.custom[id] === "string" && given.custom[id].trim() ? lt_custom(given.custom[id], f) : ""; if (own) custom[id] = own; }
  const units = [], add = (part, pri, v, more = {}) => { const u = { part, pri, need: !pri, v: (v || []).filter(Boolean), ...more }; if (u.v.length || u.spare && u.spare.some(Boolean)) units.push(u); return u; };
  const table = (part, pri, rows, more = {}, tight = null) => add(part, pri, lt_by(tone, rows), { spare: lt_spare(rows), tight: tight && lt_by(tone, tight), ...more });
  const left = [...f.items], take = want => { const i = want ? left.findIndex(want) : 0; return i < 0 ? null : left.splice(i, 1)[0]; };
  let lastJob = -2, told = 0;
  // With many parts and little room, the shorter examples are the ones that fit.
  const crowded = short && parts.length > 6, take1 = () => { if (!crowded) return take(); const good = left.filter(x => !lt_say(x, f).loose), size = x => lt_words(x.text); return good.length ? take(x => size(x) === Math.min(...good.map(size)) && good.includes(x)) : take(); };

  // The openings that lean on a piece of work need the right one, so they choose first. Without it they give way:
  // a story or a problem needs all three of its lines, a result needs a change that was measured.
  let lead = null, opening = pick("opening"); const referrer = lt_mine(lt_clean(given.referrer || me && me.referrer));
  if (opening === "referred" && !referrer) opening = "straight";
  if (parts.includes("opening") && !custom.opening) {
    const full = x => x.story && x.hard && x.result && !lt_say(x, f).loose;
    if (opening === "problem") lead = take(x => full(x) && lt_words(x.hard) > 2 && !lt_kind(x.hard.split(" ")[0]).verb && !/\b(it|this|they|them|these|those|he|she)\b/i.test(x.hard));
    if (opening === "story") lead = take(full);
    if (["problem", "story"].includes(opening) && !lead) opening = "result";
    if (opening === "result") { lead = take(x => lt_measured(x) && !lt_say(x, f).loose); if (!lead) opening = "straight"; }
  }
  // Tells one piece of work: what, what was hard, what came of it.
  const tell = (part, item, leads, pri, skipHard) => {
    const result = lt_result(item.result, f, formal), joined = result.tail && !item.rest.length && (short || skipHard || !item.hard) && lt_words(item.text) + lt_words(item.result) < 26 && !lt_say(item, f).loose;
    const a = add(part, 0, lt_said(item, f, leads, joined ? result.tail : null), { tight: lt_said(item, f, [item.job >= 0 ? null : leads[0], null], joined ? result.tail : null) });
    if (!skipHard && !joined) add(part, pri + 2, lt_hard(item.hard, f, formal), { after: a });
    if (!joined && result.v.length) add(part, pri + 1, result.v, { after: a });
    lastJob = item.job; told++;
    return a;
  };
  // More lines from the same job or an earlier one, after the main example.
  const more = (part, after, pri, most, stay) => {
    for (let n = 0; left.length && n < most; n++) {
      const same = left.findIndex(x => x.job === lastJob && x.job >= 0 && !x.result); if (stay && same < 0) return;
      const item = left.splice(same >= 0 ? same : 0, 1)[0];
      // Several notes from one job share one sentence.
      if (!item.story && item.job >= 0 && !item.rest.length && lt_say(item, f).loose) for (let i = 0, extra = 0; i < left.length && extra < 2; i++) { const x = left[i]; if (x.job === item.job && !x.story && !x.rest.length && lt_say(x, f).loose && lt_words(item.text + " " + x.text) < 28) { item.text += "; " + lt_low(x.text); left.splice(i--, 1); extra++; } }
      const said = lt_say(item, f), near = item.job >= 0 && item.job === lastJob; let v;
      if (item.story && said.loose) { const r = lt_result(item.result, f, formal).v[0]; v = lt_said(item, f, [null]).map(x => r ? [...x, { t: " ", mine: false }, ...r] : x); }
      else if (item.story) { const r = item.rest.length || lt_words(item.text) + lt_words(item.result) > 28 ? {} : lt_result(item.result, f, formal); v = lt_said(item, f, near ? [...(f.work[item.job].when.ended ? ["While I was there, "] : []), "In the same job, "] : item.job >= 0 ? lt_lead(item, f) : ["Separately, "], r.tail); }
      else if (near && !said.loose) {
        const pairAt = !said.pred || item.rest.length ? -1 : left.findIndex(x => x.job === item.job && !x.result && !x.rest.length && lt_say(x, f).tense === said.tense && !/ and |,/.test(x.text + item.text) && lt_words(x.text + " " + item.text) < 22);
        const pair = pairAt >= 0 ? left.splice(pairAt, 1)[0] : null, tail = pair ? lt_t` and ${lt_mine(lt_say(pair, f).pred)}` : null;
        v = lt_said(item, f, [...(f.work[item.job].when.ended ? ["While I was there, "] : []), "In the same job, ", ...(said.clause ? [] : ["Alongside that, "])], tail);
      } else v = lt_said(item, f, lt_lead(item, f, true));
      after = add(part, pri + n * 2 + (said.loose && !item.story ? 8 : 0), v, { after }); lastJob = item.job;
    }
  };

  const body = parts.filter(id => !["greeting", "signoff", "ps"].includes(id));
  for (const part of parts) {
    if (custom[part]) { add(part, 0, [[lt_mine(custom[part])]], { custom: true }); continue; }
    if (part === "greeting" && greeting !== "none") {
      const dear = { manager: lt_t`Dear hiring manager,`, team: f.has ? lt_t`Dear ${f.C}${/\bteam$/i.test(f.company) ? "," : " team,"}` : lt_t`Dear team,`, hello: lt_t`Hello,`, hi: lt_t`Hi there,`, sir: lt_t`Dear Sir or Madam,` };
      add(part, 0, [dear[greeting]], { spare: Object.values(dear) });
    }
    if (part === "opening") {
      const mail = layout === "email", role = mail ? T.email(f) : T.straight(f), link = mail ? T.linkEmail(f) : T.link(f), who = lt_who(f);
      if (opening === "referred") {
        table(part, 0, T.referred(f, referrer));
        if (mail) table(part, 8, { plain: [lt_t`This is only a short note.`], formal: [lt_t`The main points are set out here.`], bold: [lt_t`I'll be quick.`], warm: [lt_t`This is just a quick hello.`], friendly: [lt_t`I'll keep it quick.`], confident: [lt_t`Here's the short version.`] });
        add(part, 5, who); add(part, 13, lt_before(f));
      } else if (opening === "problem") {
        table(part, 0, T.problem(lt_inside(lead.hard)));
        tell(part, lead, [lt_by(tone, T.faced)], -1, true);
        table(part, 0, link, {}, lt_TIGHT.link(f)); add(part, 12, who);
      } else if (opening === "story") {
        table(part, 0, T.intro, {}, lt_TIGHT.intro); tell(part, lead, lt_lead(lead, f), -1); table(part, 0, link, {}, lt_TIGHT.link(f)); add(part, 12, who);
      } else if (opening === "result") {
        const led = lt_lead(lead, f, true); tell(part, lead, led, -1); table(part, 0, link, {}, lt_TIGHT.link(f)); if (lead.job !== 0) add(part, 9, who);
      } else { table(part, 0, role, {}, lt_TIGHT.straight(f)); add(part, 13, lt_before(f), { after: add(part, 4, who) }); }
    }
    if (part === (parts.includes("proof") ? "proof" : "second") && layout === "bullets" && left.length > 1) {
      const most = { short: 2, medium: 4, full: 6 }[length], keep = part === "proof" && parts.includes("second") && !custom.second ? 1 : 0; let prior = table(part, 0, T.bullets);
      for (let n = 0; n < most && (left.length > keep || n < 2 && left.length); n++) {
        const item = take1(), w = item.job >= 0 ? f.work[item.job] : null, runs = [lt_mine(lt_cap(item.text))];
        if (w && w.company) runs.push({ t: " (", mine: false }, lt_mine(w.company), { t: ")", mine: false });
        runs.push({ t: ".", mine: false }, ...item.rest.flatMap(t => [{ t: " ", mine: false }, lt_mine(lt_cap(t)), { t: ".", mine: false }]));
        if (item.result) runs.push({ t: " ", mine: false }, ...(lt_clause(item.result) ? [lt_mine(lt_cap(item.result)), { t: ".", mine: false }] : lt_result(item.result, f, formal).v[0]));
        prior = add(part, n < 2 ? 0 : 6 + n * 4, [runs], { bullet: true, after: prior });
      }
    } else if (part === "proof" || part === "second") {
      const other = part === "second" && told ? left.findIndex(x => x.job !== lastJob && (x.result || x.job >= 0)) : -1, item = other >= 0 && !crowded ? left.splice(other, 1)[0] : take1();
      if (item) {
        const a = tell(part, item, item.job >= 0 ? lt_lead(item, f, true) : [lt_by(tone, told ? T.two : T.one)], part === "proof" ? 2 : 6);
        { const pair = part === "proof" && parts.includes("second"); more(part, a, part === "proof" ? 10 : 11, pair ? 2 : 8, pair); }
      }
    }
    if (part === "skills" && f.skills.length) table(part, 0, T.skills(lt_skills(f, { short: 3, medium: 4, full: 6 }[length])), {}, lt_TIGHT.skills(lt_skills(f, 2)));
    // "why" has no text of ours: nobody but the user knows the reason.
    if (part === "gap") for (const g of lt_gap(f, tone)) {
      const a = add(part, g.pri || 0, g.lead, { spare: g.spare, tight: g.tight });
      if (g.more) add(part, 7, g.more.filter((v, i) => !(g.skills && i === 0 && parts.includes("skills"))), { after: a });
    }
    if (part === "logistics") {
      const l = lt_logistics(f, tone), a = add(part, 0, formal && l.lead[0] ? [l.lead[0], [{ t: "At present, ", mine: false }, { ...l.lead[0][0], t: l.lead[0][0].t }, ...l.lead[0].slice(1)], ...l.lead.slice(1)].filter(v => !/^At present, (?!I\b)/.test(lt_plainText(v))) : l.lead, { spare: l.spare, tight: l.tight }); if (l.more) add(part, 6, l.more, { after: a });
    }
    if (part === "close") {
      table(part, 26, T.closeMore); if (length === "full") table(part, 34, T.closeThanks);
      table(part, 0, layout === "email" ? T.closeEmail : T.close, {}, lt_TIGHT.close);
    }
    if (part === "signoff") {
      const bye = { kind: "Kind regards,", best: "Best wishes,", thanks: "Many thanks,", sincerely: "Yours sincerely,", faithfully: "Yours faithfully," };
      const reach = [f.email, !short && f.phone].filter(Boolean).join(", "), site = !short && !(parts.includes("ps") && !custom.ps) ? f.links[0] : "", lines = [f.name, reach, site].filter(Boolean);
      const v = b => b || lines.length ? [...(b ? [{ t: b, mine: false }] : []), ...lines.map((t, i) => ({ t: (b || i ? "\n" : "") + t, mine: true }))] : null;
      add(part, 0, [signoff === "name" && lines.length ? v("") : v(bye[signoff] || bye.kind)], { spare: [...Object.values(bye).map(v), v("")] });
    }
    if (part === "ps") {
      const item = !f.links[0] && left.length && !lt_say(left[0], f).loose && !left[0].story ? take() : null;
      add(part, 0, [f.links[0] ? (formal ? lt_t`P.S. Further examples of my work are at ${lt_mine(f.links[0])}.` : lt_t`P.S. There's more of my work at ${lt_mine(f.links[0])}.`) : item ? lt_end(lt_say(item, f, "P.S. One thing that didn't fit above: ")) : lt_t`P.S. If a call is easier than email, I'm happy to do that.`], { spare: [lt_t`P.S. A call is fine too.`] });
    }
  }

  const chosen = lt_pick(units, lt_AIM[length], ok, { formal }), out = [];
  for (const id of parts) {
    const here = chosen.filter(x => x.u.part === id); if (!here.length) continue;
    const runs = [], bullets = [];
    for (const x of here) { if (x.u.bullet) { bullets.push(x.runs); continue; } if (runs.length) runs.push({ t: " ", mine: false }); runs.push(...x.runs); }
    const part = { id, name: LETTER_PARTS.find(p => p.id === id).name, runs: custom[id] ? runs : lt_tidy(runs) };
    if (bullets.length) part.bullets = bullets;
    if (custom[id]) part.custom = true;
    out.push(part);
  }
  // A three-line email: the parts in the middle run on as one block.
  if (layout === "email") { const inner = out.filter(p => body.includes(p.id)); if (inner.length > 3) inner.slice(2, -1).forEach(p => { p.join = true; }); }
  return out;
}

// One part as plain text to edit, with {job} and {company} left in it so that it still names each job later.
// The user's own text comes back as they typed it; "" when we have nothing true to say there.
function draftPart(settings, me, partId) {
  const given = settings && typeof settings === "object" ? settings : {}, own = given.custom && given.custom[partId];
  if (typeof own === "string" && own.trim()) return own;
  const parts = (Array.isArray(given.parts) ? given.parts : LETTER_STYLES[0].settings.parts).map(p => p && p.id || p), on = (Array.isArray(given.parts) ? given.parts : LETTER_STYLES[0].settings.parts).filter(p => p && p.on !== false).map(p => p.id || p);
  const list = on.includes(partId) ? on : [...parts.includes(partId) ? parts : [...parts, partId]].filter(id => id === partId || on.includes(id));
  const part = writeLetter({ ...given, parts: list.map(id => ({ id, on: true })) }, me, { company: "Zqcompany", title: "Zqjob" }).find(p => p.id === partId);
  return part ? letterText([part]).replace(/Zqcompany/g, "{company}").replace(/Zqjob/g, "{job}") : "";
}

function letterText(parts) {
  let text = "";
  for (const part of parts || []) {
    const block = lt_plainText(part.runs) + (part.bullets || []).map(b => "\n- " + lt_plainText(b)).join("");
    text += (!text ? "" : part.join ? " " : "\n\n") + block;
  }
  return text;
}

/* ---------- first messages ---------- */

const OUTREACH_KINDS = [
  { id: "manager", name: "Hiring manager", for: "The person who runs the team." },
  { id: "recruiter", name: "Recruiter", for: "Wants the facts: role, experience, place, date." },
  { id: "team", name: "Someone in the team", for: "You don’t know them, so it asks about their work first." },
  { id: "known", name: "Someone I know", for: "Asks plainly if they would refer you." },
  { id: "applied", name: "After applying", for: "Adds one useful thing to your application." },
  { id: "noreply", name: "No reply yet", for: "One short nudge, easy to ignore." },
  { id: "thanks", name: "After an interview", for: "A thank-you with something in it." }
];
const OUTREACH_CHOICES = {
  channel: { name: "Send it by", options: [
    { id: "email", name: "Email", note: "With a subject line." },
    { id: "note", name: "LinkedIn note", note: "Under 200 characters, always." },
    { id: "message", name: "LinkedIn message", note: "Shorter than an email." }] },
  warmth: { name: "Enthusiasm", options: [
    { id: "calm", name: "Calm", note: "Interested, nothing more." },
    { id: "keen", name: "Keen", note: "Says you would like to do this work." },
    { id: "excited", name: "Very excited", note: "Says so, and says about what." }] },
  mention: { name: "Mention", options: [
    { id: "writing", name: "Their writing", note: "A post or an article." },
    { id: "project", name: "Their project", note: "Something they made." },
    { id: "talk", name: "Their talk", note: "Something they said in public." },
    { id: "work", name: "The company’s work", note: "What the company says it does." }] },
  ask: { name: "Ask for", options: [
    { id: "question", name: "One question", note: "Can be answered in a line." },
    { id: "ten", name: "Ten minutes", note: "A short talk." },
    { id: "referral", name: "A referral", note: "Only from someone who knows you." },
    { id: "cv", name: "Passing on my CV", note: "To whoever is hiring." }] },
  length: { name: "Length", options: [
    { id: "short", name: "Short", note: "About 75 words." },
    { id: "medium", name: "Medium", note: "About 95 words." },
    { id: "long", name: "Longer", note: "About 120 words." }] }
};
const OUTREACH_DEFAULT = { kind: "manager", channel: "email", warmth: "keen", mention: "writing", ask: "question", length: "medium" };

/* Made-up people. Beside each line: what it says when told back to its author (says), a question it
   leaves open (asks), and the work it points to (work). A source without these is quoted instead. */
const lt_source = (id, kind, title, topic, site, date, minutes, rows) => ({ id, kind, title, topic, site, date, url: "https://example.com/" + id, minutes, lines: rows.map(r => r[0]), says: rows.map(r => r[1]), asks: rows.map(r => r[2]), work: rows.map(r => r[3]) });
const EXAMPLE_PEOPLE = [
  { name: "Maya Lindqvist", job: "Engineering Lead", company: "Tallow & Reed", field: "software", read: [], sources: [
    lt_source("maya-retries", "post", "Retries are for people too", "failed updates and retries", "Maya’s blog", "2026-09-14", 6, [
      ["We stop retrying a failed delivery update after three attempts. After that it goes on a list that a person reads every morning.", "you stop retrying after three attempts and put the failure on a list that a person reads", "How did you settle on three attempts?", "making sure failures reach a person in time"],
      ["Endless retries hid a wrong address for eleven days, because every dashboard stayed green.", "endless retries once hid a wrong address for eleven days while the dashboards stayed green", "What tells you now that something is wrong when everything looks green?", "monitoring that notices quiet failures"],
      ["The list is boring on purpose: one line per failure, in plain words, with a name next to it.", "each failure gets one plain line with a name next to it", "Who decides whose name goes next to a failure?", "error messages that people can act on"]]),
    lt_source("maya-talk", "talk", "Switching off a service nobody owned", "switching off a service nobody owned", "Northern Backend Day", "2026-05-21", 24, [
      ["We announced the switch-off three times and nobody answered. So we turned it off for ten minutes, and four teams rang.", "you turned the service off for ten minutes to find out who still needed it", "Would you do the ten-minute switch-off again, or something gentler?", "taking old systems apart safely"],
      ["A service without an owner is not free. It cost us two evenings a month.", "a service without an owner was costing you two evenings a month", "How do you spot the next service without an owner?", "keeping old services from being forgotten"],
      ["The last thing we deleted was the documentation, because people were still reading it.", "the documentation was the last thing you deleted", "How long did people go on reading the documentation?", "handing old systems over properly"]])] },
  { name: "Noor Castellane", job: "Head of Data", company: "Brindle Water", field: "data", read: [], sources: [
    lt_source("noor-model", "post", "The model that was right and no use", "a leak forecast that nobody used", "Noor’s blog", "2026-08-19", 7, [
      ["Our leak forecast was right nine times in ten, and the repair crews ignored it, because it arrived at noon and they plan at six.", "your leak forecast was right nine times in ten and still ignored, because it arrived at noon and the crews plan at six", "What did it take to get the forecast ready by six?", "forecasts that arrive in time to be used"],
      ["We now ask one question before we build anything: who will do something different on Monday?", "you ask who will do something different on Monday before you build anything", "Has that question ever stopped a project you wanted to do?", "analysis that changes what people do"],
      ["The version people use has three colours and no decimals.", "the version people use has three colours and no decimals", "Did anybody ask for the decimals back?", "results that people can read at a glance"]]),
    lt_source("noor-meters", "project", "Cleaning forty thousand meter readings", "cleaning forty thousand meter readings", "Code page", "2026-04-07", 10, [
      ["One reading in thirty was impossible. Most of those came from two vans with the clock set wrong.", "one reading in thirty was impossible, and most of those came from two vans with the clock set wrong", "How did you trace the bad readings back to two vans?", "finding out where bad data comes from"],
      ["We mark a doubtful reading and keep it, because somebody will want to know why it was doubtful.", "doubtful readings are marked and kept, not deleted", "Who goes back to the doubtful readings?", "data that people can check for themselves"],
      ["Every rule has the name of the person who asked for it.", "every rule carries the name of the person who asked for it", "What happens to a rule when that person leaves?", "data rules that somebody owns"]])] },
  { name: "Idris Valcourt", job: "Senior Product Designer", company: "Fennel Street", field: "design", read: [], sources: [
    lt_source("idris-form", "case study", "The form nobody finished", "the clinic booking form", "Idris’s portfolio", "2026-06-11", 8, [
      ["We cut the booking form from fourteen questions to five and moved the rest to the day before the visit.", "you cut the booking form from fourteen questions to five and moved the rest to the day before", "How did you choose the five questions that stayed?", "forms that people finish"],
      ["Older patients did not struggle with the screens. They struggled with the word ‘submit’.", "older patients struggled with the word ‘submit’ and not with the screens", "What did you put in place of ‘submit’?", "wording that older patients trust"],
      ["The receptionists tested every version, because they would be the ones to get the phone calls.", "the receptionists tested every version", "What did the receptionists catch that patients didn’t mention?", "design that is tested by the people who take the calls"]]),
    lt_source("idris-empty", "post", "Design the empty page first", "designing the empty page first", "Idris’s blog", "2026-08-27", 5, [
      ["Most people meet our product on a day when there is nothing in it, so I draw that page first.", "most people meet your product on a day when there is nothing in it", "What do you put on the empty page when there is nothing to show yet?", "first days that don’t feel empty"],
      ["An empty page should say what happens next, not how good the product is.", "an empty page should say what happens next", "How do you find out if people understood what happens next?", "pages that say what happens next"],
      ["I keep a folder of real first days: screenshots people sent us, with their questions.", "you keep a folder of real first days, with the questions people sent", "Which question turns up most often in that folder?", "design that starts from real questions"]])] },
  { name: "Helen Achterberg", job: "Finance Director", company: "Marlow Fern Textiles", field: "finance", read: [], sources: [
    lt_source("helen-close", "article", "Closing the month in four days", "closing the month in four days", "The Plain Ledger", "2026-05-12", 6, [
      ["We went from eleven days to four, and most of the change was asking for receipts on Fridays.", "you went from eleven days to four, mostly by asking for receipts on Fridays", "How did you get people to send receipts every Friday?", "a month end that nobody dreads"],
      ["Three reports had no readers. We stopped sending them and waited, and nobody rang.", "you stopped sending three reports and nobody rang", "How did you pick the three reports to stop?", "reports that somebody reads"],
      ["The stock count used to hold us up, so now we count a tenth of the shelves every week.", "you now count a tenth of the shelves every week", "What did the weekly count show you that the yearly one missed?", "stock figures that can be trusted all year"]]),
    lt_source("helen-talk", "talk", "Budgets for people who hate budgets", "budgets for people who hate them", "Small Firms Finance Day", "2026-09-24", 22, [
      ["I gave each team one page with four numbers on it, and I let them choose the fourth.", "you gave each team one page with four numbers and let them choose the fourth", "Which fourth number surprised you most?", "budgets that teams understand"],
      ["If a manager can’t explain an overspend in a sentence, I go and stand where the money is spent.", "you go and stand where the money is spent when an overspend can’t be explained", "What did you learn the last time you went to look?", "finance that knows what happens on the floor"],
      ["We print the page. It sits on the wall by the kettle.", "the budget page is printed and sits by the kettle", "What do people say about the page by the kettle?", "figures that everybody can see"]])] },
  { name: "Samuel Okonjo-Reid", job: "Nursing Director", company: "Eskmoor Community Hospital", field: "health", read: [], sources: [
    lt_source("samuel-handover", "article", "Handover at the bedside", "handover at the bedside", "Ward Notes", "2026-03-26", 6, [
      ["We moved handover from the office to the bedside, and patients corrected us four times on the first morning.", "you moved handover to the bedside, and patients corrected you four times on the first morning", "What did patients correct most often?", "handovers that patients can hear and correct"],
      ["It takes two minutes longer and saves most of an hour of questions later.", "it takes two minutes longer and saves most of an hour of questions later", "How did you persuade the night staff about those two minutes?", "handovers that save time later in the shift"],
      ["Private matters are still said in the corridor, and we wrote down which ones.", "there is a written list of what is still said in the corridor", "How did you decide what belongs in the corridor?", "care that keeps private things private"]]),
    lt_source("samuel-talk", "talk", "Counting falls by the hour", "counting falls by the hour", "Safer Wards Evening", "2026-06-18", 19, [
      ["Half of our falls happened in the forty minutes after supper, so we moved one member of staff and not one alarm.", "half of your falls happened in the forty minutes after supper, so you moved a member of staff", "Did the falls move to another hour afterwards?", "wards where fewer people fall"],
      ["We drew the falls on a clock face, because nobody reads a table at three in the morning.", "you drew the falls on a clock face, because nobody reads a table at three in the morning", "Who keeps the clock face up to date?", "safety figures that staff can read on a shift"],
      ["The cleaners knew about the supper gap long before we did.", "the cleaners knew about the supper gap before anybody else", "How do you hear from the cleaners now?", "listening to everyone who works on a ward"]])] },
  { name: "Priya Lowenthal", job: "Head of Teaching", company: "Cobblegate School", field: "teaching", read: [], sources: [
    lt_source("priya-homework", "post", "We set less homework and marked it", "setting less homework", "Priya’s blog", "2026-02-10", 5, [
      ["We halved the homework and marked all of it by the next lesson. More of it came back.", "you halved the homework, marked it by the next lesson and got more of it back", "How did teachers find the time to mark by the next lesson?", "homework that gets a reply"],
      ["Pupils told us which tasks they copied, once we promised not to ask who.", "pupils told you which tasks they copied once you promised not to ask who", "Which tasks did pupils admit to copying?", "lessons built on what pupils say"],
      ["Parents asked for one thing: the same evening every week.", "parents asked for the same evening every week", "How hard was it to agree on one evening?", "plans that families can keep to"]]),
    lt_source("priya-reading", "project", "The twenty-minute reading room", "a twenty-minute reading room", "Cobblegate staff page", "2026-07-02", 8, [
      ["Every class reads for twenty minutes after lunch, and so does every adult in the building.", "every class reads for twenty minutes after lunch, along with every adult in the building", "What do the adults read?", "a school where everybody reads"],
      ["We let pupils give up on a book, as long as they say why on a card.", "pupils may give up on a book if they say why on a card", "What do the cards say most often?", "helping pupils choose what they read"],
      ["The cards now decide what we buy.", "the cards now decide which books are bought", "Which book did the cards make you buy that you would not have picked?", "a library that pupils shape"]])] },
  { name: "Owen Tarrant-Bhatt", job: "Operations Manager", company: "Kestrel Yard Repairs", field: "operations", read: [], sources: [
    lt_source("owen-card", "article", "The job card nobody could read", "a job card that nobody could read", "Trade Yard Monthly", "2026-04-15", 5, [
      ["A third of our second visits happened because the first job card did not say which key opened the plant room.", "a third of your second visits happened because the job card didn’t say which key to take", "What is on the job card now that wasn’t there before?", "repairs that are finished on the first visit"],
      ["We asked the engineers to design the card, and it lost eleven boxes.", "the engineers designed the new card and took eleven boxes off it", "Which box did they fight to keep?", "paperwork that helps the person doing the job"],
      ["Every van carries the same twelve parts, in the same drawers.", "every van carries the same twelve parts in the same drawers", "How did you choose the twelve parts?", "vans and stores where everything has its place"]]),
    lt_source("kestrel-company", "company", "How we plan a week of repairs", "planning a week of repairs", "Kestrel Yard Repairs", "2026-10-08", 3, [
      ["We leave one day in five empty, because something always breaks.", "one day in five is left empty, because something always breaks", "What happens to the empty day in a quiet week?", "planning that leaves room for the unexpected"],
      ["Customers get the name of the engineer the night before.", "customers get the name of the engineer the night before", "What changed when customers had a name?", "repairs where the customer knows who is coming"],
      ["New starters spend their first two weeks with four different engineers.", "new starters spend their first two weeks with four different engineers", "What do new starters say after the second week?", "training people on the job"]])] },
  { name: "Lucía Fennimore", job: "Head of Marketing", company: "Pebble & Thrush", field: "marketing", read: [], sources: [
    lt_source("lucia-newsletter", "post", "We stopped the newsletter for a month", "stopping the newsletter for a month", "Lucía’s blog", "2026-09-02", 4, [
      ["We stopped the newsletter for a month, and forty people wrote to ask where it was. We rang all forty.", "forty people wrote to ask where it was, and you rang all of them", "What did those forty people have in common?", "writing that people would miss"],
      ["They wanted the repair tips and not the offers.", "people wanted the repair tips and not the offers", "How did sales take the news about the offers?", "marketing that is useful by itself"],
      ["It now goes out when we have something to say.", "the newsletter now goes out when there is something to say", "How do you decide that there is enough to say?", "sending less and saying more"]]),
    lt_source("lucia-talk", "talk", "Ten sales calls before breakfast", "listening to sales calls", "Plain Marketing Meetup", "2026-05-07", 17, [
      ["I listen to ten sales calls a week, and I write down the words customers use for our products. They never use ours.", "you write down the words customers use on sales calls, and they never use yours", "Which of your own words did you drop first?", "copy that uses the customer’s own words"],
      ["The best headline we had this year was a complaint, word for word.", "your best headline this year was a complaint, word for word", "How did the person who complained take it?", "campaigns that start from what customers say"],
      ["We show new copy to somebody who said no to us.", "you show new copy to somebody who said no", "How do you get somebody who said no to help?", "testing words on people who aren’t convinced"]])] },
  { name: "Grace Oduya-Penn", job: "Head of Operations", company: "Larkfield Kitchens", field: "hospitality", read: [], sources: [
    lt_source("grace-talk", "talk", "The quiet hour", "the quiet hour in a busy kitchen", "Food Operations Forum", "2026-04-29", 21, [
      ["We stopped taking deliveries between eleven and one. Suppliers grumbled for a week, and lunch went out on time for a year.", "you stopped taking deliveries between eleven and one, and lunch went out on time", "How did you bring the suppliers round in that first week?", "keeping service calm at the busiest hour"],
      ["Nobody was slow. People were being interrupted nine times an hour.", "nobody was slow, but people were being interrupted nine times an hour", "How did you count the interruptions?", "finding out what really slows a team down"],
      ["I wrote the new rota on the wall in pencil, so that people would change it.", "you wrote the new rota in pencil so that people would change it", "What did people change first?", "rotas that people help to write"]]),
    lt_source("grace-post", "article", "What the bins told us", "food waste and what the bins showed", "Kitchen Ledger", "2026-07-08", 7, [
      ["For two weeks we weighed every bin and wrote down what was in it. Half of it was bread.", "you weighed every bin for two weeks and found that half the waste was bread", "What did you do about the bread?", "cutting waste by measuring it first"],
      ["The fix was a smaller loaf, not a poster about waste.", "the fix was a smaller loaf and not a poster", "Has a poster ever worked for you?", "fixing the cause and not the symptom"],
      ["We gave the savings figure to the porters first, because they had done the weighing.", "the porters heard the savings figure first, because they had done the weighing", "Did the porters suggest what to measure next?", "sharing results with the people who did the work"]])] }
];

// The three example people whose work is nearest to a role, best first. title: the user's latest job title.
const lt_NEAR = { software: "data design", data: "software finance", design: "marketing software", finance: "data operations", health: "teaching operations", teaching: "health design", operations: "hospitality finance", marketing: "design finance", hospitality: "operations marketing" };
const lt_FIELD_OF = { Software: "software", "Data and AI": "data", "Cloud and infrastructure": "software", Security: "software", "Hardware and electronics": "software", "Software testing": "software", Design: "design", "Product and project": "design", Marketing: "marketing", "Content and media": "marketing", Sales: "marketing", "Customer support": "marketing", Retail: "marketing",
  "Finance and accounting": "finance", "Banking and insurance": "finance", "Law and policy": "finance", "Human resources": "teaching", "Operations and supply chain": "operations", Engineering: "operations", "Manufacturing and quality": "operations", "Trades and logistics": "operations", "Real estate and construction": "operations", Healthcare: "health", "Science and research": "data", Education: "teaching", "Government and non-profit": "teaching", "Hospitality and travel": "hospitality" };
const lt_FAMILY_FIELD = { tech: "software", design: "design", marketing: "marketing", sales: "marketing", support: "marketing", finance: "finance", people: "teaching", health: "health", teaching: "teaching", kitchen: "hospitality", stock: "operations", trades: "operations", shop: "marketing", law: "finance", building: "operations", office: "operations" };
function lt_fieldOf(text) {
  const name = String(text ?? "").trim(); if (!name) return "";
  const known = typeof cat_FIELD !== "undefined" && lt_FIELD_OF[cat_FIELD.get(name)]; if (known) return known;
  if (/\bdata\b|machine learning|\b(?:ai|ml)\b|statistic|\banalytics\b|scientist/i.test(name)) return "data";
  return lt_FAMILY_FIELD[lt_family(name)[0]] || (/\boperations\b/i.test(name) ? "operations" : /\b(?:product|project|research)\b/i.test(name) ? "design" : "");
}
function examplesFor(role, title) {
  const mine = [lt_fieldOf(role), lt_fieldOf(title)].filter(Boolean), order = mine.length ? [...mine, ...lt_NEAR[mine[0]].split(" "), ...lt_NEAR[mine[mine.length - 1]].split(" ")] : ["operations", "marketing", "design"];
  return [...new Set(order)].slice(0, 3).map(field => EXAMPLE_PEOPLE.find(p => p.field === field));
}

const lt_TYPE = kind => { const k = String(kind || "").toLowerCase(); return /company|news|press|product|about|team|careers/.test(k) ? "work" : /talk|podcast|video|webinar|interview|speech|slides/.test(k) ? "talk" : /project|case|portfolio|repo|code|tool|design/.test(k) ? "project" : "writing"; };
const lt_opened = (person, src) => { const read = person && person.read; return read === true || src.read === true || Array.isArray(read) && read.includes(src.id); };
function lt_first(name) {
  let n = lt_clean(name); if (!n) return "";
  if (n === n.toUpperCase()) n = n.toLowerCase().replace(/(^|[\s-])\p{L}/gu, c => c.toUpperCase());
  const w = n.split(" "); return /^(dr|prof|professor|sir|dame|mr|mrs|ms|miss|mx|rev)\.?$/i.test(w[0]) && w.length > 1 ? w[0].replace(/\.$/, "") + " " + w[w.length - 1] : w[0];
}

// Everything a message needs from one line of one source, in the right voice.
function lt_cite(person, src, line, company) {
  const type = lt_TYPE(src.kind), own = type !== "work", noun = own ? lt_clean(src.kind).toLowerCase() || "post" : "page", topic = lt_clean(src.topic), title = lt_clean(src.title).replace(/"/g, "'");
  const whose = own ? "your" : company ? lt_poss(company) : "your company's", about = topic ? ` on ${topic}` : title ? ` “${title}”` : "", opened = lt_opened(person, src);
  const ref = `${whose} ${noun}${about}`, say = Array.isArray(src.says) && src.says[line] || "";
  let quote = "";
  if (!say) { quote = lt_clean((src.lines || [])[line]).replace(/"/g, "'"); if (lt_words(quote) > 28) quote = lt_sentences((src.lines || [])[line])[0].replace(/"/g, "'"); if (lt_words(quote) > 28) quote = ""; }
  // What a page does: a post says, a talk said, a piece of work explains.
  const [told, act, also] = type === "talk" ? ["you said that", `In ${ref}, you said that`, "You also said that"] : type === "writing" ? ["you say that", `In ${ref}, you say that`, "You also say that"] : type === "work" ? ["it says that", `${ref} says that`, "It also says that"] : /case|write/i.test(src.kind) ? ["you explain that", `In ${ref}, you explain that`, "You also explain that"] : ["the page for it explains that", `The page for ${ref} explains that`, "It also explains that"];
  return { src, line, type, own, noun, topic: topic || title, ref, opened, say, quote, told, act, also, ask: Array.isArray(src.asks) && src.asks[line] || "", work: Array.isArray(src.work) && src.work[line] || "", verb: type === "talk" ? (/podcast/i.test(src.kind) ? "listened to" : "watched") : type === "project" && !/case/i.test(src.kind) ? "looked through" : "read", from: { source: src.id, line } };
}
const lt_poss = name => /s$/i.test(name) ? name + "'" : name + "'s";
const lt_question = q => q && !/^(I|I'm)\b/.test(q) ? q[0].toLowerCase() + q.slice(1) : q;
// Is the page about work this person does? Their field, their skills and titles, or something they have done must touch it.
const lt_VAGUE = lt_set("servic compan product project system process custom data report help start chang plan page call number wrote writ whole keep thing part busy full open book nobod everybod someth meet used easi real better");
function lt_fits(f, who, src, line) {
  const titles = [f.role, f.title, ...f.work.slice(0, 2).map(w => w.title)].join(" "), theirs = lt_family(who.job);
  if (theirs.some(x => lt_family(titles).includes(x))) return true;
  const theme = [src.topic || src.title, src.work && src.work[line], who.job].join(" "), clear = list => list.filter(x => !lt_VAGUE.has(x)), about = new Set(clear(lt_stems(theme)));
  return clear(lt_stems(titles + " " + f.skills.join(" "))).some(x => about.has(x)) || f.items.some(item => clear(lt_stems(lt_whole(item))).filter(x => about.has(x)).length > 1);
}

function writeOutreach(settings, me, job, person) {
  const given = settings && typeof settings === "object" ? settings : {}, who = person && typeof person === "object" ? person : {}, f = lt_facts(me, job), ok = lt_avoider(given.avoid);
  const pick = id => OUTREACH_CHOICES[id].options.some(o => o.id === given[id]) ? given[id] : OUTREACH_DEFAULT[id];
  const kind = OUTREACH_KINDS.some(k => k.id === given.kind) ? given.kind : OUTREACH_DEFAULT.kind, channel = pick("channel"), warmth = pick("warmth"), mention = pick("mention"), length = pick("length");
  const known = kind === "known" || who.known === true, calm = warmth === "calm", keen = warmth === "keen", excited = warmth === "excited", notes = [];
  let ask = pick("ask");
  // A stranger cannot vouch for someone they do not know, so they are never asked to.
  if (!known && ask === "referral" || !known && kind === "team" && ask === "cv") { ask = "question"; notes.push(["manager", "team"].includes(kind) ? "You don't know each other yet, so this asks about their work and not for a referral." : "You don't know each other yet, so this doesn't ask for a referral."); }
  if (kind === "applied" && ask === "cv") notes.push("They have your application already, so this asks if they need anything else.");
  const company = lt_firm(who.company) || f.company, first = lt_first(who.name), hi = (calm ? "Hello" : "Hi") + (first ? " " + first : calm ? "" : " there") + ",";

  /* Which of their pages, and which line of it: the one nearest to something the user has done. */
  const sources = (Array.isArray(who.sources) ? who.sources : []).filter(s => s && Array.isArray(s.lines) && s.lines.some(x => lt_clean(x)));
  const src = sources.find(s => lt_TYPE(s.kind) === mention) || sources.find(s => lt_TYPE(s.kind) !== "work") || sources[0];
  if (src && lt_TYPE(src.kind) !== mention) notes.push("Nothing of that sort was found, so this uses the nearest thing there is.");
  const said = f.items.filter(x => !lt_say(x, f).loose), clear = list => list.filter(x => !lt_VAGUE.has(x)), near = (item, s, i) => { const other = new Set(clear(lt_stems([s.lines[i], s.work && s.work[i]].join(" ")))); return clear(lt_stems(lt_whole(item))).filter(x => other.has(x)).length; };
  let line = 0, item = said[0] || f.items[0] || null, tie = 0;
  if (src) for (let i = 0; i < src.lines.length; i++) for (const x of said) { const n = lt_clean(src.lines[i]) ? near(x, src, i) : 0; if (n > 1 && n > tie) { tie = n; line = i; item = x; } }
  // A message has room for one or two sentences about the user's own work.
  if (item) item = { ...item, rest: item.result || lt_words(item.text) > 18 ? [] : item.rest.slice(0, 1) };
  const cite = src ? lt_cite(who, src, line, company) : null, usable = cite && (cite.say || cite.quote) ? cite : null, fits = !!usable && lt_fits(f, who, src, line), read = !!usable && usable.opened;
  const others = src ? src.lines.map((x, i) => i).filter(i => i !== line && lt_clean(src.lines[i])).map(i => lt_cite(who, src, i, company)).filter(c => c.say) : [], other = others[0] || null;

  /* Sentences. Only a page the user has opened may be spoken of as read, or as having moved them. */
  const cap = lt_cap, T = lt_t, plus = (runs, end) => [...runs, { t: end, mine: false }];
  const hook = c => !c ? null : c.say
    ? c.opened ? { calm: [T`I ${c.verb} ${c.ref}. ${cap(c.told)} ${c.say}.`], keen: [T`I ${c.verb} ${c.ref}. What stood out was that ${c.say}.`], excited: [T`I ${c.verb} ${c.ref}, and it made me want ${["applied", "noreply", "thanks"].includes(kind) ? "the job even more" : "to write to you straight away"}. ${cap(c.told)} ${c.say}.`] }[warmth] : [T`${cap(c.act)} ${c.say}.`]
    : c.quote ? [c.opened ? T`I ${c.verb} ${c.ref}, and ${excited ? "this line made me want to write to you" : "noted this line"}: “${c.quote}”.` : T`${cap(c.ref)} has this line: “${c.quote}”.`] : null;
  const brief = c => c && c.say && c.opened ? T`I ${c.verb} ${c.ref}. ${cap(c.told)} ${c.say}.` : null;
  const end = item && lt_result(item.result, f), long = item && lt_words(item.text) + lt_words(item.result) > 26;
  const tells = lead => { if (!item) return null; const loose = lt_say(item, f).loose, tail = !loose && !long && end.tail, v = lt_said(item, f, lead, tail || null); return tail || !end.v.length || long && lt_words(item.text) > 22 ? v : v.map(runs => [...runs, { t: " ", mine: false }, ...end.v[0]]); };
  const at = item && item.job >= 0 && f.work[item.job].company ? [{ t: "at ", mine: false }, lt_mine(f.work[item.job].company), { t: ", ", mine: false }] : [];
  const loner = item && !tie && !at.length, mine = !item ? lt_who(f) : tie ? tells([[{ t: "That's close to something I've done: ", mine: false }, ...at], [{ t: "I've done something close to that: ", mine: false }, ...at]]) : at.length ? tells([...lt_lead(item, f, true).slice(-1), ...lt_lead(item, f)]) : tells(["One thing I've done: ", ...(length === "short" ? [null] : ["Here's one thing I've done: "])]);
  // The job they want, with the enthusiasm on the kind of work and the role, where it is true without any page.
  const base = f.general ? T`I'm looking for ${f.X}` : T`I'm applying for ${f.X}`, plain = [plus(base, ".")], there = company && (fits || !usable) && f.general ? company : "";
  const wish = calm ? plain : excited ? [f.general ? there ? T`${base}, and I'd be really excited to do that work at ${there}.` : T`${base}, and it's work I'd be really excited to do.` : T`${base}, and I'm really excited about it.`] : [f.general ? there ? T`${base}, and I'd like to do that work at ${there}.` : T`${base}, and it's work I'd really like to do.` : T`${base}, and I'd very much like to do it.`];
  // Wanting to work on what the page is about: only when the user's own work touches it.
  const want = calm || !fits || !usable.work ? null : keen ? [T`I'd like to work on ${usable.work}.`, T`${cap(usable.work)}: that's work I'd like to do.`] : usable.own && read ? [T`I'd love to do work like yours, on ${usable.work}.`, T`I'd love to work on ${usable.work}.`] : [T`I'd love to work on ${usable.work}.`];
  const place = lt_logistics(f, "plain"), facts = f.city || f.country || f.start ? place.lead : null, q = usable && usable.ask;
  const ASK = {
    question: () => kind === "recruiter" ? { v: [f.general ? T`Do you have anything open that would suit?` : T`Is there anything in my background you'd want to know more about?`] } : kind === "applied" ? { v: [T`Is there anything you'd like to know that the application doesn't cover?`] } : kind === "thanks" ? { v: [T`Is there anything you'd like me to expand on before you decide?`] }
      : q ? { v: kind === "noreply" ? [T`I'd still like to ask you one thing: ${lt_question(q)}`] : [T`One question, if you have a minute: ${lt_question(q)}`, T`May I ask one thing? ${q}`], from: usable.from, short: T`${q}` } : usable && usable.own ? { v: [T`One question, if you have a minute: what would you do differently if you were starting that again?`], from: usable.from } : { v: [T`One question, if you have a minute: what is the team working on that needs help most?`] },
    ten: () => ({ v: known ? [T`Could you spare ten minutes to tell me about the team first?`] : kind === "thanks" ? [T`If another ten minutes would help you decide, I'm free to talk.`] : kind === "noreply" ? [T`Would you have ten minutes to talk in the next two weeks?`] : [T`Would you have ten minutes to talk in the next two weeks? If not, that's no problem at all.`] }),
    referral: () => ({ v: [T`Would you be comfortable referring me? If you'd rather not, that's completely fine.`] }),
    cv: () => ({ v: known ? [T`Would you be happy to pass my CV to whoever is hiring for it?`] : kind === "applied" ? [T`Is there anything else you need from me?`] : kind === "thanks" ? [T`If anyone else on the team would like my CV, please do pass it on.`] : [T`May I send you my CV?`] }) };
  const asked = ASK[ask]();
  const open = {
    known: f.general ? [T`I'm looking for ${f.X}, and thought of you${company ? `, since you're at ${company}` : " first"}.`] : [T`I'm applying for ${f.X}, and thought of you${company && company === f.company ? " because you work there" : " first"}.`],
    recruiter: wish,
    applied: excited ? [f.general ? T`I've sent in an application for a job I'd be really excited to do, and wanted to add one thing to it.` : T`I've applied for ${f.X}, which I'm really excited about, and wanted to add one thing to the form.`] : [f.general ? T`I've sent in an application, and wanted to add one thing to it.` : T`I've applied for ${f.X}, and wanted to add one thing to the form.`],
    noreply: [f.general ? T`I wrote to you a little while ago, and I know how easily messages slip down the list.` : T`I wrote to you a little while ago about ${f.X}, and I know how easily messages slip down the list.`],
    thanks: { calm: [f.general ? T`Thank you for your time in the interview.` : T`Thank you for your time in the interview for ${f.X}.`], keen: [f.general ? T`Thank you for the interview. I'd still very much like the job.` : T`Thank you for the interview for ${f.X}. I'd still very much like the job.`], excited: [f.general ? T`Thank you for the interview. I'd be really excited to do this job.` : T`Thank you for the interview for ${f.X}. I'd be really excited to do this job.`] }[warmth] };

  const units = [], add = (id, pri, v, more = {}) => { const u = { id, pri, need: !pri, v: (v || []).filter(Boolean), from: null, ...more }; if (!u.skip && (u.v.length || u.spare)) units.push(u); return u; };
  const LIMIT = 199, note = channel === "note", source = { from: usable && usable.from };
  if (note) {
    // LinkedIn cuts a note at 200 characters on a free account, so this one is built to fit.
    add("greeting", 0, [T`${hi}`], { spare: [T`Hello,`] });
    const shortAsk = { question: null, ten: [T`Could we talk for ten minutes?`], referral: [T`Would you be comfortable referring me?`], cv: known ? [T`Could you pass on my CV?`] : [T`May I send you my CV?`] }[kind === "thanks" ? "" : ask] || (kind === "thanks" && ask === "ten" ? [T`I'm free to talk again if that would help.`] : null);
    const glad = !excited ? null : [f.general && company ? T`I'd be really excited to work at ${company}.` : null, T`I'd be really excited to do the job.`, T`I'd be excited to work with you.`];
    if (["known", "recruiter", "applied", "noreply", "thanks"].includes(kind)) {
      const about = f.general ? { applied: [T`I've sent in an application.`], thanks: [T`Thank you for the interview.`], noreply: [T`I wrote to you a little while ago.`] }[kind] || plain : { known: [T`I'm applying for ${f.X}.`, T`I'm applying for ${f.shortX}.`], recruiter: [T`I'm interested in ${f.X}.`, T`I'm interested in ${f.shortX}.`], applied: [T`I've applied for ${f.X}.`, T`I've applied for ${f.shortX}.`], noreply: [T`I wrote a little while ago about ${f.shortX}.`], thanks: [T`Thank you for the interview for ${f.shortX}.`] }[kind];
      add("role", 0, about);
      if (glad) add("want", 1, glad);
      if (kind === "recruiter") add("me", 2, [...lt_who(f)]);
      const nudge = kind === "noreply" && ask === "question" && q;
      if (read && !nudge) add("hook", kind === "recruiter" ? 4 : 2, [excited && !glad ? T`I ${usable.verb} ${usable.ref} and it made me want to write.` : null, T`I ${usable.verb} ${usable.ref}.`], source);
      if (want && keen && read) add("want", 4, want, source);
      if (nudge) add("ask", 0, [excited ? null : T`I'd still like to ask about ${usable.ref}: ${lt_question(q)}`, T`I'd still like to ask: ${lt_question(q)}`, T`${q}`], source);
      else add("ask", 0, kind === "noreply" ? shortAsk || [T`Is now a better time?`] : kind === "applied" && ask !== "ten" ? [T`Is there anything else you need?`] : shortAsk || (kind === "recruiter" ? [f.general ? T`Do you have anything that would suit?` : T`Is the role still open?`] : kind === "known" ? [T`What's the team like?`] : [T`Is there anything else you'd like from me?`]));
    } else {
      const c = usable;
      if (c && (c.opened || ask !== "question")) add("hook", 0, [excited && c.opened ? T`I ${c.verb} ${c.ref}, and it made me want to write to you.` : null, c.opened ? T`I ${c.verb} ${c.ref}.` : T`I'm writing about ${c.ref}.`], source);
      if (!c && ask !== "question") add("hook", 0, [T`I'd like to know more about your team's work.`]);
      const short = f.general ? base : T`I'm applying for ${f.shortX}`;
      add("role", 1, excited ? [...wish, f.general ? T`${short}, and I'd be excited to do it.` : T`${short}, and I'm excited about it.`, T`I'd be excited to work with you.`, T`I'm excited to ask.`].slice(0, 3) : [...plain, plus(short, ".")]);
      if (want && !excited) add("want", 3, want, source);
      if (tie || !want) add("me", 4, item ? lt_said(item, f, lt_lead(item, f)) : null);
      if (ask !== "question") add("ask", 0, shortAsk || [T`What does the team need most help with?`]);
      else if (!c) add("ask", 0, [T`What does the team need most help with?`]);
      else { const what = c.ask ? c.ask : "What would you do differently now?"; add("ask", 0, c.opened ? [T`${what}`] : [T`I have a question about ${c.ref}: ${lt_question(what)}`, T`A question about ${c.ref}: ${lt_question(what)}`], source); }
    }
  } else {
    const slip = kind === "noreply", thanks = kind === "thanks", hooks = hook(usable) && [...hook(usable), length === "short" ? brief(usable) : null];
    add("greeting", 0, [T`${hi}`], { spare: [T`Hello,`, T`Hi there,`] });
    if (kind === "recruiter") {
      add("role", 0, open.recruiter, { spare: plain });
      const early = read && excited ? add("hook", 0, hooks, source) : null;
      // Somebody whose last job was in other work is better shown by what they did.
      const last = f.work[0], apt = !last || !item || !!lt_overlap(last.title, f.role + " " + f.title) || lt_family(last.title).some(x => lt_family(f.title || f.role).includes(x)), here = item && item.job === 0 && last.title && last.company;
      if (apt) add("me", 0, lt_who(f));
      add("me", apt ? 1 : 0, item && tells(here && apt ? ["There, "] : lt_lead(item, f)), { near: apt });
      if (!apt) add("me", 5, lt_who(f), { near: true });
      add("facts", 2, facts, { near: true });
      if (f.skills.length > 2) add("me", 3, [T`The skills I'd bring are ${lt_skills(f, 4)}.`]);
      const h = early || add("hook", 6, hooks, source); add("want", 7, want, { ...source, near: true, after: h });
      add("ask", 0, asked.v);
    } else {
      // Before the page has been opened, the role comes first and carries the enthusiasm.
      const early = !open[kind] && !read; if (open[kind]) add("role", 0, open[kind]); else if (early) add("role", 0, wish, { spare: plain });
      if (slip && !calm) add("role", 0, [excited ? T`I'm still really excited about the job.` : T`I'd still very much like the job.`], { near: true });
      if (kind === "known" && !calm) add("role", excited ? 0 : 3, [excited ? T`I'd be really excited to work with you.` : T`I'd very much like to work with you.`], { near: true });
      const h = add("hook", thanks && !read ? 3 : 0, hooks, source);
      if (usable && other && length !== "short") add("hook", slip ? 9 : 5, [T`${cap(other.also)} ${other.say}.`], { from: other.from, near: true, after: h });
      const w = !slip && loner ? add("me", 3, lt_who(f)) : null;
      if (mine && mine.length) add("me", slip || thanks ? 4 : 0, mine, { near: !!w });
      if (item && item.hard && !item.result) add("me", 7, lt_hard(item.hard, f), { near: true, after: units[units.length - 1] });
      if (want && !slip) add("want", length === "short" ? 4 : 1, want, source);
      if (!open[kind] && !early) add("role", 0, wish, { spare: plain, near: !!want });
      if (!item && f.skills.length > 1) add("me", 6, [T`The skills I'd bring are ${lt_skills(f, 3)}.`]);
      add("ask", 0, length === "short" && asked.short ? [...asked.v, asked.short] : asked.v, { from: asked.from || null });
      if (slip) add("ask", 0, [T`If now isn't the right time, there's no need to reply.`], { near: true });
      else if (!thanks && kind !== "applied") {
        if (ask === "question" && !known) add("ask", 6, [T`A line back would be plenty.`], { near: true });
        if (ask !== "cv") add("ask", 8, [known ? T`I can send my CV over whenever you like.` : T`I can send my CV if it's useful.`], { near: true });
      }
    }
    const site = channel === "email" && !known ? f.links[0] : "", lines = [channel === "email" ? f.name : lt_first(f.name), site].filter(Boolean), bye = channel === "email" ? (thanks ? "Many thanks," : "Best wishes,") : "";
    if (bye || lines.length) add("signoff", 0, [[...(bye ? [{ t: bye, mine: false }] : []), ...lines.map((t, i) => ({ t: (bye || i ? "\n" : "") + t, mine: true }))]], { spare: [lines.map((t, i) => ({ t: (i ? "\n" : "") + t, mine: true }))] });
  }

  const aim = { email: { short: 75, medium: 95, long: 120 }, message: { short: 65, medium: 80, long: 100 }, note: {} }[channel][length];
  let chosen = note ? lt_pick(units, LIMIT, ok, { size: t => t.length, hard: LIMIT }) : lt_pick(units, aim, ok);
  const flat = list => list.map(x => lt_plainText(x.runs)).join(" ");
  if (note && flat(chosen).length > LIMIT) {
    for (const id of ["me", "want", "hook", "role"]) if (flat(chosen).length > LIMIT) chosen = chosen.filter(x => x.u.id !== id);
    if (flat(chosen).length > LIMIT || !chosen.some(x => x.u.id !== "greeting" && x.u.id !== "ask") && kind !== "team" && kind !== "manager") {
      const short = [T`${hi} I have a short question about your work, if you have a minute.`, T`Hello, I have a short question about your work, if you have a minute.`].filter(Boolean).filter(ok).find(v => lt_plainText(v).length <= LIMIT);
      chosen = short ? [{ u: { id: "ask", from: null }, runs: lt_tidy(short) }] : [];
    }
  }

  // "Hi Maya, thank you" runs on in a note.
  if (note && chosen.length > 1 && chosen[0].u.id === "greeting" && /^(Thank|A question)/.test(chosen[1].runs[0].t)) chosen[1] = { ...chosen[1], runs: chosen[1].runs.map((x, i) => i ? x : { ...x, t: x.t[0].toLowerCase() + x.t.slice(1) }) };
  const parts = chosen.map((x, i) => { const p = { id: x.u.id, runs: x.runs, from: x.u.from || null }; if (i && (note || x.u.near && (chosen[i - 1].u.id === x.u.id || x.u.id === "role"))) p.join = true; return p; });
  const text = letterText(parts), sum = lt_plainText;

  /* Read these before sending: a reply will want a conversation about them. */
  const readFirst = [];
  if (src) {
    const used = parts.some(p => p.from), q1 = lt_clean(src.lines[line]);
    readFirst.push({ source: src.id, why: used ? `Your message rests on this line: “${lt_curl(q1.replace(/"/g, "'"))}.”` : "The page closest to your work.", done: lt_opened(who, src) });
    const rest = sources.filter(s => s !== src).sort((a, b) => (lt_TYPE(a.kind) === "work") - (lt_TYPE(b.kind) === "work"));
    const own = rest.find(s => lt_TYPE(s.kind) !== "work"), firm = rest.find(s => lt_TYPE(s.kind) === "work");
    if (own) readFirst.push({ source: own.id, why: `Gives you a second thing to talk about: “${lt_curl(lt_clean(own.lines[0]).replace(/"/g, "'"))}.”`, done: lt_opened(who, own) });
    if (firm) readFirst.push({ source: firm.id, why: "What the company says about its own work.", done: lt_opened(who, firm) });
  }

  /* For a week later. One new thought, then leave it. After a nudge there is no second nudge. */
  const seenLines = new Set(parts.filter(p => p.from).map(p => p.from.line)), fresh = others.find(c => !seenLines.has(c.line)) || other;
  const FOLLOW = {
    noreply: [null],
    known: [T`${hi} a quick nudge about ${f.general ? "my last message" : f.shortX}. If it's awkward for any reason, just say so and I won't mind.`],
    applied: [T`${hi} a short follow-up on ${f.general ? "my application" : T`my application for ${f.shortX}`}. Is there anything else you need from me? There's no rush.`],
    thanks: [T`${hi} I'm still very interested in ${f.general ? "the job" : f.shortX}. Do you have a date in mind for a decision?`],
    recruiter: [f.general ? T`${hi} a short follow-up to my last message. Has anything come up that might suit me?` : T`${hi} a short follow-up to my last message. Is ${f.shortX} still open? I can send my CV today if so.`] }[kind] || (fresh ? [
      T`${hi} one thing to add to my last message. ${cap(fresh.act.replace(/ (says|say|said|explains?) that$/, " also $1 that"))} ${fresh.say}. ${fresh.ask} There's no rush, and no problem if it isn't the right time.`, T`${hi} one more question after my last message: ${lt_question(fresh.ask)} There's no rush.`] : [T`${hi} a short follow-up to my last message. Is there someone else on the team I should ask? There's no rush.`]);
  const follow = FOLLOW.filter(Boolean).filter(ok).find(v => lt_words(sum(v)) < 55);

  const topic = usable && usable.topic, clip = (t, n = 7) => { const w = t.split(" "); return w.length <= n ? t : w.slice(0, n).join(" ").replace(/(?:\s+(?:and|or|the|a|an|to|of|for|in|on|at|with|what|that))+$/i, "").replace(/[,;:]$/, ""); };
  const job_ = f.title || f.role && cap(f.role);
  const SUBJECT = {
    recruiter: [job_ && (f.city ? `${clip(job_, 4)}, based in ${f.city}` : clip(job_)), "A question about open roles"],
    known: [f.title && `The ${clip(f.title, 4)} role`, "A small favour to ask"],
    applied: [f.title && `My application: ${clip(f.title, 5)}`, "One thing to add to my application"],
    noreply: [topic && ask === "question" && `Still a question about ${topic}`, "A short nudge"],
    thanks: ["Thank you for the interview", "Thank you for your time"] }[kind] || [ask === "ten" && usable && usable.own ? (lt_words(topic) < 5 ? `Ten minutes about ${topic}?` : `Ten minutes about your ${usable.noun}?`) : null, topic && cap(topic), "A question about your team's work"];
  const subject = channel === "email" ? cap(clip(SUBJECT.filter(Boolean).find(t => ok([{ t, mine: false }])) || "", 8)) : "";
  return { subject: lt_curl(subject), parts, length: text.length, words: lt_words(text), limit: note ? 200 : 0, text, readFirst, followUp: follow ? sum(lt_tidy(follow)) : "", notes: notes.map(lt_curl) };
}
