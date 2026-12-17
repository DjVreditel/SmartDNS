T=${1:?folder with key and shared/}
export MSYS_NO_PATHCONV=1
HERE=$(cd "$(dirname "$0")" && pwd)
vm() { timeout 110 ssh -i "$T/key" -p 2223 -o StrictHostKeyChecking=no -o UserKnownHostsFile="$T/known" -o LogLevel=ERROR -o ConnectTimeout=5 tester@127.0.0.1 "[Console]::OutputEncoding=[Text.Encoding]::UTF8; \$ProgressPreference='SilentlyContinue'; $1"; }
C='& C:\Users\tester\check.ps1'
A='& C:\Users\tester\apps.ps1'
EXE='C:\Program Files\Smart DNS\SmartDNS.exe'
until_health() { vm "\$t = Get-Date; while (($C /state | ConvertFrom-Json).health -ne '$1' -and ((Get-Date) - \$t).TotalSeconds -lt 60) { Start-Sleep -Milliseconds 500 }; '($1 after {0:n0} s)' -f ((Get-Date) - \$t).TotalSeconds; Start-Sleep 1"; }
silent() { docker pause sdns-mock >/dev/null; until_health down; }
back() { docker unpause sdns-mock >/dev/null; until_health up; }
incoming() { docker exec sdns-win curl -s -m 4 "http://$1:9100/" || echo closed; echo; }
cp "$HERE/apps.ps1" "$HERE/check.ps1" "$T/shared/"
vm "copy -Force \\\\host.lan\\Data\\apps.ps1, \\\\host.lan\\Data\\check.ps1 C:\\Users\\tester\; $A -prepare; $A -save list; $C /mode -mode protect" >/dev/null

echo "== server answers"; vm "$A"
for mode in protect normal lock; do
  echo "== server is silent, $mode"; vm "$C /mode -mode $mode" >/dev/null; silent; vm "$A"; back
done
echo "== server is back"; vm "$C /mode -mode normal" >/dev/null; vm "$A"

echo "== the chosen program never reaches a listed site directly, normal"
vm "$A -watch 50" & sleep 8; docker pause sdns-mock >/dev/null; sleep 28; docker unpause sdns-mock >/dev/null; wait; until_health up

echo "== an open download is cut"
vm "\$p = Start-Process C:\\Apps\\app-1.0.1\\chat.exe -ArgumentList '-s','-o','NUL','--limit-rate','20k','--speed-time','5','--speed-limit','1','http://speed.cloudflare.com/__down?bytes=50000000' -PassThru -WindowStyle Hidden; for (\$i = 1; \$i -le 45 -and -not \$p.HasExited; \$i++) { Start-Sleep 1 }; 'stopped after ' + \$i + ' s, exit ' + \$p.ExitCode" &
sleep 8; docker pause sdns-mock >/dev/null; wait; back

echo "== incoming connection from the internet and from home"
docker exec sdns-win ip address add 203.0.113.1/24 dev docker 2>/dev/null
vm "\$n = (Get-NetAdapter | Where-Object Status -eq Up).Name; netsh interface ipv4 set interface \$n dhcpstaticipcoexistence=enabled | Out-Null; netsh interface ipv4 add address \$n 203.0.113.2 255.255.255.0 | Out-Null; netsh advfirewall firewall add rule name=e2e-listen dir=in action=allow protocol=TCP localport=9100 | Out-Null"
cat > "$T/shared/listen.ps1" <<'P'
$l = New-Object Net.Sockets.TcpListener([Net.IPAddress]::Any, 9100); $l.Start()
while ($true) { $c = $l.AcceptTcpClient(); $s = $c.GetStream(); $b = [Text.Encoding]::ASCII.GetBytes("HTTP/1.0 200 OK`r`nContent-Length: 4`r`n`r`nopen"); $s.Read((New-Object byte[] 2048), 0, 2048) | Out-Null; $s.Write($b, 0, $b.Length); $c.Close() }
P
vm "copy -Force \\\\host.lan\\Data\\listen.ps1 C:\\Apps\; schtasks /create /f /tn e2e-listen /ru SYSTEM /sc onstart /tr 'C:\\Apps\\listen.exe -NoProfile -ExecutionPolicy Bypass -File C:\\Apps\\listen.ps1' | Out-Null; schtasks /run /tn e2e-listen | Out-Null; sleep 3; Get-NetIPAddress -AddressFamily IPv4 | ForEach-Object IPAddress" | tr '\r\n' '  '; echo
HOME_IP=$(vm "(Get-NetIPAddress -AddressFamily IPv4 | Where-Object IPAddress -like '172.*').IPAddress" | tr -d '\r' | head -1)
echo "server answers:"; incoming 203.0.113.2; incoming "$HOME_IP"
silent; echo "server is silent:"; incoming 203.0.113.2; incoming "$HOME_IP"
back; echo "server is back:"; incoming 203.0.113.2
vm "schtasks /end /tn e2e-listen | Out-Null; schtasks /delete /f /tn e2e-listen | Out-Null; netsh advfirewall firewall delete rule name=e2e-listen | Out-Null; \$n = (Get-NetAdapter | Where-Object Status -eq Up).Name; netsh interface ipv4 delete address \$n 203.0.113.2 | Out-Null"
docker exec sdns-win ip address del 203.0.113.1/24 dev docker 2>/dev/null

echo "== the program updated itself into a new folder"; silent
vm "Copy-Item -Recurse C:\\Apps\\app-1.0.1 C:\\Apps\\app-1.0.2; sleep 75; $A"

echo "== the service is killed"; vm "Set-Service SmartDNS -StartupType Disabled; Stop-Process -Name SmartDNS -Force; sleep 2; $A -brief; Set-Service SmartDNS -StartupType Automatic"
echo "== reboot while the server is silent"; vm "Restart-Computer -Force"; sleep 20
until vm hostname >/dev/null 2>&1; do sleep 2; done; vm "$A"; sleep 15; vm "$A"
echo "== pause"; vm "$C /power -pause 5; sleep 2; $A; $C /power -on; sleep 2; $A"
echo "== removed from the list"; vm "$A -save none; sleep 2; $A"
back; echo "== server is back"; vm "$A"
echo "== bad list"; vm "$A -save list" >/dev/null; vm "\$s = ($C /settings) -replace 'gone.exe', 'gone.txt'; [IO.File]::WriteAllText('C:\\Apps\\bad.json', \$s); $C /settings/save -file C:\\Apps\\bad.json"

echo; echo "== presets: found on the computer"
vm "($C /presets | ConvertFrom-Json) | Where-Object roots | ForEach-Object { \$_.id + ': ' + (\$_.roots -join '; ') }"
vm "$C /mode -mode normal" >/dev/null; vm "$A -save presets; sleep 3; $A -presets"
for mode in normal protect; do
  echo "== presets: server is silent, $mode"; vm "$C /mode -mode $mode" >/dev/null; silent; vm "$A -presets"; back
done
echo "== presets: server is back"; vm "$A -presets"
echo "== presets: pause"; silent; vm "$C /power -pause 5; sleep 2; $A -presets; $C /power -on" ; back
echo "== presets: removed"; vm "$A -save none; sleep 2"; silent; vm "$A -presets"; back
echo "== unknown preset"; vm "$A -save presets" >/dev/null; vm "\$s = ($C /settings) -replace '\"discord\"', '\"nothing\"'; [IO.File]::WriteAllText('C:\\Apps\\bad.json', \$s); $C /settings/save -file C:\\Apps\\bad.json"
