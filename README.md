<p align="center">
  <img src="assets/readme/hero.svg" width="100%" alt="Pokget: scan a trading card, match the exact printing from a local catalog of 30 games, and track what it is worth.">
</p>

<p align="center">
  <a href="https://github.com/arumes31/pokget/actions/workflows/pipeline.yml"><img src="https://github.com/arumes31/pokget/actions/workflows/pipeline.yml/badge.svg?branch=main" alt="CI/CD Pipeline"></a>
  <img src="https://img.shields.io/badge/Go-1.27.4-00ADD8?logo=go&logoColor=white" alt="Go 1.27.4">
  <img src="https://img.shields.io/badge/PostgreSQL-18-4169E1?logo=postgresql&logoColor=white" alt="PostgreSQL 18">
  <img src="https://img.shields.io/badge/HTMX-3366CC?logo=htmx&logoColor=white" alt="HTMX">
  <img src="https://img.shields.io/badge/license-MIT-593997" alt="MIT License">
</p>

**Pokget** is a self-hosted vault for trading card collectors. Point your phone at a
card, and the server identifies the exact printing from a local catalog, prices it in
EUR and USD, and files it in your collection. It runs as one Go container next to
PostgreSQL.

<p align="center">
  <img src="assets/readme/scan-flow.svg" width="100%" alt="How a scan works: the phone crops and uploads the card, Claude Vision reads title, set and number, the catalog matches the exact printing with a perceptual-hash tie-break, and the vault attaches EUR and USD market prices.">
</p>

## ✨ What you get

| | |
| :--- | :--- |
| 📷 **Scanner** | Full-screen mobile camera HUD. The cropped card goes to the server, where the Claude detector reads title, set, collector number and variant and matches them against the catalog. Uncatalogued cards get a synthetic record with market search links. |
| 📚 **Catalog** | A local, versioned catalog of 30 trading card games in up to eight languages, imported from free public sources without API keys. |
| 💶 **Prices** | Daily bulk prices from Scryfall, YGOPRODeck and TCGCSV, per-card TCGdex prices for Pokémon, hourly refresh for tracked cards, price history with 24h/7d change, and a per-account EUR/USD toggle. |
| 📐 **Centering** | **Scan → Measure** compares a card's borders with PSA, BGS, CGC, SGC, TAG and ACE thresholds, entirely in the browser. See [the Measure guide](MEASURE.md). |
| 🎮 **Progress** | XP for cards, scans and trades, ranks from `Novice Collector` to `Vault Master`, and set completion tracking. |
| 🌗 **Display** | Light, Dark and System themes; English or German interface. Choices are saved in the browser. |

## 🚀 Quick start

### Docker (recommended)

Copy [example.env](example.env) to `.env`, then fill in a unique `DB_PASSWORD`, a random
`SESSION_KEY` (`openssl rand -hex 32`) and your `CLAUDE_API_KEY`. Do not overwrite an
existing `.env`; compare it with the template when upgrading.

```sh
cp example.env .env
# Edit .env before starting. Use SECURE_COOKIES=false only for local HTTP testing.
docker compose up -d --build
```

PowerShell users can use `Copy-Item example.env .env`.

* **App**: `http://localhost:18066`
* **Database**: PostgreSQL 18
* **Reference images**: `./data/catalog-images`

Keep `SECURE_COOKIES=true` for HTTPS deployments. A phone camera or the installed PWA
needs HTTPS when you reach the server over the LAN; plain `http://<server-IP>` is not a
secure camera origin. See [configuration and deployment](CONFIGURATION.md) for native
setup, proxy settings, model choices, persistence, upgrades, and troubleshooting.

To run the published image instead of a source build:

```sh
docker compose -f docker-compose.ghcr.yml pull
docker compose -f docker-compose.ghcr.yml up -d
```

Choose a published tag or digest with `POKGET_IMAGE`. A PR does not publish `latest`;
use a source build to test unmerged changes.

### Claude Vision

Card recognition runs only on the server through the Claude detector. A deployment
without it rejects scans instead of guessing a card.

```env
CLAUDE_ENABLED=true
CLAUDE_API_KEY=your_anthropic_api_key
CLAUDE_MODEL=claude-sonnet-5-5
CLAUDE_PROMPT_CACHING=true
CLAUDE_TIMEOUT_SECONDS=30
```

