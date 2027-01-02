# Use touchgrass from your AI tool (MCP)

touchgrass includes an MCP server. Connect it once and your AI tool can scan, rank, score, write and track for you, in plain words. With no API key set, your AI tool's own model does the thinking; touchgrass supplies the data, the prompts and the fact checks.

**The plugin for Claude Code and Codex installs everything.** The first time it starts, it downloads the touchgrass program for your system from this repository's [releases](https://github.com/Rajarshi44/touchgrass/releases), checks it against the published checksum and starts it. If touchgrass is already installed, it uses that one and downloads nothing. On a slow connection your AI tool may stop waiting and say that touchgrass failed. The download goes on by itself: give it a few minutes, then start a new chat, or choose touchgrass and Reconnect under `/mcp` in Claude Code.

**For every other tool, first install the program** so `touchgrass` is on your PATH (see the README).

The first start creates `~/touchgrass` if you have no workspace yet. To use a different folder, set `TOUCHGRASS_HOME`.

Every setup below runs the same command: `touchgrass mcp`. The plugin does not replace a touchgrass you already have: to update the program, run the installer from the README again.

## Claude Code

As a plugin (installs the program and the touchgrass skill too):
```
/plugin marketplace add Rajarshi44/touchgrass
/plugin install touchgrass@touchgrass
```
Or just the server:
```bash
claude mcp add touchgrass --scope user -- touchgrass mcp
```

## Codex

As a plugin (installs the program and the touchgrass skill too):
```bash
codex plugin marketplace add Rajarshi44/touchgrass
codex plugin add touchgrass@touchgrass
```
In the Codex app you can do the same under Plugins. Start a new chat and ask: *"@touchgrass what should I do today?"*

Or just the server, with touchgrass already installed:
```bash
codex mcp add touchgrass -- touchgrass mcp
```
or add to `~/.codex/config.toml`:
```toml
[mcp_servers.touchgrass]
command = "touchgrass"
args = ["mcp"]
```

## Gemini CLI

```bash
gemini extensions install https://github.com/Rajarshi44/touchgrass
```
or add to `~/.gemini/settings.json`:
```json
{ "mcpServers": { "touchgrass": { "command": "touchgrass", "args": ["mcp"] } } }
```

## Cursor

Settings → MCP → Add new server, or `~/.cursor/mcp.json`:
```json
{ "mcpServers": { "touchgrass": { "command": "touchgrass", "args": ["mcp"] } } }
```

## VS Code (GitHub Copilot agent mode)

`.vscode/mcp.json` in a workspace, or "MCP: Add Server" from the command palette:
```json
{ "servers": { "touchgrass": { "type": "stdio", "command": "touchgrass", "args": ["mcp"] } } }
```

## Claude Desktop

Settings → Developer → Edit Config (`claude_desktop_config.json`):
```json
{ "mcpServers": { "touchgrass": { "command": "touchgrass", "args": ["mcp"] } } }
```
On Windows, if it can't find the binary, give the full path, e.g. `"command": "C:\\Users\\you\\go\\bin\\touchgrass.exe"`.

## Windsurf, Cline, Zed, Continue, OpenCode, others

Any MCP client that runs stdio servers works. Use command `touchgrass`, arguments `mcp`:
- **Windsurf:** `~/.codeium/windsurf/mcp_config.json`, same `mcpServers` shape as Cursor.
- **Cline:** MCP Servers → Configure, same `mcpServers` shape.
- **Zed:** `settings.json` → `"context_servers": { "touchgrass": { "command": "touchgrass", "args": ["mcp"] } }`.
- **OpenCode:** `opencode.json` → `"mcp": { "touchgrass": { "type": "local", "command": ["touchgrass", "mcp"] } }`.

## Which AI does the thinking?

Set in `touchgrass.yml` under `ai.provider`:

| Setting | Who thinks |
|---|---|
| `auto` (default) | An API key from `ai-keys.env` if there is one; otherwise an installed AI tool (claude, codex, gemini, opencode) once you agreed to that in the dashboard; otherwise your AI tool through MCP |
| `harness` | Always your AI tool through MCP, even when a key is set. Costs you nothing extra |
| a provider name | Always that provider (see [AI.md](AI.md)) |

