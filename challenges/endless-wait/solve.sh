python3 - <<'PY'
p = "/srv/pricing/pricing.py"
s = open(p).read()
old = '        price = urlopen("http://127.0.0.1:9200").read()\n'
new = '''        try:
            price = urlopen("http://127.0.0.1:9200", timeout=1).read()
        except OSError:
            self.reply(503, b"supplier unavailable\\n")
            return
'''
assert old in s
open(p, "w").write(s.replace(old, new))
PY
/srv/pricing/restart.sh
