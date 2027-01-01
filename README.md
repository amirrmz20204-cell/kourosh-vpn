# کوروش بزرگ — Kourosh VPN (Shir o Khorshid)

Open-source circumvention client for Android and Windows, designed for Iran's
national internet (شبکه ملی اطلاعات). Persian RTL UI, Lion and Sun branding,
one **جستجو (Search)** button that finds, tests and combines the best methods,
then one **اتصال (Connect)** button.

License: GPL-3.0. Built on the Xray-core tunnel engine, in the open-source
Shir o Khorshid / Psiphon Android lineage.

**آموزش فارسی نصب و استفاده: [docs/amoozesh-fa.md](docs/amoozesh-fa.md)**

## Download (public links)

Download page: **https://kourosh-vpn-download-6hrrho-preview.freebuff.site/**

- Android APK (arm64-v8a + armeabi-v7a, signed):
  https://kourosh-vpn-download-6hrrho-preview.freebuff.site/KouroshVpn-1.0.0-android.apk
- Windows x64 (`kourosh.exe` inside the zip):
  https://kourosh-vpn-download-6hrrho-preview.freebuff.site/KouroshVpn-1.0.0-windows-x64.zip
- Source snapshot:
  https://kourosh-vpn-download-6hrrho-preview.freebuff.site/source-v1.0.0.zip

SHA-256 of the released files:
- APK: `ff1ed7ab76d660fccbf31c7acef481b1a9ef7475aef2ca728de484b6e70a5e0a`
- Windows zip: `a8f8048ed6d55461f7a17c22f8ba7e0cfc570b3492e90ca73e8997defca1030c`
- Source zip: `dc021eff7c38255beffc7e9941880f41cac13d76b40c56984c9136b470871c9f`

> **Important:** the app ships no servers. You must enter your own links
> (vless / vmess / trojan / ss / socks5 / http) or an external proxy before
> «جستجو» can find a method. Without links the app has nothing to connect to.

## How it works

1. You add your connection links (one per line):
   `vless://`, `vmess://`, `trojan://`, `ss://`, `socks5://`, `http://`
   and optionally one external proxy (`socks5://`, `http://`, `ss://`, ...).
2. Press **جستجو**:
   - Scans **DNS on port 53** (UDP and TCP) across 22 Iranian and global
     resolvers, picks the fastest working resolver and uses it to resolve the
     server addresses (DNS-53 seeding).
   - Parses every link and builds candidates: direct methods, the external
     proxy, **chains** (external proxy → base link), and the unique hybrid
     **«کوروش-۵۳» (Kourosh-53)**: DNS-53 seeded endpoint discovery +
     CDN domain-fronting settings (Host/SNI) + external-proxy protocol
     chaining + adaptive multiplexing (mux/xudp).
   - Measures TCP latency to every candidate.
   - Runs a **real connectivity test** through the top candidates, records
     exit IP, exit country and latency.
   - Picks the best combination automatically (preferred exit country if set).
3. Press **اتصال**:
   - Android: starts a `VpnService` TUN; the Go core (`libkourosh.so`) runs
     Xray-core + tun2socks and routes all device TCP/UDP traffic through the
     selected method.
   - Windows: starts Xray-core and points the Windows system proxy at the
     local HTTP inbound.

## Repository layout

```
core/                     Go core (shared by Android and Windows)
  dns53.go                DNS-over-port-53 scanner and resolver
  links.go                share-link parser + Xray outbound builder
  kourosh53.go            «کوروش-۵۳» hybrid method
  search.go               «جستجو» pipeline: scan, probe, real test, ranking
  runner.go               embedded Xray-core runner + config builder
  desktop.go              Windows connect/disconnect (xray + system proxy)
  sysproxy_windows.go     WinINET system proxy via registry
  cmd/kourosh-android/    c-shared library + JNI bridge for Android
  cmd/kourosh-win/        Windows client (local control panel + Persian UI)
  cmd/ksearch/            CLI to run the search engine (testing)
android/                  Android app (Java, no Gradle build needed)
assets/                   make_icons.py (downloads the Lion and Sun emblem)
docs/amoozesh-fa.md       Persian install and usage guide (آموزش)
build-windows.sh          cross-compiles kourosh.exe
```

## Build from source

Requirements: Go 1.26+, JDK 17, Android SDK (platform 34, build-tools 34.0.0),
Android NDK r27, Python 3 with Pillow.

```bash
cd core && go mod tidy && cd ..   # fetch Go dependencies

# Android APK (signing key stays outside the repo)
export ANDROID_HOME=/path/to/android-sdk
export ANDROID_NDK_HOME=/path/to/android-ndk-r27c
export JAVA_HOME=/path/to/jdk17
export KEYSTORE=$HOME/.kourosh-keys/release.jks
export KEY_ALIAS=kourosh
export KS_PASS=...   # never commit this
bash android/build.sh

# Windows x64
bash build-windows.sh
```

## What is included and what is not

Included:
- DNS-53 scan/resolution (UDP + TCP), used for seeding and resolution
- Methods via Xray-core: VLESS, VMess, Trojan, Shadowsocks, SOCKS5, HTTP
  (WS, gRPC, HTTPUpgrade, XHTTP, TLS, Reality from share links) + chaining
- «کوروش-۵۳» hybrid method
- Real end-to-end verification with exit IP and exit-country detection
- Android VPN client (TUN + tun2socks), Windows client (local proxy + system proxy)

Not included in this release:
- No built-in free server list. The app needs your own links or external proxy.
- Psiphon/Conduit, Tor (obfs4/meek), Hysteria2/TUIC, OpenVPN, WireGuard,
  NaiveProxy, DNSTT/SlipStream, SSH and ICMP tunnels are not implemented.
- No automatic self-update, no iOS build.
- The upstream Shir o Khorshid Gradle app is not merged into this tree; this
  is a new, smaller code base that continues the project. See `NOTICE.md`.

## Disclaimer

Free software for access to information and privacy. Users are responsible
for following the laws that apply to them. No warranty is given. The software
collects no data.
