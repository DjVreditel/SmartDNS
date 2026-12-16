T=${1:?folder with key and shared/}
LINK=$(docker logs sdns-mock 2>&1 | grep -m1 '^https')
export MSYS_NO_PATHCONV=1
vm() { timeout 110 ssh -i "$T/key" -p 2223 -o StrictHostKeyChecking=no -o UserKnownHostsFile="$T/known" -o LogLevel=ERROR -o ConnectTimeout=5 tester@127.0.0.1 "[Console]::OutputEncoding=[Text.Encoding]::UTF8; \$ProgressPreference='SilentlyContinue'; $1"; }
C='& \\host.lan\Data\check.ps1'
run() { echo "\$p = Start-Process '$1' -ArgumentList $2 -Wait -PassThru; 'exit ' + \$p.ExitCode"; }

echo "== update without a link"; vm "copy -Force \\\\host.lan\\Data\\SmartDNS.exe C:\\Users\\tester\\SmartDNS.exe; $(run 'C:\Users\tester\SmartDNS.exe' "'install'"); sleep 2; $C /state"
vm "$C /mode -mode protect" >/dev/null

echo "== service is killed"; vm "(Get-Process SmartDNS | Where-Object SessionId -eq 0) | Stop-Process -Force; Clear-DnsClientCache; try { 'right after: ' + (Resolve-DnsName example.org -Type A -DnsOnly -QuickTimeout -ErrorAction Stop).IPAddress } catch { 'right after: ' + \$_.Exception.Message }; sleep 4; $C"

echo "== rules"; vm "$C /rule -name example.org -action direct; $C /rule -name www.example.com -action block; Clear-DnsClientCache; 'direct: ' + ((Resolve-DnsName example.org -Type A).IPAddress -join ','); try { (Resolve-DnsName www.example.com -Type A -ErrorAction Stop).IPAddress } catch { 'block: ' + \$_.Exception.Message }; $C /rule -name example.org; $C /rule -name www.example.com; $C /explain -name a.example.org"

echo "== access revoked"; touch "$T/shared/revoked"; sleep 25; vm "$C; $C /state"; rm "$T/shared/revoked"; sleep 8

echo "== pause for a minute"; vm "$C /power -pause 1; sleep 2; $C; sleep 65; $C"

echo "== lock cuts an open connection"; vm "$C /mode -mode lock" >/dev/null
vm '& \\host.lan\Data\flow.ps1' &
sleep 6; docker pause sdns-mock >/dev/null; wait

echo "== reboot while the server is silent"; vm "Restart-Computer -Force"; sleep 20
until vm "hostname" >/dev/null 2>&1; do sleep 2; done; vm "$C; $C /state"
docker unpause sdns-mock >/dev/null; sleep 12; echo "== server is back after reboot"; vm "$C"

echo "== uninstall"; vm "$(run 'C:\Program Files\Smart DNS\SmartDNS.exe' "'option','browsers','on'"); 'browser policy: ' + (Test-Path HKLM:\\SOFTWARE\\Policies\\Google\\Chrome)"; docker pause sdns-mock >/dev/null; sleep 12
vm "$(run 'C:\Program Files\Smart DNS\SmartDNS.exe' "'uninstall','--quiet'"); sleep 6; $C; 'left: ' + ((Test-Path 'C:\\Program Files\\Smart DNS'), (Test-Path C:\\ProgramData\\SmartDNS), (Test-Path HKLM:\\SOFTWARE\\SmartDNS), (Test-Path HKLM:\\SOFTWARE\\Policies\\Google), (Test-Path HKLM:\\SOFTWARE\\Policies\\Mozilla), [bool](Get-Service SmartDNS -ErrorAction SilentlyContinue), [bool](Get-DnsClientNrptRule), [bool](Get-DnsClientNrptPolicy -Effective) -join ' ')"
docker unpause sdns-mock >/dev/null

echo "== wrong link"; vm "$(run 'C:\Users\tester\SmartDNS.exe' "'install','${LINK}x'"); (Get-ItemProperty HKLM:\\SOFTWARE\\SmartDNS).LastError; 'installed: ' + (Test-Path 'C:\\Program Files\\Smart DNS')"
echo "== clean install"; vm "$(run 'C:\Users\tester\SmartDNS.exe' "'install','$LINK'"); sleep 3; $C; $C /state"
