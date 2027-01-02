# touchgrass

**An open-source AI job search tool that runs on your own computer.** It covers more than 13,000 company job boards, shows which jobs and internships fit your CV and why, builds a tailored CV and cover letter from the lines of your own, fills in application forms, and tracks every reply.

One program, no account, no server. Works in any country, with any AI or none.

![The home page: what needs you today, jobs picked for you, and what closes soon](docs/img/home.png)

## Try it

**Install it.** No administrator, no Node, no Python:

```bash
curl -fsSL https://raw.githubusercontent.com/Rajarshi44/touchgrass/main/install.sh | sh     # macOS, Linux
```

```powershell
irm https://raw.githubusercontent.com/Rajarshi44/touchgrass/main/install.ps1 | iex          # Windows PowerShell
```

Both download the newest [release](https://github.com/Rajarshi44/touchgrass/releases), check its SHA-256 and put one file in your own folder. Then run `touchgrass demo` to look around, or `touchgrass` to start.

**Or build it** with [Go 1.26+](https://go.dev/dl/), in a copy of this repository:

```bash
go build -o touchgrass ./cmd/touchgrass     # on Windows: go build -o touchgrass.exe ./cmd/touchgrass
./touchgrass demo                           # look around with made-up data: nothing is sent
./touchgrass                                # start for real
```

The last command makes a `touchgrass` folder in your home folder and opens the dashboard. Add your CV (PDF, Word or text) and say what you want; the first jobs appear while the first scan is still running. `./touchgrass shortcut` adds it to your Start menu or apps, so after that you just click it.

PDFs and form filling use the Chrome, Edge, Brave or Chromium you already have.

<details>
<summary>Other ways to install</summary>

- **By hand:** take the file for your system from the [Releases page](https://github.com/Rajarshi44/touchgrass/releases) and unpack it. Windows and macOS warn about a program that is new to them; the installers above avoid most of that.
- **With Go:** `go install github.com/Rajarshi44/touchgrass/cmd/touchgrass@latest`
- **Docker:** finding, scoring, writing and tracking. Applying needs a browser window you can see, so use the program itself for that.

  ```bash
  docker build -t touchgrass .
  docker run -p 127.0.0.1:7777:7777 -v touchgrass:/data touchgrass
  ```

  Then open http://localhost:7777. Keep the `127.0.0.1`: without it, others on your network could open your dashboard.

</details>

## What you get

- **A short list, with reasons.** A few picks a day from different companies, each saying why it is there. "Not for me" means it never comes back.
- **Jobs from the source.** 41 hiring systems (Greenhouse, Lever, Ashby, Workday, and in Japan HRMOS and HERP, among others), 40 job sites and lists that need no key (among them the public employment services of 31 European countries, Switzerland, Norway and Singapore, NHS Jobs and Canada's Job Bank), and 91 internship programmes that job boards miss. [All sources](docs/GUIDE.md#where-jobs-come-from)
- **The catch, before you spend time.** Visa, citizenship, graduation year and experience rules are found in the posting and quoted. Reposted, closed and scam-like jobs are flagged.
- **A CV and letter for each job, in your own words.** The AI chooses which of your lines fit; touchgrass then builds the CV and letter from those lines, word for word, and quotes the posting for what the employer wants. Ask for changes in plain words and go back to any earlier version. Eight CV themes.
- **Applications filled in for you.** You see every answer and where it came from, then send. Questions it can't answer truthfully come to you.
- **Everything after.** Replies from your email, interviews, follow-ups and deadlines, in one list and in your own calendar.
- **Practice and offers.** Mock interview questions with feedback on your answers, and a careful reading of the offer before you sign.
- **What people say about a company.** Ratings, reviews, pay, interviews and referral offers from Glassdoor, Blind, Indeed and others, side by side.
- **People to write to.** Who works there, what they wrote, and a draft you send yourself.

![A job page: the score with its reasons, and the application with every answer shown](docs/img/job.png)

## How well does it fill in forms?

| Test | Result |
|---|---|
| Ten model forms, six of them built like Greenhouse, Lever, Ashby, Workday, SmartRecruiters and Workable, filled and sent to a local server | 145 of 145 fields right |
| 84 live pages from 21 smaller systems (Jobvite, softgarden, Zoho Recruit, HRMOS and others), filled in with the connection cut, nothing sent | 42 pages it had never seen: 36 filled in up to the button, 268 answers, 6 wrong. All 84 again after the fixes: 71 filled in, 515 answers, 2 wrong |
| 140 real forms from 140 companies on Greenhouse that touchgrass had never seen, questions read only, nothing filled in or sent, no AI | 1,079 of 1,533 required questions answered (70%), 12 of those answers wrong (1.1%); 33 forms complete |

The rest, mostly questions about your skills and short essays, wait for you or for a draft you approve. The 12 mistakes are fixed, but other forms will hold new ones: read the answers before you send. Run both yourself with `touchgrass bench` and `touchgrass questions`. [How it is measured, and what it does not show](docs/BENCHMARK.md)

## Connect an AI

Finding, matching, checking rules and tracking need no AI. For scoring and writing, pick one:

- **The AI tool you already use.** Add the [touchgrass plugin](docs/MCP.md) to Claude Code or Codex: it installs the program by itself. Cursor, Gemini CLI, VS Code and others connect as an [MCP server](docs/MCP.md). Then ask: *"Find me five internships in Japan that sponsor visas."*
- **An installed `claude`, `codex`, `gemini` or `opencode`,** which touchgrass can run for you once you say yes. It then counts against your plan there.
- **An API key** from 13 providers, or a local model through Ollama or LM Studio. [Setup](docs/AI.md)

## What it will not do

- **Say something about you that you didn't say.** Every sentence about you in a CV, letter or message is one of your own lines, under the job it belongs to; what the AI adds is left out and listed. It can't know whether your CV is right, so check the import and read what goes out. [How this works, and its limits](docs/GUIDE.md#only-what-you-said)
- **Send anything you didn't agree to.** By default you approve each application. Automatic sending is off, starts only after five you sent yourself, and has [limits no setting lifts](docs/GUIDE.md#apply-through-touchgrass). Messages to people are always yours to send.
- **Solve a CAPTCHA, type a password or open an account.** It hands you the window instead.
- **Share your data.** Everything stays in one folder on your computer. Your CV goes only to the AI you choose, and one page lists every request that left.

**LinkedIn and Indeed** forbid programs from reading them, so touchgrass doesn't, unless you switch that on yourself. Their jobs still reach you through a free aggregator, your own job-alert emails and the browser extension. [Details](docs/GUIDE.md#where-jobs-come-from)

## More

| | |
|---|---|
| [Guide](docs/GUIDE.md) | Every feature and command |
| [Browser extension](extension/README.md) | Save the job you're looking at, and fill in its form |
| [MCP](docs/MCP.md) · [AI setup](docs/AI.md) | Use it from an AI tool, or connect a model |
| [Contributing](CONTRIBUTING.md) | New job-board readers and company lists are the most useful |

MIT © 2026 Rajarshi Mondal
