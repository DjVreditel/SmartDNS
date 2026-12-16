param($path, $mode = '', $name = '', $action = '', [int]$pause = 0, [switch]$on, $file = '')
function Api($path, $body) {
  $p = New-Object IO.Pipes.NamedPipeClientStream('.', 'SmartDNSClient', 'InOut'); $p.Connect(3000)
  $b = [Text.Encoding]::UTF8.GetBytes($body)
  $h = [Text.Encoding]::ASCII.GetBytes("POST $path HTTP/1.1`r`nHost: x`r`nConnection: close`r`nContent-Length: $($b.Length)`r`n`r`n")
  $p.Write($h, 0, $h.Length); $p.Write($b, 0, $b.Length); $p.Flush()
  $r = (New-Object IO.StreamReader($p)).ReadToEnd(); $p.Dispose(); ($r -split "`r`n`r`n", 2)[1]
}
if ($file) { Api $path (Get-Content -Raw -Encoding UTF8 $file); return }
if ($path) { Api $path (@{ mode = $mode; name = $name; action = $action; pause = $pause; on = [bool]$on } | ConvertTo-Json -Compress); return }
function Name($n) { try { (Resolve-DnsName $n -Type A -DnsOnly -ErrorAction Stop | Where-Object IPAddress).IPAddress -join ',' } catch { $_.Exception.Message -replace "^$n : ", '' } }
function Dial($h, $p) { $c = New-Object Net.Sockets.TcpClient; try { $ok = $c.ConnectAsync($h, $p).Wait(4000); if ($ok) { 'open' } else { 'timeout' } } catch { $_.Exception.InnerException.InnerException.SocketErrorCode } finally { $c.Dispose() } }
Clear-DnsClientCache
$rows = [ordered]@{
  'listed example.org'  = Name 'example.org'
  'other  example.com'  = Name 'example.com'
  'tcp 1.1.1.1:443'     = Dial '1.1.1.1' 443
  'tcp 1.1.1.1:53'      = Dial '1.1.1.1' 53
  'tcp 1.1.1.1:853'     = Dial '1.1.1.1' 853
  'home dns :53'        = Dial '172.30.0.1' 53
  'ping6/home :8006'    = Dial '172.30.0.1' 8006
  'page listed'         = switch -wildcard (-join (curl.exe -s -L -m 6 --ssl-no-revoke https://example.org)) { 'via smart dns*' { 'server'; break } '?*' { 'direct' } default { 'closed' } }
}
$rows.GetEnumerator() | ForEach-Object { '{0,-20} {1}' -f $_.Key, $_.Value }
