# Mock Outages

Your pager goes off. The shop returns 502 to every customer. You get a root shell and a hint if you
ask for one. Fix it.

Mock Outages is a set of small broken systems to repair on your own computer. The outages are staged,
but the systems are really broken. Every incident runs in a throwaway Docker container with no
network, so you can break whatever you like.

![The route: every outage is a break in one long line, and each fix closes it](docs/images/route.png)

![An open incident: the task and hints on the left, a shell on the right](docs/images/incident.png)

After each fix you get a short report: how long it took, what happened when, and the steps you skipped.

## Start

You need Docker (Docker Desktop, OrbStack, Colima or Docker Engine) on macOS, Linux or WSL 2.

    git clone https://github.com/akassharjun/mockoutages.git
    cd mockoutages
    ./start.sh

The first start builds everything and takes a few minutes. After that it also works offline. Your
browser opens by itself. If it does not, open the link that `start.sh` prints. Stop it with Ctrl+C.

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

Fifteen so far, on Linux, networking and Postgres.

**I would love to add yours.** If something once broke at work and taught you a lesson, it would
probably make a good incident. You are welcome to use an AI assistant to write it. What matters most
is what you know: what really breaks, how it looks from the outside, and how you would track it down.

An incident is a folder of text and shell scripts, and you do not need to know Go. Start with
[CONTRIBUTING.md](CONTRIBUTING.md).

## Is it safe?

An incident is code from somebody else that runs as root in a container. It gets no network, none of
your files and few privileges, and it cannot ask for more. The website answers only to your own
computer. A container is still not a perfect wall: [SECURITY.md](SECURITY.md) says what is and is not
covered.

## Good to know

- Your progress and notes are in `mockoutages/progress.json`, in `~/Library/Application Support` on
  macOS and `~/.config` on Linux.
- The report finds the steps you took in the commands you typed inside the incident. It saves the steps
  and their times, not the commands.
- `./start.sh -port 9200` uses another port, and `-no-browser` only prints the link.
- To remove everything: delete this folder and the progress file, then run
  `docker image rm mockoutages-base`.

## License

[Apache 2.0](LICENSE). The bundled terminal and fonts have their own licenses in `web/vendor`.
