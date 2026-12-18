<div align="center">

# Smart DNS for Windows

**English** | [Русский](readme.ru.md)

Connects your computer to your own Smart DNS server and keeps your IP hidden from the sites on its list, even when the server stops answering. Without a server it works as an encrypted DNS client with rules for each site.

[![Build](../../actions/workflows/build.yml/badge.svg)](../../actions/workflows/build.yml)

[**Download SmartDNS.exe**](../../releases/latest)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/main-dark.webp">
  <img src="docs/main.webp" width="760" alt="Main screen: Smart DNS is working, with the choice of what to do if it fails below">
</picture>

</div>

## What it does

A Smart DNS server routes only selected sites through itself, for example ChatGPT, Claude or Spotify. All other sites open as usual, without the server. The program sends DNS queries from the whole computer to the server, so you don't have to set up each browser separately.

It runs as a background service and starts with Windows. The icon next to the clock shows whether the server is answering, and you can pause the program from there. You can turn the icon off: the service keeps working, and you open the window from the Start menu when you need it.

The interface is in English and Russian, with light and dark themes. At first it follows Windows. The switches are in the lower left corner of the window.

The window opens in a simple view: the main switch, pause, the programs to keep offline and your server. "Settings" opens the program settings and updates right there, "Full view" opens the full view with the log, the site list, rules and other DNS servers, and "Simple view" in the lower left corner brings the short one back. After you connect for the first time, the program asks whether some programs should lose internet access while Smart DNS is not working.

## If the server doesn't answer

| Option | Sites on the list | The rest of the internet |
| --- | --- | --- |
| Block only the listed sites (default) | blocked | works |
| Block the whole internet | blocked | blocked, except the home network |
| Block nothing | see your IP | works |

The whole-internet block stays in place after a reboot and if the service itself crashes. If the server hangs, this block takes effect in 8-16 seconds.

### Keep programs and sites offline without Smart DNS

<img src="docs/apps.webp" width="640" alt="Programs and sites that lose internet access while the server is not answering">

On the Home page you can choose programs and sites that go offline while the server is not answering, even if everything else works. The list has more than 40 ready-made items, such as Claude, ChatGPT, Suno, Discord and Spotify. The ones installed on your computer come first.

<img src="docs/presets.webp" width="640" alt="The list of programs with their icons">

- One item covers the whole program, including its helper files, and its sites in every browser.
- If the program is not installed, only its sites are blocked. Install it later, and it is blocked too within 10 minutes.
- If your program is not on the list, start it or choose its file. Only that `.exe` is blocked, without sites and helper files.

The block takes effect in about 15 seconds and survives a reboot and a service crash. It is lifted when the server answers. While Smart DNS is paused or off, the block stays. To lift it, take the program off the list or stop Smart DNS completely in the settings. The home network stays available to the programs, and their open connections are cut.

Sites are blocked through DNS, so a page that is already open in the browser can stay connected for a while. The same goes for apps built on WebView2, such as the new WhatsApp and Teams, because they go online through the shared `msedgewebview2.exe`.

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
<tr>
<td><img src="docs/rules.webp" alt="Rules: the order, the sites and the DNS server of each rule"></td>
<td><img src="docs/servers.webp" alt="DNS servers with their response time"></td>
</tr>
<tr>
<td>The first matching rule from the top applies</td>
<td>The check shows how fast each server answers</td>
</tr>
</table>

## The list of sites

<img src="docs/sites.webp" width="640" alt="Sites: the list from the server with a search and a button to add a site">

The Sites page shows every address the server routes through itself, with a search. The program checks the list every minute, so a change on the server reaches your computer almost at once.

The list can also be changed from the program: add a site or remove it, so that it opens without the server. The change applies to everyone who uses the server. The server owner has to allow this for your computer in the Telegram panel. By default it is off.

If a site doesn't open, go to Rules, type its address and click "Try to open it". The program shows whether the request went through the server and where it stopped.

## Ready-made lists

The Lists page connects lists of sites that other people collect and keep up to date.

