$c = New-Object Net.Sockets.TcpClient; $c.Connect('1.1.1.1', 80); $s = $c.GetStream(); $s.ReadTimeout = 3000
$q = [Text.Encoding]::ASCII.GetBytes("HEAD / HTTP/1.1`r`nHost: 1.1.1.1`r`n`r`n"); $r = New-Object byte[] 4096
foreach ($i in 0..39) { try { $s.Write($q, 0, $q.Length); $n = $s.Read($r, 0, 4096); "$i $n" } catch { "$i cut: $($_.Exception.InnerException.Message)"; break }; if (!$n) { break }; sleep 1 }
