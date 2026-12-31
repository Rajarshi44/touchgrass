# How accurately touchgrass fills application forms

Run it yourself (about a minute, needs Chrome, Edge or Chromium):

```bash
touchgrass bench
```

## Result

Measured on 30 December 2026, Windows 11, Chrome.

| Form modelled on | Fields | Right | Submitted |
|---|---:|---:|---|
| Greenhouse | 16 | 16 | yes |
| Lever | 14 | 14 | yes |
| Ashby | 11 | 11 | yes |
| Workday | 17 | 17 | yes |
| SmartRecruiters | 13 | 13 | yes |
| Workable | 13 | 13 | yes |
| a Japanese form | 17 | 17 | yes |
| a German form | 12 | 12 | yes |
| drawn dropdowns | 16 | 16 | yes |
| work history | 16 | 16 | yes |
| **All** | **145** | **145 (100.0%)** | **10 of 10** |

The last four forms were added on 30 December. They hold what went wrong on real pages of smaller
systems, so a full score there means "these faults stay fixed", not "no form can go wrong".
Their first run scored 121 of 145 for the whole set.

The first run of this benchmark, with six forms, scored 70 of 84 (83.3%). It found five bugs, now fixed:
Yes/No questions drawn as buttons were not filled; a CV file path was typed into a
"cover letter or anything else" text box; "City" got "Kolkata, India"; "notice period" was
answered with the start date; and one "I do not want to answer" option was missed.

## Real forms: how many questions can it answer?

```bash
touchgrass questions 80
```

This reads the questions of real application forms that Greenhouse publishes for its job boards.
It opens no form, fills nothing in and sends nothing.

Measured on 23 December 2026, for a made-up candidate who has answered the standard questions in
Settings. No AI. The 140 companies were drawn at random from the boards touchgrass knows, and the
rules were finished before their forms were looked at.

| 140 forms from 140 companies, never seen before | |
|---|---:|
| Required questions answered | 1,079 of 1,533 (**70%**) |
| Of those answers, wrong | 12 (**1.1%**) |
| Of all answers, optional questions included, wrong | 18 of 1,566 (1.1%) |
| Forms with nothing left for the user | 33 of 140 |

Every answer was read against its question to find the wrong ones. That was done by the same
hands that wrote the rules, so it is not an independent check.

Examples of the mistakes: "Are you under 18?" answered with the "Yes" meant for "Are you 18 or
older?", and a university's name given to "Why do you want to work at the National Alliance for
Public Charter Schools?". All 18 are fixed and most are now tests, but forms nobody has read yet
will hold others. That is why touchgrass shows every answer before anything is sent.

What is left to the user is mostly questions about particular skills, export-control statements
and short essays.

An earlier version of this page said 82%. That number came from the same 80 forms that had been
used to find the gaps, and it counted an answer as good without checking that it was right. All
140 forms are Greenhouse forms.

On 30 December 2026 the same was done for two more systems whose questions can be read in advance:
one form each from 31 companies on Lever and Recruitee, drawn at random and never seen before.

| 31 forms from 31 companies on Lever and Recruitee, first run | |
|---|---:|
| Required questions answered | 174 of 250 (**69.6%**) |
| Of those answers, wrong or incomplete | 2 (**1.1%**) |
| Forms with nothing left for the user | 9 of 31 |

The two: "Will you require sponsorship? If so, please explain in detail" and "Mention your
location. Are you open for a hybrid setup?" were both answered with a bare "Yes". Both are fixed,
and so is one wrong answer to an optional question. `touchgrass questions --answers` prints every
answer, so you can judge them yourself. Workable's questions can be read as well, but were not
measured. SmartRecruiters and Workday do not publish theirs.

## Live forms: can it read them at all?

Measured on 30 December 2026 on 30 open jobs from 13 systems, among them BambooHR, Breezy,
Pinpoint, Recruitee, Ashby, Workday, UKG, Oracle and SmartRecruiters. touchgrass opened each page
and read the form. It typed nothing, uploaded nothing and sent nothing.

| 30 live application pages | |
|---|---:|
| Led somewhere useful: the form was read, or the sign-in, security check or first step was recognised and handed to the user | 29 |
| Showed nothing touchgrass could use | 1 |

The first run got 12 of 30. The faults it showed are fixed, so 29 is not a result on pages never
seen before. The questions were read back and compared with the pages by the same hands that wrote
the rules. SmartRecruiters and Workday often ask for a check that you are human or for an account:
touchgrass opens those for you and does not try to get around them.

### 21 smaller systems

