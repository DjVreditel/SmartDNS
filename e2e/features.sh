T=${1:?folder with key and shared/}
export MSYS_NO_PATHCONV=1
vm() { timeout 110 ssh -i "$T/key" -p 2223 -o StrictHostKeyChecking=no -o UserKnownHostsFile="$T/known" -o LogLevel=ERROR -o ConnectTimeout=5 tester@127.0.0.1 "[Console]::OutputEncoding=[Text.Encoding]::UTF8; \$ProgressPreference='SilentlyContinue'; $1"; }
C='& C:\Users\tester\check.ps1'
EXE='C:\Program Files\Smart DNS\SmartDNS.exe'
BRIEF="\$s = ($C /state | ConvertFrom-Json); 'health ' + \$s.health + ', mode ' + \$s.mode + ', pass ' + (\$s.passUntil -gt 0) + ', sites ' + \$s.routeCount"
MOCK=$(docker exec sdns-mock hostname -i)
change() { vm "$C /sites/change -name $1 -action $2; ($C /sites | ConvertFrom-Json).names -join ','"; }
rm -f "$T/shared/editor" "$T/shared/portal" "$T/shared/old-server"
cat > "$T/shared/network.ps1" <<'P'
$out = 'C:\Users\tester\network.txt'; Remove-Item $out -ErrorAction SilentlyContinue
function Health { (& C:\Users\tester\check.ps1 /state | ConvertFrom-Json).health }
$n = (Get-NetAdapter | Where-Object Status -eq Up).Name
Disable-NetAdapter $n -Confirm:$false; Start-Sleep 25; 'cable out: ' + (Health) | Add-Content $out
Enable-NetAdapter $n -Confirm:$false
while (-not (Get-NetIPAddress -InterfaceAlias $n -AddressFamily IPv4 -AddressState Preferred -ErrorAction SilentlyContinue)) { Start-Sleep -Milliseconds 100 }
$t = Get-Date; while ((Health) -ne 'up' -and ((Get-Date) - $t).TotalSeconds -lt 60) { Start-Sleep -Milliseconds 100 }
'answers after {0:n1} s' -f ((Get-Date) - $t).TotalSeconds | Add-Content $out
P
vm "copy -Force \\\\host.lan\\Data\\check.ps1, \\\\host.lan\\Data\\network.ps1 C:\\Users\\tester\\; $C /mode -mode protect; $BRIEF" | tail -1

echo "== no right to change the list"; change example.net add
echo "== server without the panel"; touch "$T/shared/old-server"; vm "$C /sites/editing"; rm "$T/shared/old-server"
echo "== add and remove"; touch "$T/shared/editor"; change example.net add
vm "'now through the server: ' + (Resolve-DnsName example.net -Type A | Where-Object IPAddress).IPAddress"
change example.net remove
vm "'now directly: ' + ((Resolve-DnsName example.net -Type A | Where-Object IPAddress).IPAddress -join ',')"
change example.net reset

echo "== the list changes on the server"; docker exec sdns-mock touch /out/grow; sleep 70; vm "($C /sites | ConvertFrom-Json).names -join ','"; rm "$T/shared/grow" "$T/shared/editor"

POLICIES="foreach (\$k in 'Google\Chrome','Microsoft\Edge','YandexBrowser','BraveSoftware\Brave','Vivaldi','Mozilla\Firefox\DNSOverHTTPS') { \$p = 'HKLM:\SOFTWARE\Policies\' + \$k; if (Test-Path \$p) { \$i = Get-Item \$p; \$k + ': ' + ((\$i.Property | ForEach-Object { \$_ + '=' + \$i.GetValue(\$_) }) -join ' ') } }"
option() { echo "\$p = Start-Process '$EXE' -ArgumentList 'option','$1','$2' -Wait -PassThru; 'exit ' + \$p.ExitCode"; }
echo "== browsers, Edge already has a policy of its own"
vm "New-Item -Force 'HKLM:\SOFTWARE\Policies\Microsoft\Edge' | Out-Null; Set-ItemProperty 'HKLM:\SOFTWARE\Policies\Microsoft\Edge' DnsOverHttpsMode automatic; $(option browsers on); $POLICIES"
echo "== browsers off"; vm "$(option browsers off); $POLICIES; Remove-Item 'HKLM:\SOFTWARE\Policies\Microsoft\Edge'"

echo "== sign-in page, lock"
vm "$C /mode -mode lock; Get-NetAdapter | Where-Object Status -eq Up | Set-DnsClientServerAddress -ServerAddresses $MOCK" >/dev/null
touch "$T/shared/portal"; sleep 25; vm "$BRIEF; $C"
echo "== sign-in page is opened"; vm "$C /portal; sleep 2; $BRIEF; $C; 'page: ' + (curl.exe -s -L -m 8 -o NUL -w '%{url_effective} %{http_code}' http://www.msftconnecttest.com/redirect)"
rm "$T/shared/portal"; sleep 12
echo "== signed in"; vm "$BRIEF; $C; Get-NetAdapter | Set-DnsClientServerAddress -ResetServerAddresses; $C /mode -mode protect"

echo "== network is back"
vm "schtasks /create /f /tn e2e-network /ru SYSTEM /sc onstart /tr 'powershell -NoProfile -ExecutionPolicy Bypass -File C:\\Users\\tester\\network.ps1' | Out-Null; schtasks /run /tn e2e-network | Out-Null"
sleep 75; vm "Get-Content C:\\Users\\tester\\network.txt; schtasks /delete /f /tn e2e-network | Out-Null"
