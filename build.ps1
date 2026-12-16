$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    go run github.com/wailsapp/wails/v2/cmd/wails@v2.17.3 build -clean -trimpath -skipbindings -platform windows/amd64 -webview2 embed
    if ($LASTEXITCODE) { throw 'build failed' }
    $cert = Get-ChildItem Cert:\CurrentUser\My -CodeSigningCert | Where-Object Subject -eq 'CN=Smart DNS Setup' | Select-Object -First 1
    if ($cert) { Set-AuthenticodeSignature build\bin\SmartDNS.exe -Certificate $cert -HashAlgorithm SHA256 | Out-Null }
    Get-Item build\bin\SmartDNS.exe
} finally { Pop-Location }
