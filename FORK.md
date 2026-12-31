# flint-proxy/mihomo

Fork of [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo) for clients of
Xray-core servers: an upstream release plus current browser fingerprints and
the fixes below, places where mihomo as a client disagreed with an Xray-core
26.12.31 server or got something wrong. It is one branch, `compat`, and one
line of releases. Everything here is checked against a real Xray-core binary,
see [Tests](#tests).

A fix of something the client already does belongs here. A new protocol or
transport does not: it goes to upstream.

## Fingerprints

`github.com/metacubex/utls` is replaced with
[flint-proxy/utls](https://github.com/flint-proxy/utls) (MetaCubeX `v1.9.0-alpha.1` plus
a Firefox 158 parrot and Chrome 155 from refraction-networking/utls). See its
`FORK.md` for the details.

flint-proxy/utls requires `github.com/klauspost/compress` v1.20.4: before v1.20.2 a
crafted zstd-compressed certificate panics the decoder on its own goroutine and
takes the process down
([GHSA-fpmh-frq8-7rj8](https://github.com/klauspost/compress/security/advisories/GHSA-fpmh-frq8-7rj8)).
flint-proxy/utls also carries bug fixes from open uTLS pull requests (the TLS 1.3
Certificate transcript, ECH rejection checked against the public name, key
share private keys dropped after the handshake, the close of a REALITY
fallback target passed on, and more), listed in its `FORK.md`.
The `go` line of this module is 1.26, where upstream has 1.20, so the runtime
GODEBUG defaults (timers, TLS, x509, net/http) are those of Go 1.26; `go.mod`
also names the TLS and x509 ones it relies on.

What that means for `client-fingerprint`:

| value | upstream v1.19.36 | this fork |
|---|---|---|
| `chrome` | Chrome 133 | Chrome 133, same ClientHello |
| `firefox` | Firefox 148, with X25519MLKEM768 | Firefox 158, with X25519MLKEM768 |
| `chrome155` | — | Chrome 155, with X25519MLKEM768 |
| `firefox120` | Firefox 120 | Firefox 120, same ClientHello |
| `safari` | Safari 26.3 | Safari 26.3 |
| `random` | chrome, safari, firefox weighted 6/3/1, picked once per process | same weights, with the `firefox` above |

Firefox 158 is the ClientHello of current Firefox stable in normal browsing mode.
It carries X25519MLKEM768, so Xray REALITY servers from 26.9 on accept it. Over
REALITY, mihomo strips that key share unless the proxy sets
`reality-opts.support-x25519mlkem768: true`, in upstream and here alike.

`chrome155` is the one name the fork adds: Chrome 155 on macOS as
refraction-networking/utls captured it, the default fingerprint of Xray-core
v26.12.31. Its BoringSSL GREASE ECH payload length varies per connection like the
browser's. `chrome` stays Chrome 133.

The utls key share fix also changes one thing for the unchanged ClientHellos:
fingerprints that offer X25519 and P-256 shares, such as `firefox120`, now finish
the handshake when the server picks P-256 instead of failing.

## `testseed`: the Vision padding of Xray-core

```yaml
- name: vless-vision
  type: vless
  flow: xtls-rprx-vision
  testseed: [900, 500, 900, 256]
```

The same four numbers as `testseed` of the Xray VLESS outbound. With the key
set the XTLS Vision writer follows Xray-core:

- a block shorter than `testseed[0]` bytes that belongs to a TLS handshake is
  padded to `testseed[2]`..`testseed[2]+testseed[1]` bytes, any other block
  gets 0..`testseed[3]` bytes. Without the key a block of 900 bytes or more is
  sent with no padding at all, which leaves the length of a post-quantum inner
  ClientHello (about 1.2–1.8 KB) visible. `[900, 500, 900, 256]` are Xray's
  defaults; raise the first and the third value above the ClientHello size to
  hide it completely;
- the padding phase ends, and direct copy starts, on the boundary of a TLS
  record, wherever the writes cut the records; what follows the boundary in
  the same write goes out directly. Without the key the switch is on a record
  boundary too (MetaCubeX/mihomo#3578, below), but after the first whole
  application data record of a write, and only if no record of another type
  comes before it in that write.

Fewer than four values mean Xray's defaults. Without the key the padding is
the one of upstream. An option of this fork, not sent upstream.

## Options read the way Xray-core writes them

- XHTTP, client and listener: the defaults of the padding obfuscation keys and
  of the uplink data key are Xray's, the upload method is upper-cased, and
  `?query` in `path` goes into the query. An old mihomo and the fork no longer
  match when those keys are left empty with the data placed in headers or
  cookies. Open upstream from others: MetaCubeX/mihomo#3645 and #3647 (padding
  defaults), #3318 (query). Upstream closed MetaCubeX/mihomo#3726, the data key
  and the upper case, without a comment, so they stay here. The upstream way is
  to set `uplink-data-key` and write `uplink-http-method` in upper case.
- HTTPUpgrade: `?ed=N` in the path of `v2ray-http-upgrade` turns on fast open
  instead of a WebSocket header the server does not read. Upstream closed
  MetaCubeX/mihomo#3723 without a comment, so it stays here: a `vless://` link
  with `ed` inside its `path` still gets that header there. The upstream way is
  `v2ray-http-upgrade-fast-open: true` and no `ed` in the path.
- `reality-opts.client-version: 26.12.31` sets the client version sent to a
  REALITY server, which checks it with `minClientVer` and `maxClientVer`.
  Without the key the version is 26.12.31, where upstream sends 1.8.2: a server
  with `minClientVer`, which Xray-core v26.7.11 and v26.7.28 set to 26.3.27 by
  themselves, passes 1.8.2 on to its cover site. A server with a `maxClientVer`
  below 26.12.31 needs the key. Upstream does not want it: it closed the same
  change (MetaCubeX/mihomo#3070, #3458), an option for it (#3069, #3094) and
  the reports (#2967 as wontfix).
- `grpc-opts.authority` sets `:authority` apart from the SNI. A new option, not
  sent upstream.

## Smaller fixes

- VLESS `encryption` with 0-RTT keeps the expiry of its ticket on the wall
  clock, like Xray-core 26.12.31. The monotonic clock stands still while a
  device sleeps, so a phone went on using tickets the server had dropped and
  the first connection after a sleep failed. Merged upstream after v1.19.36:
  MetaCubeX/mihomo#3722.
- The selected node of `select` and `url-test` groups has no data race between
  the API and connections. Sent upstream: MetaCubeX/mihomo#3721, without the
  test, which stays here. `fallback` still has one, MetaCubeX/mihomo#3697 locks
  it.
- A failed VLESS, VMess or Trojan dial keeps the cause of its error, which the
  group check below needs. Not sent on its own: with the cause the tunnel stops
  retrying when the name of a server does not resolve, and a group gets no second
  pick for that connection.
- WebSocket and HTTPUpgrade over TLS with a Chrome fingerprint leave out ALPS:
  Chrome sends that extension only next to `h2`, and these offer `http/1.1`
  alone. The JA4 of such a connection changes with it. Merged upstream after
  v1.19.36: MetaCubeX/mihomo#3724.
- The `User-Agent` and `Sec-CH-UA` of XHTTP name a current Chrome, Edge or
  Firefox: the browsers release every two weeks since September 2026, and the
  old count was some ten versions behind by December. The `User-Agent` of Edge
  has the space it lacked. Merged upstream after v1.19.36:
  MetaCubeX/mihomo#3725.
- With `client-fingerprint` of Firefox or Safari the default headers of XHTTP
  are of that browser too, like Xray-core 26.12.31: a Firefox ClientHello came
  with the `User-Agent` and `Sec-CH-UA` of Chrome. Not for `alpn: [h3]`, where
  the fingerprint is not used. The headers of Firefox lose `DNT` and `Priority`,
  which it does not send with a fetch. Sent upstream: MetaCubeX/mihomo#3730,
  without the tests, which stay here.
- A connection with a `client-fingerprint` sends full-size TLS records from
  the start, as browsers do, REALITY included. The small records Go begins a
  connection with gave it away. Not sent: upstream already has a private report
  of it (MetaCubeX/mihomo#3670).
- Dependencies with known vulnerabilities on reachable code are raised:
  `golang.org/x/net` v0.64.0 (GO-2026-7051, GO-2026-6603, GO-2026-6610,
  GO-2026-6611, GO-2026-6612, GO-2026-6617), `github.com/gobwas/ws` v1.5.0
  (GO-2026-6940) and `github.com/andybalholm/brotli` v1.2.7 (GO-2026-6888).
  `golang.org/x/crypto` follows to v0.60.0. Not sent upstream: these versions
  need Go 1.22 to 1.26, upstream still builds with 1.20.
- The SOCKS5 outbound fails a request the server rejected; the reply code used
  to be ignored and the client went on with a garbage address. Open upstream from
  another author: MetaCubeX/mihomo#3673.
- VLESS `encryption` bounds a record by 16640 bytes like Xray-core, not by
  17000. Not sent upstream: no case is known where it matters.
- A group with a health check (`fallback`, `url-test`, `load-balance`) leaves a
  dead node also when there is little traffic. Upstream tests the nodes after
  `max-failed-times` (5) failures within `timeout` (5 s), but a dial to a server
  that does not answer fails only after seconds, so the failures never gathered
  and the group waited for the next `interval`. Here two failures of a node in a
  row, more than `timeout` and at most 10 s apart, are enough; during a longer
  outage the next tests wait for `max-failed-times` failures. A TCP connection
  through the node ends the row. A UDP dial counts when it times out. Upstream
  closed MetaCubeX/mihomo#3727, the same for TCP dials, without a comment, so it
  stays here.
- `MIHOMO_XUDP_BASEKEY`, an environment variable with 32 random bytes in
  unpadded URL-safe base64, the format of Xray's `XRAY_XUDP_BASEKEY`. With it
  the XUDP GlobalID is a keyed BLAKE3 hash of the client address, as in Xray,
  and survives a restart for as long as the server keeps the flow. By default
  the ID is seeded per process. Use a different key on every installation. An
  option of this fork, not sent upstream.

## Fixes from upstream pull requests

Picked with their authors, each commit names its pull request.
They are open unless noted. What is added
here to #3087, #3108, #2836, #3323, #3201, #3660 and #3720 is offered to their
authors in the pull requests:

- MetaCubeX/mihomo#3212: a closed gRPC (`gun`) conn cancels its stream, also
  one still waiting for response headers (with a regression test).
- MetaCubeX/mihomo#3269: `url-test` rebinds its pick to the provider's current
  proxy after a provider refresh and fails over again.
- MetaCubeX/mihomo#3313: a reload with `store-fake-ip: true` no longer empties
  the cache file the running pool still uses.
- MetaCubeX/mihomo#3733: with `store-fake-ip: true` the allocation state is
  saved together with each fake IP, not only on a clean shutdown. After a crash
  or a kill the pool dropped its mappings or gave an address a client still uses
  to another domain. Here it sits on top of #3313.
- MetaCubeX/mihomo#3271: a reload or provider update closes the old WireGuard
  (and AmneziaWG) device when its replacement starts.
- MetaCubeX/mihomo#3344: idle TProxy UDP local conns are released, so their
  reader goroutines and descriptors no longer leak.
- MetaCubeX/mihomo#3453: the HTTP inbound no longer reads the body of a
  rejected request as the next request.
- MetaCubeX/mihomo#3588: a group's dial failure after the failure window
  expired starts a new window and counts as its first failure.
- MetaCubeX/mihomo#3585: a runtime `dialer-proxy` cycle fails instead of
  recursing. Closed upstream without a comment, so it stays here.
- MetaCubeX/mihomo#3593: a group no longer holds its failure lock through a
  health check, and its failure counter has no data race.
- MetaCubeX/mihomo#3108: with `authentication` the SOCKS5 inbound relays UDP
  only for a client with a live UDP ASSOCIATE, applies `lan-allowed-ips` and
  `lan-disallowed-ips` to it, and `IN-USER` rules match its UDP. Here the
  association also belongs to one listener and is registered before the reply.
  Datagrams carry no user: of several users behind one address the last one to
  associate counts.
- MetaCubeX/mihomo#3087: UDP from one client socket to several tunnel
  listeners is kept apart, here also in the XUDP GlobalID.
- MetaCubeX/mihomo#3720: the TProxy listener keeps the DNS (port 53) and the
  other UDP of one client socket apart, so a rule for one no longer decides for
  both. Here also in the XUDP GlobalID and in the idle release of #3344.
- MetaCubeX/mihomo#2836: the check of `geosite.dat` and `geoip.dat` no longer
  loads the `cn` lists and leaves them in memory. Here it also decodes the
  entries, so a broken download does not replace a working database.
- MetaCubeX/mihomo#3578: without `testseed`, and in the VLESS listener, XTLS
  Vision no longer switches to direct copy in the middle of an inner TLS
  record. Here the padding is also zeroed: it could carry old data of the
  buffer pool to the server.
- MetaCubeX/mihomo#3696, the reader: XTLS Vision no longer takes the first raw
  byte after the switch to direct copy for a TLS alert when it is `0x15`. When
  a server switched inside an inner TLS record, as Xray-core before 26.12.22
  does, and the raw bytes arrived together with the last outer record, one such
  switch in 256 broke the connection. The writer of that pull request is not
  needed: with and without `testseed` the raw stream here starts on a record
  boundary.
- MetaCubeX/mihomo#3687: a MASQUE (WARP) tunnel that reconnects no longer loses
  its first packet to the reader of the closed tunnel, which also stayed behind
  (with a regression test). Upstream has its own fix after v1.19.36, commit
  943c31fa. Here the one reader also survives an error of the IP stack, and a packet taken by a closing tunnel goes to the next one.
- MetaCubeX/mihomo#3323: an invalid `filter` or `exclude-filter` of a group is
  a config error, not a panic. Here the health check also keeps the spaces of
  a filter: one that ends in an escaped space panicked there.
- MetaCubeX/mihomo#3239: the health check has no data race with the update of
  its provider.
- MetaCubeX/mihomo#3201: when the default interface changes, the TUN listener
  resets the sessions of Hysteria, Hysteria2 and TUIC instead of leaving them
  to a 30-second idle timeout. Here it also reaches the outbounds of a config,
  which are wrapped and were skipped, the resets run in the background and new
  TUIC dials do not wait for them (with a test on real sessions). An app that
  opens the TUN itself, as on Android, has no such monitor and has to call
  `tunnel.ResetOutboundSessions`.
- MetaCubeX/mihomo#3703: `url-test` no longer picks a dead first node while no
  alive one has a measured delay for the test URL of the group.
- MetaCubeX/mihomo#3660: on Windows the TUN listener disables weak host send on
  the outbound and the TUN interface, also when Teredo enables it later: with
  it Windows ignores the interface an outbound is bound to and sends the
  connection back into the TUN. An echo request that comes back is dropped
  instead of circling without end. Forwarding on the outbound interface
  (Mobile Hotspot, WSL) has the same effect and is only warned about, see
  MetaCubeX/mihomo#3186. Here the check also repeats after its rate limit, a
  steady flow of network events does not put it off, and forwarding enabled
  again is warned about again. Not covered: the interface of an outbound with
  an `interface-name` of its own, and echo requests on Linux without raw
  sockets, where the kernel picks the identifier.

Fixed here in another way than upstream proposes:

- MetaCubeX/mihomo#3530 (MetaCubeX/sing-tun#50): on macOS the TUN listener with
  `auto-detect-interface` stayed on an unplugged interface until a restart. The
  failing connections made a steady flow of route messages, and each put the
  check of the default interface off by another second. The flow is now thinned
  out before it gets to the monitor of sing-tun, which needs no fork for that.

## Versions

A release is tagged `v<upstream>-flint.<n>`, for example `v1.19.36-flint.1`:
the upstream release it is made from, then the number of our build on it, which
starts again at 1 on a new upstream release. `mihomo -v` prints the tag.

Pushing a tag runs `.github/workflows/flint-release.yml`, which publishes
gzipped binaries named like upstream assets (`mihomo-linux-arm64-<tag>.gz`)
with `SHA256SUMS`: for Linux on `arm64`, `amd64-compatible`, `armv7`, `mipsle`
and `mips` (each of the two in `softfloat` and `hardfloat`), which covers
Keenetic and OpenWrt routers, and for macOS on `arm64`. Each Linux build is
started under QEMU first. Run by hand with a tag, the workflow adds the builds
an earlier release lacks.
`.github/workflows/flint-test.yml` runs the tests on every push. The upstream
workflows are disabled in this repository.

## New upstream release

```sh
git fetch upstream --tags
git rebase --onto vNEW vOLD compat
go mod tidy && go build ./...
git push --force-with-lease origin compat
# once flint test is green
git tag vNEW-flint.1 compat && git push origin vNEW-flint.1
```

A patch that upstream has taken is dropped in the rebase, and its lines here
with it; those marked "Merged upstream after" wait for the next release. When
upstream moves to a utls with Firefox 158 and Chrome 155 of its own, the
`replace` can go.

## Tests

`xraytest/` runs the outbounds against a real Xray-core binary. Without
`XRAY_BIN` the tests are skipped.

```sh
docker create --name x ghcr.io/xtls/xray-core:26.12.31 && docker cp x:/usr/local/bin/xray /tmp/xraybin/xray && docker rm x
docker run --rm -v "$PWD":/src -v /tmp/xraybin:/xray:ro -e XRAY_BIN=/xray/xray \
  -w /src -e GOFLAGS=-buildvcs=false \
  golang:1.26 go test -tags with_gvisor -count=1 ./xraytest/ ./transport/...
```

Some of its cases are known gaps: what an Xray-core server offers and mihomo
does not speak. They are expected to fail.
`.github/workflows/flint-test.yml` runs these and all other tests on every push.
