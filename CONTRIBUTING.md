# Contributing

Thank you for being here. Every incident teaches somebody something, and small ones count too.

## Write an incident

You need Docker and a shell. Run `./start.sh` once first: it builds the `bin/mockoutages` command.

    bin/mockoutages new leaky-bucket     # creates challenges/leaky-bucket
    bin/mockoutages test leaky-bucket    # proves that it breaks, and that your fix fixes it
    ./start.sh                           # play it

| File | What it is |
| --- | --- |
| `challenge.yaml` | Title, the alert (`page`), topic, difficulty, minutes, 2 to 5 hints and the trail |
| `task.md` | What a user would notice, and the goal. Do not give away the cause. |
| `setup.sh` | Breaks the system. Runs as root in a fresh container, for 60 seconds at most. |
| `check.sh` | Exits 0 when it is fixed. Otherwise prints one line and exits 1. |
| `solve.sh` | Your fix. Only the test runs it. |
| `solution.md` | The cause, the commands, and **Why:** the idea worth remembering |
| `files/` | Optional. `files/srv/app.py` becomes `/srv/app.py` before `setup.sh` runs. |

**What makes a good one**
- It happens in real life. The best ones happened to you.
- It has one cause, and the evidence for it is on the machine.
- The check tests the result, not the method. It accepts every honest fix and refuses the lazy one,
  such as `chmod 777`.
- Hints go from where to look, to which tool, to almost the answer.
- It is original. Please do not copy or closely adapt challenges from other websites, courses or
  books. Common problems, such as a full disk, belong to everybody. Somebody's wording and scripts do
  not.
- It holds nothing private: no real company names, customer data, addresses or keys.

**The trail** is 2 to 6 steps that a good investigation takes, such as reading the log. After the fix,
the learner sees which ones they skipped. `seen` is a regular expression that finds the step in the
commands they ran, in bash or psql. Each one must match a command in a code block of `solution.md`,
which becomes the example. Accept every usual tool: `\b(ss|netstat|lsof)\b`, not only `ss`. Leave out
steps nobody can skip.

**What the container has**
- Ubuntu 24.04, Python 3, nginx, Postgres 16, cron, OpenSSL, and the usual tools.
  `start-postgres` starts Postgres with an empty database called `shop`.
- No network except `localhost`, 512 MB of memory, 1 CPU and 256 processes.
- `/logs`, a separate 64 MB disk with room for 4,096 files.

**With `topic: kubernetes`** it also has `kubectl` and a real Kubernetes control plane. Run
`start-kubernetes` in `setup.sh`. Its two nodes are simulated with [KWOK](https://kwok.sigs.k8s.io): pods
are scheduled and get a status and an address, but no program runs in them. So there is no
`kubectl exec`, and nothing answers at a pod's address. `challenges/nobody-home` shows one way to give
the learner something to `curl`.

An incident cannot change these. If yours needs another package, add it to `images/base/Dockerfile`
in its own pull request and say why.

**Scripts:** start background programs with `nohup ... >/dev/null 2>&1 &`. Bind servers to
`127.0.0.1`.

## Using AI

You are welcome to use any AI assistant, for incidents and for code. What we value is your
experience: knowing what breaks in real life and what is worth learning from it. We ask three things,
with or without AI:

- **Understand what you send.** You should be able to explain every line in the review.
- **Play it yourself.** Check that the symptoms are realistic and that the explanation is correct.
- **Be sure that you may share it** under the project's license.

## Change the program

The program is Go, and the website in `web/` is plain HTML, CSS and JavaScript without a build step.

    go test ./...                     # quick tests
    go test -tags docker ./...        # with real containers, after ./start.sh has built the image
    go run ./cmd/mockoutages          # start it from source

Read [SECURITY.md](SECURITY.md) before you change `internal/sandbox`, `internal/server/security.go`
or the fields of `challenge.yaml`.

## Pull requests

Open them against `dev`. One incident or one change each. A maintainer reads every script before
merging it.

**To try somebody's pull request,** first look at which files it changes. If they are all in
`challenges/`, test them with the `bin/mockoutages` you already have: their scripts then run only in
the container. If it changes anything else, read that first, because it runs on your computer.
