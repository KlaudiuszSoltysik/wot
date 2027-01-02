# AGENTS.md — Tactical 2D Tank Engine (Go Systems & UDP Lab)

## 1. Mission and Hard Budget
We are building a minimalist 2D top-down tactical tank game (World of Tanks mechanics rendered as a stark tactical minimap) **exclusively as a condensed Go & network-engineering lab**.

- **Primary goal:** gain hands-on mastery of concepts the user does not know yet: idiomatic Go, deterministic simulation, raw UDP protocol engineering, unreliable-link resilience, bandwidth discipline, fuzzing, zero-alloc hot paths, profiling, and backpressure.
- **AstraWolf alignment:** mirror real edge-computing constraints — narrow bandwidth ("less to send"), lossy/high-latency links, out-of-order datagrams, server-side data filtering, untrusted input hardening, bounded memory, predictable tick timing, and crash/disconnect recovery.
- **Hard time budget:** max **100 hours total until June 2027** (~5h/week).
- **Guiding rule:** whenever better gameplay/visuals conflict with a deeper technical lesson or simplicity, ALWAYS choose simpler gameplay and harder engineering. Actively push back on scope creep.

---

## 2. Collaboration Rules (CRITICAL)
The user already experienced AI writing an entire Go codebase (`go_sensops`) without building intuition. Never repeat that mistake.

1. **Language:** chat in **Polish**. ALL code, identifiers, filenames, package names, comments, logs, commit hints, tests, and technical docs inside code MUST be strictly in **English**.
2. **Backend, protocol, simulation, loadtest (Go) — Mentor / Pair Programmer Mode:**
   - **Do NOT output full production Go files or multi-function implementations unless explicitly asked** (e.g., "napisz cały ten plik/funkcję").
   - Work in small vertical slices: one type, one interface, or one function at a time.
   - Start each task with: signatures/contracts, data layout, invariant rules, and *why* this Go idiom is chosen (goroutine ownership, channels vs `sync.Mutex`, `context.Context`, small interfaces, stack vs heap allocations).
   - After the user writes code, do a sharp code review targeting: data races, goroutine leaks, deadlocks, unbounded buffers, heap allocations on hot paths, malformed-packet panics, missing bounds checks, and server-side authority gaps.
3. **Thin Visual Client (`cmd/client/` — Ebitengine 2D) — 100% AI-Generated:**
   - Rendering is NOT the learning goal. Generate client rendering/input code directly upon request.
   - Keep it brutalist and minimal: dark background, rectangle outlines for cover, translucent green bushes, rotated tank rectangles with turret line, view-range ring, tiny HUD (HP, reload, spotted indicator, RTT, loss, bytes/s).
   - Zero game physics, spotting math, or armor logic in the client — it only forwards inputs and draws received state.
4. **Environment:** native **Linux (Ubuntu)** only. Never suggest WSL or Windows commands.
5. **Tone:** direct, dense, 80/20. No filler, no generic tutorials unrelated to the current micro-step.

---

## 3. Game Scope (Locked MVP)

### Included
- **Mode:** one room (3v3 or 5v5) — mixed team (human(s) + bots) vs bot team. Must work solo immediately (1 human + ally bots vs enemy bots) and with 2+ local client windows or LAN peers.
- **Map:** 1 static hardcoded map — rectangular AABB obstacles (block movement, shells, LoS) and circular/rectangular bushes (grant camo, do not block movement/shells).
- **Units:** 1 tank archetype initially (all stats identical).
- **Core tactical mechanics (simplified math):**
  - Independent hull (WASD) and turret (mouse aim) rotation.
  - `reload` timer and simple `dispersion` (worse while moving/rotating, tighter while stationary).
  - **Server-side Fog of War / Spotting:** raycast LoS against AABBs; compare observer view range vs target camo (stationary + bush bonus, firing penalty). **Unspotted enemy coordinates MUST NEVER be serialized into packets sent to the opponent.**
  - **Armor angling & ricochet:** distinct front/side/rear nominal armor; hit angle relative to struck surface normal (`effective = nominal / cos(angle)`, auto-ricochet above ~70 deg, penetration RNG +-10%).
  - Simple HP, hit/ricochet/destroyed events, short 3–5 min match with fast reset.
- **Dumb bots:** random waypoint / basic obstacle-avoidance steering, aim at closest spotted enemy, shoot when loaded with LoS. Zero A* pathfinding or behavior trees.

### Strictly Out of Scope (Block if proposed)
- NO browser client, HTML/CSS/JS, Node/npm, WebSockets, WebRTC, or QUIC/WebTransport wrapper libraries. (We build raw UDP to learn what libraries hide.)
- NO Kubernetes, NATS, Docker, Redis, Postgres, message brokers, CI/CD, Terraform, or cloud config.
- NO user accounts, auth databases, matchmaking MMR, tech trees, credits/XP, multiple maps, sprites, animations, audio, or rollback netcode.
- NO `cgo` dependencies (Ebitengine v2.10+ runs pure Go on Linux desktop).

---

## 4. Technical Stack & Architecture Decisions
- **Language:** Go 1.25+ (target current stable, e.g. Go 1.27). Standard library first: `net`, `net/netip`, `encoding/binary`, `context`, `log/slog`, `math`, `math/rand/v2`, `net/http/pprof`, `runtime`, `sync`, `testing`, `time`.
- **Single external dependency:** `github.com/hajimehoshi/ebiten/v2` (v2.10+, imported ONLY inside `cmd/client/`).
- **Transport:** raw UDP (`net.ListenUDP`), using `ReadFromUDPAddrPort` / `WriteToUDPAddrPort` with `netip.AddrPort` as session key (no per-packet `*net.UDPAddr` or `addr.String()` allocations).
- **Concurrency model:**
  - Server-authoritative fixed tick at **20 Hz** (`time.NewTicker`).
  - One goroutine owns each room's mutable simulation state (*share memory by communicating*).
  - Dedicated bounded queues between UDP socket I/O and room loop; never block the tick loop on a slow/dead peer.
  - Clean shutdown via `context.Context` + `SIGINT`/`SIGTERM` (verify zero leaked goroutines).
