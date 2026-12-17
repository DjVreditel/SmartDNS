T=${1:?folder with key and shared/}
EXE=${2:-'C:\Users\tester\SmartDNS.exe'}
export MSYS_NO_PATHCONV=1
vm() { timeout 110 ssh -i "$T/key" -p 2223 -o StrictHostKeyChecking=no -o UserKnownHostsFile="$T/known" -o LogLevel=ERROR -o ConnectTimeout=5 tester@127.0.0.1 "[Console]::OutputEncoding=[Text.Encoding]::UTF8; \$ProgressPreference='SilentlyContinue'; $1"; }
C='& \\host.lan\Data\check.ps1'
LINKS=($(docker logs sdns-mock 2>&1 | grep '^https'))
MOCK=$(docker exec sdns-mock hostname -i)
BRIEF="\$s = ($C /state | ConvertFrom-Json); 'health ' + \$s.health + ', sites ' + \$s.routeCount"
SITES="'list: ' + (($C /sites | ConvertFrom-Json).names -join ',')"
relink() { vm "\$t = Get-Date; \$p = Start-Process '$EXE' -ArgumentList 'install','$1' -Wait -PassThru; 'exit {0} after {1:n0} s {2}' -f \$p.ExitCode, ((Get-Date) - \$t).TotalSeconds, \$(if (\$p.ExitCode) { (Get-ItemProperty HKLM:\\SOFTWARE\\SmartDNS).LastError }); $SITES; sleep 3; $BRIEF"; }
change() { vm "\$t = Get-Date; \$r = $C /sites/change -name $1 -action $2; '{0} after {1:n0} s' -f \$r, ((Get-Date) - \$t).TotalSeconds; $SITES"; }
rm -f "$T/shared/editor" "$T/shared/slow" "$T/shared/frozen"

echo "== another link to the same server"; relink "${LINKS[1]}"
echo "== Windows itself asks the server for DNS"
vm "Get-NetAdapter | Where-Object Status -eq Up | Set-DnsClientServerAddress -ServerAddresses $MOCK"
relink "${LINKS[0]}"
echo "== the same while everything is blocked"; vm "$C /mode -mode lock" >/dev/null; relink "${LINKS[1]}"
echo "== wrong link keeps the old one"; relink "${LINKS[0]}x"
vm "$C /mode -mode protect; Get-NetAdapter | Set-DnsClientServerAddress -ResetServerAddresses" >/dev/null
relink "${LINKS[0]}"

echo "== slow server adds a site"; touch "$T/shared/editor" "$T/shared/slow"; change slow.example add; rm "$T/shared/slow"
echo "== server freezes for 12 seconds"; touch "$T/shared/frozen"; (sleep 12; rm "$T/shared/frozen") & change frozen.example add; wait
echo "== server never comes back"; touch "$T/shared/frozen"; change never.example add; rm "$T/shared/frozen"
change slow.example remove; change frozen.example remove; change slow.example reset; change frozen.example reset; rm "$T/shared/editor"

echo "== a repeated query without an answer"
vm "$C /clear; $C /rule -name nothing.example -action block; 1..3 | ForEach-Object { Resolve-DnsName nothing.example -Type A -DnsOnly -ErrorAction SilentlyContinue; Clear-DnsClientCache }; ($C /journal) -replace '.*?(\"answers\":[^,]*).*?(\"count\":\d+).*', '\$1 \$2'; $C /rule -name nothing.example"
