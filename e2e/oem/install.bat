msiexec /i C:\OEM\OpenSSH.msi /qn ADDLOCAL=Server
copy C:\OEM\key.pub C:\ProgramData\ssh\administrators_authorized_keys
icacls C:\ProgramData\ssh\administrators_authorized_keys /inheritance:r /grant *S-1-5-32-544:F /grant *S-1-5-18:F
netsh advfirewall firewall add rule name=sshd dir=in action=allow protocol=TCP localport=22
reg add HKLM\SOFTWARE\OpenSSH /v DefaultShell /t REG_SZ /d C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe /f
sc config sshd start= auto
net start sshd
powercfg /change standby-timeout-ac 0
powercfg /change monitor-timeout-ac 0
