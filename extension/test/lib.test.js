// Run with: node --test extension/test
"use strict";
const test = require("node:test");
const assert = require("node:assert/strict");
const TG = require("../lib.js");

test("htmlToText keeps paragraphs and bullets, drops tags and scripts", () => {
  const html = "<h2>About</h2><p>We build&nbsp;tools &amp; things.</p><ul><li>Go</li><li>SQL</li></ul><script>alert(1)</script>";
  assert.equal(TG.htmlToText(html), "About\n\nWe build tools & things.\n\n- Go\n- SQL");
});

test("htmlToText handles descriptions escaped twice", () => {
  assert.equal(TG.htmlToText("&lt;p&gt;Hello &amp;amp; welcome&lt;/p&gt;"), "Hello & welcome");
});

test("htmlToText leaves plain text alone", () => {
  assert.equal(TG.htmlToText("  Line one\n\n\n\nLine two  "), "Line one\n\nLine two");
});

test("parseJSONLD finds a JobPosting inside @graph and skips broken blocks", () => {
  const blocks = [
    "{ not json",
    JSON.stringify({ "@context": "https://schema.org", "@type": "Organization", name: "Acme" }),
    JSON.stringify({
      "@graph": [
        { "@type": "WebPage" },
        {
          "@type": ["JobPosting"],
          title: "Backend Engineer",
          hiringOrganization: { "@type": "Organization", name: "Acme &amp; Co" },
          jobLocation: [{ address: { addressLocality: "Berlin", addressCountry: "DE" } }, { address: { addressLocality: "Berlin", addressCountry: { name: "DE" } } }],
          description: "<p>Write Go.</p>",
          datePosted: "2026-12-01",
          baseSalary: { currency: "EUR", value: { minValue: 70000, maxValue: 90000, unitText: "YEAR" } },
        },
      ],
    }),
  ];
  const jp = TG.fromJobPosting(TG.parseJSONLD(blocks));
  assert.equal(jp.title, "Backend Engineer");
  assert.equal(jp.company, "Acme & Co");
  assert.equal(jp.location, "Berlin, DE · Berlin, DE");
  assert.equal(jp.text, "Write Go.");
  assert.equal(jp.salary, "EUR 70,000–90,000 a year");
  assert.equal(jp.posted_at, "2026-12-01T00:00:00.000Z");
});

test("fromJobPosting marks remote roles and their allowed countries", () => {
  const jp = TG.fromJobPosting({ "@type": "JobPosting", title: "SRE", hiringOrganization: "Zed", jobLocationType: "TELECOMMUTE", applicantLocationRequirements: { "@type": "Country", name: "India" } });
  assert.equal(jp.company, "Zed");
  assert.equal(jp.location, "Remote (India)");
  assert.equal(jp.salary, "");
  assert.equal(jp.posted_at, "");
});

test("parseJSONLD returns null when the page has no posting", () => {
  assert.equal(TG.parseJSONLD(['{"@type":"Product"}']), null);
  assert.equal(TG.fromJobPosting(null), null);
});

test("salaryText handles single values and hourly pay", () => {
  assert.equal(TG.salaryText({ currency: "USD", value: { value: 55, unitText: "HOUR" } }), "USD 55 an hour");
  assert.equal(TG.salaryText({ currency: "INR", value: 1200000 }), "INR 1,200,000");
  assert.equal(TG.salaryText({ value: { unitText: "YEAR" } }), "");
});

test("canonicalURL turns list views into the posting and drops tracking", () => {
  assert.equal(TG.canonicalURL("https://www.linkedin.com/jobs/search/?currentJobId=4012345678&keywords=go"), "https://www.linkedin.com/jobs/view/4012345678/");
  assert.equal(TG.canonicalURL("https://www.linkedin.com/jobs/view/backend-engineer-at-acme-4012345678?trk=abc"), "https://www.linkedin.com/jobs/view/4012345678/");
  assert.equal(TG.canonicalURL("https://in.indeed.com/jobs?q=go&vjk=9a8b7c"), "https://in.indeed.com/viewjob?jk=9a8b7c");
  assert.equal(TG.canonicalURL("https://boards.greenhouse.io/acme/jobs/123?gh_src=x&utm_source=y&gh_jid=123#app"), "https://boards.greenhouse.io/acme/jobs/123?gh_jid=123");
  assert.equal(TG.canonicalURL("not a url"), "not a url");
});

