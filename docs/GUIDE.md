# The touchgrass guide

Everything touchgrass does, in detail. New here? Start with the [README](../README.md).

- [Features in full](#features-in-full)
- [Commands](#commands)
- [Connect an AI](#connect-an-ai)
- [Use it from an AI tool](#use-it-from-an-ai-tool)
- [Only what you said](#only-what-you-said)
- [Apply through touchgrass](#apply-through-touchgrass)
- [Writing to people](#writing-to-people)
- [Where jobs come from](#where-jobs-come-from)
- [Read replies from your email](#read-replies-from-your-email)
- [New matches on your phone](#new-matches-on-your-phone)
- [Share a public list](#share-a-public-list)
- [Privacy](#privacy)
- [How it works](#how-it-works)

## Features in full

| | |
|---|---|
| **Starts with a short list** | The home page shows what needs you today (a reply, a form waiting, a deadline on a job you saved), a few jobs picked for you from different companies and countries, and what closes soon. Every pick says why it is there. |
| **Reads before it recommends** | Many sources give only a title. After each scan touchgrass opens the 40 best matches on the employer's own board, compares the full text with your CV, checks the rules it states, and drops the ones already closed. The dashboard then goes on in the background for up to eight minutes (`touchgrass scan --deep` does the same): boards that send all their texts at once are read whole, one request each, and up to 1,000 more of the best matches one by one. Workday limits how often it may be asked, so its jobs are read slowly and may take several scans. A job nobody has read yet says "not compared" and shows no match number. |
| **Finds programmes job boards miss** | 91 internship programmes that take applications on their own pages: HENNGE's Global Internship Program, Google Summer of Code, research schemes, government and fellowship programmes. Each entry says who may apply, what it gives (pay, visa help, flights, housing), when it closes, and the sentence and date it was checked against. touchgrass reads those pages again every few days and marks the ones that changed. |
| **Remembers a no** | Press **Not for me** and that job never comes back. Say why, if you like, and similar jobs move down. Everything it learned this way is listed in Settings, where you can remove it. |
| **Finds jobs** | Two kinds of sources, all public and read the way their owners publish them. **Company boards**: Greenhouse, Lever, Ashby, Workday, SmartRecruiters, Recruitee, Workable, Oracle Recruiting, UKG, BambooHR, Personio, Teamtailor, Breezy, Pinpoint, JazzHR, Rippling, Gem, Manatal, Jobvite, softgarden, d.vinci, JOIN, Traffit, HireHive, easycruit, Homerun, Trakstar, Varbi, PageUp, Zoho Recruit, Comeet, Paylocity, Freshteam, Welcome Kit, CATS, Kula, HRMOS, HERP and Talentio (Japan), SAP SuccessFactors (paste the link of one of its jobs), and the careers sites of large employers that publish a list of their jobs for search engines (Microsoft, Mastercard, Adobe, UnitedHealth, Citi, L'Oréal, Sanofi, Boeing and others), plus any page with schema.org job data. Type a company name and touchgrass finds its board. **Job sites** searched with your roles: SimplifyJobs internship and new-grad lists, Amazon Jobs, Hacker News "Who is hiring", Himalayas, Remote OK, Remotive, Jobicy, We Work Remotely, Working Nomads, Arbeitnow, the public services EURES (31 European countries), Arbetsförmedlingen (Sweden), NHS Jobs, Teaching Vacancies (England), Job Bank (Canada), MyCareersFuture (Singapore), Job-Room (Switzerland) and Arbeidsplassen (Norway), TokyoDev and Japan Dev, The Hub (Nordic startups), Get on Board (Latin America), Hasjob (India), HigherEdJobs, python.org, Golang Projects, Authentic Jobs, Remote First Jobs, Jobspresso, Remotely, Real Work From Anywhere, Nodesk, two sites for blockchain jobs, and Adzuna (19 countries incl. India, free key). The same job from two places is kept once. A first scan takes a minute or two and shows its first picks while it is still reading. No logins. Out of the box it reads no site whose terms forbid it; LinkedIn and Indeed can be switched on, see [Where jobs come from](#where-jobs-come-from). |
| **Covers LinkedIn, Indeed, Naukri and Glassdoor, honestly** | Those sites forbid programs from reading them, so by default touchgrass doesn't (reading LinkedIn and Indeed directly is there, switched off, if you choose it). Their jobs still reach you: through a job search engine you bring a free key for (JSearch or Google Jobs list what is published on them; each job says "via LinkedIn", "via Indeed"…), and through the job-alert emails those sites send you, which touchgrass reads from your own mailbox. |
| **Checks the rules before it spends anything** | Before any AI call, plain code reads the posting for rules you don't meet: no visa sponsorship, citizenship or clearance, the wrong graduation year, students only, far more years than you have, a language your CV does not show. Such a job is marked with the posting's own sentence and costs nothing. You can still score it. |
| **Shows its evidence** | Every answer the AI drafts for a form shows the line of your CV it rests on, or says plainly that no line backs it. Every rule shows the posting's sentence. |
| **Checks before it sends** | Just before an application goes out, touchgrass confirms the posting is still open and that touchgrass has no record of you applying already, also when the same role is posted again under a new link. An application you sent elsewhere counts once you record it or its email is read. |
| **Reads its own CV back** | Each tailored PDF is read back as plain text, the way a tracking system reads it, to confirm your name, contact details, headings and at least 95% of the words survive. |
| **Measures its form filling** | `touchgrass bench` fills six application forms built like Greenhouse, Lever, Ashby, Workday, SmartRecruiters and Workable and counts the fields it got right. The number is in [BENCHMARK.md](BENCHMARK.md) and is checked on every change. `touchgrass questions` reads the public forms of your own best matches and says how many of their questions it can answer today. It fills in and sends nothing. |
| **Learns from your results** | Once you have ten scored applications with an outcome, the parts of the score that were higher on the ones that led to interviews count for more. It moves slowly while results are few. |
| **Remembers your answers** | Answer "notice period" once and every later form, on any site, gets it with no AI call. It lists the questions forms keep asking that are still unanswered. |
| **Shows what left your computer** | Settings → Privacy and data lists every request touchgrass sent: where, why and how big. Contents are never kept. |
| **Tells you what the AI cost** | Tokens per job, and dollars once you enter your model's price. Score the ten best matches in one go; an optional cheaper model takes a first look so the full scoring is spent on likely fits. |
| **Knows about visas** | Flags "no sponsorship" postings, and shows whether a company sponsored work visas before, from the USCIS H-1B employer data and the UK Home Office sponsor register, with the source and date. |
| **Follows every answer (read-only)** | One list of what came back: interview invites, tests, offers and rejections from companies you applied to, and answers to your referral asks and cold messages, including LinkedIn notices, out-of-office notes and addresses that bounced. It suggests status changes and you accept each one; it never sends, deletes or marks mail. |
| **Learns what works** | Reply and interview rates by source, level, score, tailoring and referral, whether the score predicts interviews, and the skills postings you want keep asking for. |
| **Ranks them for free** | Every posting gets an instant **tech match**: how much of the technology it names is already on your CV, and what's missing. Knowing PostgreSQL counts as knowing SQL, and TypeScript as JavaScript; "Spring 2028" and "R&D" are not read as Spring and R. No AI, no cost, so you know which 5 of 300 are worth a closer look. |
| **Scores the best ones** | AI scores a job from 1 to 5 across seven areas (role fit, skills, level and eligibility, pay vs your floor, location and visa, growth, posting quality). The model only gives judgments; touchgrass computes the score itself, so it can't be talked into a 5. |
| **Writes for each job** | Tailored CV (PDF, on one page when it fits), cover letter, outreach messages, interview prep with STAR stories, follow-up notes, answers to application questions, a recruiter's first read of your CV for that job, and a referral ask to the people you know there. Edit a draft yourself or say what to change ("shorter, lead with the Go work"); every version is kept and can be brought back. |
| **Practises the interview with you** | On a job's page, answer seven likely questions one at a time and get honest feedback on each. The stronger version it suggests uses only your CV and your own answer. After the real interview, write down what they asked: those questions come back when you practise for the same company or kind of job. |
| **Reads the offer before you sign** | Paste the letter. touchgrass shows pay, start and deadline, clauses to be careful with (fees, bonds, non-competes), what differs from the posting and what to ask, with a polite reply you can copy. Every point quotes the offer; a point it cannot quote is dropped. It is not legal advice. |
| **Checks the AI's work** | Scores rest on quotes from the posting and your CV. A blocker the posting does not state, or a strength your CV does not show, is taken out of the score and listed for you. A text in which the AI chose the words about you is held back until you say it is true. |
| **Prints your CV your way** | Eight CV themes, your own accent colour, A4 or Letter, with a live preview. A Word copy when a site wants one. |
| **Says only what you said** | A tailored CV is built from the lines of your own CV, word for word, each under its own job. In a letter, a message or a form answer, every sentence about you is one of your lines too. What the AI wrote beyond that is left out and listed. See [Only what you said](#only-what-you-said). |
| **Spots bad postings** | Flags roles reposted again and again (likely ghost jobs), old postings, "no visa sponsorship", and posting text written to manipulate AI screeners. |
| **Tracks everything** | Saved, applied, interviewing, offer, with history, notes, follow-up reminders and side-by-side comparison. Set an interview's time and place, and take every date (interviews, deadlines, follow-ups) to your own calendar as a file. Coming from a spreadsheet or another tool? Bring in its CSV or Markdown table. |
| **Finds companies worth moving for** | Best companies ranks employers by visa help, housing, relocation and flights, pay (by what it buys locally) and care for staff. Each tick shows the sentence in the company's own posting that proves it, in any of several languages. Offers that look like job fraud are flagged and ranked last. |
| **Puts the referral first** | Import your LinkedIn connections export once; a job where you know someone shows them above the Apply button, with a drafted ask. You send it yourself. |
| **Finds the right person, and helps you write something worth reading** | For any job, touchgrass reads the company's own site and blog, asks a free web search who works there, and lists them, those in the job's city first: who they are, what they wrote, their LinkedIn, GitHub, personal site and any address they publish, each with the page it came from. It then reads what that person writes and drafts an email, a LinkedIn note and one follow-up, either to introduce yourself or to ask about a referral. Every statement is checked against the page it rests on, and you get the two or three pages to read before you send it. You send it yourself. See [Writing to people](#writing-to-people). |
| **Sets up once** | Write your name, add your CV, and answer short questions: which jobs, levels, places, visas and pay, what you won't accept, what you are proud of, and how your letters should read. It works without a CV too, and one short form is there if you prefer it. |
| **Imports your CV** | Drop in a PDF (LaTeX ones too), Word file or text CV; it becomes editable Markdown. |
| **Saves from any site** | A [browser extension](../extension/README.md) saves the job you're looking at from any site, shows its CV match, referral and visa hints, gives you copy buttons for your details, and marks it applied when you say so. On an application form, press **Fill in this form** and it fills in what your profile, settings and CV answer. You check it and press Submit yourself. |
| **Applies for you, your way** | touchgrass opens the company's real application form in its own browser, fills it from your profile and CV, attaches the tailored CV, and sends it: after you check each one, for a batch you pick, or automatically above a score you set. It stops and shows you the window for a CAPTCHA, a sign-in or a question your CV can't answer. See [Apply through touchgrass](#apply-through-touchgrass). |
| **Keeps you sane** | A break suggestion after a run of rejections, a daily time budget and rest days. No streaks and no targets; set a weekly limit yourself if you want one. It never blocks you. |

touchgrass **applies only the way you chose, and never sends a message for you.** Applying is off-limits until you pick a mode; the default asks you before every application.

## Commands

```bash
touchgrass init                 # ~/touchgrass: touchgrass.yml, companies.yml, cv.md, ai-keys.env
touchgrass ui                   # http://localhost:7777: the first visit asks for your CV and what you want
# without the dashboard: touchgrass cv import resume.pdf, then edit touchgrass.yml
```

Everything in the dashboard is also a command:

```bash
touchgrass demo                          # the dashboard on made-up data
touchgrass today                         # what needs you, today's picks, what closes soon
touchgrass scan                          # read every board and job site, keep matches (--deep goes on reading texts for up to 8 minutes)
touchgrass questions --answers           # how many questions on your matches' real forms it can answer, and each answer
touchgrass interview 3f9a1c "2027-01-05 14:00" --where https://meet.example.com/abc
touchgrass calendar --out dates.ics      # interviews, deadlines and follow-ups for your calendar
touchgrass write 3f9a1c cv --change "shorter, lead with the Go work"   # also --versions and --restore
touchgrass shortcut                      # add touchgrass to your Start menu or apps
touchgrass internships --open            # programmes taking applications now
touchgrass pass 3f9a1c --why place       # not for you: never shown again
touchgrass import tracker jobs.csv       # bring in applications you tracked elsewhere
touchgrass growth                        # how many boards it knows, and how many it found itself
touchgrass sources                       # which job sites are on, and what needs a key
touchgrass company add "Scale AI"        # find a company's job board by name (or paste its careers link)
touchgrass jobs --level intern --country japan --visa --order fit
touchgrass add https://jobs.lever.co/acme/1234 --eval
touchgrass eval 3f9a1c                   # score one job (ids can be shortened)
touchgrass eval --top 10                 # score the ten best-matching unscored jobs
touchgrass learn                         # re-weight scores from your own results
touchgrass memory                        # answers remembered across forms, and questions still open
touchgrass outbound                      # every request that left this computer
touchgrass bench                         # how accurately it fills forms, measured
touchgrass practice-companies            # twelve invented employers on your computer, to try applying without sending anything
touchgrass write 3f9a1c cv               # tailored CV → PDF
touchgrass status 3f9a1c applied
touchgrass mail                          # replies from employers in your email → suggested status changes
touchgrass visa download && touchgrass visa Stripe   # did they sponsor visas before?
touchgrass insights                      # what's working, skills to learn next
touchgrass backup                        # everything in one zip (restore with touchgrass restore)
touchgrass grass                         # how you're pacing this week
touchgrass help                          # everything else
```

## Connect an AI

1. **No key: use touchgrass from your AI tool.** Add touchgrass as an MCP server to Claude Code, Codex, Cursor, Gemini CLI, VS Code, Windsurf, Zed or Claude Desktop. Your AI tool does the thinking with its own model; touchgrass supplies the data, the prompts and the checks. See [docs/MCP.md](MCP.md).
2. **No key: let touchgrass drive an installed AI tool.** If `claude`, `codex`, `gemini` or `opencode` is on your PATH, touchgrass offers to use it for the dashboard's Score and Write buttons. It asks first, because that counts against your plan with that tool.
3. **An API key.** Paste one into `ai-keys.env` (or on the Settings page): Anthropic, OpenAI, Gemini, OpenRouter, Groq, DeepSeek, Mistral, xAI, Together, Fireworks — or a local model through Ollama, LM Studio or any OpenAI-compatible server. See [docs/AI.md](AI.md).

No AI at all? `touchgrass eval <id> --prompt` prints the full prompt for any chat window, and `--save answer.json` stores the answer.

## Use it from an AI tool

With the MCP server connected, ask in plain words:

> *"Scan for new jobs and show me the five best matches for an internship."*
> *"Score the Rubrik intern role and tell me what's missing from my CV."*
> *"Write a tailored CV and a cover letter for it, then mark it applied."*

Tools exposed: `touchgrass_status`, `scan_jobs`, `list_jobs`, `get_job`, `add_job`, `evaluate_job`, `save_evaluation`, `write_document`, `save_document`, `set_status`, `check_job`, `wellbeing`, `followups`, `compare_jobs`, `add_company`, `today`, `find_jobs`, `internship_programmes`, `not_for_me`, `import_tracker` and more: the full list is in [docs/MCP.md](MCP.md).

## Only what you said

An AI that writes about you will sometimes add things: a bigger title, a tool from the posting, a number. Looking for such mistakes afterwards always misses some, so touchgrass goes the other way.

- **CV.** The AI only chooses and orders. touchgrass then builds the CV from your own lines, each under the job, school or heading it stands under in your CV. A line that limits the ones around it (“unpaid”, “not finished”, “team of six”) stays with them. Where it is not certain which line belongs to which, nothing is moved or dropped. The page lists the lines of your CV that this version leaves out.
- **Letters, messages and written form answers.** What the AI writes only points to a line; what goes into the text is that line itself:
  - **About you**: a line of your CV with its job, “At Acme, I built …”. Where “I” in front of it could change what it says, it is quoted instead: *From my CV: “Head of kitchen, 40 covers”*. A remark such as “volunteer”, “tutorial” or “with 5 others” always comes along.
  - **About the employer**: a whole sentence of their posting, in quotation marks: *You write: “…”* or *Under “Requirements”, you list “…”*.
  - **The rest**: a greeting, a wish or a thank-you from a fixed set, a farewell and your name.

  A sentence the AI put in other words, or got wrong, is replaced by your closest line, or left out. The page shows each change under the text. When little remains, touchgrass writes a short plain letter from your best lines.
- **Your own additions.** Type what you like. What you write is yours, and touchgrass marks what your CV does not show.
- **If you want the AI to choose the words,** tick “Let the AI choose its own words about me” in Settings → Writing. Those texts are checked for claims your CV does not make, and wait until you confirm them.

What this cannot do: know whether your CV is true or was imported correctly, stop a reader from concluding more than a line says, or judge whether the chosen lines give a fair picture. It proves letters sentence by sentence only in English; in other languages the CV works the same way, but a letter waits for you to confirm it. And the wording is plainer than an AI's own: true, but stiff in places, so read it once and add a sentence of your own. [What testers found](BENCHMARK.md#only-the-users-own-words)

## Apply through touchgrass

Press **Apply through touchgrass** on a job (or run `touchgrass apply <id>`). touchgrass opens the posting's real application form in its own Chrome or Edge window, fills every field it can, and shows you each answer with where it came from: your profile, your settings, a saved answer, your CV, or a draft from the AI based only on your CV.

Pick how much it does alone under **Settings → Applying** (`apply.mode` in `touchgrass.yml`):

| Mode | What happens |
|---|---|
| `approve` (default) | You see the filled answers and a screenshot of the form, fix anything, and press **Send application**. |
| `batch` | Press **Select several** on the Jobs page, tick jobs, and press **Apply through touchgrass**. It sends each one without asking again, except where the CV or letter written for that job says something your own CV does not: that one waits for you. In `approve` mode the same button only prepares them. |
| `auto` | After every scan it applies to new jobs scoring at least `min_score`, up to `daily_cap` a day. It skips your rest days. The limits below always hold. |

**Limits on `auto` that no setting lifts.** It starts only after you have read and sent five applications yourself. It sends at most 20 a day, one per company in 30 days, only to jobs scored 3.5 or more, and never to a recruiter's repost. An AI answer that no line of your CV backs holds the application for you. A job it has tried once is never tried again, and three failures in a row stop the run.

**Work history.** Many employers want every job typed in again, though it is in your CV. touchgrass copies employer, title, months and duties from your CV, presses "Add another position" until there is a block for each job, and ticks "I still work here" where that is true. If it cannot read every job in your CV with certainty, it leaves all of them to you: a list with one job mixed up is worse than an empty one. Exact days are not in a CV, so a form that wants them asks you. School, degree, subject and years come from the first entry of your education section in the same way.

**Other people, and favours.** A referee, or somebody to call in an emergency, is always asked of you, never filled with your own name. A consent the form needs is ticked only if you allowed that in Settings; one that is optional, such as a talent pool or a newsletter, stays empty.

**When a site objects after sending.** Some forms show their rules only then: "digits only", "80 words at most". touchgrass puts each complaint beside the answer it is about, and nothing goes out again until you press Send. There is one exception: when the only complaint is about the spaces in your phone number, it writes the same number without them and sends the form once more. When a site answers with an error page, touchgrass does not call the application sent or failed. It asks you to look for an email, because sending again could apply twice.

**Try it first.** `touchgrass practice-companies` starts twelve invented employers on your computer, from a small shop's short form to a company with several pages, an emailed code or a sign-in. Add one of their links as a job and apply. Nothing leaves your computer, and `/inbox` behind each address shows what that company received.

**Questions most forms ask.** Under **Settings → Applying** you can answer 20 common questions once: citizenship, notice period, whether you worked there before, and so on. Anything you leave on "Ask me" comes back to you. Promises such as "I wrote this without AI" always do.

What it never does:
- **Invent answers.** A question your CV and settings don't answer (start date, "why us", anything personal) waits for you. Typed answers are checked against your CV like everything else.
- **Accept a notice for you,** unless you turned on `accept_privacy_notices`.
- **Solve a CAPTCHA, type your password, or create an account.** When a form needs one, touchgrass brings its window to the front. Do that part yourself; touchgrass then fills in each form page as it appears, leaves alone what you typed, and never presses a button there. It records the application when the site confirms.

**Connected sites.** Some employers make you sign in to apply: Workday tenants and company candidate portals. Add the site under **Settings → Applying** (`touchgrass sites add <url>`). touchgrass opens it in its own browser, you sign in once there, and the session stays in `.touchgrass/browser`. touchgrass then applies there and reads each site's "My applications" page for status changes, which you accept like email suggestions.

**Gmail.** With email set up, the "we received your application" message marks the application as confirmed, and later replies (interview, test, offer, rejection) become status suggestions.

Every sent application keeps its answers, a screenshot of the form, the time, and the confirmation (`touchgrass applications`).

## Know the company before you apply

Every job page has a box **What people say about** the company, and **Companies** looks up any company you type (`touchgrass company insights "<name>"`). touchgrass gathers, in about half a minute:

- **Ratings side by side** from Glassdoor, Blind, Indeed, AmbitionBox, Comparably and kununu, with the parts they rate (pay, balance, management).
- **Recent reviews,** good and bad, with the role and date.
- **Reported pay** for your kind of job, and **what candidates say about the interviews**. Your interview prep uses these.
- **News** such as layoffs.
- **People who offer referrals** on Blind, Fishbowl and Reddit from the last two years. Those writers are anonymous, so you answer under their post. Employees who offer one on LinkedIn, under their own name, are listed too.

touchgrass does not open the review sites, which forbid programs. It reads what free web searches show of them, keeps short parts, and links to the rest. So a small company may have little, and a review can be missing. If a site knows the company by another name, the page says so. **Sum them up** asks your AI for the points several reviews share (one AI call).

**The steps on a job page** show how far you are: know the company, write to someone, CV and letter, apply, their answer. The last one fills itself in from your email once it is connected.

## Writing to people

Open a job and look for **People to write to**, or run `touchgrass people <id>` and `touchgrass message <id> "<name>"` (add `--referral` to ask for a referral).

- **It works for any kind of employer.** A hotel or a factory rarely names its recruiters, and some sites refuse programs. A web search by [Exa](https://exa.ai) then finds who works there now, or by [Parallel](https://parallel.ai) or [You.com](https://you.com) when Exa has had enough for the day. All three offer this to programs free, without an account; they receive the company's name, its domain, the kind of job and its place, the people's names when it looks for their websites, and nothing about you. When all three want a break, touchgrass says so and waits; a free Exa key of your own (Settings) gives you more. Results can be out of date, so open the person's LinkedIn before you write. Turn it off under **Settings → Email and alerts**.
- **Where people come from:** the company's site, team page and blog, the posting, Y Combinator's company page, the author of a Hacker News hiring post, public members of the company's GitHub organisation, and your own LinkedIn connections export. If you know someone better, add them by hand.
- **Who comes first:** people you know and people who offered a referral in public. Then, taking turns, recruiters or HR and people in your field who have been there three to five years. Then everybody else.
- **When nobody published an address,** touchgrass looks at what the web search shows of the person's LinkedIn profile, then for their GitHub profile and own website, and reads that website for an address or contact form. It keeps a site only when something proves it is theirs, because names repeat. You can do one more thing that touchgrass can't: open **Find their address**, follow the link to their LinkedIn contact info, copy it, and paste it. People you are connected with often show it to you.
- **Where addresses come from:** only public pages that show them, such as the company's site, the person's own site, a speaker page or a press release. Each address links to its page. touchgrass never makes one up from the company's usual format: when nobody published it, it says "No public email". With your own [Hunter](https://hunter.io) key it asks Hunter too, and keeps only addresses Hunter saw on a page or tested. An address seen only on GitHub is never used, because GitHub's rules forbid that. Addresses sold by contact brokers are not used either.
- **What it leaves alone:** LinkedIn profiles (you get ready-made searches to open yourself), sites that refuse programs, and anything `robots.txt` excludes.
- **What it checks:** each claim must be found, word for word, in the page it names. Numbers and tools must be in your CV or on their pages. Lines like "I've been using your product" are flagged, because only you know if they are true.
- **Asking for a referral:** someone you know gets a direct, easy-to-decline ask. A stranger gets a question about their work first, unless they offered referrals in a public post; then you may ask directly, and the message says where you saw it.
- **One reminder:** a week after a message went out, touchgrass suggests one follow-up, then stops. With your email connected it sees by itself what you sent and who answered.

## Where jobs come from

Every source that is on by default is a public API, a feed, or a public job page that the site's robots.txt leaves open to programs. A source for one country is asked only when that country is among your places. Each job shows where it was found, with a link back. Turn sources on and off under **Settings → Where jobs come from**, or with `sources:` in `touchgrass.yml`.

**Any kind of work.** Pick the roles you want and touchgrass looks for the words job titles in that field use: “Marketing Executive” also finds “Marketing Intern”, “Accounts Assistant” also “Junior Accountant”. The match with your CV knows about 150 skills outside software, from bookkeeping to nursing. Change your roles or levels and every list follows; jobs found earlier that no longer fit are counted below the list and stay one press away. The lists of internships still hold mostly software, data and research programmes.

**Any country.** Set where you live and where you want to work: a city, a country or a region (`Lagos`, `Sweden`, `Europe`, `LATAM`, `Remote`, or `Remote in India` for remote jobs open to people there). Leave the locations empty to search everywhere, with your own country first. Job titles are searched as you write them, so add local ones (`Softwareentwickler`, `Desarrollador`) to your roles to find postings in that language.

**The shared job index.** A GitHub Action in this repository reads a list of public company boards every night ([index/](../index/)) and publishes one file, once the repository runs its Actions. Until that file exists a scan simply leaves it out. A scan downloads that file, so it is quick and puts no load on the boards. To read all of them yourself at any time, press Read all boards under **Settings → Where jobs come from** or run `touchgrass index local`: no key, no limit. `touchgrass index discover` finds new boards in Common Crawl, a free public archive of the web. It is the same file for everyone and nothing about you is sent to get it. Add a company with a one-line pull request.

**The list of sources grows by itself.** Nobody has to keep it up by hand:

- Every scan looks at where each posting really lives. When it sits on a company board touchgrass did not know, that board is remembered and read from then on.
- Every full scan also reads the 1,500 company boards it has not read for the longest time (for 75 seconds at most), so that all of them come round.
- Some lists leave out where a job is. When such a job fits otherwise, touchgrass opens its page and reads the place there, for up to 40 jobs per source in one scan; the rest follow in later scans.
- Opening the dashboard starts a scan when the last one is more than 12 hours old (`auto_scan_hours`; `-1` turns it off).
- In this repository, one workflow looks for new companies every day and commits those with open jobs ([the current list](../index/README.md)). Another rebuilds the shared index every night, right after it.

To add a programme, copy an entry in [programmes.yml](../internal/programmes/programmes.yml): it needs the sentence from the organiser's page that proves the dates.

**LinkedIn, Indeed, Naukri, Glassdoor, Internshala and Wellfound** forbid programs from reading their sites, so out of the box touchgrass does not. Their jobs also reach you these ways, without touchgrass reading those sites in a scan. The first is on by default and needs nothing from you.

| Way | What you do | What you get |
|---|---|---|
| [freehire.me](https://freehire.me), a free open-source aggregator | Nothing: it is on, with no key. | Postings published on LinkedIn, Indeed, Naukri, foundit, Shine, Instahyre, Cutshort and hundreds of other sites. Its free API is for your own job search; republishing its postings needs its paid plan. |
| A job search engine, with your own key | Paste a key on the Settings page. JSearch (openwebninja.com) and Google Jobs through SerpApi both have free plans; Jooble, Adzuna and Reed too. | Postings published on LinkedIn, Indeed, Glassdoor, Naukri and many more. Each job shows the site it came from. |
| Your own web search | Run [SearXNG](https://docs.searxng.org), a free search engine for your own computer, allow `json` under `search.formats`, and save its address on the Settings page. No key. | LinkedIn, Indeed and Naukri postings that search engines list. Only the title, place and a snippet; Indeed results do not name the employer. |
| Their job-alert emails | Set up alerts on those sites and connect your email (below). Every scan then reads them by itself; Check email does it on demand. | The jobs they email you, added to your list. Reading titles and companies out of these emails is best effort: the emails have no published format. |
| One job at a time | `touchgrass add <link>`, or the browser extension. | The job you are looking at. |

**Reading LinkedIn and Indeed directly (off; your choice).** Settings → Where jobs come from has two more sources, `linkedin` and `indeed`, that are never on unless you tick them. Both break those sites' terms, and the site may block your network for a while. To keep that unlikely they never use your account, read a few pages per scan with a pause between pages, and stop the moment the site refuses.

- `linkedin` reads LinkedIn's public job search, the pages anyone sees without signing in.
- `indeed` opens Indeed in touchgrass's own browser window, because Indeed refuses anything that isn't a browser. If Indeed asks whether you're human, you answer; touchgrass never does.

## Read replies from your email

Connect the mailbox you apply from under **Settings → Email and alerts**, with an **app password**, never your normal one. Or add `TOUCHGRASS_IMAP_USER` and `TOUCHGRASS_IMAP_PASSWORD` to `ai-keys.env`. Gmail, Yahoo, iCloud, Zoho and most addresses on your own domain are found automatically; for others, add the mail server (`TOUCHGRASS_IMAP_HOST`).

**Outlook, Hotmail and Live** refuse every password for reading mail; they want a sign-in at Microsoft. touchgrass can do that with permission to read mail and nothing else, but Microsoft asks for a registered app:

1. Open [entra.microsoft.com](https://entra.microsoft.com) → App registrations → New registration. It is free. Choose “Accounts in any organizational directory and personal Microsoft accounts”, and under Authentication allow public client flows.
2. Under API permissions add the delegated Microsoft Graph permission `Mail.Read`.
3. Put the Application (client) ID into `ai-keys.env` as `TOUCHGRASS_MS_CLIENT_ID`.
4. In Settings → Email and alerts enter your address and leave the password empty. touchgrass shows a code to type at Microsoft.

Simpler: let Outlook forward your job mail to a Gmail address, or export it. Work and school accounts need their administrator's consent.

**Applications → Replies** then lists every answer: to applications, to referral asks and to cold messages. touchgrass looks when you open it and with every scan. An answer to a person you wrote to is recognised by its thread, their address, or their name at the company's domain. If a match is wrong, press **Not about this**. From your Sent folder it reads only who a message went to, when, and its subject. It keeps the first lines of an answer; the rest stays in your mailbox.

touchgrass opens the mailbox read-only. No email account? `touchgrass mail --file export.mbox` reads an export.

## New matches on your phone

Put any of `NTFY_URL`, `DISCORD_WEBHOOK_URL`, `SLACK_WEBHOOK_URL`, or `TELEGRAM_BOT_TOKEN` + `TELEGRAM_CHAT_ID` in `ai-keys.env`. After each scan, touchgrass posts the new matches. `touchgrass scan --every 6h` keeps scanning in the background.

## Share a public list

```bash
touchgrass export list --levels intern,entry --out INTERNSHIPS.md
```

A Markdown table of open internships and new-grad roles with direct links to each company's own posting — ready to publish as a GitHub list and refresh on a schedule.

## Privacy

- Everything lives in your workspace folder: a SQLite database, your CV, generated documents and reports.
- The dashboard listens on `127.0.0.1` only and refuses requests from other websites. (In Docker, the port you publish decides: publish it to `127.0.0.1` as shown in the README.)
- Job boards see an ordinary request for their public job list. Your CV goes only to the AI you chose — and with MCP or a local model, nowhere new.
- `ai-keys.env` is git-ignored and, on macOS and Linux, readable only by you. Backups leave it out unless you add `--keys`.
- Settings → Privacy and data (or `touchgrass outbound`) lists every request that left your computer: which site, why, and how many bytes. There is no touchgrass server, no account and no analytics.
- Email is read only once you connect it, and visa data only when you ask. `touchgrass wipe` deletes everything touchgrass created, after you type the folder name. Close the dashboard first: while it runs, `wipe` refuses and deletes nothing.

## How it works

```
cmd/touchgrass      command line and entry point
internal/ats        job-board readers (Greenhouse, Lever, Ashby, Workday, …) and link detection
internal/eligible   rules a posting states (visa, citizenship, graduation year, years), checked with code before any AI
internal/filter     level, years-of-experience, location and age filters
internal/match      free local tech-match score
internal/programmes internship programmes with their own application pages
internal/places     countries, regions and cities, in any spelling postings use
internal/scan       parallel board scanning, repost and ghost-job signals
internal/llm        one client for every OpenAI-compatible API, plus local AI tools
internal/evaluate   scoring rubric, prompt-injection fence, reports
internal/write      tailored CV, cover letter, outreach, prep, follow-ups
internal/ground     builds CVs and letters from the user's own lines, and proves it
internal/cv         Markdown → HTML → PDF, and the check of texts the AI or the user worded
internal/wellbeing  rejection streaks, time budget, rest days, an optional weekly cap
internal/apply      reads and fills application forms in touchgrass's own browser
internal/formbench  the form-filling benchmark
internal/outbound   the record of every request that left the computer
internal/inbox      read-only email: employer replies and job-alert emails
internal/store      SQLite (pure Go, no C compiler needed)
internal/server     local dashboard (embedded, no build step)
internal/mcpserver  MCP server for AI tools
internal/reach      finds people at a company from its own pages, checks drafted messages
```
