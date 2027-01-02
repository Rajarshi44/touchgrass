# Contributing to touchgrass

Thanks for helping. The most useful contributions:

- **A new job-board reader** (`internal/ats`): one type with `Name()` and `List()` (add `Describe()` if the list omits descriptions), plus a test against a fake server. Look at the Lever reader for the shape.
- **Company lists** for a country or field, as a ready-to-paste `companies.yml` block.
- **Bug reports** with the command you ran and what you expected.

## Ground rules

- touchgrass never sends messages for the user. Applications are filled and sent only by `internal/apply`, only in the mode the user chose, and never with invented answers. Nothing may solve CAPTCHAs, type the user's passwords or create accounts.
- No scraping behind logins. New sources use public job-board APIs or public pages and keep to the site's terms. The only exceptions are the two opt-in sources in `internal/ats/scrape.go`; please don't add more.
- The user's data stays on their machine. Network calls go only to job boards, the AI the user chose, and the notification services they configured.
- Keep it one binary: pure Go, no C compiler, no Node build step.

## Where things are

| Folder | What is in it |
|---|---|
| `cmd/touchgrass` | The program and its commands |
| `internal/app` | The core. The commands, the dashboard and the MCP server all call it, so each feature exists once |
| `internal/server` | The dashboard: a JSON API, with the pages in `ui/` |
| `internal/mcpserver` | The same features for AI tools |
| `extension` | The browser extension |
| `index` | The public list of company job boards. `boards.yml` is edited by hand, `boards-found.yml` is added to by a workflow |
| `skills`, `bin`, `.claude-plugin`, `.codex-plugin`, `.cursor`, `.vscode`, `gemini-extension.json` | What AI tools need to connect to touchgrass. `bin/touchgrass` installs the program when a plugin starts without it |
| `docs` | The guide, AI and MCP setup, and the form-filling results |

Inside `internal`, by what they do:

| Part | Packages |
|---|---|
| Finding jobs | `ats` (job boards and sites), `scan`, `filter`, `liveness`, `programmes` |
| Judging a job | `match` (no AI), `evaluate` (AI score), `eligible` (rules in the posting), `visa`, `perks` |
| CV and letters | `importcv`, `cv`, `write`, `ground` (nothing invented about the user) |
| Applying | `apply`, `browser`, `formbench` (accuracy on model forms) |
| After applying | `inbox`, `reach` (people to write to), `insights`, `wellbeing` |
| Shared | `config`, `workspace`, `store`, `backup`, `llm`, `outbound`, `places`, `lang`, `textutil`, `testdir` (tests only) |

## Working on it

```bash
go test ./...
go vet ./...
gofmt -l .                       # should print nothing
go run ./cmd/touchgrass bench    # form-filling accuracy; must not drop (docs/BENCHMARK.md)
go run ./cmd/touchgrass demo     # the dashboard on made-up data
go run ./cmd/touchgrass ui       # dashboard; needs a workspace: go run ./cmd/touchgrass init /tmp/tg
```

The dashboard is plain HTML, CSS and JavaScript in `internal/server/ui`, embedded into the binary. Every value that comes from a job posting must go through `esc()` before it reaches the page.

By sending a pull request you agree your contribution is released under the MIT license.

## Easy first contributions

- **Add an internship programme:** copy an entry in `internal/programmes/programmes.yml` and quote the organiser's own page in `proof`.
- **Add a company to the shared job index:** one line in `index/boards.yml`.
- **Add a form touchgrass gets wrong:** a model of it in `internal/formbench/forms/`, with its right answers in `internal/formbench/formbench.go`.
- **Add a job-alert email layout:** a sample (with personal details removed) as a test case in `internal/inbox/inbox_test.go`.