`claude-opus-5-5` also works. The selected game and card language ground the prompt.
`SCAN_TIMEOUT_SECONDS` bounds a whole scan (detector queueing, local image analysis and
the detector call), `SCAN_MAX_CONCURRENT` sizes the detector slots, and each account
runs one scan at a time. Scans stay cancellable when the caller disconnects.

### Manual setup

Install Go 1.27.4+ and Node.js 26. No C/C++ compiler, Tesseract or Leptonica is
required: the server builds with `CGO_ENABLED=0`. PostgreSQL must be reachable;
Chromium is needed for browser tests and headless scraping.
Build the bundled static assets with `npm ci --ignore-scripts` followed by
`npm run build:static`.

Export the required `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, and
`SESSION_KEY` variables before `go run ./cmd/pokget`. **Native Go does not read
`.env` automatically.** Adapt the template's Compose URLs to localhost and your
actual database port; see [the native configuration guide](CONFIGURATION.md#native-processes).
Logs use readable `key=value` text by default; use `LOG_FORMAT=json` for a
structured-log collector.

### Install on a phone

Install Pokget as an app to drop the browser bar:

* **iOS (Safari)**: **Share** → **Add to Home Screen** → **Add**, then launch it from the home screen.
* **Android (Chrome)**: **⋮** → **Install app** (or **Add to Home Screen**).

## 📚 Card catalog

| Game | Source |
| :--- | :--- |
| Pokémon | [TCGdex](https://tcgdex.dev/) |
| Magic: The Gathering | [Scryfall bulk data](https://scryfall.com/docs/api/bulk-data) |
| One Piece | [Official card list](https://en.onepiece-cardgame.com/cardlist/) |
| Disney Lorcana | [LorcanaJSON](https://lorcanajson.org/) |
| Weiss Schwarz | [Official card search](https://en.ws-tcg.com/) |
| Yu-Gi-Oh! | [YGOPRODeck](https://ygoprodeck.com/api-guide/) |
| Star Wars: Unlimited | [SWU-DB](https://www.swu-db.com/) |
| Flesh and Blood | [the-fab-cube](https://github.com/the-fab-cube/flesh-and-blood-cards) |
| Digimon | [DigimonCard.io](https://digimoncard.io/) |
| Grand Archive | [GATCG API](https://api.gatcg.com/) |
| Altered | [Altered TCG Card Database](https://github.com/PolluxTroy0/Altered-TCG-Card-Database) |
| Sorcery: Contested Realm | [Sorcery API](https://api.sorcerytcg.com/) |
| Dragon Ball Super (Masters, Fusion World) | [Official card lists](https://www.dbs-cardgame.com/) |
| Union Arena | [Official card list](https://www.unionarena-tcg.com/na/cardlist/) |
| Gundam Card Game | [Official card list](https://www.gundam-gcg.com/en/cards/) |
| Battle Spirits Saga | [Official card list](https://battlespirits-saga.com/cards/) |
| World of Warcraft TCG | [TCG Browser](https://wow.tcgbrowser.com/) |
| Final Fantasy TCG | [Official card browser](https://fftcg.square-enix-games.com/) |
| Shadowverse: Evolve | [Official card list](https://en.shadowverse-evolve.com/) |
| Godzilla Card Game | [Official card list](https://en.godzilla-cardgame.com/) |
| UniVersus | [UVS Ultra](https://uvsultra.online/) |
| Cardfight!! Vanguard | [Official card list](https://en.cf-vanguard.com/) |
| hololive OCG | [Official card list](https://hololive-official-cardgame.com/) |
| Duel Masters | [duel-masters-json](https://github.com/Latepate64/duel-masters-json) |
| Cookie Run: Braverse, Force of Will, WIXOSS, Alpha Clash, Riftbound | [TCGCSV](https://tcgcsv.com/) |

`CATALOG_LANGUAGE` accepts a comma-separated list and defaults to
`en,de,ja,fr,zh-cn,zh-tw,ko,es`: English, German, Japanese, French, both Chinese
scripts, Korean and Spanish. Existing installations with `CATALOG_LANGUAGE=en` in their
deployment environment must update that value and recreate the application
container. The next catalog sync imports the selected languages. The catalog CLI
accepts the same list through `--lang`. TCGdex imports all selected languages in
one source snapshot, preserving separate card and printing identities. LorcanaJSON
imports the supported subset (English, German, French, Italian); other sources
retain their upstream language coverage. A missing language never silently changes
the scanner selection; the prepared image remains available to retry after sync.
Pokémon TCG Pocket sets are not imported: they are digital-only and would compete
with physical printings of the same name.

The application syncs on its own schedule. Operators can also run:

```bash
go run ./cmd/catalog sync --game all --mode full
go run ./cmd/catalog status
go run ./cmd/catalog verify
go run ./cmd/catalog images
```

The first full import can take substantial time and disk space because it downloads large catalogs and reference images. Public sources can change or be temporarily unavailable, and no free public source can guarantee every language, promotional printing, or future physical variant. Sync history and verification commands make such gaps visible.

<details>
<summary><b>Sync semantics</b></summary>

Imports retain source provenance and sync history. A successful full snapshot deactivates records no longer present; failed, incremental, and unchanged runs never remove active records. A run that skipped a set, page or language after an upstream error is partial and deactivates nothing, and so is a "complete" snapshot with less than half of the previous complete record count (after confirming a genuine shrink of that size, set `catalog_source_state.last_record_count` to 0 for the source and run a full sync). The application attempts a full sync per source when the last full attempt is older than seven days. The application worker and the catalog CLI share a per-source lease (renewed while a run is active, released on completion, failure or shutdown); a source that is already syncing elsewhere is skipped, not failed. Reference images are downloaded through an exact hostname allowlist, content-addressed by SHA-256, and indexed with perceptual hashes for the original and small rotations.

Scryfall bulk data is downloaded to a bounded temporary file before database
import, so database processing cannot exhaust the HTTP download timeout. The
temporary file is removed after success or failure.

</details>

<details>
<summary><b>Fingerprint throughput</b></summary>

Reference images are downloaded and hashed by four parallel processors by default
(`CATALOG_IMAGE_CONCURRENCY=4`, range 1–8). Database writes stay serialized.
`CATALOG_IMAGE_BATCH_SIZE=8` is a lease limit, **not** the number of active processors;
it is capped at twice concurrency to avoid a long queue of waiting leases.
The five-second poll interval applies only to idle/error cycles, not queued batches.
Lower concurrency to 1–2 if background work competes with scans for CPU or RAM;
larger images increase memory use per processor. Recreate the app container after
changing these environment settings. No fingerprint algorithm or matching threshold
changes are required, and existing fingerprints remain valid.

`Catalog image batch finished` reports ready/failed/uncommitted counts and elapsed,
lease-query, processing, and database-write timings. `process_total_ms` sums overlapping
jobs and can exceed wall time; `persist_total_ms` measures serialized writes.
The periodic `Catalog image fingerprints reloaded` event also includes its duration.
With `DEBUG=true`, image ID/source and current stage (`download`, `decode`, `hash`,
`store`) are logged, followed by per-stage timings. Processing `outcome=ready` means
the file and hashes are prepared; only the batch's `ready` count confirms database
publication. URLs and image contents are omitted. During imports the queue grows,
so short-window ETA is an estimate, not a stable completion promise.

</details>

## 💶 Market prices

| Source | Games | Currencies |
| :--- | :--- | :--- |
| Scryfall | Magic (incl. foil and etched) | USD, EUR |
| TCGdex | Pokémon, per card (hourly backfill, not a bulk export) | Cardmarket EUR, TCGplayer USD |
| YGOPRODeck | Yu-Gi-Oh! | USD, EUR |
| TCGCSV | the TCGplayer categories in `internal/service/price_bulk.go` | USD |

EUR for TCGplayer-only cards comes from the daily ECB rate and is marked as estimated.
Altered and Duel Masters have no marketplace with public prices. Bulk exports (Scryfall,
YGOPRODeck, TCGCSV) run at
startup and every `PRICE_BULK_INTERVAL_HOURS` (default 24); tracked cards refresh every
`PRICE_SYNC_INTERVAL_MINUTES` (default 60). `go run ./cmd/pricegaps` reports coverage per
game, language and rarity.

## 🛡️ Security

* **Private notes**: Card notes are never shown on public vault pages. They are stored unencrypted in PostgreSQL, so protect database access and backups.
* **Brute-force protection**: Token-bucket rate limiting per IP (IPv6 per /64), a per-account failed-login limit, and a cap on concurrent password hashing.
* **Accounts**: New passwords need at least 12 characters; email verification links expire after 24 hours and are stored hashed. Confirming the link asks for the account password; registering an unverified address again replaces its password, so only the inbox owner who knows the latest password can activate it.
* **Audit logging**: Every sensitive action (Login, Register, Add Card) is logged to the immutable `audit_logs` table.
* **Sessions**: Signed and encrypted HttpOnly/Secure session cookies. Logging out or changing the password revokes the account's sessions on every device.
* **Validation**: Mandatory password confirmation during registration and CSRF protection on all POST methods.

See [SECURITY.md](SECURITY.md) to report a vulnerability.

## 🏗️ Project layout

| Package | Responsibility |
| :--- | :--- |
| `internal/auth` | Middleware, hashing, rate limiting, session management. |
| `internal/service` | Claude card detection, pHash tie-break, prices, LLM binder naming, mailer. |
| `internal/handlers` | HTMX-driven logic for dashboard, scan API and sharing. |
| `internal/catalog` | Versioned multi-TCG catalog, reference-image storage and fingerprints. |
| `internal/worker` | Background catalog, image and price synchronization. |
| `internal/db` | Interface-based SQL management and automated migrations. |

## 🔧 Operations

<details>
<summary><b>Scan diagnostics</b></summary>

On submission, server logs record `input=server_image` along with the unique `scan_id`. `Scan scope selected` logs the normalized game/language and eligible-card count. `Scan stage started` / `Scan stage finished` track the active stage (`detector_queue`, `claude_detection`), durations, and completion/timeout outcomes. `Scan request finished` records the HTTP status and total processing duration. Set `DEBUG=true` for detailed stage diagnostics; `LOG_FORMAT=json` enables structured log ingestion.

</details>

<details>
<summary><b>Binder-name suggestions (optional LLM)</b></summary>

Set these variables in `.env` to use an OpenAI-compatible gateway for binder-name
suggestions:

```env
LLM_BASE_URL=https://your-gateway.example/v1
LLM_MODEL=moonshotai/kimi-k3
LLM_API=your-api-key
LLM_MAX_TOKENS=1024
```

Card recognition does not use this model. Provider failures are retried up to three
total primary attempts, with five seconds between failed attempts. Canceling the
request cancels the completion and any pending retry. After three failures, an Ollama
instance configured with `OLLAMA_HOST` (not shipped in the Compose files) receives its
own bounded request budget; Ollama defaults to 128 output tokens. Keep the key in
`.env`, never in source or logs.

</details>

<details>
<summary><b>Scan accuracy</b></summary>

One captured image, end to end through the web UI:

```bash
go run ./cmd/ui_scan_test --base-url http://localhost:18066 \
  --fixture <captured-card-image> \
  --expected-id <canonical-card-id> \
  --expected-name <exact-card-name>
