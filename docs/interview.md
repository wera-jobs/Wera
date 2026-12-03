# Interview practice

The dashboard's Interview page has two kinds of practice:

- **Question rounds**: multiple-choice questions by domain and difficulty
  (`interview_questions`, answers in `interview_attempts`).
- **Work simulations**: a few days at Wera told as emails, each with four
  replies to choose from. Each reply is rated best, okay or weak, with
  feedback on why. These work like the situational rounds in big-tech
  interview loops.

## Tracks: by role, with the stack as a filter

A track is a role: Backend, Frontend, Full-stack, Data & ML, DevOps & SRE,
Mobile, Product & program, and Any role (`internal/interview/tracks.go`).

- **Why role first:** an interview loop is shaped by the role. A backend
  loop covers system design and databases, a frontend loop covers the
  browser and accessibility, and a PM loop covers product sense.
- **What a track picks:** its domains, in the order the loop weighs them,
  and its simulations.
- **Where the stack fits:** the stack (Go, React, Kubernetes, ...) mostly
  changes the language of the coding round, which multiple choice can't
  test well. So the stack is a finer filter: questions carry `tags`, and a
  round with `stack=go,postgres` puts tagged questions first, after the
  ones the user hasn't answered or got wrong last time.
- **The suggestion:** `GET /api/interview/tracks` suggests a track from the
  profile's role families. Roles outside tech get Any role, whose practice
  is behavioral questions and the everyday-workplace simulation.

## Simulations

Simulations ship in the binary (`internal/interview/scenarios.json`), so
editing one needs no migration.

- **Load-time checks:** each step has exactly one best reply, four replies
  in all, feedback on every reply, and a takeaway. Every track has at least
  one simulation.
- **Answers stay hidden:** the API serves a simulation without ratings or
  feedback. A step's ratings come back only once it is answered.
- **Storage:** replies go in `interview_scenario_answers`. Answering step 0
  starts a new run. A simulation's best score is its best finished run
  (2 points for best, 1 for okay, 0 for weak).
- **Writing new ones:** keep the best reply's position varied (a test
  checks this), use the shared cast at Wera, and make the okay replies
  plausible: right instinct, missing a piece.

## API

| Method | Path | What |
| --- | --- | --- |
| GET | `/api/interview/tracks` | tracks with domains, stack tags (with counts), simulation ids, and `suggested` |
| GET | `/api/interview/domains?tz=` | progress by domain, plus `practice`: day streak, answers this week, questions last answered wrong |
| GET | `/api/interview/quiz?track=&domain=&difficulty=&stack=&missed=1&limit=` | a round; `missed=1` only draws questions last answered wrong |
| POST | `/api/interview/questions/{id}/answer` | `{"choice": 0-3}`, reveals the answer and explanation |
| GET | `/api/interview/scenarios` | every simulation with the user's progress |
| GET | `/api/interview/scenarios/{id}` | its emails and replies, plus the steps already answered on the current run, revealed |
| POST | `/api/interview/scenarios/{id}/steps/{step}/answer` | `{"choice": 0-3}`, reveals every reply's rating and feedback, and the takeaway |

## Debug a codebase (#351)

The third way to practice, after question rounds and work simulations: a
small app with six planted bugs, a brief written as an email from a
colleague, 60 minutes, and tests to turn green. It follows the debugging
rounds companies now run, including the ones that allow AI on purpose: the
skill is fixing real code with an assistant, not hiding from one.

- **Projects** live in `internal/debugrun/projects/<id>/`: `project.json`
  (brief, bugs, three hint levels and each fix as exact edits per stack) and,
  per stack, `starter/` and `hidden/`. Tasks, Room Bookings and Shared
  Expenses each ship in Node (Express, node:test) and Django (pytest). Both
  stacks of a project share the bugs and the test names, so results compare.
- **Bugs:** two easy, two medium, two hard. One hard bug has no visible test:
  the brief describes it and the user has to reproduce it.
- **Tests:** shipped test files are put back on every run; users can add
  their own. Hidden tests run on every run (for the report's "fixed at
  minute N") but only come back after Submit. `TestProjectsAgainstTheRunner`
  proves each bug alone: the starter fails exactly the six, all fixes pass,
  and all fixes but one fail only that one.
- **Hints:** 12 points. A hint costs its level (1-3); a question to the
  assistant costs 1. The assistant sees the bugs and the user's code but is
  told never to write the fix, and its replies are checked (`Leaks`) for code
  blocks and fix lines; one that leaks is asked again, then replaced.
- **Report:** bugs fixed and when, hidden tests, regressions, lines changed,
  hints and whether each was followed by a run, the user's notes, and each
  bug's cause and reference fix.
- **Runner:** `wera runner` in its own container (`deploy/runner.Dockerfile`,
  `wera-runner` in docker-compose.yml) with no network, no secrets and no
  database. The API reaches it on a Unix socket only the API's user can open.
  Each run is its own user (one per slot, two slots) with process, file and
  CPU limits and a 30 second cap; init reaps what a run leaves behind.
  `TestSandboxAgainstTheRunner` checks network, /proc, writes outside the
  tree, leftover processes, fork bombs and timeouts.
