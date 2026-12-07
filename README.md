# Pastalikek65

Systems and product-minded software engineer building **Rust/Python performance libraries**, **AI developer tools**, **GeoAI systems**, and **local-first infrastructure**.

I focus on zero-dependency internals, reproducible benchmarks, and tools that run cleanly on your own machine.

## Selected Projects

| Project | Stack | Description |
| :--- | :--- | :--- |
| [**dateoxide**](https://github.com/Pastalikek65/dateoxide) | Rust · PyO3 · Python | Linear-time multilingual natural-language date parser across 205 languages with embedded Umm al-Qura Hijri support — drop-in replacement for `dateparser`. Published on [PyPI](https://pypi.org/project/dateoxide/) & [crates.io](https://crates.io/crates/dateoxide-core). |
| [**icaloxide**](https://github.com/Pastalikek65/icaloxide) | Rust · PyO3 · Python | RFC 5545/7986/9073/7953 iCalendar parser, writer, and `RRULE` engine with drop-in `icalendar` / `recurring-ical-events` compatibility (up to 100x faster parsing, ~60% lower RSS). |
| [**zeminrisk**](https://github.com/Pastalikek65/zeminrisk) | Rust · Python · React · Tauri | Real-time seismic hazard, ShakeMap simulation, and GeoAI disaster response platform — ASB14 GMPE, Residual Kriging, Sentinel-1A InSAR, GeoParquet city twins, and offline desktop app. |
| [**goredis**](https://github.com/Pastalikek65/goredis) | Go | Zero-dependency Redis-compatible server and embeddable Go library (`pkg/goredis`) with RESP2/RESP3, Multi-DB, Streams, ACL, Pub/Sub, Replication, TLS, and RDB/AOF persistence. |
| [**bugpack**](https://github.com/Pastalikek65/bugpack) | TypeScript | Local-first inspector and redactor for HAR files, logs, and screenshots before sharing bug reports — verifiable releases with zero cloud uploads. |
| [**rehearse**](https://github.com/Pastalikek65/rehearse) | Go · Docker | Rehearses self-hosted application upgrades from real backups, compares retained data across versions, and verifies rollback recovery with evidence reports. |
| **glassbox** *(publishing soon)* | TypeScript · SQLite · React | Local-first AI agent & LLM reverse proxy, interactive in-flight breakpoint debugger, prompt cache-busting X-ray, OTLP collector, and CI eval studio. |

## Other Systems & Local-First Tools

- [**archivebridge**](https://github.com/Pastalikek65/archivebridge) *(Go)* — Preserves original media, metadata, and album relationships from Google Photos Takeout exports.
- [**edgewasm-runtime**](https://github.com/Pastalikek65/edgewasm-runtime) *(Rust · Wasmtime)* — Resource-bounded WebAssembly module runtime with caching and isolation.
- [**gotorrent**](https://github.com/Pastalikek65/gotorrent) *(Go)*, [**mae**](https://github.com/Pastalikek65/mae) *(C++17)*, [**memforge**](https://github.com/Pastalikek65/memforge) *(C++20)* — From-scratch BitTorrent client, single-binary mock API server, and Linux process memory toolkit.
- [**gh-starview**](https://github.com/Pastalikek65/gh-starview) *(Go · Bubble Tea)* — Offline SQLite-backed `gh` CLI extension for repository metrics.

## Upstream Open-Source Contributions

- [**anacrolix/torrent**](https://github.com/anacrolix/torrent) — SOCKS5 proxy dialer for peer connections ([#1075](https://github.com/anacrolix/torrent/pull/1075)), tracker-announcer leak fix ([#1076](https://github.com/anacrolix/torrent/pull/1076)), message-writer wakeup race fix ([#1078](https://github.com/anacrolix/torrent/pull/1078)), and announce dispatcher fixes/tests ([#1079](https://github.com/anacrolix/torrent/pull/1079), [#1080](https://github.com/anacrolix/torrent/pull/1080))
- [**rclone/rclone**](https://github.com/rclone/rclone) — Redacted environment-variable configuration secrets in logs ([#9763](https://github.com/rclone/rclone/pull/9763))
- [**alecthomas/participle**](https://github.com/alecthomas/participle) — Token type context in unexpected-token errors ([#463](https://github.com/alecthomas/participle/pull/463)) and EBNF railroad diagram token references ([#465](https://github.com/alecthomas/participle/pull/465))
- [**caarlos0/env**](https://github.com/caarlos0/env) — `envDefault` fallback documentation and godoc fixes ([#431](https://github.com/caarlos0/env/pull/431), [#432](https://github.com/caarlos0/env/pull/432))
- [**freeCodeCamp/freeCodeCamp**](https://github.com/freeCodeCamp/freeCodeCamp) — Curriculum documentation clarity ([#69530](https://github.com/freeCodeCamp/freeCodeCamp/pull/69530))

See all [pull requests](https://github.com/search?q=author%3APastalikek65+type%3Apr&type=pullrequests) and [repositories](https://github.com/Pastalikek65?tab=repositories).
