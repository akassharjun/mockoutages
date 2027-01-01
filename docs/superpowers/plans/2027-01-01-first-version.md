# Mock Outages: first version plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this
> plan task-by-task.

**Goal:** A local website where you start, fix and check nine broken systems.

**Architecture:** A Go program serves embedded static files and a JSON API on 127.0.0.1, and drives
one locked-down Docker container per incident. Challenges are folders of text and shell scripts.

**Tech stack:** Go 1.26, moby/client, coder/websocket, goldmark, yaml.v3, xterm.js 6 (vendored).

**Spec:** `docs/superpowers/specs/2027-01-01-mockoutages-design.md`

## Global constraints

- Every value in the spec's Security section, exactly.
- Docker tests carry the build tag `docker` and fail, never skip, when Docker is missing.
- Plain English in all copy. No remote asset is loaded at run time.

## Review focus

1. A check or setup script that never ends: it stops at its limit and says so. (Task 2)
2. Closing a browser tab with a program running: the shell ends, no process leaks. (Task 2)
3. Starting a second incident while the first is starting: exactly one container remains. (Task 3)
4. The program was killed: the next start removes the leftover container. (Task 3)
5. Progress file damaged: the program says so and does not overwrite it. (Task 3)

## Tasks

- [x] **1. Challenges.** `internal/challenge`: `Load(dir) (*Challenge, error)`,
  `LoadAll(root) ([]*Challenge, error)`, `(*Challenge).Archive() (io.Reader, error)`. Tests: valid
  folder loads; `privileged: true` is rejected; symlink in `files/` is rejected; missing script,
  bad topic and bad id are rejected; raw HTML in `task.md` is not rendered.
- [x] **2. Sandbox.** `internal/sandbox`: `New`, `Start(ctx, *Challenge)`, `Run(ctx, id, script,
  limit)`, `Shell(ctx, id, cols, rows)`, `Remove`, `RemoveAll`, and `images/base`. Docker
  tests: no network, exact capabilities, limits set, no mounts; a script past its limit returns an
  error; a closed shell leaves no process.
- [x] **3. Server.** `internal/progress` and `internal/server`: API, terminal socket, token, Host
  and Origin checks, headers. Tests: wrong Host, missing token and foreign Origin are refused; the
  start, check, hint, reset flow against a real container.
- [x] **4. Challenges converted.** Nine folders from Break Lab, each with `solve.sh`. Proof:
  `mockoutages test` passes for all nine.
- [x] **5. Website.** Home list, incident page, terminal tabs. Proof: ego lite run through a full
  solve, at desktop and phone widths.
- [x] **6. Project files.** `start.sh`, `mockoutages new`, README, CONTRIBUTING, SECURITY, LICENSE,
  issue and pull request templates, CI.