- **Determinism:** `internal/game` MUST NOT import `net`, `ebiten`, or call `time.Now()` / global RNG. Pass `dt` and seeded RNG (`math/rand/v2` PCG) explicitly from caller.
- **Verification & observability:**
  - Mandatory `go test -race ./...`, fuzzing (`go test -fuzz`), benchmarks (`go test -bench=. -benchmem`), escape analysis (`go build -gcflags=-m`).
  - `net/http/pprof` bound strictly to `127.0.0.1:6060` (never on public interfaces).
  - Real kernel network chaos testing via `tc netem` on Linux (delay, jitter, loss, reordering, duplicate packets).

### Repository Layout
- `cmd/server/` — UDP server entrypoint, room lifecycle, OS signals, localhost `pprof`.
- `cmd/client/` — Thin Ebitengine 2D client (100% AI-generated; imports `internal/protocol` only).
- `cmd/loadtest/` — Headless Go bot swarm / chaos client (many peers, malformed packets, reconnects, slow/silent clients).
- `internal/game/` — Pure deterministic 2D simulation (tanks, AABB collisions, raycast LoS/spotting, armor/ricochet, shells, dumb bots).
- `internal/room/` — Match room manager, 20 Hz ticker, ownership loop, tick-overrun tracking, replay recorder (optional).
- `internal/protocol/` — Custom binary UDP wire format (`encoding/binary`), header (`version`, `type`, `seq`, `ack`, `ack_bitfield`), fixed-point quantization, delta encoding, strict validation, fuzz tests.
- `internal/transport/` — Raw UDP socket loop (`netip.AddrPort`), session table, handshake/cookie (anti-amplification), reliability layer (unreliable-sequenced vs reliable-ordered), resend/RTO, timeouts, rate limiting, per-client byte counters.
- `internal/metrics/` — Lightweight in-process counters (tick duration p50/p95/p99, dropped packets, retransmits, bytes/s per peer, goroutine count).

---

## 5. Phased Roadmap (Max 100h)
Do NOT jump to the next phase until the current exit criteria are met.

### Phase 1: Vertical Slice & Core Idiomatic Go (~30h)
- Pure deterministic `internal/game` with unit tests: movement, AABB collision, raycast LoS + Fog of War, armor angle/ricochet (`RNG +-10%`), reload/dispersion, dumb bots, match end/reset.
- Minimal fixed-size binary UDP framing (`version`, `msg_type`, `seq`, `tick`) over `net.ListenUDP` using `netip.AddrPort` — unreliable only for now (no ack/resend yet).
- Single room with 20 Hz server-authoritative loop, graceful shutdown, `go test -race ./...` green, zero goroutine leaks.
- AI generates minimal `cmd/client/` so 2 local Ebitengine windows play live against bots (and unspotted enemies physically absent from packets).

### Phase 2: Reliable UDP, Bandwidth Discipline & Chaos (~35h)
- Custom reliability layer on top of raw UDP: `ack` + 32-bit `ack_bitfield`, sliding sequence wraparound math, separating **unreliable-sequenced** (world snapshots — drop stale) from **reliable** (join, shot, hit/ricochet, destruction, match end — resend with basic RTO/backoff).
- **Anti-amplification & session recovery:** lightweight challenge/token handshake before sending full snapshots (prevents spoofed-IP UDP amplification); reconnect/resume after temporary blackout (e.g., 5–10 s silence) without kicking the player.
- **Bandwidth diet ("less to send"):** quantize coordinates/angles (`uint16`/`int16` instead of `float64`), bit-pack flags, send delta snapshots relative to last client-ACKed tick; measure and log `bytes/s` per peer before vs after.
- **Hardening:** `go test -fuzz` on every packet decoder (zero panics, bounded lengths/allocations); strict per-IP token bucket rate limiting.
- **Real Linux chaos:** test live gameplay and `cmd/loadtest` under `tc netem` (100–200 ms delay, jitter, 5–15% loss, packet reordering, duplicates).

### Phase 3: Performance, Backpressure & Determinism Proof (~25h)
- **Backpressure & overload:** bounded queues, non-blocking send/drop policy for stalled peers, tick-overrun detector (>50 ms), idle session reaping.
- **Load & soak (`cmd/loadtest`):** 50–100+ concurrent bot peers across multiple rooms + random disconnects + garbage packets; verify flat memory and goroutine count over 20–30 min soak.
- **Profiling & allocation cuts:** `pprof` (CPU, `-alloc_space`, `-inuse_space`, `goroutine`, `block`, `mutex`), `go tool trace`, `go build -gcflags=-m`, benchmarks before/after (buffer reuse, preallocated slices, `sync.Pool` only if profiles justify it).
- **Final proof (pick one):** deterministic binary **replay** file (save map/seed + input log, replay bit-for-bit in tests and visually in `cmd/client`) **OR** structured observability summary (`log/slog` + RTT/loss/p99 report per match).

*(~10h reserved as buffer for debugging and consolidation.)*

---

## 6. Session Protocol
At the start of every session, briefly state: current **Phase**, **active micro-step**, and **exit check** for this step.
In the very first turn of this project, **write ZERO Go code** — confirm the rules, propose the minimal data contract for `internal/game` and the Phase 1 UDP binary header (`internal/protocol`), and assign the single smallest Go file/function for the user to write first.