In harness mode, `evaluate_job`, `write_document` and `draft_message` return a prompt. Your AI tool answers it and calls `save_evaluation`, `save_document` or `save_message`. touchgrass still computes the score, builds the CV from your own lines and leaves out what a letter adds to them.

## Tools

| Tool | What it does |
|---|---|
| `touchgrass_status` | Setup state, AI engine, counts, wellbeing, next actions. Call first |
| `today` | What needs the user, a few picked jobs with the reason for each, what closes soon |
| `find_jobs` | Search the jobs found so far, best fit first: level, country, age, visa, deadline |
| `not_for_me` | The user turned a job down: it never comes back, and similar ones move down. Can be undone |
| `internship_programmes` | Programmes with their own application pages: who may apply, what they give, dates. Can save one to the user's list |
| `import_tracker` | Bring in a tracker kept elsewhere, as CSV or a Markdown table |
| `sources_growth` | How many company boards touchgrass knows and how many it found itself |
| `scan_jobs` | Read every board in `companies.yml`, add matching new postings |
| `list_jobs` | Filter by status, text, minimum score; order by match, score, company or recent |
| `get_job` | One job in full: report, history, documents, people you know there |
| `add_job` | Save a job by link or pasted text |
| `evaluate_job` / `save_evaluation` | Score a job 1–5 and write a report |
| `write_document` / `save_document` | Tailored CV (PDF), cover letter, outreach, interview prep, follow-up, answers. With `change`, rewrites the current draft as asked; earlier versions are kept |
| `set_interview` | When and where an interview is |
| `calendar` | Coming interviews, deadlines and follow-ups |
| `find_people` | Who to write to at the job's company, from its own pages and a free web search, with the page that shows each address |
| `find_contact` | Looks for one person's address, website or contact form, or files what the user copied from their contact info |
| `company_insights` | What employees say about a company: ratings, reviews, reported pay, interviews, news and who offers referrals, each with its link |
| `draft_message` / `save_message` | A personal message to one of them, to introduce the user or ask about a referral, with every claim checked. Never sent |
| `set_status` | Move a job along: applied, interview, offer, rejected… |
| `check_job` | Is the posting still open? |
| `wellbeing` | Rejection streak, time today, rest day, and a weekly cap if the user set one |
| `followups` | Applications and interviews waiting on you |
| `compare_jobs` | Side-by-side comparison |
| `add_company` | Add a company's job board from its careers page, or find it by company name |
| `import_cv` | Turn a PDF, Word or text CV into cv.md |
| `practice_interview` / `save_interview_questions` | A practice interview, one question at a time; keeps the questions real interviewers asked |
| `check_offer` | Reads an offer: what it says, what differs from the posting, what to ask. Each point quotes the offer |
| `check_email` / `dismiss_email_suggestion` | Read-only: answers to applications, referral asks and cold messages, with suggested status changes for the user to confirm |
| `insights` | What's working: rates by source, level, score and tailoring, skills to learn next |
| `visa_sponsors` | Did a company sponsor US H-1B or UK work visas before? With the source |
| `prepare_application` | Fill the job's real application form and return every answer, with what still needs the user. Sends nothing |
| `answer_application` | Set answers the user gave (or approved) on a prepared application |
| `submit_application` | Send it. In approve mode, only after the user said send (`user_said_yes`) |
| `open_application_in_browser` | Leave the filled form in a visible window for the user to finish (sign-in, CAPTCHA, last answers) |
| `apply_batch` | Send to jobs the user picked, within the daily cap |
| `applications` | What was sent, its confirmation, and what's waiting for the user |
| `connect_site` / `check_sites` | Sign in once to a Workday or candidate portal in touchgrass's browser; read its application statuses |
| `best_companies` | Companies ranked by visa help, housing, relocation, pay and care, each backed by a sentence from their own postings; warns about signs of job fraud |
| `check_eligibility` | Rules the posting states that the user does not meet, found with code, each with the posting's sentence |
| `score_top` | Score the best-matching unscored jobs in one go (in harness mode: the ordered list to score) |
| `learn_from_results` | Re-weight the score from the user's own interview results |
| `form_answers` | Answers remembered across forms, the questions still unanswered, and saving the user's answer to one |
| `outbound_log` | What touchgrass sent off the computer: which sites, why, how much |