test("guessFromTitle reads common tab titles", () => {
  assert.deepEqual(TG.guessFromTitle("Job Application for Data Engineer at Acme"), { title: "Data Engineer", company: "Acme" });
  assert.deepEqual(TG.guessFromTitle("Acme - Platform Engineer"), { title: "Platform Engineer", company: "Acme" });
  assert.deepEqual(TG.guessFromTitle("Careers"), { title: "Careers", company: "" });
});

test("companyFromURL reads ATS URLs", () => {
  assert.equal(TG.companyFromURL("https://jobs.lever.co/acme-labs/abc"), "Acme Labs");
  assert.equal(TG.companyFromURL("https://job-boards.greenhouse.io/zed/jobs/1"), "Zed");
  assert.equal(TG.companyFromURL("https://bigcorp.wd5.myworkdayjobs.com/en-US/careers/job/x"), "Bigcorp");
  assert.equal(TG.companyFromURL("https://wellfound.com/company/tiny-co/jobs/1"), "Tiny Co");
  assert.equal(TG.companyFromURL("https://example.com/careers"), "");
});

test("parsePairing accepts a bare code, a port and code, or the dashboard URL", () => {
  const tok = "ab".repeat(32);
  assert.deepEqual(TG.parsePairing(tok), { token: tok, port: 0 });
  assert.deepEqual(TG.parsePairing(`7779 ${tok.toUpperCase()}`), { token: tok, port: 7779 });
  assert.deepEqual(TG.parsePairing(`Dashboard: http://127.0.0.1:7781/\nCode: ${tok}`), { token: tok, port: 7781 });
  assert.equal(TG.parsePairing("short").token, "");
});

test("detailRows splits the name and skips empty values", () => {
  const rows = TG.detailRows({ name: "Ada Mary Lovelace", email: "ada@example.com", phone: "", github: "https://github.com/ada" });
  assert.deepEqual(rows, [
    { label: "First name", value: "Ada Mary" },
    { label: "Last name", value: "Lovelace" },
    { label: "Email", value: "ada@example.com" },
    { label: "GitHub", value: "https://github.com/ada" },
  ]);
  assert.deepEqual(TG.detailRows(null), []);
});

test("statusLabel and verdictLabel use the dashboard's words", () => {
  assert.equal(TG.statusLabel("shortlisted"), "Saved");
  assert.equal(TG.statusLabel("interview"), "Interviewing");
  assert.equal(TG.verdictLabel("apply"), "Worth applying");
  assert.equal(TG.verdictLabel("x"), "");
});

test("formReport separates what was filled in from what is left", () => {
  const plan = {
    open: 2,
    can_draft: true,
    answers: [
      { id: "1", label: "Email", kind: "email", answer: "a@example.com", source: "profile" },
      { id: "2", label: "Notice period", kind: "text", answer: "Now", source: "remembered" },
      { id: "3", label: "Why us?", kind: "textarea" },
      { id: "4", label: "Consent", kind: "checkbox", required: true, need: "tick it yourself" },
      { id: "5", label: "Nickname", kind: "text", source: "skipped" },
    ],
  };
  const r = TG.formReport(plan, { 2: "field is gone" });
  assert.deepEqual(r.done.map((x) => x.label), ["Email"]);
  assert.deepEqual(r.left.map((x) => x.label), ["Consent", "Notice period", "Why us?"]);
  assert.equal(r.drafts, true);
});

test("formReport warns about an AI answer nothing backs up", () => {
  const r = TG.formReport({ open: 0, can_draft: true, answers: [{ id: "1", label: "Why?", answer: "Because", source: "cv (AI)" }] }, {});
  assert.match(r.done[0].why, /read it/);
  assert.equal(r.drafts, false);
});

test("formFrame finds a job board's form inside a careers page", () => {
  assert.equal(TG.formFrame(["https://www.youtube.com/embed/x", "https://boards.greenhouse.io/embed/job_app?token=1"]), "https://boards.greenhouse.io/embed/job_app?token=1");
  assert.equal(TG.formFrame(["https://greenhouse.io.evil.example/x", "http://jobs.lever.co/x"]), "");
});

test("the extension never presses a button on the page", () => {
  const popup = require("node:fs").readFileSync(require("node:path").join(__dirname, "../popup.js"), "utf8");
  assert.ok(!/__tg\.click|\.submit\(|requestSubmit/.test(popup));
});
