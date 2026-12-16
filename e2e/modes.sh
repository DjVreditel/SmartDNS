T=${1:?folder with key and shared/}
export MSYS_NO_PATHCONV=1
vm() { timeout 110 ssh -i "$T/key" -p 2223 -o StrictHostKeyChecking=no -o UserKnownHostsFile="$T/known" -o LogLevel=ERROR tester@127.0.0.1 "[Console]::OutputEncoding=[Text.Encoding]::UTF8; $1"; }
C='& \\host.lan\Data\check.ps1'
for m in normal protect lock; do
  docker unpause sdns-mock >/dev/null 2>&1; docker start sdns-mock >/dev/null; sleep 9
  vm "$C /mode -mode $m" >/dev/null; sleep 2
  echo "== $m, server answers"; vm "$C"
  docker pause sdns-mock >/dev/null; sleep 16
  echo "== $m, server hangs"; vm "$C"
  docker unpause sdns-mock >/dev/null; docker stop -t 0 sdns-mock >/dev/null; sleep 5
  echo "== $m, server refuses"; vm "$C"
done
docker start sdns-mock >/dev/null; sleep 9
echo "== lock, server is back"; vm "$C; $C /state"
