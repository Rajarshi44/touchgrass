// Reads the job on the current page. Injected only when you click the toolbar button.
// It reads the page; it never changes it and never sends anything anywhere itself.
// The value of the last expression is what the popup receives.
(() => {
  "use strict";
  const TG = globalThis.TG;
  const $ = (sel, root = document) => {
    try {
      return root.querySelector(sel);
    } catch (_) {
      return null;
    }
  };
  const text = (el) => (el ? TG.tidy(el.innerText || el.textContent || "") : "");
  const first = (...sels) => {
    for (const s of sels) {
      const el = $(s);
      const t = text(el);
      if (t) return t;
    }
    return "";
  };
  const firstEl = (...sels) => {
    for (const s of sels) {
      const el = $(s);
      if (el && text(el).length > 80) return el;
    }
    return null;
  };
  const meta = (name) => {
    const el = $(`meta[property="${name}"]`) || $(`meta[name="${name}"]`);
    return el ? TG.tidy(el.getAttribute("content") || "") : "";
  };

  // __touchgrassTestURL lets the offline tests pretend to be on a job board. Pages can't set it:
  // extension scripts run in their own isolated world.
  const href = globalThis.__touchgrassTestURL || location.href;
  const host = new URL(href).hostname.replace(/^www\./, "");
  const url = TG.canonicalURL(href);

  // 1. schema.org JobPosting — most career sites and ATS pages publish it.
  const ld = TG.parseJSONLD([...document.querySelectorAll('script[type="application/ld+json"]')].map((s) => s.textContent));
  let job = ld ? TG.fromJobPosting(ld) : null;
  let how = job && job.title ? "structured" : "";

  // 2. Known boards whose pages lack JSON-LD, or show a job inside a list view.
  const SITES = [
    {
      test: /(^|\.)linkedin\.com$/,
      title: [".job-details-jobs-unified-top-card__job-title", ".jobs-unified-top-card__job-title", ".top-card-layout__title", "h1"],
      company: [".job-details-jobs-unified-top-card__company-name", ".jobs-unified-top-card__company-name", ".topcard__org-name-link", ".top-card-layout__second-subline a"],
      location: [".job-details-jobs-unified-top-card__primary-description-container .tvm__text", ".job-details-jobs-unified-top-card__bullet", ".topcard__flavor--bullet"],
      body: ["#job-details", ".jobs-description__content", ".jobs-description-content__text", ".show-more-less-html__markup", ".description__text"],
    },
    {
      test: /(^|\.)indeed\.[a-z.]+$/,
      title: ['[data-testid="jobsearch-JobInfoHeader-title"]', ".jobsearch-JobInfoHeader-title", "h1"],
      company: ['[data-testid="inlineHeader-companyName"]', '[data-company-name="true"]', ".jobsearch-InlineCompanyRating div"],
      location: ['[data-testid="inlineHeader-companyLocation"]', '[data-testid="job-location"]'],
      body: ["#jobDescriptionText"],
      salary: ["#salaryInfoAndJobType", '[data-testid="jobsearch-OtherJobDetailsContainer"]'],
    },
    {
      test: /greenhouse\.io$/,
      title: [".job__title h1", "h1.section-header", ".app-title", "h1"],
      company: [".company-name", ".job__header .company"],
      location: [".job__location", ".location"],
      body: [".job__description", "#content", ".job-post"],
    },
    {
      test: /lever\.co$/,
      title: [".posting-headline h2", "h2"],
      location: [".posting-categories .location", ".sort-by-location"],
      body: ['[data-qa="job-description"]', ".section-wrapper.page-full-width", ".content"],
    },
    {
      test: /myworkdayjobs\.com$/,
      title: ['[data-automation-id="jobPostingHeader"]', "h2"],
      location: ['[data-automation-id="locations"] dd', '[data-automation-id="locations"]'],
      body: ['[data-automation-id="jobPostingDescription"]'],
    },
    {
      test: /ashbyhq\.com$/,
      title: ["h1"],
      location: ['[class*="_location"]'],
      body: ['[class*="_descriptionText"]', '[class*="description"]'],
    },
    {
      test: /(^|\.)glassdoor\.[a-z.]+$/,
      title: ['[data-test="job-title"]', "h1"],
      company: ['[data-test="employer-name"]', '[data-test="employerName"]'],
      location: ['[data-test="location"]'],
      body: ['[class*="JobDetails_jobDescription"]', ".jobDescriptionContent"],
      salary: ['[data-test="detailSalary"]'],
    },
    {
      test: /(^|\.)wellfound\.com$/,
      title: ["h1"],
      company: ['a[href^="/company/"] h2', 'a[href^="/company/"]'],
      body: ['[class*="description"]'],
    },
  ];

  const site = SITES.find((s) => s.test.test(host));
  if (site) {
    const body = firstEl(...site.body);
    const found = {
      title: first(...site.title),
      company: site.company ? first(...site.company) : "",
      location: site.location ? first(...site.location) : "",
      text: text(body),
      salary: site.salary ? first(...site.salary).split("\n")[0] : "",
    };
    // On list views (LinkedIn, Indeed) JSON-LD can describe a different job than the one open on the right.
    const ldIsStale = job && found.title && job.title && !found.title.toLowerCase().includes(job.title.toLowerCase().slice(0, 20));
    if (!job || ldIsStale) {
      job = { posted_at: "", ...found };
      how = found.title || found.text ? "site" : how;
    } else {
      for (const k of ["company", "location", "salary"]) if (!job[k] && found[k]) job[k] = found[k];
      if (found.text.length > (job.text || "").length * 1.3) job.text = found.text;
    }
  }

  // 3. Any other page: the heading, the tab title, and the biggest block of text.
  if (!job || !job.title) {
    const fromOG = TG.guessFromTitle(meta("og:title"));
    const fromTab = TG.guessFromTitle(document.title);
    const guess = fromOG.company ? fromOG : fromTab.company ? fromTab : fromOG.title ? fromOG : fromTab;
    const h1 = first("h1");
    job = {
      title: h1 && h1.length < 140 ? h1 : guess.title,
      company: (job && job.company) || guess.company,
      location: (job && job.location) || "",
      text: (job && job.text) || "",
      salary: (job && job.salary) || "",
      posted_at: (job && job.posted_at) || "",
    };
    how = how || "page";
  }
  if (!job.company) job.company = TG.companyFromURL(href) || meta("og:site_name");
  if (!job.text || job.text.length < 200) {
    const candidates = [...document.querySelectorAll('[class*="description" i], [id*="description" i], [class*="job-details" i], article, main, [role="main"]')];
    let best = null;
    let bestLen = 0;
    for (const el of candidates.slice(0, 60)) {
      const n = (el.innerText || "").length;
      if (n > bestLen && n < 150000) {
        best = el;
        bestLen = n;
      }
    }
    const t = best ? text(best) : text(document.body).slice(0, 60000);
    if (t.length > (job.text || "").length) job.text = t;
  }

  // Your own selection wins: if the reader picked the wrong part, select the job text and click again.
  const sel = String(window.getSelection ? window.getSelection() : "").trim();
  if (sel.length > 200) {
    job.text = TG.tidy(sel);
    how = "selection";
  }

  const words = (job.text || "").toLowerCase();
  const jobWords = ["responsibilit", "requirement", "qualification", "experience", "what you'll do", "about the role", "you will", "apply"].filter((w) => words.includes(w)).length;
  const looksLikeJob = how === "structured" || (how === "site" && !!job.title) || (words.length > 500 && jobWords >= 2);

  return {
    url,
    title: TG.tidy(job.title).slice(0, 300),
    company: TG.tidy(job.company).slice(0, 200),
    location: TG.tidy(job.location).slice(0, 300),
    text: job.text || "",
    salary: TG.tidy(job.salary).slice(0, 120),
    posted_at: job.posted_at || "",
    how,
    looks_like_job: looksLikeJob,
    has_form: !!document.querySelector('input[type="email"], input[name*="email" i], input[autocomplete="email"], input[type="file"]'),
  };
})();
