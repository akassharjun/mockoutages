# The one image every challenge runs in. It is built on your computer by start.sh.
FROM ubuntu:26.04@sha256:a8417def3fc37c2d8cf513fe69ef871d415a45a27847779fae461c5047710edd
ENV DEBIAN_FRONTEND=noninteractive
# The official image leaves out man pages. Bring them back for the tools used here.
RUN rm -f /etc/dpkg/dpkg.cfg.d/excludes && apt-get update \
    && apt-get install -y --reinstall coreutils \
    && apt-get install -y --no-install-recommends \
      bash-completion cron curl dnsutils iproute2 iputils-ping less lsof man-db \
      nano nginx-light openssl postgresql procps psmisc python3 python3-psycopg2 strace vim-tiny \
    && if [ "$(dpkg-divert --truename /usr/bin/man)" = /usr/bin/man.REAL ]; then \
         rm -f /usr/bin/man && dpkg-divert --quiet --remove --rename /usr/bin/man; fi \
    && rm -rf /var/lib/apt/lists/*
RUN useradd --system --no-create-home app
COPY start-postgres /usr/local/bin/
COPY psqlrc /usr/local/share/
WORKDIR /root
