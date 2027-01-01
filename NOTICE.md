# Notices and upstream credits

This project is licensed under the GNU General Public License v3.0.

It builds on the open-source work of the Shir o Khorshid project and related
upstreams:

- Shir o Khorshid Android client (community fork of the Psiphon Android client)
  https://github.com/shirokhorshid/shirokhorshid-android — GPL-3.0
- Psiphon Android client / Psiphon tunnel core — GPL-3.0
- Xray-core (https://github.com/XTLS/Xray-core) — MPL-2.0, used as a library
- tun2socks (https://github.com/xjasonlyu/tun2socks) — MIT, used as a library
- gVisor netstack (gvisor.dev/gvisor) — Apache-2.0, transitive dependency
- golang.org/x/net dnsmessage — BSD-3-Clause

The Lion and Sun emblem artwork in `assets/` is an original asset created for
this project and is released under the same GPL-3.0 license.

This source tree is a new implementation. It does not copy code from the
upstream Android repositories listed above; it reuses the Xray-core and
tun2socks libraries under their licenses. Upstream projects and their authors
keep all their rights.
