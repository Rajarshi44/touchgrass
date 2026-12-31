# Choosing an AI

touchgrass needs an AI only to **score** a job and to **write** documents. Scanning, the tech match, tracking, the PDF and the fact check all run locally with no AI.

You have three options, and you can mix them.

## 1. No key: your AI tool, through MCP

Connect touchgrass to Claude Code, Codex, Cursor, Gemini CLI or another MCP client ([MCP.md](MCP.md)). That tool's model does the thinking. Set `ai.provider: harness` to always work this way.

## 2. No key: an AI tool installed on this computer

If one of these is on your PATH, touchgrass can use it for the dashboard's Score and Write buttons:

| Tool | `ai.provider` |
|---|---|
| Claude Code (`claude`) | `claude` |
| Codex CLI (`codex`) | `codex` |
| Gemini CLI (`gemini`) | `gemini` |
| OpenCode (`opencode`) | `opencode` |

With `ai.provider: auto` and no key, touchgrass shows which one it found and asks before using it: these tools run on your own subscription or login, and what touchgrass asks counts there. Pressing **Use it** writes the choice into `touchgrass.yml`.

Your own server (Ollama, LM Studio or any address that speaks the OpenAI format) can be filled in under **Settings → AI → My own server**.

## 3. An API key

Put one key in `ai-keys.env` in your workspace (or paste it on the dashboard's Settings page). The file is created private and is git-ignored. Real environment variables take precedence over the file.

| Provider | `ai.provider` | Key | Default model |
|---|---|---|---|
| Anthropic | `anthropic` | `ANTHROPIC_API_KEY` | claude-sonnet-5-5 |
| OpenAI | `openai` | `OPENAI_API_KEY` | gpt-4o-mini |
| Google Gemini | `gemini` | `GEMINI_API_KEY` | gemini-flash-latest |
| OpenRouter | `openrouter` | `OPENROUTER_API_KEY` | openrouter/auto |
| Groq | `groq` | `GROQ_API_KEY` | llama-3.3-70b-versatile |
| DeepSeek | `deepseek` | `DEEPSEEK_API_KEY` | deepseek-chat |
| Mistral | `mistral` | `MISTRAL_API_KEY` | mistral-large-latest |
| xAI | `xai` | `XAI_API_KEY` | grok-3-mini |
| Together AI | `together` | `TOGETHER_API_KEY` | Llama 3.3 70B Turbo |
| Fireworks AI | `fireworks` | `FIREWORKS_API_KEY` | Llama 3.3 70B |
| Ollama (local) | `ollama` | none | llama3.2 |
| LM Studio (local) | `lmstudio` | none | the loaded model |
| Any OpenAI-compatible server | `custom` | `AI_API_KEY` + `AI_BASE_URL` | set `ai.model` |

To use another model, set `ai.model` in `touchgrass.yml`. For `custom`, also set `ai.base_url` (or `AI_BASE_URL` in the keys file).

Where touchgrass looks for keys, first match wins:
1. Environment variables
2. The file named by `TOUCHGRASS_KEYS_FILE`
3. `ai-keys.env` in your workspace
4. `touchgrass/ai-keys.env` in your user config folder (shared by all workspaces)

## Other keys in ai-keys.env

| Key | What it turns on |
|---|---|
| `JSEARCH_API_KEY` (or `RAPIDAPI_KEY` if you subscribed on RapidAPI) | JSearch: postings published on LinkedIn, Indeed, Glassdoor and more, through Google for Jobs. Free plan at openwebninja.com |
| `SERPAPI_API_KEY` | Google Jobs through SerpApi: the same, plus Naukri. 250 free searches a month at serpapi.com |
| `JOOBLE_API_KEY`, `JOOBLE_COUNTRY` | Jooble: many job sites in 60+ countries. A key belongs to one country's site (`in`, `gb`, `de`…). Free at jooble.org/api/about |
| `REED_API_KEY` | Reed (UK). Free at reed.co.uk/developers |
| `SEARXNG_URL` | The address of a SearXNG you run, e.g. `http://localhost:8080`. Finds LinkedIn, Indeed and Naukri postings in web search results; no key. Its settings.yml must list `json` under `search.formats` |
| `ADZUNA_APP_ID`, `ADZUNA_APP_KEY` | The Adzuna job search (India, US, UK and 16 more countries). Free at developer.adzuna.com |
| `TOUCHGRASS_IMAP_USER`, `TOUCHGRASS_IMAP_PASSWORD` | Reading employer replies from your email, read-only. Use an app password |
| `TOUCHGRASS_MS_CLIENT_ID` | Signing in to Outlook, Hotmail and Live for reading replies: the ID of an app you register at Microsoft, free. [How](GUIDE.md#read-replies-from-your-email) |
| `TOUCHGRASS_IMAP_HOST`, `TOUCHGRASS_IMAP_PORT` | Only for mail providers touchgrass doesn't recognise |
| `NTFY_URL`, `DISCORD_WEBHOOK_URL`, `SLACK_WEBHOOK_URL`, `TELEGRAM_BOT_TOKEN` + `TELEGRAM_CHAT_ID` | New matches on your phone after each scan |

## What it costs

Scoring one job sends your CV, your search settings and the posting: about 3,000–6,000 tokens in and 800 out. A tailored CV is about the same. Applications → Progress shows the calls made and tokens used this month.

## No AI at all

```bash
touchgrass eval <id> --prompt > prompt.txt     # paste into any chat window
touchgrass eval <id> --save answer.json        # store the JSON answer
```

## Spending less

- **Rules first.** A job the posting's own words exclude you from (no sponsorship, citizens only, wrong graduation year, far too senior) is marked by plain code. No AI call.
- **Best matches first.** `touchgrass eval --top 10` scores the ten unscored jobs with the best free CV match.
- **A cheaper first look.** Set `ai.triage_model` to a small model of the same provider. It reads the title and the start of the posting and gives a 0-100 fit; below 40 the job is marked "weak fit on a quick look" and the full scoring is skipped. Score it anyway with `--force`.
- **See the bill.** Every job page shows the tokens its AI calls used. Set `ai.price_in_per_million` and `ai.price_out_per_million` (US dollars, from your provider's pricing page) to see dollars. touchgrass ships no price list, because prices change.
