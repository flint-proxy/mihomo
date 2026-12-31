<div align="center">

<a href="https://github.com/flint-proxy"><img src="https://raw.githubusercontent.com/flint-proxy/.github/main/brand/banner-mihomo.jpg" alt="mihomo for Flint: upstream releases with current browser fingerprints" width="100%"></a>

**Temporary patchset on top of [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo) for current TLS fingerprints and Xray-core 26.12.31 interoperability.**

**English** · [Русский](README.ru.md)

<p>
  <a href="https://github.com/flint-proxy/mihomo/releases/latest"><img src="https://img.shields.io/github/v/release/flint-proxy/mihomo?style=flat-square&color=FF6B00&logo=github" alt="Latest Release"></a>
  <a href="https://github.com/flint-proxy/mihomo/actions/workflows/flint-test.yml"><img src="https://img.shields.io/github/actions/workflow/status/flint-proxy/mihomo/flint-test.yml?branch=compat&style=flat-square&logo=githubactions&logoColor=white&label=compat%20tests" alt="Tests"></a>
  <a href="https://github.com/MetaCubeX/mihomo/releases/tag/v1.19.36"><img src="https://img.shields.io/badge/upstream%20base-MetaCubeX%2Fmihomo%20v1.19.36-162B3D?style=flat-square" alt="Upstream Base"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/flint-proxy/mihomo?style=flat-square&color=2B6CB0" alt="GPL-3.0 License"></a>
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
> It exists solely while [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo) lags behind on specific features needed against current `Xray-core 26.12.31` servers and modern browser TLS ClientHellos. It is rebased onto every new upstream release tag, and individual patches are **dropped as soon as upstream merges equivalents**.

---

## One Branch, One Line of Releases

Branch `compat` is an upstream release tag plus every fix below: the fingerprints of [flint-proxy/utls](https://github.com/flint-proxy/utls) (Firefox 158, Chrome 155) and the client-side interoperability fixes against an `Xray-core 26.12.31` server. [FORK.md](FORK.md) describes each of them.

Releases are tagged `v<upstream>-flint.<n>`: the upstream version, then our build on it. This is the core of [flint-proxy/flint](https://github.com/flint-proxy/flint) and, through [flint-proxy/libmihomo-android](https://github.com/flint-proxy/libmihomo-android), of [flint-proxy/flint-android](https://github.com/flint-proxy/flint-android).

## What Upstream Currently Lacks

| Area | Upstream `v1.19.36` | This patchset |
| :--- | :--- | :--- |
| **Browser TLS parrots** | `firefox` = Firefox 148; no Chrome 155 | `firefox` = Firefox 158 (with 240B GREASE ECH + X25519MLKEM768); adds `chrome155` |
| **P-256 key-share & zstd CVE** | Drops P-256 private key; `klauspost/compress v1.17.9` | Keeps every classical key share; bumps `klauspost/compress` to `v1.20.4` (`GHSA-fpmh-frq8-7rj8`) |
| **XTLS Vision padding** | Unpadded inner ClientHello ≥ 900 B (exposes PQ ClientHello size) | Supports Xray's `testseed` padding law and waits for whole TLS records before direct copy |
| **XHTTP / HTTPUpgrade / gRPC / REALITY parity** | Minor option & header mismatches with Xray-core 26.12.31 | Xray-compatible padding/query/method defaults, `?ed=N`, `client-version`, `grpc-opts.authority` |
| **Dead nodes in groups** | With little traffic a group stays on a dead node until the next scheduled test | Two timed-out dials in a row make the group test its nodes |
| **SOCKS5 / VLESS enc / XUDP** | Ignored SOCKS5 error reply; 17000 B vlessenc bound; per-process XUDP ID | Enforces SOCKS5 reply code, 16640 B bound, and optional `MIHOMO_XUDP_BASEKEY` |

The interoperability fixes are tested against a real Xray-core 26.12.31 binary in `xraytest/` on every push (`.github/workflows/flint-test.yml`).

## Upstream Convergence Policy

- **No permanent divergence:** patches are never stacked into a custom fork identity; module structure and config syntax stay compatible with upstream `MetaCubeX/mihomo`.
- **Drop-on-rebase:** on every new upstream release tag `vNEW`, the branch is rebased onto it, and any patch already landed in upstream is removed.
- **Release naming:** tags follow `v<upstream>-flint.<n>` (for example `v1.19.36-flint.1`), with gzipped binaries for Linux (`arm64`, `amd64-compatible`, `armv7`, `mipsle` and `mips`, the last two in `softfloat` and `hardfloat`) and macOS (`arm64`), named `mihomo-<system>-<arch>-<tag>.gz`, and `SHA256SUMS`.
- **Upstream docs & bug reports:** for general mihomo documentation see [wiki.metacubex.one](https://wiki.metacubex.one/) and [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo).

## Flint Ecosystem

Part of [Flint](https://github.com/flint-proxy): apps for macOS, Windows, Linux, Android and routers on two cores, mihomo and Concord. The [organization page](https://github.com/flint-proxy#how-the-repositories-fit-together) shows every repository and what depends on what.

## License

GNU General Public License v3.0 (GPL-3.0), unchanged from [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo). See [LICENSE](LICENSE).
