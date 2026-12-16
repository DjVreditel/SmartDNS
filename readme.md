<div align="center">

# Smart DNS for Windows

**English** | [Русский](readme.ru.md)

Connects your computer to your own Smart DNS server and keeps your IP hidden from the sites on its list, even when the server stops answering.

[![Build](../../actions/workflows/build.yml/badge.svg)](../../actions/workflows/build.yml)

[**Download SmartDNS.exe**](../../releases/latest)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/main-dark.webp">
  <img src="docs/main.webp" width="760" alt="Main screen: the server is answering, with the choice of what to do if it fails below">
</picture>

</div>

> [!NOTE]
> The program's interface is in Russian only.

## What it does

A Smart DNS server routes only selected sites through itself, for example ChatGPT, Claude or Xbox. All other sites open directly. The program sends DNS queries from the whole computer to the server, so you don't have to set up each browser separately.

It runs as a background service and starts with Windows. The icon next to the clock shows whether the server is answering, and you can pause the program from there.

## If the server doesn't answer

| Option | Sites on the list | The rest of the internet |
| --- | --- | --- |
| Block the listed sites (default) | blocked | works |
| Block the whole internet | blocked | blocked, except the home network |
| Open everything directly | see your IP | works |

The whole-internet block stays in place after a reboot and if the service itself crashes. If the server hangs, this block takes effect in 8-16 seconds.

> [!IMPORTANT]
> The program hides your IP only from the sites on the server's list. All other sites always see it. To hide your IP completely, you need a VPN.

<table>
<tr>
<td width="50%"><img src="docs/down.webp" alt="The server is not answering: listed sites are blocked, the rest work"></td>
<td width="50%"><img src="docs/journal.webp" alt="Log: addresses and how each one was opened"></td>
</tr>
<tr>
<td>Shows what is blocked and what still works</td>
<td>Click an address in the log to set a rule for it</td>
</tr>
</table>

## Installation

1. Download `SmartDNS.exe` from the [releases](../../releases/latest) page and run it.
2. Paste a link like `https://dns.example.com:8443/dns-query/…`. You get it from the server owner or the Smart DNS bot.
3. Allow the changes when Windows asks.

You need 64-bit Windows 10 or 11 and your own Smart DNS server. The program does not work with ordinary public DNS services.

> [!NOTE]
> The file has no digital signature yet, so Windows may show "Windows protected your PC". Click "More info", then "Run anyway". To check the checksum, run `Get-FileHash .\SmartDNS.exe` in PowerShell.

Uninstall it like any other program, in Settings under Apps. Your previous DNS settings come back automatically.

## How it works

- A Windows NRPT rule intercepts the queries. Network adapter settings are not changed.
- Queries go to the server over DNS over HTTPS.
- The Windows firewall (WFP) does the blocking. In every mode except "Open everything directly" it also blocks other DNS servers on ports 53 and 853.
- The server link is stored in `C:\ProgramData\SmartDNS`, and only an administrator can read it.
- The log is kept in memory and is never sent anywhere. There is no telemetry.

## Development

| Folder | Contents |
| --- | --- |
| [`core/`](core) | Choosing the route for a query, talking to the server, the log |
| [`system/`](system) | Service, DNS interception, firewall, install and uninstall |
| [`tray/`](tray) | The icon next to the clock |
| [`frontend/`](frontend) | The window, built with React |
| [`e2e/`](e2e) | Tests on Windows 11 in Docker |

You need Go and Node to build it:

```powershell
.\build.ps1
```

The full test runs in a virtual machine and does not touch your computer's settings. The first run downloads Windows and takes about fifteen minutes:

```bash
bash e2e/prepare.sh <folder>
bash e2e/modes.sh <folder>
bash e2e/life.sh <folder>
```

GitHub Actions builds the release. Raise the version in `wails.json` and `main.go`, then push a tag with the same number:

```bash
git tag v1.0.0 && git push origin v1.0.0
```
