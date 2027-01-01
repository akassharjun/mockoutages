# Mock Outages: design

Status: approved 2027-01-01. Scope: first version.

## Intent

Practise fixing broken systems in a real shell, on your own computer. It starts
in seconds and works offline. The challenges are open: anyone can read, run and contribute one.

**Goals**
- Clone, run `./start.sh`, and be in a broken system. Docker is the only requirement.
- The task, hints, check and solution live in the website. The terminal is only a shell.
- Writing a challenge needs shell scripts and text, never Go.
- A challenge written by a stranger cannot reach the network, your files or Docker.

**Not in this version:** hosting, accounts, leaderboards, challenges that need Docker or several
containers, and custom images per challenge.

**It fails if** a challenge can ask for more privilege, or if running it safely depends on the
user reading the code first.

## Approaches

| Approach | Trade-off |
| --- | --- |
| **A Go program on the computer starts one container per challenge (chosen)** | Needs a build step, which Docker does. Docker's socket never enters a container. |
| The website itself runs in a container | Simplest to start, but needs the Docker socket inside it, which is root on the computer. |
| One shared container with every challenge | Challenges interfere, and every contributor edits one image. |

Go over Rust: Docker's own client library is Go, it cross-compiles for Mac from a Linux container,
and this audience often knows it.

## Parts

- **`mockoutages` program.** `mockoutages` serves the website, `mockoutages new <id>` scaffolds a
  challenge, `mockoutages lint` validates all of them, `mockoutages test [id]` proves they work.
- **Challenge folder** `challenges/<id>/`: `challenge.yaml` (title, page, topic, difficulty,
  minutes, hints), `task.md`, `solution.md`, `setup.sh`, `check.sh`, `solve.sh`, and optional
  `files/`, copied onto the container's root before setup.
- **Base image** `mockoutages-base`, shared by every challenge. Adding a tool to it is a reviewed
  change.
- **Website**, plain HTML, CSS and JavaScript embedded in the program. No build step.
- **Progress** in a JSON file in the user's config directory.

## Behaviour

- One incident is active at a time. Starting another removes the first one's container.
- Reset makes a fresh container. It keeps the clock and the hints used.
- Several shells can be open at once. Closing a tab ends its shell, not the incident.
- `check.sh` exits 0 when fixed. Otherwise it prints one line saying what is still wrong.
- After solving, the site asks for the cause in the learner's own words and keeps the note.
- The site advises waiting 25 minutes before the solution, but does not prevent opening it.
- Stopping the program removes its containers. Leftovers from a crash go at the next start.

## Security

Threats: a hostile challenge, a hostile website open in the same browser, another user on the
same computer.

- **Container:** no network, no published port, no mount, all capabilities dropped except CHOWN,
  DAC_OVERRIDE, FOWNER, SETUID, SETGID, KILL and SYS_PTRACE, no-new-privileges, default seccomp,
  512 MB memory without extra swap, 1 CPU, 256 processes, no container log. `/logs` is a 64 MB
  tmpfs.
- **Manifest:** unknown fields are errors. There is no field that affects isolation. Links and
  special files in a challenge folder are errors.
- **Scripts** have a time limit and an output limit. `check.sh` and `solve.sh` are sent over
  stdin and never stored in the container. `solution.md` never enters it.
- **Website:** listens on 127.0.0.1 only and this cannot be configured. Checks the Host header
  (DNS rebinding) and Origin. Every API call needs a random token, new each start, delivered in
  the URL fragment and kept in localStorage. A cookie would be sent to every port on localhost.
- **Content:** Markdown is rendered with raw HTML off, and a Content-Security-Policy allows only
  the site's own scripts and no remote images.
- **Contributions:** CI runs with a read-only token on `pull_request`, never
  `pull_request_target`. A person reviews every challenge.

Known limits, to be stated in SECURITY.md: containers share the kernel on Linux, and the disk a
container may fill is only checked every two seconds.

## Left to the builder

Visual design, file layout inside `internal/`, and exact wording.