- **Block on this computer**: ads and trackers, a stricter ads list, malware and phishing, Windows and Office telemetry, adult sites, gambling. The lists come from [HaGeZi](https://github.com/hagezi/dns-blocklists). "Find more" searches more than a thousand lists in the [FilterLists](https://filterlists.com) catalog, and you can also paste your own `https://` link to a hosts file, a plain list of addresses or AdGuard rules like `||example.com^`
- **Open through your server**: sites closed to Russia, sites blocked in Russia, YouTube, Meta, Discord, X, TikTok, Telegram, Google AI and more, from [itdoginfo/allow-domains](https://github.com/itdoginfo/allow-domains). The list is added to the server, so it works on every device connected to it, and one click takes it off again. This needs the same right as changing the list of sites, and the latest Smart DNS on the server

The program downloads new versions of the lists on this computer once a day. On the same page you can make it every 6 or 12 hours, once a week, only when you open the program, or never. In the simple view a single switch turns on the ads list.

## Rules and DNS servers

A rule sends the chosen sites to another DNS server, opens them without the server or blocks them. A rule can:

- match `example.com` with its subdomains, only `=example.com`, or a mask such as `*.example.*`
- take its sites from a text list or a hosts file
- use a specific connection, for example a work VPN, and be skipped while that connection is down
- require DNSSEC, checked by the server or on your computer

Supported servers: plain DNS, DoH, DoH3, DoT, DoQ, DNSCrypt, anonymized DNSCrypt with relays, and NextDNS. You can paste a `sdns://` stamp or load a public list, measure all its servers and keep the fast ones. Several servers can be joined into a group, so if one does not answer, another will. All this is on the Other DNS page.

> [!NOTE]
> Rules apply to programs that ask Windows for an address, which is nearly all of them. A program that contacts its own DNS server directly bypasses the rules. In every mode except "Block nothing" such queries on ports 53 and 853 are blocked.

## Moving to another computer

In the settings, save everything to a file: the server link, DNS servers, rules, lists, chosen programs and appearance. On the new computer choose "Load your settings" on the first screen.

Keep the file like a password. Anyone who has it can use your server.

## Installation

1. Download `SmartDNS.exe` from the [releases](../../releases/latest) page and run it.
2. Paste a link like `https://dns.example.com:8443/dns-query/…`. You get it from the server owner or the Smart DNS bot. If you don't have a server, choose NextDNS, another DNS or "Continue without a server".
3. Allow the changes when Windows asks.

You need 64-bit Windows 10 or 11. Your IP is hidden from the listed sites only with your own Smart DNS server. An ordinary DNS service does not hide it.

> [!NOTE]
> The file has no digital signature yet, so Windows may show "Windows protected your PC". Click "More info", then "Run anyway". To check the checksum, run `Get-FileHash .\SmartDNS.exe` in PowerShell.

Uninstall it like any other program, in Settings under Apps. Your previous DNS settings come back automatically.

## How it works

- A Windows NRPT rule intercepts the queries. Network adapter settings are not changed.
- Queries go to the server over DNS over HTTPS.
- Chrome, Edge, Firefox and some other browsers can ask for addresses on their own. A switch in the settings turns that off with a Windows policy, and the browser then says it is managed by your organization. Uninstalling removes the policy.
- In a hotel or cafe network with a sign-in page, a button lifts the whole-internet block for up to 10 minutes so you can sign in. Listed sites stay blocked unless you chose "Block nothing".
- The Windows firewall (WFP) does the blocking. In every mode except "Block nothing" it also blocks other DNS servers on ports 53 and 853.
- The server link is stored in `C:\ProgramData\SmartDNS`, and only an administrator can read it.
- When the window opens, the program asks GitHub whether there is a new version. It installs one only after you click the button, and checks the SHA-256 of the file first.
- The log is kept in memory. If you turn on the log file, it stays on your computer for 30 days. There is no telemetry.
- The settings can be locked so that only an administrator can change them.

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
bash e2e/features.sh <folder>
bash e2e/apps.sh <folder>
bash e2e/life.sh <folder>
```

GitHub Actions builds the release. Raise the version in `wails.json` and `main.go`, then push a tag with the same number:

```bash
git tag v1.3.2 && git push origin v1.3.2
```

The icons and the site lists come from open projects: [third-party.md](third-party.md).