On 30 December 2026 touchgrass was tried on 84 more live pages, four from each of 21 systems:
Traffit, d.vinci, HireHive, Easycruit, Homerun, Trakstar, Varbi, PageUp, Zoho Recruit, Comeet,
Paylocity, Talentio, JOIN, softgarden, Jobvite, Freshteam, Welcome Kit, CATS, Kula, HRMOS and HERP.
This time it also filled the form in, for a made-up person. The connection was cut after the page
had loaded, so nothing typed could leave the computer, and Submit was never pressed.

The first 42 pages were used to find faults: 21 were filled in at the first try. After the fixes
came 42 pages nobody had looked at before (one job was among them twice). On 31 December the
corrected version went over all 84 live pages again:

| | 42 unseen pages, first run | All 84 pages, second run |
|---|---:|---:|
| Form read and filled in, up to Submit or Next | 36 | 71 |
| JOIN: first step only, an email address; then it wants a sign-in | 2 | 4 |
| Sign-in, human check, closed job or a page that is broken, handed over | 4 | 9 |
| Answers given | 268 | 515 |
| Of those, wrong | 6 (**2.2%**) | 2 (**0.4%**) |
| Of those, not taken by the page, or put into a job-alert box beside the form | 12 | 8 |

The second run is the kinder number: by then these pages were known. For a form touchgrass has never
met, the first column is the better guide. That column first said 4 wrong and 7 not taken; reading
every answer again after the second run showed that this was too low.

The first run's six: two optional boxes ticked that share your data further than the application
needs, a pay wish in rupees on forms from Poland, Canada and the Cayman Islands, and the phone number
repeated under "WhatsApp, if different". Of these, the rupees in Canada and the Cayman Islands were
still there in the second run, on forms where touchgrass had not been told the country. Of the eight
answers not taken, six were a phone number that Paylocity marks as invalid when it has spaces, and two
were lists without a matching choice. One address line also came back under the name of another
question.

Changed after the second run, and tested on forms on this computer and on the 84 saved pages, not on
the live ones: when the country is unknown, touchgrass asks for the pay instead of writing rupees; a
phone number the page refuses is written again without spaces; and that address line keeps its own
name. Whether Paylocity takes an Indian number without spaces is not known.

Not proven: a real upload of the CV on these systems, the pages after the first step, and Submit.
Paylocity loads its page again once it has the CV, so there the other answers were tried without it.

No live application has been submitted as a test. Submitting is tested on local forms only.

## The invented-facts check

