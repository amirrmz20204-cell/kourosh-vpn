# کوروش بزرگ — Kourosh VPN (Shir o Khorshid)

Open-source circumvention client for Android and Windows, designed for Iran's
national internet (شبکه ملی اطلاعات). Persian RTL UI, Lion and Sun branding,
one **جستجو (Search)** button that finds, tests and combines the best methods,
then one **اتصال (Connect)** button.

License: GPL-3.0. Based on the open-source Shir o Khorshid / Psiphon Android
lineage and built on the Xray-core tunnel engine.

**آموزش فارسی نصب و استفاده: [docs/amoozesh-fa.md](docs/amoozesh-fa.md)**

## Downloads

Go to the **Releases** page:
- Android: `KouroshVpn-1.0.0-android.apk` (arm64-v8a, armeabi-v7a)
- Windows x64: `KouroshVpn-1.0.0-windows-x64.zip` (`kourosh.exe`)

## How it works

1. You add your connection links (one per line):
   `vless://`, `vmess://`, `trojan://`, `ss://`, `socks5://`, `http://`
   and optionally one external proxy (`socks5://`, `http://`, `ss://`, ...).
2. Press **جستجو**:
   - Scans **DNS on port 53** (UDP and TCP) across 22 Iranian and global
     resolvers, picks the fastest working resolver and uses it to resolve the
     server addresses (DNS-53 seeding).
   - Parses every link and builds candidates:
     - direct methods (VLESS, VMess, Trojan, Shadowsocks, SOCKS5, HTTP proxy;
       XTLS/Reality/WS/gRPC/HTTPUpgrade/XHTTP transports are mapped from the
       link parameters);
     - the external proxy as its own method;
     - **chains**: external proxy → base link (dialerProxy);
     - the unique hybrid **«کوروش-۵۳» (Kourosh-53)**: DNS-53 seeded endpoint
       discovery + CDN domain-fronting settings (Host/SNI) + external-proxy
       protocol chaining + adaptive multiplexing (mux/xudp).
   - Measures TCP latency to every candidate.
   - Runs a **real connectivity test** through the top candidates (an actual
     HTTPS request through the tunnel), records exit IP, exit country and
     latency.
   - Automatically picks the best combination (preferred exit country if set,
     otherwise automatic) and prepares it for the Connect button.
3. Press **اتصال**:
   - Android: starts a `VpnService` TUN; the Go core (`libkourosh.so`) runs
     Xray-core + tun2socks (gVisor netstack) and routes all device TCP/UDP
     traffic through the selected method. The app excludes itself from the
     VPN, so its own probe sockets never loop into the tunnel.
   - Windows: starts Xray-core with the selected method and points the Windows
     system proxy at the local HTTP inbound.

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
android/                  Android app (Java, no Gradle needed to build)
  AndroidManifest.xml, res/, java/com/kourosh/vpn/
  build.sh                builds and signs the APK with SDK build-tools
assets/                   Lion and Sun emblem (logo.png) + make_icons.py
docs/amoozesh-fa.md       Persian install and usage guide (آموزش)
build-windows.sh          cross-compiles kourosh.exe
```

## Build from source

Requirements: Go 1.26+, JDK 17, Android SDK (platform 34, build-tools 34.0.0),
Android NDK r27, Python 3 with Pillow (generates icons from assets/logo.png).

```bash
cd core && go mod tidy && cd ..   # fetch Go dependencies (go.sum is generated)

# Android APK (signing key stays outside the repo)
export ANDROID_HOME=/path/to/android-sdk
export ANDROID_NDK_HOME=/path/to/android-ndk-r27c
export JAVA_HOME=/path/to/jdk17
export KEYSTORE=$HOME/.kourosh-keys/release.jks
export KEY_ALIAS=kourosh
export KS_PASS=...   # never commit this
./android/build.sh

# Windows x64
./build-windows.sh
```

## What is included and what is not

Included and functional in the engine:
- DNS-53 scan/resolution (UDP + TCP), used for seeding and resolution
- Protocol methods via Xray-core: VLESS, VMess, Trojan, Shadowsocks,
  SOCKS5, HTTP (with WS, gRPC, HTTPUpgrade, XHTTP, TLS, Reality transports
  as expressed in share links), plus external proxy chaining
- «کوروش-۵۳» hybrid method
- Real end-to-end verification with exit IP and exit-country detection
- Android VPN client (TUN + tun2socks), Windows client (local proxy + system proxy)

Not included in this release (known limitations):
- No built-in free server list: the app needs your own links/proxies or a
  subscription you paste in (it does not ship third-party accounts).
- Psiphon/Conduit, Tor (obfs4/meek), Hysteria2/TUIC, OpenVPN, WireGuard,
  NaiveProxy, DNSTT/SlipStream, SSH and ICMP tunnels are not implemented in
  this release. Xray-core's own WireGuard/Hysteria outbounds are not exposed
  through link parsing yet.
- No automatic APK self-update and no iOS build.
- The upstream Shir o Khorshid Android code base (Gradle, Psiphon core,
  Conduit, disguise icon, LAN sharing) was not merged into this tree; this is
  a new, smaller code base that continues the same project. See `NOTICE.md`.

## Disclaimer

This software is provided for free access to information and privacy. Users
are responsible for complying with the laws that apply to them. No warranty is
given. The software collects no data.
