# Security

## Report a problem

Please do not open a public issue. Use **Report a vulnerability** on the repository's Security tab.

## What we defend against

**A hostile incident.** Incidents come from many authors and run as root inside their container.
- No network, no published ports, no folders from your computer, and never the Docker socket.
- All Linux capabilities are dropped except seven, `no-new-privileges` is set, and Docker's default
  seccomp filter stays on.
- Limits on memory, CPU, processes, script time and output.
- A container is removed when its files pass 1 GB, when it has written 4 GB in total, or when Docker
  cannot measure its files.
- Docker can ignore a setting that it does not support. So every new container is asked for its real
  network, privileges, seccomp filter, memory limit and process limit before anything from the
  incident is in it. If one is wrong, the incident does not start.
- The program removes control characters from its errors, because a terminal obeys them.
- `challenge.yaml` has no setting for any of this, and an unknown setting is an error. So are links
  inside an incident's folder.
- Its text is rendered without raw HTML, and the site's Content-Security-Policy runs only our own
  scripts.

**A hostile website in your browser.** Any page can send requests to `127.0.0.1`.
- The server checks the `Host` and `Origin` of every request, and the API needs a random token that
  changes at every start.

**Other people on your computer or network.**
- The server listens on `127.0.0.1` only, and there is no option to change that. The token keeps out
  other users of the same computer.

The settings are in `internal/sandbox/sandbox.go` and `internal/server/security.go`, and tests check
them against a real container. Every change is also checked for known vulnerabilities in Go and in the
libraries.

## What we do not defend against

- **A bug in the Linux kernel or in Docker.** On Linux, containers share your kernel. For a stronger
  wall, use [rootless Docker](https://docs.docker.com/engine/security/rootless/) or a virtual
  machine. On macOS, Docker already runs in one.
- **A disk that is almost full.** The space is checked every two seconds, so a fast program can write a
  few GB before its container is removed. A hostile program can also reserve space in a deleted file
  without writing to it, and nothing counts that. Some setups, such as rootless Docker, may not count
  what a container writes, and then no deleted file is counted. Removing the container frees it all.
- **Code outside `challenges/`.** `start.sh`, the Go program and the image's Dockerfile run with your
  own rights. Read them before you run a fork or somebody's pull request.
- **Building the images.** They download Ubuntu packages, as any Docker build does. The Kubernetes image
  also downloads programs from the Kubernetes, etcd and KWOK projects, and checks their checksums.
- **Somebody who already controls your user account.**

Do not put this website on the internet, and do not forward its port. It hands out root shells.
