package config

// Starter files written by `touchgrass init`. Users edit them; touchgrass never overwrites them.

const SettingsTemplate = `# touchgrass settings. Edit freely: every field is optional.
candidate:
  name: ""
  email: ""
  phone: ""
  location: ""            # where you live, e.g. "Lagos, Nigeria" or "Berlin, Germany"
  headline: ""            # one line about you, used in outreach
  graduation_date: ""     # YYYY-MM if you are a student
  years_experience: 0
  links: []               # GitHub, LinkedIn, portfolio
  needs_visa_sponsorship_abroad: false

search:
  roles:                  # what you are looking for, most wanted first
    - Software Engineer
  include_keywords: []    # a job title must contain one of these; empty = the usual words for your roles, "*" = any title
  exclude_keywords:       # titles with any of these are dropped
    - senior
    - staff
    - principal
    - director
    - sales
    - marketing
    - customer
    - support
  levels: [intern, entry, mid] # intern, entry, mid, senior, staff, principal, manager, director
  max_years_required: 2   # drop postings that ask for more years than this (0 = no limit)
  locations: []           # e.g. [India, Remote]; empty = anywhere
  max_posting_age_days: 45
  auto_scan_hours: 12     # opening the dashboard scans if the last scan is older than this; -1 = only when you ask

# Job sites searched with your roles, on top of the company boards in companies.yml.
# Each keeps the site's link and shows "via <site>". Remove a line to stop using it.
# Sources that need a key (free plans exist) turn on when you save the key on the Settings page:
#   jsearch      LinkedIn, Indeed, Glassdoor and more, through Google for Jobs   JSEARCH_API_KEY
#   google-jobs  the same, plus Naukri, through SerpApi                          SERPAPI_API_KEY
#   jooble       many job sites in 60+ countries                                 JOOBLE_API_KEY (+ JOOBLE_COUNTRY)
#   adzuna       India, US, UK and 16 more countries                             ADZUNA_APP_ID, ADZUNA_APP_KEY
#   reed         UK                                                              REED_API_KEY
#   web-search   LinkedIn, Indeed and Naukri links found by your own SearXNG     SEARXNG_URL (its address, no key)
sources:
  - freehire              # LinkedIn, Indeed and hundreds of other sites through freehire.me; free for personal use
  - offers                # the same site, asked for jobs that state visa help, housing or relocation
  - index                 # touchgrass's own index of company boards, rebuilt nightly: one small download
  - simplify-internships  # Simplify's GitHub list of open internships
  - simplify-newgrad      # Simplify's GitHub list of new-grad roles
  - vansh-internships     # vanshb03's GitHub list of open internships
  - speedyapply           # speedyapply's GitHub lists: internships and new-grad roles, US and worldwide
  - jobtech-sweden        # the Swedish employment service's open data; asked only when Sweden is in your places
  - eures                 # Europe's public employment services, 31 countries, every trade; asked only for places there
  - nhs-jobs              # health care in England and Wales; asked only when the UK is in your places
  - teaching-vacancies    # schools in England; asked only for school work in the UK
  - jobbank-canada        # the Government of Canada's job site; asked only when Canada is in your places
  - amazon                # Amazon's own job search
  - hn                    # Hacker News "Who is hiring?" monthly thread
  - himalayas             # remote jobs
  - remoteok
  - remotive
  - jobicy
  - weworkremotely
  - workingnomads
  - arbeitnow             # Germany and remote Europe
  - mycareersfuture       # the public job service of Singapore; asked only when Singapore is in your places
  - job-room              # the public job service of Switzerland; asked only for places there
  - nav                   # the public job service of Norway; asked only for places there
  - thehub                # startups in the Nordic countries; asked only for places there
  - getonbrd              # tech jobs in Latin America; asked only for places there
  - tokyodev              # tech jobs in Japan for English speakers; asked only when Japan is in your places
  - japandev              # the same, from another site
  - remotefirstjobs       # remote jobs
  - python-jobs           # the job board of python.org
  - golangprojects        # Go jobs
  - hasjob                # India's startup job board; asked only when India is in your places
  - authenticjobs         # design and web jobs
  - higheredjobs          # universities and colleges
  - jobspresso            # remote jobs
  - remotely              # tech jobs
  - realworkfromanywhere  # remote jobs open to every country
  - nodesk                # remote jobs
  - cryptocurrencyjobs    # blockchain companies
  - cryptojobslist        # blockchain companies
  # - adzuna
  # - linkedin            # reads LinkedIn's public job search directly. Against LinkedIn's terms: your choice
  # - indeed              # reads Indeed in touchgrass's browser window. Against Indeed's terms: your choice

compensation:
  currency: USD
  floors: []              # e.g. - {where: Germany, intern_monthly: 1200, fulltime_yearly: 50000, currency: EUR}
  notes: ""

apply:                    # applying through touchgrass
  mode: approve           # approve: you check each one before it's sent; batch: you pick several, it sends them; auto: it applies to good matches after each scan
  min_score: 4            # auto: only jobs scored at least this
  daily_cap: 5            # at most this many applications a day sent by touchgrass
  authorized_countries: []  # where you can already work without a visa, e.g. [India]
  salary_expectation: ""  # e.g. "€50,000 a year" or "Open to discussion"
  available_from: ""      # e.g. "Immediately" or "June 2027"
  willing_to_relocate: true
  how_did_you_hear: Company website
  pronouns: ""
  school: ""              # for "which university" questions
  degree: ""              # e.g. "B.Tech, Computer Science"
  accept_privacy_notices: false   # true lets touchgrass tick privacy and consent boxes for you
  facts: {}               # what most forms ask, answered once: over_18, on_site, non_compete, citizenship... (Settings → Applying lists them)
  answers: {}             # your own answers, keyed by words in the question, e.g. {"18 years": "Yes", "notice period": "Immediately"}

cv:                       # how your CVs and letters look; the CV page shows each theme
  theme: clean            # clean, classic, compact, bold, plain, academic, margin, airy
  accent: ""              # a colour like "#234a7c"; empty = the theme's own
  paper: a4               # a4 or letter

wellbeing:
  weekly_application_cap: 0    # 0 = no limit; a number makes touchgrass suggest stopping there each week
  rejection_streak_break: 5    # after this many rejections in a row, it suggests a day off
  daily_minutes_limit: 120     # time in touchgrass per day before it tells you to go outside
  rest_days: [sunday]

ai:
  provider: auto          # auto, harness, anthropic, openai, gemini, openrouter, groq, deepseek, mistral, xai, together, fireworks, ollama, lmstudio, custom
  model: ""               # empty = the provider's default
  language: en
  # triage_model: ""            # a cheaper model of the same provider takes a quick first look; weak fits skip full scoring
  # price_in_per_million: 0     # your model's price in US dollars per million tokens, to see what each job cost
  # price_out_per_million: 0
`

