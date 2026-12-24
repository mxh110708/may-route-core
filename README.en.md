# May Route Core

The paired sing-box core source for [May Route](https://github.com/mxh110708/may-route-desktop), covering protocol processing and Windows service/local-IPC integration. Desktop behavior, installer, updates and failover policy are maintained in the desktop repository.

[简体中文](README.md) · [Integration guide](docs/MAY-CORE.zh-CN.md) · [Upstream protocol reference](https://sing-box.sagernet.org)

May extends native VLESS + TLS/Reality + XHTTP outbounds with four modes, valid HTTP-version combinations, independent download identities and advanced fields. See the [May XHTTP guide](docs/MAY-XHTTP.zh-CN.md) for configuration, pooling policy and isolated acceptance limits. Installed builds and public CDN compatibility are not established by a source update.

## Choose a build

Use the [complete desktop installer](https://github.com/mxh110708/may-route-desktop/releases/latest) for `may-route-daemon.exe`. [Core releases](https://github.com/mxh110708/may-route-core/releases/latest) provide a standalone Windows amd64 CLI, source, checksums and `SOURCE-AND-BUILD.json`. Keep the CLI separate from the service.

Use the exact core revision and toolchain selected by the desktop build record. Current source on `custom-main` integrates sing-box 1.14.8 for desktop 1.14.8-may.2 with Go 1.26.11. See the [synchronization record](docs/MAY-UPSTREAM-1.14.8.zh-CN.md). End users download the complete desktop installer; this repository has no separate May desktop product release.

Retained Go module/protocol identifiers are technical compatibility and attribution, not unfinished branding. The upstream-derived `docs/` tree is a core syntax reference, not proof that every protocol, platform or optional feature has a supported May desktop workflow. Server deployment belongs to [May VPS Manager](https://github.com/mxh110708/may-vps-manager).

Derived from [SagerNet/sing-box](https://github.com/SagerNet/sing-box), not an official SagerNet release. Preserve [license, attribution and naming conditions](LICENSE). Keep private profiles, credentials and signing material outside this repository.
