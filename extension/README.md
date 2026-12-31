# touchgrass browser extension

Save the job you're looking at to your own touchgrass with one click, see how well it fits your CV, and fill in application forms from your own details. You press Submit.

It talks only to touchgrass on your own computer (`127.0.0.1`). No account, no cloud, no tracking.

## What it does

- **Save any job posting.** On LinkedIn, Indeed, Glassdoor, Greenhouse, Lever, Ashby, Workday, Wellfound and any site that publishes job details (most career pages do), it reads the role, company, location, salary, posting date and full description. On other sites it reads the page text. If it reads the wrong part, select the job description and click again.
- **Tells you if it's worth it.** Shows the free tech match with your CV (and which skills are missing), and if you tick the box, the full AI score with your own key.
- **Knows people there.** If your LinkedIn connections include someone at the company, it says so before you apply, so you can ask for a referral.
- **Visa sponsors.** If you've downloaded sponsor data (`touchgrass visa download`), it tells you whether the company has sponsored visas.
- **Your details, one click away.** Name, email, phone, city and links with a Copy button each.
- **Fills in the form when you ask.** On an application form, press **Fill in this form**. It fills in what your profile, your settings, your remembered answers and your CV answer, attaches your CV, and lists what is left for you.
- **"I submitted it".** Marks the job Applied, so touchgrass can remind you to follow up.
- **Already saved?** Opening it on a job you've saved shows its status and score.

It fills in a form only when you press the button, and never presses Submit, Next or any other button on the page. It leaves passwords and CAPTCHAs to you. Check the answers, then submit the form yourself.

## Install

The extension isn't in the browser stores yet. Load it from this folder.

**Chrome, Edge, Brave, Arc, Opera**
1. Open `chrome://extensions` (Edge: `edge://extensions`).
2. Turn on **Developer mode**.
3. Click **Load unpacked** and pick this `extension` folder.
4. Pin touchgrass to the toolbar. The shortcut is `Alt+Shift+S`.

**Firefox** (128 or newer)
1. Open `about:debugging#/runtime/this-firefox`.
2. Click **Load Temporary Add-on…** and pick `manifest.json` in this folder.

## Connect it

1. Start the dashboard: `touchgrass ui`
2. Get a connection code: `touchgrass extension pair` (or **Settings → Browser extension** in the dashboard).
3. Click the touchgrass button in your browser and paste the code.

The code works like a password for your local touchgrass: keep it private. `touchgrass extension pair --new` makes a fresh one and disconnects the old one.
If the dashboard runs on a different port (it moves to the next free port when 7777 is taken), the extension finds it.

## Privacy

- Page text is read **only when you click** the button, and only on that tab.
- When you fill in a form, its questions are read too, and your answers go into that page. The site gets them when you submit, though some sites save a form as it is being filled in.
- Page text is sent only to `http://127.0.0.1` (touchgrass on your computer). Nothing goes anywhere else.
- If you tick "score it", touchgrass sends the posting to the AI provider **you** set up, as it does from the dashboard.
- The extension stores the connection code, the port and your "score it" choice in the browser's extension storage. Nothing else.

## Permissions

| Permission | Why |
| --- | --- |
| `activeTab` | Read the job, or read and fill in the form, on the tab you're on, only after you click. |
| `scripting` | Run the page reader (`extract.js`) or the form filler (`form.js`) in that tab when you click. |
| `storage` | Remember the connection code and port. |
| `http://127.0.0.1/*` | Talk to touchgrass on your computer. |

## Files

| File | What it is |
| --- | --- |
| `manifest.json` | Extension manifest (Manifest V3). |
| `popup.html`, `popup.css`, `popup.js` | The toolbar popup. |
| `extract.js` | Reads the job from the page. Runs only when you click. |
| `form.js` | Reads and fills in an application form. A copy of `internal/apply/form.js`; a test keeps the two the same. |
| `lib.js` | Pure helpers (job details parsing, URL cleanup, wording), shared by the popup and the reader. |
| `test/lib.test.js` | Tests for `lib.js`: `node --test` in this folder. No dependencies. |

## API

The popup uses `/api/ext/v1/*` on the dashboard, authorised by the connection code (`Authorization: Bearer …`). The dashboard answers those paths for browser-extension origins only, and refuses extension origins everywhere else. See `internal/server/ext.go`.
