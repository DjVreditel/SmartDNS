T=$(realpath "${1:?empty folder for the VM files}")
HERE=$(cd "$(dirname "$0")" && pwd)
export MSYS_NO_PATHCONV=1
command -v cygpath >/dev/null && T=$(cygpath -m "$T")
mkdir -p "$T/oem" "$T/shared"
[ -f "$T/key" ] || ssh-keygen -q -t ed25519 -N '' -C e2e -f "$T/key"
cp "$T/key.pub" "$T/oem/key.pub"
sed 's/\r*$/\r/' "$HERE/oem/install.bat" > "$T/oem/install.bat"
[ -f "$T/oem/OpenSSH.msi" ] || curl -fsSL -o "$T/oem/OpenSSH.msi" "$(curl -fsSL https://api.github.com/repos/PowerShell/Win32-OpenSSH/releases/latest | grep -o 'https://[^"]*Win64[^"]*\.msi' | head -1)"
cp "$HERE/check.ps1" "$HERE/flow.ps1" "$HERE/../build/bin/SmartDNS.exe" "$T/shared/"
(cd "$HERE/.." && GOOS=linux CGO_ENABLED=0 go build -o "$T/shared/mock" ./e2e/mock)
bash "$HERE/vm.sh" "$T"
docker rm -f sdns-mock >/dev/null 2>&1
docker run -d --name sdns-mock -v "$T/shared:/out" alpine sh -c 'exec /out/mock $(hostname -i)'
vm() { ssh -i "$T/key" -p 2223 -o StrictHostKeyChecking=no -o UserKnownHostsFile="$T/known" -o LogLevel=ERROR -o ConnectTimeout=10 tester@127.0.0.1 "$1"; }
until vm hostname >/dev/null 2>&1; do sleep 10; done
LINK=$(docker logs sdns-mock 2>&1 | grep -m1 '^https')
vm "certutil -addstore -f Root \\\\host.lan\\Data\\ca.crt | Select-Object -Last 1; Set-ExecutionPolicy -Scope LocalMachine Bypass -Force; copy \\\\host.lan\\Data\\SmartDNS.exe C:\\Users\\tester\; \$p = Start-Process C:\\Users\\tester\\SmartDNS.exe -ArgumentList 'install','$LINK' -Wait -PassThru; 'installed, exit ' + \$p.ExitCode"
