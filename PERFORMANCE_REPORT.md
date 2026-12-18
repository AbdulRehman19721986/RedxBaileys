# Performance report: 7.0.0-redx.2 vs 7.2.4-redx.1

Measured on 2026-12-18 in a shared Linux cloud container (Node 22.23.5), so absolute numbers are noisy. Same script and machine for both builds.

## Method

- Script: a micro-benchmark (`bench.mjs`, kept outside the repo) run with `node --expose-gc` against each build's `lib/`.
- Old build: RedX main (`68ae984`), as installed in RedX Mini Bot. 3 runs.
- New build: `redx/upstream-7.2.4`. 6 runs (the first was a cold run and is included).
- Values below are medians, with the min-max range.

## Results

| Metric | Old (7.0.0-redx.2) | New (7.2.4-redx.1) | Change |
| --- | --- | --- | --- |
| Import time (ms) | 207 [204-214] | 296 [249-348] | +43% (about +90 ms, once per process) |
| RSS after import (MB) | 63.7 [61.5-63.9] | 63.5 [63.1-64.1] | same |
| Binary node encode (ops/s) | 83,041 | 80,426 | -3% (within noise) |
| Binary node decode (ops/s) | 364,668 | 346,160 | -5% (within noise) |
| `jidDecode` (ops/s) | 4.05 M | 4.00 M | -1% |
| `generateWAMessageFromContent` text (ops/s) | 166,328 | 160,998 | -3% |
| `proto.Message` encode (ops/s) | 851,610 | 658,428 | -23% |
| 20 MiB media encrypt (ms) | 111 | 114 | +3% (within noise) |
| RSS growth during media encrypt (MB) | 20.8 | 20.8 | same |

## Reading the numbers

- Startup is about 90 ms slower because the package now loads `protococktail` and the `baileys-core` WASM module. This happens once per process.
- Protobuf encoding through `protococktail` is about 23% slower than RedX's old generated static code. At 650k encodes per second (about 1.5 µs each) this is not a bottleneck; sending a message is bound by network round-trips and Signal encryption.
- Everything else is within run-to-run noise. No memory regression.
- This release does **not** claim faster message delivery. Its gains are correctness and security (see SECURITY_REPORT.md).

## RedX Mini Bot (plugin load, 3 runs each)

| Metric | Before | After |
| --- | --- | --- |
| Load all 191 plugins (ms) | 1,061-1,183 | 1,007-1,073 |
| RSS (MB) | 240-243 | 237-239 |
| Heap (MB) | 89.1 | 86.4 |

The bot is slightly lighter because `jimp` is now loaded on first use. Without that change, the dependency security updates would have added about 0.5 s and 50 MB of heap at startup (measured).
