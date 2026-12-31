<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/hero-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="assets/hero-light.svg" />
    <img alt="Pastalikek65 — Systems Programming Engineer" src="assets/hero-dark.svg" width="850" />
  </picture>
</p>

<p align="center">
  Systems programming engineer building <strong>zero-dependency Go &amp; C++ infrastructure primitives</strong>, <strong>linear-time Rust/PyO3 accelerators</strong> (<code>#![forbid(unsafe_code)]</code>, zero-ReDoS), and <strong>local-first AI agent security &amp; observability</strong> tooling.<br />
  Focused on deterministic benchmarks, honest threat models, differential verification, and standalone binaries that run cleanly on your own hardware.
</p>

<p align="center">
  <a href="#flagship-systems">Flagship Systems</a> &middot;
  <a href="#live-engineering-telemetry">Live Telemetry</a> &middot;
  <a href="#upstream-open-source">Upstream OSS</a> &middot;
  <a href="#systems-architecture">Architecture</a> &middot;
  <a href="#repository-index">Repository Index</a> &middot;
  <a href="https://pastalikek65.github.io/termux-portfolio/">Portfolio</a>
</p>

---

## Flagship Systems

### AI Agent Infrastructure & Security

| System | Stack & Release | Architecture & Verified Benchmarks |
| :--- | :--- | :--- |
| [**agentwall**](https://github.com/Pastalikek65/agentwall) | Rust (Ed. 2024) · Tokio · SQLite WAL · ratatui<br />[`v0.1.0`](https://github.com/Pastalikek65/agentwall/releases/tag/v0.1.0) *(5 platform binaries + SHA-256)* | Local-first, zero-cloud MCP firewall (Stdio & Streamable HTTP/SSE) across a 6-crate workspace DAG (5/6 crates `#![forbid(unsafe_code)]`). Fail-closed policy (`DENY > ASK > REDACT > ALLOW`), SHA-256 `tools/list` rug-pull pinning, zero-ReDoS 14-detector redactor, honest cross-platform OS sandbox (Linux `bwrap`/Landlock, macOS Seatbelt, Win32 Job Objects), and hash-chained SQLite audit trail. **0.070 ms** (`70.09 µs`, 55.74 MiB/s) 4 KiB ALLOW roundtrip · **277 tests** + 3 proptest suites + **4 fuzzers**. |
| [**glassbox**](https://github.com/Pastalikek65/glassbox) | TypeScript · React 19 · Native SQLite FTS5<br />[`v1.0.0`](https://github.com/Pastalikek65/glassbox/releases/tag/v1.0.0) *(0 runtime deps)* | Local-first AI agent & LLM reverse proxy + Studio UI (`:4318`) with **zero runtime dependencies** and zero native C++ addons (`~292 KB` tarball; dual-runtime `bun:sqlite` / `node:sqlite`). Supports OpenAI, Anthropic, Bedrock, Gemini, Ollama, verbatim stdio MCP (`mcp-wrap`), and native OTLP traces; includes bidirectional in-flight request/response breakpoints (`$0` synthetic mocks), full-prefix prompt cache-busting X-Ray, SHA-256 VCR cassettes, and Eval Matrix Arena. |

### Rust × PyO3 Accelerators (`*oxide` Series)

Drop-in native replacements for Python standard-ecosystem parsers built with `abi3-py39` wheels, compiled static metadata, linear-time scanning, and GIL-free Rayon parallelism.

| Library | Drop-In Target | Single-Thread / Rayon Batch | Memory & Verification | Release & Registries |
| :--- | :--- | :--- | :--- | :--- |
| [**dateoxide**](https://github.com/Pastalikek65/dateoxide) | `dateparser`<br />*(205 languages + Umm al-Qura Hijri)* | **45.6x–7,200x** (1T)<br />**395.8x–30,711x** Rayon (`1.50M/s` ISO) | `5.51 ms` cold import (`+0.75 MB` RSS vs `+8.01 MB`); `0.00 MB` leak across 50k unique parses; **3,710+ tests** + `mypy --strict` + `stubtest` | [PyPI](https://pypi.org/project/dateoxide/) · [crates.io](https://crates.io/crates/dateoxide-core) · [`v0.7.1`](https://github.com/Pastalikek65/dateoxide/releases/tag/v0.7.1) |
| [**phoneoxide**](https://github.com/Pastalikek65/phoneoxide) | `phonenumbers`<br />*(Google `libphonenumber` v9.0.45)* | **11.9x–26.8x** (1T, up to `2.44M/s`)<br />**45.4x–77.6x** Rayon (**up to `5.03M/s`**) | `#![forbid(unsafe_code)]`; flat `.rodata` tables; zero-ReDoS (`nfa-backtrack` excluded); **2.9x smaller heap** (`577.4 KB` vs `1,687.1 KB`); 206 tests + fuzzing | [GitHub](https://github.com/Pastalikek65/phoneoxide) |
| [**icaloxide**](https://github.com/Pastalikek65/icaloxide) | `icalendar` +<br />`recurring-ical-events` | **66x–614x** faster<br />(`103.8x` 10k parse · `111.6x` 5y `count()` · `613.9x` `after()`) | **64.6% lower RSS** (`21.73 MB` vs `61.31 MB`); `0.16 KB` vs `61.1 MB` Python heap on 10k events; `memchr` SIMD + embedded `jiff` TZDB | [GitHub](https://github.com/Pastalikek65/icaloxide) |

### Zero-Dependency Systems Primitives

| System | Stack & Release | Capabilities & Measured Performance |
| :--- | :--- | :--- |
| [**goredis**](https://github.com/Pastalikek65/goredis) | Go *(0 external deps)*<br />[`v2.0.1`](https://github.com/Pastalikek65/goredis/releases/tag/v2.0.1) | Redis-compatible server & embeddable Go library (`pkg/goredis`): RESP2/RESP3, 16 DBs × 32 FNV-1a lock-striped shards, Strings/Hashes/Lists/Sets/ZSets/Streams + Consumer Groups/Bitmaps/HyperLogLog/Geo, SHA-256 ACL, TLS 1.2+, CRC32 RDB + AOF, `PSYNC`/`WAIT` replication. **~35.5M GET/s** (`28.14 ns/op`) · **2.40 GB/s** (`0 allocs`) bulk RESP serialize · `2.76 ms` 10k-key snapshot. |
| [**edgewasm-runtime**](https://github.com/Pastalikek65/edgewasm-runtime) | Rust · Wasmtime 47 · Tokio<br />[Source](https://github.com/Pastalikek65/edgewasm-runtime) | Resource-bounded WASI serverless runtime with LRU + disk Cranelift AOT caching, 64 MiB `StoreLimits`, 500 ms epoch watchdog, SHA-256 API-key auth, and `/metrics`. **0.34 ms** compile+instantiate avg · **7.8 MiB idle RSS** · 88 tests passing. |
| [**gitguard-core**](https://github.com/Pastalikek65/gitguard-core) | Go *(0 external deps)*<br />[Source](https://github.com/Pastalikek65/gitguard-core) | Secret scanner (`CGO_ENABLED=0`) with 30+ embedded rules, alloc-free keyword prefilter, Shannon entropy scoring, binary guard, incremental git history scan, and pre-commit hook (`~4.1 ms/op` FS / `~48 ms/op` 10-commit git). |
| [**rehearse**](https://github.com/Pastalikek65/rehearse) | Go · Docker Compose<br />[`v1.0.0`](https://github.com/Pastalikek65/rehearse/releases/tag/v1.0.0) | Rehearses self-hosted application upgrades from real backups across three isolated environments (current, upgraded, rollback recovery) and emits verifiable JSON/HTML evidence reports. |
| [**mae**](https://github.com/Pastalikek65/mae) · [**memforge**](https://github.com/Pastalikek65/memforge) | C++17 / C++20 · Linux<br />[`mae v0.1.0`](https://github.com/Pastalikek65/mae/releases/tag/v0.1.0) | `mae`: zero-runtime-dep `epoll` REST mock server with `O(log n)` trie routing, token-bucket rate limiting, and in-memory SQLite (`~3.8 MiB` idle RSS on ARM64). `memforge`: x86-64/AArch64 process memory I/O & ELF `.dynsym` (SysV + glibc ≥ 2.39 GNU hash) toolkit. |
| [**gotorrent**](https://github.com/Pastalikek65/gotorrent) · [**termtunnel**](https://github.com/Pastalikek65/termtunnel) · [**sqlite-backups**](https://github.com/Pastalikek65/sqlite-backups) | Go<br />[`termtunnel v0.1.0`](https://github.com/Pastalikek65/termtunnel/releases/tag/v0.1.0) | Zero-dep BEP 3/12 BitTorrent client verified against live Debian swarms; WebRTC DataChannel + Noise XX E2E encrypted P2P tunnel; hot SQLite Online Backup API daemon (`~7 MB` idle RSS, LZ4/gzip, S3/MinIO/R2). |

### GeoAI, Local-First Tools & Edge / Termux

| System | Stack & Links | Capabilities & Verified Highlights |
| :--- | :--- | :--- |
| [**zeminrisk**](https://github.com/Pastalikek65/zeminrisk) | Rust · PyO3 · FastAPI · React · Tauri v2<br />[`v0.1.0`](https://github.com/Pastalikek65/zeminrisk/releases/tag/v0.1.0) | Real-time seismic hazard, ShakeMap & GeoAI disaster response platform with GeoParquet city twins (**1.46M buildings**: 127,494 Antakya + 1,336,590 Istanbul), Sentinel-1A InSAR, and offline Tauri desktop app. **2.76 ms** 10k-pt ASB14 ShakeMap (`30.5x` NumPy / `149x` PostGIS) · `1.49 ms` `zemin-rt` streamer · OpenQuake `<1e-4` parity · validated against 23,167 Antakya 2023 damaged structures. |
| **Local-First Desktop & CLI Suite** | TypeScript · Go · Rust/WASM<br />[Live `visual-flow` Demo](https://pastalikek65.github.io/visual-flow/) | Verifiable `v1.0.0` offline tools with zero cloud uploads: [**bugpack**](https://github.com/Pastalikek65/bugpack) (HAR/log/screenshot redactor), [**archivebridge**](https://github.com/Pastalikek65/archivebridge) (Google Photos Takeout preserver + Immich adapter), [**docdiff-studio**](https://github.com/Pastalikek65/docdiff-studio) (PDF/DOCX text & visual diff), [**demoforge**](https://github.com/Pastalikek65/demoforge) (Chromium/FFmpeg workflow recorder), [**docforge**](https://github.com/Pastalikek65/docforge) (~12 MB single-binary GFM docs server), and [**visual-flow**](https://github.com/Pastalikek65/visual-flow) (React + Rust/WASM Web Worker dataflow graph editor). |
| **Termux Station & Edge Suite** | Go (`CGO_ENABLED=0`) · Bubble Tea · SQLite WAL<br />[Live Portfolio](https://pastalikek65.github.io/termux-portfolio/) | Compact static TUI binaries engineered for Android Termux resource budgets: [**txs**](https://github.com/Pastalikek65/txs) (5-panel station), [**gh-starview**](https://github.com/Pastalikek65/gh-starview) (`gh` CLI extension), [**passman**](https://github.com/Pastalikek65/passman) (age scrypt, 9 MB), [**sqlite-tui**](https://github.com/Pastalikek65/sqlite-tui) (`v1.0.1`, 8.5 MB), [**logcat-viewer**](https://github.com/Pastalikek65/logcat-viewer) (4.9 MB), [**habit**](https://github.com/Pastalikek65/habit), [**dotman**](https://github.com/Pastalikek65/dotman), [**cronping**](https://github.com/Pastalikek65/cronping), [**termuxkit**](https://github.com/Pastalikek65/termuxkit), and the zero-build [**termux-portfolio**](https://github.com/Pastalikek65/termux-portfolio) site. |

---

## Live Engineering Telemetry

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/telemetry-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="assets/telemetry-light.svg" />
    <img alt="Pastalikek65 Live Engineering Telemetry" src="assets/telemetry-dark.svg" width="850" />
  </picture>
</p>

<!-- START:telemetry-summary -->
<p align="center">
  <sub><strong>32</strong> active source repos · <strong>752</strong> contributions (1y) · <strong>12</strong> merged upstream PRs · <strong>43</strong> GitHub releases · Primary stacks: Go (17), TypeScript (6), Rust (5), C++ (2) · Data rev <code>2026-12-31</code></sub>
</p>
<!-- END:telemetry-summary -->

---

## Upstream Open-Source

Merged pull requests in external open-source repositories (automatically synced from GitHub GraphQL):

<!-- START:upstream-prs -->
| Repository | Pull Request | Merged |
| :--- | :--- | :---: |
| [**freeCodeCamp/freeCodeCamp**](https://github.com/freeCodeCamp/freeCodeCamp) | [#69530](https://github.com/freeCodeCamp/freeCodeCamp/pull/69530) — fix: improve wording in the keyboard and mouse lesson | `2026-08-13` |
| [**caddyserver/caddy**](https://github.com/caddyserver/caddy) | [#8464](https://github.com/caddyserver/caddy/pull/8464) — map: expand placeholders in input_regexp outputs | `2026-12-31` |
| [**rclone/rclone**](https://github.com/rclone/rclone) | [#9763](https://github.com/rclone/rclone/pull/9763) — config: redact env var config values in logs | `2026-08-13` |
| [**caarlos0/env**](https://github.com/caarlos0/env) | [#431](https://github.com/caarlos0/env/pull/431) — fix: doubled word in godoc comment | `2026-09-04` |
| [**caarlos0/env**](https://github.com/caarlos0/env) | [#432](https://github.com/caarlos0/env/pull/432) — docs: document that an empty env var falls back to envDefault | `2026-09-04` |
| [**anacrolix/torrent**](https://github.com/anacrolix/torrent) | [#1075](https://github.com/anacrolix/torrent/pull/1075) — dialer: add SOCKS5 proxy support for peer connections | `2026-08-31` |
| [**anacrolix/torrent**](https://github.com/anacrolix/torrent) | [#1079](https://github.com/anacrolix/torrent/pull/1079) — announce dispatcher: don't record announce keys that couldn't be created | `2026-08-23` |
| [**anacrolix/torrent**](https://github.com/anacrolix/torrent) | [#1080](https://github.com/anacrolix/torrent/pull/1080) — add test pinning TrackerDialContext use for http announces | `2026-08-23` |
| [**anacrolix/torrent**](https://github.com/anacrolix/torrent) | [#1078](https://github.com/anacrolix/torrent/pull/1078) — peer-conn-msg-writer: install wakeup channel before filling the buffer | `2026-08-23` |
| [**anacrolix/torrent**](https://github.com/anacrolix/torrent) | [#1076](https://github.com/anacrolix/torrent/pull/1076) — tracker-announcer: release dropped torrents held by pending announce updates | `2026-08-18` |
| [**alecthomas/participle**](https://github.com/alecthomas/participle) | [#465](https://github.com/alecthomas/participle/pull/465) — fix(ebnf): emit token references for parseable/custom productions so railroad diagrams render | `2026-10-02` |
| [**alecthomas/participle**](https://github.com/alecthomas/participle) | [#463](https://github.com/alecthomas/participle/pull/463) — fix: include token type in unexpected token error messages | `2026-08-22` |

<sub><strong>12</strong> merged upstream pull requests across <strong>6</strong> external repositories · <a href="https://github.com/search?q=author%3APastalikek65+type%3Apr+is%3Amerged+-user%3APastalikek65&type=pullrequests">Browse all merged upstream PRs</a></sub>
<!-- END:upstream-prs -->

**Notable open upstream PRs:** [`caddyserver/caddy#8464`](https://github.com/caddyserver/caddy/pull/8464) *(map: expand placeholders in `input_regexp` outputs)* · [`markedjs/marked#4287`](https://github.com/markedjs/marked/pull/4287) *(fix: avoid quadratic scans and stack overflow on nested emphasis)* · plus active submissions in `rclone/rclone`, `alecthomas/participle`, `alecthomas/kong`, and `caarlos0/env`.

See all [external pull requests](https://github.com/search?q=author%3APastalikek65+type%3Apr+-user%3APastalikek65&type=pullrequests) and [public repositories](https://github.com/Pastalikek65?tab=repositories).

---

## Systems Architecture

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/architecture-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="assets/architecture-light.svg" />
    <img alt="Pastalikek65 Ecosystem Architecture" src="assets/architecture-dark.svg" width="850" />
  </picture>
</p>

---

## Repository Index

<details>
<summary><strong>Complete Public Source Repository Index</strong></summary>

<!-- START:repo-index -->
| Repository | Stack | Description | Release / Stars | Updated |
| :--- | :---: | :--- | :---: | :---: |
| [**file-organizer-cli**](https://github.com/Pastalikek65/file-organizer-cli) | `TypeScript` | A professional Node.js CLI that analyzes files by type, date and size, then moves/copies them into automatically categorized fo… | `file-organizer-cli-v1.1.2` · ★ 1 | `2026-12-28` |
| [**mae**](https://github.com/Pastalikek65/mae) | `C++` | Mock API Engine — single-binary, dependency-free REST mock server (C++17, epoll, SQLite, JSON/YAML config, hot-reload) | `v0.1.0` · ★ 1 | `2026-12-08` |
| [**termtunnel**](https://github.com/Pastalikek65/termtunnel) | `Go` | P2P TCP/HTTP tunnel over WebRTC with Noise E2E encryption — an ngrok alternative for Termux | `v0.1.0` · ★ 1 | `2026-12-08` |
| [**txs**](https://github.com/Pastalikek65/txs) | `Go` | Termux Station — single-binary TUI dashboard for Termux (github, jobs, db, sys, files) | `v1.0.0` | `2026-12-31` |
| [**habit**](https://github.com/Pastalikek65/habit) | `Go` | TUI habit tracker for Termux — SQLite WAL, streaks, 6.8M, offline. | `v1.0.0` | `2026-12-31` |
| [**sqlite-tui**](https://github.com/Pastalikek65/sqlite-tui) | `Go` | TUI viewer for SQLite — tables, rows, WAL size. No CGO, 8.5M, Termux-friendly. | `v1.0.1` | `2026-12-31` |
| [**dotman**](https://github.com/Pastalikek65/dotman) | `Go` | Dotfiles manager for Termux — git sync, TUI, 5M. | `v1.0.0` | `2026-12-31` |
| [**gh-starview**](https://github.com/Pastalikek65/gh-starview) | `Go` | TUI for GitHub repo metrics — gh CLI extension with offline SQLite cache, Termux-friendly | `v1.0.0` | `2026-12-29` |
| [**glassbox**](https://github.com/Pastalikek65/glassbox) | `TypeScript` | Local-first AI Agent & LLM reverse proxy with interactive in-flight breakpoints, prompt cache-busting X-ray, stdio MCP intercep… | `v1.0.0` | `2026-12-29` |
| [**passman**](https://github.com/Pastalikek65/passman) | `Go` | Age-encrypted password manager for Termux — SQLite WAL, bubbletea TUI, 9M. | `v1.0.0` | `2026-12-28` |
| [**logcat-viewer**](https://github.com/Pastalikek65/logcat-viewer) | `Go` | TUI viewer for Android logcat — Termux, 4.9M, no CGO. | `v1.0.0` | `2026-12-28` |
| [**edgewasm-runtime**](https://github.com/Pastalikek65/edgewasm-runtime) | `Rust` | Resource-bounded WebAssembly module runtime built in Rust with Wasmtime, isolation limits, and caching. | — | `2026-12-28` |
| [**demoforge**](https://github.com/Pastalikek65/demoforge) | `TypeScript` | Record browser workflows, replay them, and create real video demos and step-by-step guides locally. No accounts or paid APIs. | `v1.0.0` | `2026-12-28` |
| [**termuxkit**](https://github.com/Pastalikek65/termuxkit) | `Go` | Shared plumbing for the Termux tools: XDG paths, safe SQLite opens, token-leak guards, build-derived versions and a list model… | `v0.1.0` | `2026-12-28` |
| [**phoneoxide**](https://github.com/Pastalikek65/phoneoxide) | `Rust` | Fast, low-memory, zero-ReDoS phone number parser, validator & formatter in Rust (PyO3) — drop-in accelerator for Python's phone… | `v0.1.0` | `2026-12-08` |
| [**icaloxide**](https://github.com/Pastalikek65/icaloxide) | `Rust` | Fast, low-memory RFC 5545 iCalendar parser, writer & O(1) RRULE engine in Rust (PyO3) — drop-in replacement for Python's icalen… | `v0.10.0` | `2026-12-08` |
| [**gotorrent**](https://github.com/Pastalikek65/gotorrent) | `Go` | BitTorrent client written from scratch in Go — bencode, HTTP tracker (with BEP 12 failover), peer wire protocol, verified piece… | — | `2026-12-08` |
| [**agentwall**](https://github.com/Pastalikek65/agentwall) | `Rust` | Local-first AI coding agent & MCP security firewall, policy engine, zero-ReDoS redactor, OS sandbox wrapper & SHA-256 audit tra… | `v0.1.0` | `2026-12-07` |
| [**dateoxide**](https://github.com/Pastalikek65/dateoxide) | `Rust` | Fast, low-memory multilingual natural-language date parser in Rust (PyO3) — drop-in accelerator for Python's dateparser across… | `v0.7.1` | `2026-12-07` |
| [**goredis**](https://github.com/Pastalikek65/goredis) | `Go` | Zero-dependency Redis-compatible server & embeddable Go library (pkg/goredis) — RESP2/RESP3, Multi-DB, Streams, ACL, Pub/Sub, R… | `v2.0.1` | `2026-12-07` |
| [**zeminrisk**](https://github.com/Pastalikek65/zeminrisk) | `Python` | Real-time seismic hazard, ShakeMap & GeoAI disaster response platform — Rust GMPE/MVT engine, FastAPI/GeoParquet, Sentinel-1A I… | `v0.1.0` | `2026-12-07` |
| [**arelbot**](https://github.com/Pastalikek65/arelbot) | `Python` | A modular, production-oriented AI Telegram super bot with media, productivity, group tools, quotes, stickers, games and typed p… | — | `2026-11-26` |
| [**bugpack**](https://github.com/Pastalikek65/bugpack) | `TypeScript` | Inspect and redact HAR, logs and screenshots locally, then share a reviewed bug report ZIP. No uploads or accounts. | `v1.0.0` | `2026-10-20` |
| [**gitguard-core**](https://github.com/Pastalikek65/gitguard-core) | `Go` | Zero-dependency secret scanner in Go detecting API keys, tokens, and private keys across working trees, git history, and pre-co… | — | `2026-10-20` |
| [**archivebridge**](https://github.com/Pastalikek65/archivebridge) | `Go` | Preserve original photos, sidecars, dates and album relationships from multipart Google Photos Takeout exports. Local Windows/L… | `v1.0.0` | `2026-10-09` |
| [**docdiff-studio**](https://github.com/Pastalikek65/docdiff-studio) | `TypeScript` | Compare PDF revisions locally with text changes, visual differences and self-contained reports. No uploads or account required. | `v1.0.0` | `2026-10-09` |
| [**rehearse**](https://github.com/Pastalikek65/rehearse) | `Go` | Rehearse self-hosted upgrades from backups, compare retained data, and verify clean old-version recovery. Local Go CLI. | `v1.0.0` | `2026-10-09` |
| [**docforge**](https://github.com/Pastalikek65/docforge) | `Go` | Single-binary markdown docs server: GFM rendering, auto sidebar, client-side search, live reload over WebSockets | — | `2026-08-17` |
| [**sqlite-backups**](https://github.com/Pastalikek65/sqlite-backups) | `Go` | Consistent hot-backups of live SQLite databases: official Online Backup API, LZ4/gzip compression, cron + retention, local/S3 s… | — | `2026-08-12` |
| [**cronping**](https://github.com/Pastalikek65/cronping) | `Go` | Tiny low-memory cron daemon for Linux that pushes Telegram/Discord/ntfy/generic webhook alerts when a scheduled job fails, with… | `v1.0.0` | `2026-08-12` |
| [**memforge**](https://github.com/Pastalikek65/memforge) | `C++` | Process memory analysis, ELF symbol resolution, and memory-hygiene toolkit for Linux (x86-64 / AArch64, C++20). | `v0.4.0` | `2026-08-09` |
| [**visual-flow**](https://github.com/Pastalikek65/visual-flow) | `TypeScript` | Node-based dataflow graph editor built with React, TypeScript, and a Rust/WebAssembly compute engine in a Web Worker. | — | `2026-08-08` |
<!-- END:repo-index -->

</details>

<details>
<summary><strong>Engineering Principles &amp; Verification Standards</strong></summary>

- **Linear-time automata over backtracking regex:** Eliminate ReDoS structurally using `aho-corasick`, finite-state DFAs, and Thompson NFA engines (`agentwall`, `phoneoxide`, `dateoxide`, `icaloxide`) rather than trusting ad-hoc input timeouts.
- **Differential parity & fuzzing:** Cross-check drop-in native engines directly against upstream reference implementations (`dateparser`, `libphonenumber` v9.0.45, `icalendar`, OpenQuake) with property testing (`proptest`, Hypothesis) and `cargo-fuzz` targets.
- **Zero-dependency core architecture:** Keep critical protocol, storage, proxy, and tooling cores free of external supply-chain bloat (`goredis`, `glassbox`, `gotorrent`, `gitguard-core`, and this profile's own `cmd/profilegen`).
- **Local-first security & honest threat boundaries:** Default to zero cloud telemetry, pre-redact audit logs before persistence, and declare platform-specific sandbox capabilities explicitly instead of overstating isolation guarantees.
- **Deterministic CI & reproducible release evidence:** Ship idempotent generators, SHA-256 checksums, strict XML/sanitizer validation, and race-tested builds on every change.

</details>

---

<!-- START:footer -->
<p align="center">
  <sub>Autonomously rendered by <a href="cmd/profilegen"><code>cmd/profilegen</code></a> (zero-dependency Go) via <a href=".github/workflows/update-profile.yml">GitHub Actions</a> · Data revision: <code>2026-12-31</code> · SVGs validated with <code>encoding/xml</code></sub>
</p>
<!-- END:footer -->
