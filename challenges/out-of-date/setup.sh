set -e
# A certificate authority that exists only here. Its key is deleted below.
ca=$(mktemp -d)
cat > "$ca/ca.cnf" <<EOF
[ca]
default_ca = lab
[lab]
database = $ca/index.txt
new_certs_dir = $ca
certificate = /srv/checkout/ca.crt
private_key = $ca/ca.key
rand_serial = yes
unique_subject = no
default_md = sha256
copy_extensions = copy
policy = names
[names]
commonName = supplied
EOF
touch "$ca/index.txt"
issue() { # from, until, file
  openssl ca -batch -notext -config "$ca/ca.cnf" -in "$ca/checkout.csr" -out "$3" \
    -startdate "$(date -u -d "$1" +%Y%m%d%H%M%SZ)" -enddate "$(date -u -d "$2" +%Y%m%d%H%M%SZ)" 2>/dev/null
}
cd /srv/checkout
openssl req -x509 -newkey rsa:2048 -nodes -days 3650 -subj "/CN=Lab CA" -keyout "$ca/ca.key" -out ca.crt 2>/dev/null
openssl req -newkey rsa:2048 -nodes -subj "/CN=localhost" -addext "subjectAltName=DNS:localhost" \
  -keyout checkout.key -out "$ca/checkout.csr" 2>/dev/null
# nginx starts with the old certificate. The renewal then replaces the file, and nobody tells nginx.
issue "-94 days" "-4 days" checkout.crt
nginx -c /srv/checkout/nginx.conf
issue "-10 days" "+80 days" checkout.crt
touch -d "-10 days" checkout.crt
rm -r "$ca"