```

`go run ./cmd/scan_matrix -game pokemon -per 10 -seed <n> -json` samples
random catalog cards per language and runs them through the Claude detector
against the real catalog (it needs the server's `DB_*` and `CLAUDE_*`
environment). In JSON output, non-exact rows include the text the model read
in `rows[].extracted`; `-ids <id,id,…>` replays chosen cards after a fix and
fails when an ID is not in scope. When name and number tie across sets, a
printed total (`005/189`) selects the only set whose published official size
matches it.

</details>

<details>
<summary><b>Verification gates</b></summary>

Pull requests run bounded unit and race-detector shards, rendered mobile and
service-worker lifecycle tests, static asset tests, and a production-container
smoke test. The container gate starts PostgreSQL on
an isolated network, applies every migration, checks the application health and
runtime dependencies, then verifies a complete dump/restore into a second
database. Historical migrations that cannot be reversed without data loss are
listed in `migrations/irreversible.txt` rather than given unsafe down scripts.

Useful local checks:

```bash
go test -timeout=10m -count=1 ./...
go test -race -timeout=8m -count=1 ./internal/service
go test -timeout=3m -count=1 -v ./cmd/ui_scan_test
docker build -t pokget:verification .
bash scripts/container-smoke.sh pokget:verification
```

</details>

<details>
<summary><b>Translations</b></summary>

Run `npm run test:translations` to check translation behavior and coverage. These checks also run in `npm run test:static` and CI. Mark interface text with `data-i18n` and accessibility text with `data-i18n-attrs="aria-label placeholder"`, then add German copy to `static/js/i18n.js`. Keep user content separate; use numbered placeholders for messages containing values. The coverage guard checks templates, authored JavaScript UI messages, and literal handler errors/notifications, and rejects missing translations or markers. Card names and personal content are not translated.

</details>

## 📜 License

Distributed under the [MIT License](LICENSE). Created with 💜 by **arumes31**.
