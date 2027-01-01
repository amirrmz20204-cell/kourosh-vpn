# کوروش بزرگ — Kourosh VPN 2.0.0 (Shir o Khorshid)

Open-source circumvention client for Android and Windows, for Iran's national
network (شبکه ملی اطلاعات). Persian RTL UI, Lion and Sun + Iranian flag +
Islamic Republic of Iran emblem branding. One «جستجو» button, zero pasted
links required: it fetches public endpoints, scans DNS on port 53, tests every
method and combination, and picks the best working one. Then one «اتصال».

License: GPL-3.0.

## Downloads (v2.0.0)

Download page: **https://kourosh-vpn-download-6hrrho-preview.freebuff.site/**

- Android APK (arm64-v8a + armeabi-v7a, signed):
  https://kourosh-vpn-download-6hrrho-preview.freebuff.site/KouroshVpn-2.0.0-android.apk
- Windows x64 (`kourosh.exe` inside the zip):
  https://kourosh-vpn-download-6hrrho-preview.freebuff.site/KouroshVpn-2.0.0-windows-x64.zip
- Source snapshot:
  https://kourosh-vpn-download-6hrrho-preview.freebuff.site/source-v2.0.0.zip

SHA-256:
- APK: `8332c9774bd5b027c37d84bedca44a7d08d9947feaa4082b2024edeb405a796a`
- Windows zip: `ce101a6fd846db547fd65c5026cc3a4377fbcbcc8eebf704333b893751e2c334`
- Source zip: `a737a7db9c83b3a49e5a8469d1c76e6b104e5b8acbea0c1d485447cc6116994f`

> **Important:** the app ships no servers. «جستجو» first tries built-in public
> endpoint lists and DNS-53 channels; if those are blocked, add your own links
> (vless / vmess / trojan / ss / socks5 / http) or an external proxy.

## Methods implemented

- DNS port 53: scan of 22 resolvers (UDP+TCP), fastest resolver used for
  endpoint discovery (DNS-53 seeding).
- Xray-core protocols: VLESS, VMess, Trojan, Shadowsocks, SOCKS5, HTTP,
  Hysteria (v2), WireGuard (via Xray outbounds).
- Chaining: external proxy → base link (dialerProxy).
- «کوروش-۵۳»: DNS-53 seeding + CDN domain-fronting (Host/SNI) + chaining +
  adaptive mux/xudp.
- «روش کوروش-۵۳ پلاس»: «کوروش-۵۳» + stronger fronting + fallback chain +
  aggressive mux (16 concurrency) + adaptive retry. See `core/plus.go`.
- Tor (when `tor` binary is bundled): zero-config SOCKS5 candidate.
- Direct connectivity candidate.

Psiphon, Tor with obfs4/meek/snowflake, DNSTT, SlipStream, OpenVPN, SSH and
NaiveProxy are wired as candidate hooks but require their binaries (not
bundled in this build). See docs for bundling.

## Build

See docs/amoozesh-fa.md.

## License

GPL-3.0.