const CompaniesTemplate = `# Company job boards touchgrass scans. Add your own:
#   touchgrass company add <careers page URL>
# Supported ATS: greenhouse, lever, ashby, smartrecruiters, recruitee, workable, workday, oracle, ukg, bamboohr, personio, teamtailor, breezy, pinpoint, jazzhr, successfactors, rippling, gem, manatal, careersite
companies:
  - {name: Stripe, ats: greenhouse, board: stripe}
  - {name: Databricks, ats: greenhouse, board: databricks}
  - {name: Cloudflare, ats: greenhouse, board: cloudflare}
  - {name: Figma, ats: greenhouse, board: figma}
  - {name: Notion, ats: ashby, board: notion}
  - {name: Ramp, ats: ashby, board: ramp}
  - {name: Palantir, ats: lever, board: palantir}
  - {name: Rubrik, ats: greenhouse, board: rubrik}
  - {name: Atlan, ats: ashby, board: atlan}
  - {name: Composio, ats: ashby, board: composio}
`

const CVTemplate = `# Your Name

your.email@example.com · City, Country · github.com/you · linkedin.com/in/you

## Summary

Two or three lines about what you do best.

## Experience

### Role — Company (Mon YYYY – Mon YYYY)

- What you built, with a number if you have one.

## Projects

### Project name — short description

- What it does and what you did.

## Education

### Degree — University (YYYY – YYYY)

## Skills

Languages, frameworks, tools.
`

const KeysTemplate = `# touchgrass AI keys. This file stays on your machine (it is git-ignored).
# You need NO key if you use touchgrass from an AI tool (Claude Code, Codex, Cursor, Gemini CLI...)
# through its MCP server: that tool's model does the thinking.
#
# Otherwise set ONE key below. With ai.provider: auto in touchgrass.yml, the first key found is used.
ANTHROPIC_API_KEY=
OPENAI_API_KEY=
GEMINI_API_KEY=
OPENROUTER_API_KEY=
GROQ_API_KEY=
DEEPSEEK_API_KEY=
MISTRAL_API_KEY=
XAI_API_KEY=
TOGETHER_API_KEY=
FIREWORKS_API_KEY=
# For ollama, lmstudio or a custom OpenAI-compatible server, set ai.provider and ai.model in touchgrass.yml.
# custom also needs: AI_BASE_URL= and AI_API_KEY=
`

const GitignoreTemplate = `ai-keys.env
.touchgrass/
output/
`
