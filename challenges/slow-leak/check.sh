open_files() { find "/proc/$(pgrep -of avatars.py)/fd" -mindepth 1 2>/dev/null | wc -l; }
[ "$(curl -sm3 localhost:8084)" = "avatar ok" ] || { echo 'localhost:8084 does not answer "avatar ok"'; exit 1; }
before=$(open_files)
good=$(curl -sm20 "localhost:8084/?customer=[1-200]" | grep -cx "avatar ok")
[ "$good" -eq 200 ] || { echo "It works at first, but only $good of the next 200 requests succeeded"; exit 1; }
more=$(($(open_files) - before))
[ "$more" -lt 20 ] || { echo "200 requests succeeded, but they left $more more files open. It will fail again later"; exit 1; }
