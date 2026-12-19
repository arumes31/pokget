# Parity harness

Records the Go app's HTTP behaviour (bodies, headers, DB state after each request,
sent mail) with `rust-anything app record`, then replays the Rust build against it.
Everything runs in Docker on an internal network: no internet, synthetic data only.

1. Go reference image from a clean `origin/main` worktree: `docker build -t rcard-go-ref:main .`
2. `docker compose -p rcard-harness -f rust/harness/compose.yml up -d db`
3. `docker build -t rcard-harness rust/harness`
4. Record: `docker run --rm --network rcard-harness_harness -v <repo>:/work rcard-harness /harness/record.sh`
5. Replay the Rust build: `docker run --rm --network rcard-harness_harness -v <repo>:/work rcard-harness /harness/replay.sh`

- `seed.sql`: schema migrated by the Go app plus a test user, admin, binder, portfolio
  and wantlist (re-dump after a new migration).
- `creds.env`: harness-only bcrypt hash, session and CSRF cookies minted by
  `go run ./rust/harness/mint harness <SESSION_KEY>` (never production keys).
- Rate limits are lifted while recording because the token bucket makes answers
  timing dependent; the limiter is covered by unit tests instead.
