T=${1:?folder with key and shared/}
export MSYS_NO_PATHCONV=1
vm() { timeout 110 ssh -i "$T/key" -p 2223 -o StrictHostKeyChecking=no -o UserKnownHostsFile="$T/known" -o LogLevel=ERROR -o ConnectTimeout=5 tester@127.0.0.1 "[Console]::OutputEncoding=[Text.Encoding]::UTF8; \$ProgressPreference='SilentlyContinue'; $1"; }
C='& \\host.lan\Data\check.ps1'
HOST=$(docker logs sdns-mock 2>&1 | grep -m1 '^https' | sed 's#^https://\([^/]*\)/.*#\1#')
LIST="https://$HOST/lists/ads.txt"
SOURCE="https://$HOST/lists/geoblock.lst"
hits() { echo "downloads: $(docker logs sdns-mock 2>&1 | grep -c 'list ads.txt')"; }
mkdir -p "$T/shared/lists"
printf '! ads\n0.0.0.0 example.net\n||www.example.com^\nexample.com##.banner\n@@||example.com^\n' > "$T/shared/lists/ads.txt"
rm -f "$T/shared/editor" "$T/shared/old-panel"

RULE="[pscustomobject]@{id='e2e-ads'; name='Ads'; off=\$false; hosts=@(); file='$LIST'; fileCount=0; url='$LIST'; updated=0; action='block'; server=''; interface=''; signed=\$false; validate=\$false}"
save() {
  local rules='@($s.rules)'
  [ "$2" = add ] && rules="@(\$s.rules) + @($RULE)"
  [ "$2" = drop ] && rules="@(\$s.rules | Where-Object url -ne '$LIST')"
  vm "\$s = $C /settings | ConvertFrom-Json; \$s.listUpdate = '$1'; \$s.rules = @($rules); \$s | ConvertTo-Json -Depth 8 | Set-Content -Encoding UTF8 C:\\Users\\tester\\s.json; 'save: ' + ($C /settings/save -file C:\\Users\\tester\\s.json)"
}
look() { vm "\$r = ($C /settings | ConvertFrom-Json).rules | Where-Object url -eq '$LIST'; 'rule: ' + \$r.fileCount + ' addresses, updated ' + (\$r.updated -gt 0); foreach (\$n in 'example.net','www.example.com','example.com') { Clear-DnsClientCache; try { \$n + ' ' + ((Resolve-DnsName \$n -Type A -DnsOnly -ErrorAction Stop | Where-Object IPAddress).IPAddress -join ',') } catch { \$n + ' closed' } }"; hits; }
source() { vm "'{\"url\":\"$SOURCE\",\"add\":$1}' | Set-Content C:\\Users\\tester\\src.json; 'change: ' + ($C /sources/change -file C:\\Users\\tester\\src.json); 'server lists: ' + ((($C /sites/editing) | ConvertFrom-Json).sources -join ',')"; }

echo "== updates off: the list is not downloaded"; save off drop; save off add; sleep 12; look
echo "== on opening the program: nothing until the window opens"; save launch; sleep 12; hits
echo "== the window opens"; vm "$C /lists/refresh" >/dev/null; sleep 12; look
echo "== the window opens again within the hour"; vm "$C /lists/refresh" >/dev/null; sleep 12; hits
echo "== once a day, a new list is downloaded at once"; save 24h drop; save 24h add; sleep 12; look
echo "== after a service restart"; vm "Restart-Service SmartDNS; Start-Sleep 15" >/dev/null; look
echo "== list turned off"; save 24h drop; sleep 3; look

echo "== server lists, no right"; source true
echo "== server lists, allowed"; touch "$T/shared/editor"; source true; source false
echo "== server without lists"; touch "$T/shared/old-panel"; source true
rm -f "$T/shared/editor" "$T/shared/old-panel"
