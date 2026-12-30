<div align="center">

# oviron/mihomo

**Temporary patchset on top of [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo) for current TLS fingerprints and Xray-core 26.12.22 interoperability.**

**English** · [Русский](README.ru.md)

<p>
  <a href="https://github.com/oviron/mihomo/releases/latest"><img src="https://img.shields.io/github/v/release/oviron/mihomo?style=flat-square&color=FF6B00&logo=github" alt="Latest Release"></a>
  <a href="https://github.com/oviron/mihomo/actions/workflows/flint-test.yml"><img src="https://img.shields.io/github/actions/workflow/status/oviron/mihomo/flint-test.yml?branch=compat&style=flat-square&logo=githubactions&logoColor=white&label=compat%20tests" alt="Tests"></a>
  <a href="https://github.com/MetaCubeX/mihomo/releases/tag/v1.19.36"><img src="https://img.shields.io/badge/upstream%20base-MetaCubeX%2Fmihomo%20v1.19.36-162B3D?style=flat-square" alt="Upstream Base"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/oviron/mihomo?style=flat-square&color=2B6CB0" alt="GPL-3.0 License"></a>
</p>

<p>
  <a href="#one-branch-one-line-of-releases">Releases</a> ·
  <a href="#what-upstream-currently-lacks">Patch Matrix</a> ·
  <a href="#upstream-convergence-policy">Convergence Policy</a> ·
  <a href="#flint-ecosystem">Flint Ecosystem</a>
</p>

</div>

> [!IMPORTANT]
> **This is a temporary bridge fork, not a permanent replacement for upstream.**
> It exists solely while [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo) lags behind on specific features needed against current `Xray-core 26.12.22` servers and modern browser TLS ClientHellos. It is rebased onto every new upstream release tag, and individual patches are **dropped as soon as upstream merges equivalents**.

---

## One Branch, One Line of Releases

Branch `compat` is an upstream release tag plus every fix below: the fingerprints of [oviron/utls](https://github.com/oviron/utls) (Firefox 158, Chrome 155) and the client-side interoperability fixes against an `Xray-core 26.12.22` server. [FORK.md](FORK.md) describes each of them.

Releases are tagged `v<upstream>-flint.<n>`: the upstream version, then our build on it. This is the core of [oviron/flint](https://github.com/oviron/flint) and, through [oviron/libmihomo-android](https://github.com/oviron/libmihomo-android), of [oviron/flint-android](https://github.com/oviron/flint-android).

## What Upstream Currently Lacks

| Area | Upstream `v1.19.36` | This patchset |
| :--- | :--- | :--- |
| **Browser TLS parrots** | `firefox` = Firefox 148; no Chrome 155 | `firefox` = Firefox 158 (with 240B GREASE ECH + X25519MLKEM768); adds `chrome155` |
| **P-256 key-share & zstd CVE** | Drops P-256 private key; `klauspost/compress v1.17.9` | Keeps every classical key share; bumps `klauspost/compress` to `v1.20.4` (`GHSA-fpmh-frq8-7rj8`) |
| **XTLS Vision padding** | Unpadded inner ClientHello ≥ 900 B (exposes PQ ClientHello size) | Supports Xray's `testseed` padding law and waits for whole TLS records before direct copy |
| **XHTTP / HTTPUpgrade / gRPC / REALITY parity** | Minor option & header mismatches with Xray-core 26.12.22 | Xray-compatible padding/query/method defaults, `?ed=N`, `client-version`, `grpc-opts.authority` |
| **Dead nodes in groups** | With little traffic a group stays on a dead node until the next scheduled test | Two timed-out dials in a row make the group test its nodes |
| **SOCKS5 / VLESS enc / XUDP** | Ignored SOCKS5 error reply; 17000 B vlessenc bound; per-process XUDP ID | Enforces SOCKS5 reply code, 16640 B bound, and optional `MIHOMO_XUDP_BASEKEY` |

The interoperability fixes are tested against a real `ghcr.io/xtls/xray-core:26.12.22` binary in `xraytest/` on every push (`.github/workflows/flint-test.yml`).

## Upstream Convergence Policy

- **No permanent divergence:** patches are never stacked into a custom fork identity; module structure and config syntax stay compatible with upstream `MetaCubeX/mihomo`.
- **Drop-on-rebase:** on every new upstream release tag `vNEW`, the branch is rebased onto it, and any patch already landed in upstream is removed.
- **Release naming:** tags follow `v<upstream>-flint.<n>` (for example `v1.19.36-flint.1`), with `mihomo-linux-arm64-<tag>.gz`, `mihomo-darwin-arm64-<tag>.gz`, and `SHA256SUMS`.
- **Upstream docs & bug reports:** for general mihomo documentation see [wiki.metacubex.one](https://wiki.metacubex.one/) and [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo).

## Flint Ecosystem

```mermaid
flowchart LR
  FD["<b>oviron/flint</b><br/>macOS · Windows · Linux"] --> MH
  FA["<b>oviron/flint-android</b><br/>Android app"] --> LM["<b>oviron/libmihomo-android</b><br/>Android JNI .aar"]
  LM --> MH["<b>oviron/mihomo</b><br/>temporary patchset"]
  MH --> UT["<b>oviron/utls</b><br/>temporary patchset"]
  MH -. "rebased onto" .-> UP["MetaCubeX/mihomo"]
```

| Repository | Role | Lifecycle |
| :--- | :--- | :--- |
| **[oviron/flint](https://github.com/oviron/flint)** | Native desktop client (macOS AppKit, Windows WPF, Linux GTK 4) | Standalone app |
| **[oviron/flint-android](https://github.com/oviron/flint-android)** | Android client (Flutter + Kotlin Material 3) | Standalone app |
| **[oviron/libmihomo-android](https://github.com/oviron/libmihomo-android)** | Standalone Android JNI `.aar` library wrapping mihomo | Standalone library |
| **[oviron/mihomo](https://github.com/oviron/mihomo)** | Patchset on `MetaCubeX/mihomo` | Temporary upstream bridge |
| **[oviron/utls](https://github.com/oviron/utls)** | Firefox 158, Chrome 155, P-256 key-share & zstd CVE fixes | Temporary upstream bridge |

## License

GNU General Public License v3.0 (GPL-3.0), unchanged from [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo). See [LICENSE](LICENSE).