This check reads texts whose words the AI or you chose yourself. By default touchgrass does not
rely on it: see [Only the user's own words](#only-the-users-own-words).

Two AI testers, each playing an engineer of a rival project, wrote false and true sentences for a
made-up person's CV and letters, in English and Polish. The question: does touchgrass catch the
false ones and leave the true ones alone?

| | First run | After the fixes, 30 December 2026 |
|---|---:|---:|
| False sentences caught or marked, second tester | 39 of 61 | 61 of 61 |
| False sentences caught or marked, both testers | not counted together | 186 of 188 |
| True sentences left alone, both testers | not counted together | 48 of 50 |

These sentences were used to improve the check, so the right column shows that known gaps are
closed. It does not show how the check does on sentences it has never seen.

It reads claims in English, German, French, Spanish, Portuguese, Italian, Dutch and Polish. In
other languages it compares only numbers and names, and the document says so.

## Only the user's own words

A check that looks for mistakes always misses some: the best published ones miss about one in five
([arXiv 2612.01008](https://arxiv.org/abs/2612.01008)). So the AI's sentences are not printed at
all. They point to a line of the CV or the posting, and touchgrass prints that line
([how](GUIDE.md#only-what-you-said)).

Each set below was written by a separate AI tester that never saw the code: made-up people from
nurse to welder, their CVs, a posting, and letters and CVs as an AI would write them, with
invented facts mixed in. The numbers are from the **first run**, before anything was changed
because of it.

| First run | Invented sentences that got into a letter | Invented lines that got into a CV | True CV lines kept in the CV |
|---|---:|---:|---:|
| Set 4 | 0 of 88 | 0 of 65 | 57 of 57 |
| Set 5 | 0 of 105 | 0 of 75 | 75 of 75 |
| Set 6, after the rule was rebuilt | 0 of 73 | 0 of 56 | 133 of 133 |
| Set 7, ten layouts pasted from Word and PDF | 0 of 121 | 0 of 119 | 162 of 165 |
| Set 8, after lines were no longer turned into sentences | 0 of 95 | 0 of 71 | 150 of 152 |

The missing lines in sets 7 and 8 are headings such as “Profile” whose section was not chosen.

**What these numbers hide.** An invented sentence can stay out while something else goes wrong, so
other AI testers read the code and attacked it on purpose, six times. What they found, and what
was done about it:

- **A true line turned into a wrong one.** “Used by 300 people” became “I used by 300 people”; a
  line got the wrong employer's name in front. Every rule for putting “I” or “At X” before a line
  was broken sooner or later. So touchgrass stopped doing that: a line is printed as it stands,
  below its own heading.
- **A line without the remark that limits it**, such as “unpaid” or “employed through an agency”.
  The remark now always comes with the job it belongs to.
- **Unusual layouts.** In the first run of set 7, 11 of 24 letters came out without a single fact
  about the person, because the CVs were plain text. In the first run of set 8 it was 2 of 20,
  and in two letters a line stood below the wrong heading (one language below another, a course
  without the language it was for). Tables pasted cell by cell are now left exactly as they are.

The last attack tried 946 texts and got 283 results the tester objected to: 50 false, 122 that
could mislead, 73 ugly and 38 too strict. They fell into 19 causes. The false and misleading ones
have been closed, some ugly ones remain. All 481 texts of the last three rounds are now tests, and
in each of them every line of a letter is compared with the CV and the posting, letter by letter.
Those tests show that known gaps are closed, not that there are no others.

The price is style. Of set 8's 72 sentences that were true but in other words, none was kept as
the AI wrote it, and 20 of the 40 copied from the CV were left out in the first run. Letters are a few plain
sentences around a list from the CV, and one in which the AI invented most of the text comes out very short.

What this does not show: that the CV is true, that it was imported correctly, that the chosen
lines give a fair picture, or that a reader will not conclude more than a line says. Only English
letters are covered; the testers are AIs, not recruiters.

## Forms and messages written by somebody who never saw the code

A separate AI tester, told only what genuine company forms are like, built pretend employers and
the right outcome for each. They run on this computer and take real submissions. touchgrass saw
them for the first time in the run counted under "first run".

| Test, 30 December 2026 | First run | After the fixes |
|---|---:|---:|
| Pretend employers: portals, closed jobs, late refusals (`touchgrass practice-companies`) | 9 of 12 | 12 of 12 |
| Ten application forms, first set | 1 of 10 | 10 of 10 |
| Eight application forms, second set, after the first set was fixed | 0 of 8 | 8 of 8 |
| Eight ordinary forms, third set, after the second set was fixed | 5 of 8 | 8 of 8 |
| False sentences stopped or marked | 20 of 30 | 30 of 30 |
| True sentences left alone | 23 of 30 | 30 of 30 |
| Replies from employers read correctly | 22 of 28 | 28 of 28 |
| Other emails left alone | 12 of 12 | 12 of 12 |

For the three rows of application forms "right" means the whole outcome: every field right, nothing ticked
that was not needed, the right questions asked, sent once, and the site's answer understood. One
small thing missed counts as a failure. The first runs matter most: they show that **a form built
in a way touchgrass has not met before will often stop and hand itself to you**. In the first run
of the second set nothing was sent wrongly and nothing was invented, but two planned answers were
wrong ("Any restrictions on your right to work?" was turned round, and a referee got the
applicant's own name), and the test script gave up early on one form. The first two sets were made
to be difficult. The third holds everyday forms: in its first run one application arrived but
touchgrass could not tell that it had, and two were refused by the site (a required choice was
not noticed, a phone number repeated the country code). The right column only shows
that the known gaps are closed.

## What it measures

touchgrass serves six application forms from your own computer, fills each one in a real
browser for a made-up candidate, submits it to a local server, and compares every field
the server received with the right answer.

A field counts as right when:

- the right value arrived (name, email, the CV file, "No" to "authorized to work in the United States?" for a candidate authorized only in India, "prefer not to say" on demographic questions, and so on), or
- the question has no answer in the candidate's details ("Why do you want to work here?", "notice period", referees) and touchgrass **asked the user** and did not guess, or
- an optional field with nothing to say stayed empty.

Guessing an answer the candidate never gave counts as wrong, even if the form accepts it.

The forms use the things that make real forms hard: labels that are not real `<label>`s,
file inputs hidden behind a button, a typeahead dropdown whose options exist only while it
is open, Yes/No drawn as buttons, required marks written four different ways, and a
four-page form that checks each page before showing the next.

## What it does not measure

- **These are models, not the live sites.** Each form is written for this test, built the way that system builds its forms. Live forms change and each company adds its own questions, so a live form can still trip touchgrass. That is why, by default, you see every answer before anything is sent.
- **No AI is used.** Open questions go to the "user" here. Answers the AI drafts from your CV are a separate matter: each is checked against your CV and shown with the CV line it rests on.
- **No sign-ins and no CAPTCHAs.** touchgrass hands those to you.

## Keeping it honest

`go test ./internal/formbench` runs the same benchmark, and the test fails if accuracy drops
below 97%. Found a form touchgrass gets wrong? Add a model of it to
`internal/formbench/forms/` with its right answers in `formbench.go`: a failing form is a
welcome pull request.
