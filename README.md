# Mock Outages

Practise fixing broken servers on your own computer.

Each incident is a small Linux system with one real fault: a website that answers 502, a disk that
fills up, a slow database query. You get a root shell, find the cause and fix it. There are hints if
you get stuck. Every incident runs in a throwaway Docker container with no network, so you can try
things out without worrying about breaking them.

![The route: every outage is a break in one long line, and each fix closes it](docs/images/route.png)

![An open incident: the task and hints on the left, a shell on the right](docs/images/incident.png)

After each fix you get a short report: how long it took, what happened when, and the steps you skipped.

## Start

You need Docker (Docker Desktop, OrbStack, Colima or Docker Engine) on macOS, Linux or WSL 2. With
Colima or Docker Engine, you may also have to install the
[buildx plugin](https://github.com/docker/buildx#installing).

    git clone https://github.com/akassharjun/mockoutages.git
    cd mockoutages
    ./start.sh

The first start builds everything and takes a few minutes. After that it also works offline. Only the
first Kubernetes incident has to download more, about 400 MB. Your browser opens by itself. If it does
not, open the link that `start.sh` prints. Stop it with Ctrl+C.

## How to get the most out of it

1. Write down what you expected and what happened.
2. Make one guess and test it.
3. Stay with it for 25 minutes before you open the solution. Man pages and hints are fine.
4. Do an incident again a week later, from memory.

## Why I built this

I wanted to get better at fixing broken systems, and the best way to learn is to fix some. There are
good websites for this, and they are worth a look. They usually give you a virtual machine in the
cloud, so you wait a little while it boots. I wanted something I could start in seconds, on my own
computer, even without internet.

AI tools have made it much easier to build something like that, and to design challenges for it. So I
built Mock Outages to learn from, and I am sharing it in case it helps you too.

## Incidents

Sixteen so far, on Linux, networking, Postgres and Kubernetes.

**I would love to add yours.** If something once broke at work and taught you a lesson, it would
probably make a good incident. You are welcome to use an AI assistant to write it. What matters most
is what you know: what really breaks, how it looks from the outside, and how you would track it down.

An incident is a folder of text and shell scripts, and you do not need to know Go. Start with
[CONTRIBUTING.md](CONTRIBUTING.md).

## How it works

```mermaid
flowchart LR
  browser["<b>Your browser</b><br>task, hints, shells"]
  program["<b>mockoutages</b><br>a Go program that listens<br>on 127.0.0.1 only"]
  folders[("<b>challenges/</b><br>text and shell scripts")]
  progress[("<b>progress.json</b><br>times, hints, notes")]
  subgraph box ["<b>Docker</b>"]
    system["<b>One container</b><br>the broken system<br>and your root shell,<br>without a network"]
  end
  browser <-->|"every request needs<br>a secret token"| program
  folders -->|"read once,<br>at the start"| program
  program <--> progress
  program <-->|"start, run scripts,<br>open shells, remove"| system
```

Everything runs on your computer. `start.sh` uses Docker to build a program called `mockoutages` and
the Ubuntu image that all incidents share. Then it starts the program, which also serves the website.

**When you start an incident:**

1. The program asks Docker for a new container with no network and few privileges.
2. It checks from the inside that the container really is locked down. If not, it stops here.
3. It copies in the incident's files and runs `setup.sh`, which breaks something.
4. Your browser opens a shell in the container. What you type goes through the program to Docker.

**When you press "Check my fix":** the program runs `check.sh` in the container. It accepts any
fix that works. Then it compares the commands you ran with the steps of a good investigation, and that
becomes your report.

**When you reset, switch or stop:** the container is deleted, with everything in it.

| Folder | What is in it |
| --- | --- |
| `challenges/` | The incidents, one folder each |
| `cmd/mockoutages/` | The command: the website, and the tools to write and test incidents |
| `internal/challenge/` | Reads an incident's folder and refuses anything unexpected |
| `internal/sandbox/` | Starts the containers and keeps them locked down |
| `internal/server/` | The API, the shell connection and the access checks |
| `internal/progress/` | Saves your results |
| `images/base/` | The Ubuntu image that every incident runs in |
| `images/kubernetes/` | The same, plus a Kubernetes control plane. Built when you first need it. |
| `web/` | The website: plain HTML, CSS and JavaScript |

## Is it safe?

An incident is code from somebody else that runs as root in a container. These walls are the same for
every incident, and an incident has no setting to change them:

| If an incident or a website tries to | What stops it |
| --- | --- |
| Reach the internet or your home network | The container has no network |
| Read your files or control Docker | Nothing from your computer is shared with the container |
| Get more power over your computer | Most of root's privileges are removed and cannot come back |
| Use up your computer | Limits on memory, CPU and processes. Above 1 GB of disk, it is removed. |
| Use Mock Outages from another website | Every request needs a secret token, which is new at each start |

A container is still not a perfect wall, above all on Linux, where it shares your kernel.
[SECURITY.md](SECURITY.md) says what is and is not covered, and how to report a problem.

**Use incidents from this repository, or read them first.** `start.sh` and the Go code run on your
computer and not in a container, so do not run them from a fork or a pull request you have not read.

## Good to know

- Your progress and notes are in `mockoutages/progress.json`, in `~/Library/Application Support` on
  macOS and `~/.config` on Linux.
- The report finds the steps you took in the commands you typed inside the incident. It saves the steps
  and their times, not the commands.
- `./start.sh -port 9200` uses another port, and `-no-browser` only prints the link.
- To remove everything: delete this folder and the progress file, then run
  `docker image rm mockoutages-kubernetes mockoutages-base`.

## License

[Apache 2.0](LICENSE). The bundled terminal and fonts have their own licenses in `web/vendor`.
