# The one image every challenge runs in. It is built on your computer by start.sh.
FROM ubuntu:24.04@sha256:541f4bc68ba6724c7bbf055e3f8e9fd1be134f690a5521a22e7904249ed82f09
ENV DEBIAN_FRONTEND=noninteractive
# The official image leaves out man pages. Bring them back for the tools used here.
RUN rm -f /etc/dpkg/dpkg.cfg.d/excludes && apt-get update \
    && apt-get install -y --reinstall coreutils \
    && apt-get install -y --no-install-recommends \
      bash-completion cron curl dnsutils iproute2 iputils-ping less lsof man-db \
      nano nginx-light openssl postgresql procps psmisc python3 python3-psycopg2 python3-redis \
      redis-server strace vim-tiny \
    && if [ "$(dpkg-divert --truename /usr/bin/man)" = /usr/bin/man.REAL ]; then \
         rm -f /usr/bin/man && dpkg-divert --quiet --remove --rename /usr/bin/man; fi \
    && rm -rf /var/lib/apt/lists/*
RUN useradd --system --no-create-home app
COPY start-postgres /usr/local/bin/
COPY psqlrc /usr/local/share/
WORKDIR /root
