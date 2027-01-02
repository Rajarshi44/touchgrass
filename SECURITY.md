# Security

touchgrass handles CVs, API keys and the job history of the people who use it. Please report problems privately through GitHub's **Report a vulnerability** button on this repository rather than in a public issue.

Worth reporting:
- Any way a web page, a job posting or an MCP client could read or change workspace files outside `output/` and `reports/`, read `ai-keys.env`, or make the dashboard act for another site.
- Any way posting text could make touchgrass take an action (prompt injection that gets past the fence and the red-flag check).
- Keys or CV text leaking into logs, reports or network requests they don't belong in.

How touchgrass protects you today:
- The dashboard listens on 127.0.0.1 only, checks the Host header, refuses other origins, and requires a custom header on every change.
- `ai-keys.env` is created owner-only on macOS and Linux and is git-ignored; the dashboard writes only known key names to it and never shows saved keys.
- Posting text is fenced and treated as data in every prompt; attempts to instruct the AI are flagged on the job.
- The plugin's launcher (`bin/touchgrass`) downloads the program only when it is missing, only from this repository's GitHub releases, and refuses a file that does not match the published checksum.
- Scores are computed by touchgrass from per-area judgments, so a posting can't talk the AI into a perfect score.
