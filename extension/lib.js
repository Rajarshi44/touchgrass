// Pure helpers shared by the popup, the page reader and the form filler.
// No DOM, no chrome.* — so the same file runs in Node for tests.
(function (root) {
  "use strict";

  const MAX_TEXT = 200000;

  const ENTITIES = { amp: "&", lt: "<", gt: ">", quot: '"', apos: "'", nbsp: " ", ndash: "–", mdash: "—", hellip: "…", rsquo: "’", lsquo: "‘", rdquo: "”", ldquo: "“", bull: "•", middot: "·" };

  function decodeEntities(s) {
    return String(s).replace(/&(#x[0-9a-f]+|#\d+|[a-z]+);/gi, (m, e) => {
      if (e[0] === "#") {
        const n = e[1] === "x" || e[1] === "X" ? parseInt(e.slice(2), 16) : parseInt(e.slice(1), 10);
        return Number.isFinite(n) && n > 0 && n < 0x110000 ? String.fromCodePoint(n) : m;
      }
      const v = ENTITIES[e.toLowerCase()];
      return v === undefined ? m : v;
    });
  }

  // tidy collapses runs of spaces, keeps paragraph breaks, trims, and caps the size.
  function tidy(s) {
    return String(s || "")
      .replace(/\r\n?/g, "\n")
      .replace(/[ \t\u00a0\u200b]+/g, " ")
      .replace(/ *\n */g, "\n")
      .replace(/\n{3,}/g, "\n\n")
      .trim()
      .slice(0, MAX_TEXT);
  }

  // htmlToText turns a job description's HTML into readable plain text with bullets kept.
  function htmlToText(html) {
    let s = String(html || "");
    if (!/[<&]/.test(s)) return tidy(s);
    s = s
      .replace(/<(script|style|noscript|template)[\s\S]*?<\/\1>/gi, "")
      .replace(/<!--[\s\S]*?-->/g, "")
      .replace(/<br\s*\/?>/gi, "\n")
      .replace(/<li[^>]*>/gi, "\n- ")
      .replace(/<\/(p|div|section|ul|ol|li|h[1-6]|tr|table|blockquote|article|header|footer)>/gi, "\n")
      .replace(/<(p|div|section|ul|ol|h[1-6]|tr|table|blockquote)[^>]*>/gi, "\n")
      .replace(/<[^>]+>/g, "");
    s = decodeEntities(s);
    // descriptions are sometimes HTML-escaped twice
    if (/<\/?[a-z][^>]*>/i.test(s)) return htmlToText(s);
    let out = tidy(s.replace(/\n- *\n/g, "\n"));
    // list items sit on consecutive lines
    while (/(^|\n)(- [^\n]*)\n\n(?=- )/.test(out)) out = out.replace(/(^|\n)(- [^\n]*)\n\n(?=- )/g, "$1$2\n");
    return out;
  }

  function asArray(v) {
    return v == null ? [] : Array.isArray(v) ? v : [v];
  }

  function hasType(node, t) {
    return asArray(node && node["@type"]).some((x) => String(x).toLowerCase() === t);
  }

  // findJobPosting walks parsed JSON-LD blocks (arrays, @graph) for the first JobPosting.
  function findJobPosting(blocks) {
    const stack = [...asArray(blocks)];
    let guard = 0;
    while (stack.length && guard++ < 500) {
      const n = stack.shift();
      if (!n || typeof n !== "object") continue;
      if (Array.isArray(n)) {
        stack.push(...n);
        continue;
      }
      if (hasType(n, "jobposting")) return n;
      if (n["@graph"]) stack.push(...asArray(n["@graph"]));
      if (n.mainEntity) stack.push(n.mainEntity);
    }
    return null;
  }

  function placeName(p) {
    if (!p) return "";
    if (typeof p === "string") return p;
    const a = p.address || p;
    if (typeof a === "string") return a;
    const parts = [a.addressLocality, a.addressRegion, a.addressCountry && (a.addressCountry.name || a.addressCountry)]
      .map((x) => (typeof x === "string" ? x.trim() : ""))
      .filter(Boolean);
    return [...new Set(parts)].join(", ") || (typeof p.name === "string" ? p.name : "");
  }

  function salaryText(bs) {
    if (!bs || typeof bs !== "object") return typeof bs === "string" ? bs : "";
    const cur = bs.currency || "";
    const v = bs.value && typeof bs.value === "object" ? bs.value : { value: bs.value };
    const unit = String(v.unitText || bs.unitText || "").toLowerCase();
    const num = (x) => (x === undefined || x === null || x === "" ? "" : Number(x).toLocaleString("en-US"));
    let amount = "";
    if (v.minValue != null && v.maxValue != null && v.minValue !== v.maxValue) amount = `${num(v.minValue)}–${num(v.maxValue)}`;
    else amount = num(v.value != null ? v.value : v.minValue != null ? v.minValue : v.maxValue);
    if (!amount || amount === "NaN") return "";
    const per = { year: "a year", month: "a month", week: "a week", day: "a day", hour: "an hour" }[unit] || "";
    return [cur, amount, per].filter(Boolean).join(" ");
  }

  function isoDate(s) {
    if (!s) return "";
    const d = new Date(s);
    return isNaN(d) ? "" : d.toISOString();
  }

  // fromJobPosting maps a schema.org JobPosting to the fields touchgrass saves.
  function fromJobPosting(jp) {
    if (!jp) return null;
    const org = asArray(jp.hiringOrganization)[0];
    const company = typeof org === "string" ? org : (org && org.name) || "";
    let location = asArray(jp.jobLocation).map(placeName).filter(Boolean).join(" · ");
    const remote = asArray(jp.jobLocationType).some((x) => /telecommute|remote/i.test(String(x)));
    if (remote) {
      const where = asArray(jp.applicantLocationRequirements).map(placeName).filter(Boolean).join(", ");
      location = ["Remote" + (where ? ` (${where})` : ""), location].filter(Boolean).join(" · ");
    }
    return {
      title: decodeEntities(String(jp.title || jp.name || "")).trim(),
      company: decodeEntities(String(company)).trim(),
      location: decodeEntities(location).trim(),
      text: htmlToText(jp.description || ""),
      salary: salaryText(jp.baseSalary || jp.estimatedSalary),
      posted_at: isoDate(jp.datePosted),
    };
  }

  // parseJSONLD reads the text of <script type="application/ld+json"> blocks; bad JSON is skipped.
  function parseJSONLD(texts) {
    const out = [];
    for (const t of asArray(texts)) {
      try {
        out.push(JSON.parse(String(t).replace(/^\s*<!--|-->\s*$/g, "")));
      } catch (_) {
        /* sites ship broken JSON-LD all the time */
      }
    }
    return findJobPosting(out);
  }

  // canonicalURL strips tracking from job URLs, and turns list views into the posting's own URL.
  function canonicalURL(href) {
    let u;
    try {
      u = new URL(href);
    } catch (_) {
      return String(href || "");
    }
    const host = u.hostname.replace(/^www\./, "");
    if (/(^|\.)linkedin\.com$/.test(host)) {
      const id = u.searchParams.get("currentJobId") || (u.pathname.match(/\/jobs\/view\/(?:[^/]*?-)?(\d{6,})/) || [])[1];
      if (id) return `https://www.linkedin.com/jobs/view/${id}/`;
    }
    if (/(^|\.)indeed\.[a-z.]+$/.test(host)) {
      const jk = u.searchParams.get("vjk") || u.searchParams.get("jk");
      if (jk) return `https://${u.hostname}/viewjob?jk=${encodeURIComponent(jk)}`;
    }
    if (/(^|\.)glassdoor\.[a-z.]+$/.test(host)) {
      const jl = u.searchParams.get("jobListingId") || u.searchParams.get("jl");
      if (jl) return `https://${u.hostname}/job-listing/index.htm?jl=${encodeURIComponent(jl)}`;
    }
    const keep = new Set(["gh_jid", "jk", "jl", "jobid", "job_id", "id", "token", "p", "jobreq", "req", "pid", "ajid"]);
    for (const k of [...u.searchParams.keys()]) if (!keep.has(k.toLowerCase())) u.searchParams.delete(k);
    u.hash = "";
    return u.toString();
  }

  const TITLE_SPLITTERS = [
    /^job application for (.+?) at (.+?)$/i, // Greenhouse
    /^(.+?) at (.+?)(?: \| .*)?$/i,
    /^(.+?) - (.+?) \| (?:linkedin|indeed|glassdoor|wellfound)/i,
  ];

  // guessFromTitle splits a browser tab title into role and company when the page says nothing better.
  function guessFromTitle(docTitle) {
    const t = String(docTitle || "").replace(/\s+/g, " ").trim();
    for (const re of TITLE_SPLITTERS) {
      const m = t.match(re);
      if (m) return { title: m[1].trim(), company: m[2].trim() };
    }
    const lever = t.match(/^(.+?) - (.+)$/); // Lever: "Company - Role"
    if (lever) return { title: lever[2].trim(), company: lever[1].trim() };
    return { title: t, company: "" };
  }

  const BOARD_PATHS = [
    [/^(?:jobs|boards|job-boards)(?:\.eu)?\.greenhouse\.io$/, 1],
    [/^jobs(?:\.eu)?\.lever\.co$/, 1],
    [/^jobs\.ashbyhq\.com$/, 1],
    [/^apply\.workable\.com$/, 1],
    [/^jobs\.smartrecruiters\.com$/, 1],
    [/^ats\.rippling\.com$/, 1],
    [/^jobs\.jobvite\.com$/, 1],
    [/^careers\.kula\.ai$/, 1],
    [/^join\.com$/, 2, /^\/companies\//],
    [/^hrmos\.co$/, 2, /^\/pages\//],
    [/^herp\.careers$/, 2, /^\/v1\//],
    [/^www\.comeet\.com$/, 2, /^\/jobs\//],
    [/^wellfound\.com$/, 2, /^\/company\//],
  ];

  function titleCase(slug) {
    return slug
      .replace(/[-_]+/g, " ")
      .replace(/\s+/g, " ")
      .trim()
      .replace(/\b[a-z]/g, (c) => c.toUpperCase());
  }

  // companyFromURL reads the company out of ATS URLs like jobs.lever.co/acme or acme.wd5.myworkdayjobs.com.
  function companyFromURL(href) {
    let u;
    try {
      u = new URL(href);
    } catch (_) {
      return "";
    }
    const host = u.hostname.toLowerCase();
    const segs = u.pathname.split("/").filter(Boolean);
    for (const [re, idx, pathRe] of BOARD_PATHS) {
      if (re.test(host) && (!pathRe || pathRe.test(u.pathname)) && segs[idx - 1]) return titleCase(decodeURIComponent(segs[idx - 1]));
    }
    let m = host.match(/^([a-z0-9-]+)\.wd\d+\.myworkdayjobs\.com$/);
    if (m) return titleCase(m[1]);
    m = host.match(/^([a-z0-9-]+)\.(?:breezy\.hr|recruitee\.com|bamboohr\.com|teamtailor\.com|pinpointhq\.com|applytojob\.com|personio\.(?:de|com)|jobs\.personio\.de)$/);
    if (m) return titleCase(m[1]);
    return "";
  }

  function splitName(name) {
    const n = String(name || "").trim().replace(/\s+/g, " ");
    const i = n.lastIndexOf(" ");
    return i < 0 ? { first: n, last: "" } : { first: n.slice(0, i), last: n.slice(i + 1) };
  }

  // detailRows lists the profile values people paste into application forms, in form order.
  function detailRows(p) {
    if (!p) return [];
    const nm = splitName(p.name);
    const rows = [
      ["First name", p.first_name || nm.first],
      ["Last name", p.last_name || nm.last],
      ["Email", p.email],
      ["Phone", p.phone],
      ["City", p.location],
      ["LinkedIn", p.linkedin],
      ["GitHub", p.github],
      ["Website", p.website],
    ];
    return rows.filter(([, v]) => v && String(v).trim()).map(([label, value]) => ({ label, value: String(value).trim() }));
  }

  // ---------- popup wording ----------

  const STATUS_LABEL = { new: "New", shortlisted: "Saved", evaluated: "Scored", applied: "Applied", interview: "Interviewing", offer: "Offer", hired: "Hired", rejected: "Rejected", withdrawn: "Withdrawn", skipped: "Skipped", closed: "Closed" };

  function statusLabel(s) {
    return STATUS_LABEL[s] || s || "";
  }

  function verdictLabel(v) {
    return { apply: "Worth applying", consider: "Maybe — read the report", skip: "Probably skip" }[v] || "";
  }

  // parsePairing accepts what people paste: a bare token, "7778 <token>", or the dashboard URL plus the token.
  function parsePairing(s) {
    const str = String(s || "");
    const tok = (str.match(/\b[0-9a-f]{64}\b/i) || [])[0] || "";
    const pm = str.match(/(?:127\.0\.0\.1|localhost|\[::1\]):(\d{2,5})/) || str.replace(tok, "").match(/\b(\d{4,5})\b/);
    const port = pm ? Number(pm[1]) : 0;
    return { token: tok.toLowerCase(), port: port > 0 && port < 65536 ? port : 0 };
  }

  // formFrame finds an application form that a careers page shows inside a frame from a job board.
  function formFrame(srcs) {
    return (srcs || []).find((s) => /^https:\/\/([\w-]+\.)*(greenhouse\.io|lever\.co|ashbyhq\.com|workable\.com|smartrecruiters\.com|bamboohr\.com|recruitee\.com|teamtailor\.com|jobvite\.com|icims\.com|breezy\.hr|pinpointhq\.com|applytojob\.com)\//i.test(s)) || "";
  }

  // formReport turns the plan and what failed into what was filled in and what is left.
  function formReport(plan, failed, earlier) {
    const done = [...(earlier || [])];
    const left = [];
    for (const a of plan.answers || []) {
      if (failed[a.id]) left.push({ label: a.label, text: failed[a.id], required: a.required });
      else if (a.answer && !a.need) done.push({ label: a.label, text: tidy(a.answer).slice(0, 160), why: a.evidence ? `your CV: ${a.evidence}` : a.source === "cv (AI)" ? "written by AI, nothing in your CV backs it up: read it" : a.source });
      else if (a.need) left.push({ label: a.label, text: a.need, required: a.required });
      else if (a.kind === "textarea") left.push({ label: a.label, text: "optional" });
    }
    left.sort((x, y) => (y.required ? 1 : 0) - (x.required ? 1 : 0));
    return { done, left, drafts: !!plan.can_draft && plan.open > 0 && !plan.answers.some((a) => a.source === "cv (AI)"), saveFirst: plan.open > 0 && !plan.can_draft };
  }

  const TG = {
    formFrame,
    formReport,
    MAX_TEXT,
    tidy,
    decodeEntities,
    htmlToText,
    findJobPosting,
    fromJobPosting,
    parseJSONLD,
    salaryText,
    canonicalURL,
    guessFromTitle,
    companyFromURL,
    splitName,
    detailRows,
    statusLabel,
    verdictLabel,
    parsePairing,
  };
  root.TG = TG;
  if (typeof module !== "undefined" && module.exports) module.exports = TG;
})(typeof globalThis !== "undefined" ? globalThis : this);
