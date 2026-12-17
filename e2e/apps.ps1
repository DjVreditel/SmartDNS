param([switch]$prepare, [switch]$brief, [switch]$presets, [int]$watch, [string]$save)
$apps = 'C:\Apps\app-1.0.1', 'C:\Apps\app-1.0.2'
$discord = "$env:LOCALAPPDATA\Discord"
$steam = 'C:\Games\Valve'
$store = 'C:\Program Files\WindowsApps\Claude_1.0.0.0_x64__e2e\app'
function Page($exe, $url) { if (-not (Test-Path $exe)) { return 'no file' }; $code = & $exe -s -m 4 -o NUL -w '%{http_code}' $url; if ($code -ne '000') { 'open' } else { 'closed' } }
if ($prepare) {
  New-Item -ItemType Directory -Force $apps[0] | Out-Null
  Remove-Item -Recurse $apps[1] -ErrorAction SilentlyContinue
  Copy-Item C:\Windows\System32\curl.exe "$($apps[0])\chat.exe"
  Copy-Item C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe C:\Apps\listen.exe
  New-Item -ItemType Directory -Force "$discord\app-1.0.9\modules", "$discord\many", "$steam\bin\cef", "$steam\steamapps\common\Game" | Out-Null
  foreach ($exe in "$discord\app-1.0.9\Discord.exe", "$discord\app-1.0.9\modules\voice.exe", "$steam\steam.exe", "$steam\bin\cef\steamwebhelper.exe", "$steam\steamapps\common\Game\game.exe") { Copy-Item C:\Windows\System32\curl.exe $exe }
  1..300 | ForEach-Object { [IO.File]::WriteAllText("$discord\many\tool$_.exe", 'x') }
  $key = 'HKLM:\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\Steam'
  New-Item -Force $key | Out-Null
  Set-ItemProperty $key DisplayName 'Steam'
  Set-ItemProperty $key DisplayIcon "$steam\steam.exe"
  Set-Content C:\Apps\store.ps1 "New-Item -ItemType Directory -Force '$store' | Out-Null; if (-not (Test-Path '$store\Claude.exe')) { Copy-Item C:\Windows\System32\curl.exe '$store\Claude.exe' }; & '$store\Claude.exe' -s -m 4 -o NUL -w '%{http_code}' http://1.1.1.1/ | Set-Content C:\Apps\store.txt"
  schtasks /create /f /tn e2e-store /ru SYSTEM /sc onstart /tr 'powershell.exe -NoProfile -ExecutionPolicy Bypass -File C:\Apps\store.ps1' | Out-Null
  schtasks /run /tn e2e-store | Out-Null
  return
}
if ($presets) {
  function Site($name) { Clear-DnsClientCache; try { Resolve-DnsName $name -Type A -DnsOnly -ErrorAction Stop | Out-Null; 'open' } catch { 'closed' } }
  Remove-Item C:\Apps\store.txt -ErrorAction SilentlyContinue
  schtasks /run /tn e2e-store | Out-Null
  '{0,-12} {1}' -f 'health', (& C:\Users\tester\check.ps1 /state | ConvertFrom-Json).health
  foreach ($exe in "$discord\app-1.0.9\Discord.exe", "$discord\app-1.0.9\modules\voice.exe", "$steam\steam.exe", "$steam\bin\cef\steamwebhelper.exe", "$steam\steamapps\common\Game\game.exe") { '{0,-20} internet {1}, home {2}' -f (Split-Path $exe -Leaf), (Page $exe 'http://1.1.1.1/'), (Page $exe 'http://172.30.0.1:8006/') }
  while (-not (Test-Path C:\Apps\store.txt)) { Start-Sleep 1 }
  Start-Sleep 1
  '{0,-20} internet {1}' -f 'Claude from Store', $(if ((Get-Content C:\Apps\store.txt) -eq '000') { 'closed' } else { 'open' })
  foreach ($name in 'discord.com', 'cdn.discordapp.com', 'store.steampowered.com', 'claude.ai', 'suno.com', 'wikipedia.org') { '{0,-24} site {1}' -f $name, (Site $name) }
  return
}
if ($watch) {
  $seen = [ordered]@{}
  $end = (Get-Date).AddSeconds($watch)
  while ((Get-Date) -lt $end) {
    Clear-DnsClientCache
    $ip = & "$($apps[0])\chat.exe" -s -k -m 2 -o NUL -w '%{remote_ip}' https://example.org/
    if (-not $ip) { $ip = 'closed' }
    $seen[$ip]++
    Start-Sleep -Milliseconds 300
  }
  ($seen.GetEnumerator() | ForEach-Object { "$($_.Key) x$($_.Value)" }) -join ', '
  return
}
if ($save) {
  $list = if ($save -eq 'none') { '[]' } elseif ($save -eq 'presets') { '[{"name":"Discord","preset":"discord"},{"name":"Steam","preset":"steam"},{"name":"Claude","preset":"claude"},{"name":"Suno","preset":"suno"}]' } else { '[{"name":"Chat","path":"c:\\apps\\APP-1.0.1\\chat.exe"},{"name":"Listen","path":"C:\\Apps\\listen.exe"},{"name":"Gone","path":"C:\\Apps\\gone.exe"}]' }
  $now = & C:\Users\tester\check.ps1 /settings
  [IO.File]::WriteAllText('C:\Apps\settings.json', ($now -replace '"apps":\[.*?\]', ('"apps":' + $list)))
  & C:\Users\tester\check.ps1 /settings/save -file C:\Apps\settings.json
  return
}
if (-not $brief) { '{0,-12} {1}' -f 'health', (& C:\Users\tester\check.ps1 /state | ConvertFrom-Json).health }
foreach ($dir in $apps) { if (Test-Path $dir) { '{0,-12} internet {1}, home {2}' -f (Split-Path $dir -Leaf), (Page "$dir\chat.exe" 'http://1.1.1.1/'), (Page "$dir\chat.exe" 'http://172.30.0.1:8006/') } }
'{0,-12} internet {1}' -f 'other', (Page C:\Windows\System32\curl.exe 'http://1.1.1.1/')
