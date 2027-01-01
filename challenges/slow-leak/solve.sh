python3 - <<'EOF'
path = "/srv/avatars/avatars.py"
code = open(path).read()
old = """    fd = os.open(path, os.O_RDONLY)
    return os.read(fd, 1024 * 1024)
"""
new = """    with open(path, "rb") as f:
        return f.read()
"""
assert old in code
open(path, "w").write(code.replace(old, new))
EOF
/srv/avatars/restart.sh
