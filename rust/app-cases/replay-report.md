# App replay

Build: `/harness/run-rust.sh`

Passed: 41/83

Fallback rate: not reported by this build

## Distinct differences

| Cases | Id | Where | Kind |
| ---: | --- | --- | --- |
| 30 | `6b521040` | `body` | text |
| 25 | `6d7a78c6` | `effects` | text |
| 19 | `5292d578` | `status` | 200→501 |
| 14 | `0da8054c` | `header content-type` | text |
| 13 | `9f91c5a6` | `header cache-control` | missing key |
| 10 | `8cda7d2d` | `header hx-trigger` | missing key |
| 8 | `e636aa60` | `effects` | lines missing |
| 8 | `e0eac859` | `status` | 400→501 |
| 4 | `7bcd38ab` | `status` | 404→501 |
| 4 | `5a352777` | `body` | lines added |
| 3 | `5f51edc9` | `header content-type` | extra key |
| 2 | `00c26cb1` | `header content-disposition` | missing key |
| 1 | `3c060e98` | `status` | 204→501 |
| 1 | `7d1c7cd4` | `status` | 415→501 |
| 1 | `082b7342` | `header x-scan-id` | missing key |

## Failing cases

### 011-anon-vault-harness-vault

Arguments: `GET /vault/harness-vault`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header cache-control (missing key)

header cache-control:

```diff
- no-cache
(missing)
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨N⟩ot implemented"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="utf-8"/>␍
-     <meta content="width=device-width, initial-scale=1, viewport-fit=cover" name="viewport"/>␍
-     <title data-i18n>harness-vault's Public Vault - Rcard</title>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <meta name="theme-color" content="#050505">␍
- </head>␍
- ␍
- <body class="text-zinc-900 dark:text-zinc-100 min-h-dvh pb-16 overflow-x-hidden"␍
-     style="padding-top: env(safe-area-inset-top); padding-bottom: env(safe-area-inset-bottom)">␍
-     ␍
-     <header class="app-header"␍
-         style="padding-top: env(safe-area-inset-top)">␍
-         <div class="flex justify-between items-center px-4 h-16 w-full max-w-6xl mx-auto">␍
-             <a href="/" class="flex shrink-0 items-center gap-2.5 min-h-11">␍
-                 <img data-i18n-attrs="alt" src="/static/img/logo-128.webp?[..]" alt="Rcard" class="w-8 h-8">␍
-                 <span data-i18n class="text-lg font-extrabold tracking-tight text-zinc-900 dark:text-zinc-100">Rcard</span>␍
-             </a>␍
-             <div class="flex items-center gap-2 min-w-0">␍
-                 <span data-i18n class="text-sm font-medium text-zinc-500 dark:text-zinc-400">Public vault</span>␍
-             </div>␍
-         </div>␍
-     </header>␍
- ␍
-     <main class="pt-24 px-4 sm:px-6 w-full max-w-6xl mx-auto space-y-8">␍
-         ␍
-         <section class="page-header">␍
-             <div><h2 data-i18n class="page-title break-words">harness-vault's vault</h2>␍
-             <p data-i18n class="page-description">Cards this collector has chosen to share.</p></div>␍
-             <span data-collection-total class="text-sm text-zinc-600 dark:text-zinc-300">1 <span data-i18n>shared card</span></span>␍
-         </section>␍
- ␍
-         ␍
-         <section class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-3 sm:gap-4">␍
-             ␍
-             ␍
-             ␍
-             <article data-collection-item class="card min-w-0 p-2.5 flex flex-col gap-3">␍
-                 <div class="aspect-[3/4] rounded-xl overflow-hidden relative bg-[#0a0a0c] border border-red-500/20">␍
-                     <img src="https://images.pokemontcg.io/swsh7/215_hires.png" alt="Umbreon VMAX" class="w-full h-full object-contain" loading="lazy">␍
-                     ␍
-                 </div>␍
-                 <div class="px-1 min-w-0">␍
-                     <p class="text-xs font-medium text-zinc-500 dark:text-zinc-400 break-words">Evolving Skies</p>␍
-                     <h3 class="text-sm font-semibold text-zinc-100 break-words">Umbreon VMAX</h3>␍
-                     <div class="flex flex-wrap justify-between items-center gap-2 mt-2">␍
-                         ␍
-                         <span class="text-base font-bold text-zinc-100 font-mono">␍
-                             €␍
-                                 600.00␍
-                             ␍
-                         </span>␍
-                         ␍
-                         <span class="text-xs text-zinc-500 dark:text-zinc-400">NM</span>␍
-                     </div>␍
-                 </div>␍
-             </article>␍
-             ␍
-         </section>␍
-         ␍
-     </main>␍
- ␍
-     <footer class="mt-16 py-8 border-t border-red-500/25 text-center px-4">␍
-         <a data-i18n href="/auth" class="btn-ghost text-sm">Organize your collection with Rcard<span class="material-symbols-outlined text-lg">arrow_forward</span></a>␍
-     </footer>␍
- </body>␍
- ␍
- </html>␍
+ Not implemented
```

### 012-anon-vault-missing

Arguments: `GET /vault/missing`

at status (404→501)

status:

```diff
expected 404, got 501
```

at body, line 1, column 1, char 0: expected "⟨V⟩ault not found", got "⟨N⟩ot implemented"

body:

```diff
- Vault not found
+ Not implemented
```

### 013-anon-errors

Arguments: `GET /errors`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header cache-control (missing key)

header cache-control:

```diff
- no-cache
(missing)
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨N⟩ot implemented"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="utf-8">␍
-     <meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">␍
-     <title data-i18n>Rcard Misprint Encyclopedia</title>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/dialogs.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <meta name="theme-color" content="#050505">␍
-     <meta name="csrf-token" content="[..]">␍
- </head>␍
- ␍
- <body class="min-h-dvh overflow-x-hidden"␍
-     hx-headers='{"X-CSRF-Token": "[..]"}'>␍
-     <header class="app-header"␍
-         style="padding-top: env(safe-area-inset-top)">␍
-         <div class="flex items-center justify-between px-4 h-16 w-full max-w-6xl mx-auto">␍
-             <a href="/" class="flex items-center gap-2.5 min-h-11">␍
-                 <img src="/static/img/logo-128.webp?[..]" alt="" class="w-8 h-8">␍
-                 <span data-i18n class="text-lg font-extrabold tracking-tight text-zinc-900 dark:text-zinc-100">Rcard</span>␍
-             </a>␍
-             <a data-i18n href="/auth" class="btn-ghost -mr-2 text-sm">Sign in</a>␍
-         </div>␍
-     </header>␍
-     <main id="main-content" class="px-4 py-8 sm:py-10 w-full max-w-6xl mx-auto">␍
-         <div class="app-page" x-data="{ showSubmitErrorModal: false, submitError: '', reportsLoading: false, reportsError: '' }"␍
-     @htmx:before-request="if ($event.detail.elt?.closest('[data-misprint-query]')) { reportsLoading = true; reportsError = '' }"␍
-     @htmx:after-request="if ($event.detail.elt?.closest('[data-misprint-query]')) { reportsLoading = false; if ($event.detail.successful) { const focusId = $event.detail.elt.closest('[data-misprint-clear]') ? 'misprint-query' : 'misprint-results'; requestAnimationFrame(() => document.getElementById(focusId)?.focus()) } }"␍
-     @htmx:response-error="if ($event.detail.elt?.closest('[data-misprint-query]')) { reportsLoading = false; reportsError = 'Could not load reports. Try again.' }"␍
-     @htmx:send-error="if ($event.detail.elt?.closest('[data-misprint-query]')) { reportsLoading = false; reportsError = 'Could not connect. Check your connection and try again.' }">␍
-     <div class="page-header">␍
-         <div>␍
-             <h2 data-i18n class="page-title">Misprints</h2>␍
-             <p data-i18n class="page-description">Printing errors, miscuts, and holo shifts reported by collectors. Entries and value estimates are community contributions.</p>␍
-         </div>␍
-         ␍
-     </div>␍
- ␍
-     <form data-i18n-attrs="aria-label" id="misprint-search" data-misprint-query method="get" action="/errors" hx-get="/errors" hx-target="#main-content"␍
-         hx-sync="#main-content:replace" hx-push-url="true"␍
-         class="card flex flex-wrap items-end gap-3 p-3" role="search" aria-label="Filter misprints">␍
-         <label class="relative min-w-0 basis-full grow sm:basis-48">␍
-             <span data-i18n class="sr-only">Search misprints</span>␍
-             <span class="material-symbols-outlined pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-xl text-zinc-500 dark:text-zinc-400">search</span>␍
-             <input data-i18n-attrs="placeholder" type="search" id="misprint-query" x-ref="misprintSearch" name="q" value="" maxlength="200"␍
-                 class="form-control pl-11" placeholder="Search all reports">␍
-         </label>␍
-         <label class="min-w-0 grow basis-40"><span data-i18n class="sr-only">Error type</span><select name="type" class="form-control">␍
-             <option data-i18n value="all" selected>All error types</option>␍
-             <option data-i18n value="miscut">Miscut</option>␍
-             <option data-i18n value="ink">Ink error</option>␍
-             <option data-i18n value="holo">Holo shift</option>␍
-         </select></label>␍
-         <button data-i18n type="submit" :disabled="reportsLoading" class="btn-primary grow sm:grow-0">Search</button>␍
-         ␍
-     </form>␍
- ␍
-     <p data-i18n x-show="reportsLoading" x-cloak role="status" aria-live="polite" class="text-sm text-zinc-600 dark:text-zinc-300">Loading reports…</p>␍
-     <p data-i18n x-show="reportsError" x-cloak x-text="reportsError" role="alert" class="rounded-xl border border-red-500/40 bg-red-950/70 p-3 text-sm text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-     <p id="misprint-results" tabindex="-1" class="text-sm text-zinc-600 dark:text-zinc-300"><span data-i18n>Showing</span> 0 <span data-i18n>reports</span>.</p>␍
- ␍
-     <div class="grid grid-cols-1 md:grid-cols-2 gap-4" :aria-busy="reportsLoading">␍
-         ␍
-         <div class="col-span-full py-1 sm:py-12">␍
-             <div class="empty-state" role="status" aria-live="polite">␍
-             <div class="empty-state-icon">␍
-                 <span class="material-symbols-outlined text-3xl">find_in_page</span>␍
-             </div>␍
-             ␍
-             <h3 data-i18n class="font-display text-xl font-bold text-zinc-100">Nothing documented yet</h3>␍
-             <p data-i18n class="mt-2 max-w-sm text-sm leading-6 text-zinc-600 dark:text-zinc-300">Share a printing error you have found. Your report will appear in the public community catalog.</p>␍
-             ␍
-             <a data-i18n href="/auth" class="btn-primary mt-6">Sign in to contribute</a>␍
-             ␍
-             ␍
-             </div>␍
-         </div>␍
-         ␍
-     </div>␍
- ␍
-     ␍
- ␍
-     ␍
- </div>␍
- ␍
-     </main>␍
-     <div x-data="{ toasts: [] }" x-cloak role="status" aria-live="polite" aria-atomic="true"␍
-         @notify.window="toasts.push({ id: Date.now(), msg: $event.detail.msg, type: $event.detail.type }); setTimeout(() => toasts.shift(), 3000)"␍
-         class="fixed top-4 inset-x-4 z-[100] flex flex-col items-center gap-2 pointer-events-none">␍
-         <template x-for="toast in toasts" :key="toast.id">␍
-             <div x-transition.duration.300ms class="card px-4 py-3 shadow-lg flex items-center gap-3 w-full max-w-sm"␍
-                 :class="toast.type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-                 <span class="material-symbols-outlined text-lg"␍
-                     :class="toast.type === 'error' ? 'text-red-500' : 'text-red-400'"␍
-                     x-text="toast.type === 'error' ? 'error' : 'check_circle'"></span>␍
-                 <p data-i18n class="text-sm font-semibold" x-text="toast.msg"></p>␍
-             </div>␍
-         </template>␍
-     </div>␍
- </body>␍
- ␍
- </html>␍
+ Not implemented
```

### 032-auth-portfolio-00000000-0000-4000-8000-0000000000c1-photo

Arguments: `GET /portfolio/00000000-0000-4000-8000-0000000000c1/photo`

at status (404→501)

status:

```diff
expected 404, got 501
```

at body, line 1, column 1, char 0: expected "⟨C⟩ard not found", got "⟨N⟩ot implemented"

body:

```diff
- Card not found
+ Not implemented
```

### 033-auth-portfolio-export

Arguments: `GET /portfolio/export`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header cache-control (missing key)

header cache-control:

```diff
- no-cache, no-store, must-revalidate
(missing)
```

at header content-disposition (missing key)

header content-disposition:

```diff
- attachment; filename="rcard-vault-2026-12-19.csv"
(missing)
```

at header content-type, line 1, column 6, char 5: expected "text/⟨c⟩sv; charset=utf-…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/csv; charset=utf-8
+ text/plain; charset=utf-8
```

at body, line 1, column 1, char 0: expected "⟨C⟩ard Name,Game,Se…", got "⟨N⟩ot implemented"

body:

```diff
- Card Name,Game,Set,Set Code,Collector Number,Condition,Grade,Grading Company,Custom Price,Market Price,Currency,Notes,Binder,Public,Added At
- Shanks,one_piece,Romance Dawn,,,LP,,,,230.00,EUR,,,No,[..]
- Umbreon VMAX,pokemon,Evolving Skies,,,NM,,,,600.00,EUR,<b>escape me</b>,Holo binder,Yes,[..]
+ Not implemented
```

### 034-auth-portfolio-editor-metadata

Arguments: `GET /portfolio/editor-metadata`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header cache-control (missing key)

header cache-control:

```diff
- no-store
(missing)
```

at header content-type, line 1, column 1, char 0: expected "⟨a⟩pplication/json", got "⟨t⟩ext/plain; chars…"

header content-type:

```diff
- application/json
+ text/plain; charset=utf-8
```

at body, line 1, column 1, char 0: expected "⟨{⟩\"currency\":\"EUR\"…", got "⟨N⟩ot implemented"

body:

```diff
- {"currency":"EUR","currency_symbol":"€","binders":[{"id":"[..]","name":"Holo binder"}]}
+ Not implemented
```

### 035-auth-api-price-card-id-swsh7-215

Arguments: `GET '/api/cards/price?id=swsh7-215'`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header cache-control (missing key)

header cache-control:

```diff
- no-store
(missing)
```

at header content-type, line 1, column 1, char 0: expected "⟨a⟩pplication/json", got "⟨t⟩ext/plain; chars…"

header content-type:

```diff
- application/json
+ text/plain; charset=utf-8
```

at body, line 1, column 1, char 0: expected "⟨{⟩\"cached\":false,\"…", got "⟨N⟩ot implemented"

body:

```diff
- {"cached":false,"currency":"EUR","eur":600,"id":"swsh7-215","price":600,"unavailable":false,"usd":650}
+ Not implemented
```

### 036-auth-api-price-card-id-missing

Arguments: `GET '/api/cards/price?id=missing'`

at status (404→501)

status:

```diff
expected 404, got 501
```

at body, line 1, column 1, char 0: expected "⟨C⟩ard not found", got "⟨N⟩ot implemented"

body:

```diff
- Card not found
+ Not implemented
```

### 037-auth-errors

Arguments: `GET /errors`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header cache-control (missing key)

header cache-control:

```diff
- no-cache
(missing)
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨N⟩ot implemented"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="utf-8">␍
-     <meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">␍
-     <title data-i18n>Rcard Misprint Encyclopedia</title>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/dialogs.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <meta name="theme-color" content="#050505">␍
-     <meta name="csrf-token" content="[..]">␍
- </head>␍
- ␍
- <body class="min-h-dvh overflow-x-hidden"␍
-     hx-headers='{"X-CSRF-Token": "[..]"}'>␍
-     <header class="app-header"␍
-         style="padding-top: env(safe-area-inset-top)">␍
-         <div class="flex items-center justify-between px-4 h-16 w-full max-w-6xl mx-auto">␍
-             <a href="/" class="flex items-center gap-2.5 min-h-11">␍
-                 <img src="/static/img/logo-128.webp?[..]" alt="" class="w-8 h-8">␍
-                 <span data-i18n class="text-lg font-extrabold tracking-tight text-zinc-900 dark:text-zinc-100">Rcard</span>␍
-             </a>␍
-             <a data-i18n href="/auth" class="btn-ghost -mr-2 text-sm">Sign in</a>␍
-         </div>␍
-     </header>␍
-     <main id="main-content" class="px-4 py-8 sm:py-10 w-full max-w-6xl mx-auto">␍
-         <div class="app-page" x-data="{ showSubmitErrorModal: false, submitError: '', reportsLoading: false, reportsError: '' }"␍
-     @htmx:before-request="if ($event.detail.elt?.closest('[data-misprint-query]')) { reportsLoading = true; reportsError = '' }"␍
-     @htmx:after-request="if ($event.detail.elt?.closest('[data-misprint-query]')) { reportsLoading = false; if ($event.detail.successful) { const focusId = $event.detail.elt.closest('[data-misprint-clear]') ? 'misprint-query' : 'misprint-results'; requestAnimationFrame(() => document.getElementById(focusId)?.focus()) } }"␍
-     @htmx:response-error="if ($event.detail.elt?.closest('[data-misprint-query]')) { reportsLoading = false; reportsError = 'Could not load reports. Try again.' }"␍
-     @htmx:send-error="if ($event.detail.elt?.closest('[data-misprint-query]')) { reportsLoading = false; reportsError = 'Could not connect. Check your connection and try again.' }">␍
-     <div class="page-header">␍
-         <div>␍
-             <h2 data-i18n class="page-title">Misprints</h2>␍
-             <p data-i18n class="page-description">Printing errors, miscuts, and holo shifts reported by collectors. Entries and value estimates are community contributions.</p>␍
-         </div>␍
-         ␍
-     </div>␍
- ␍
-     <form data-i18n-attrs="aria-label" id="misprint-search" data-misprint-query method="get" action="/errors" hx-get="/errors" hx-target="#main-content"␍
-         hx-sync="#main-content:replace" hx-push-url="true"␍
-         class="card flex flex-wrap items-end gap-3 p-3" role="search" aria-label="Filter misprints">␍
-         <label class="relative min-w-0 basis-full grow sm:basis-48">␍
-             <span data-i18n class="sr-only">Search misprints</span>␍
-             <span class="material-symbols-outlined pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-xl text-zinc-500 dark:text-zinc-400">search</span>␍
-             <input data-i18n-attrs="placeholder" type="search" id="misprint-query" x-ref="misprintSearch" name="q" value="" maxlength="200"␍
-                 class="form-control pl-11" placeholder="Search all reports">␍
-         </label>␍
-         <label class="min-w-0 grow basis-40"><span data-i18n class="sr-only">Error type</span><select name="type" class="form-control">␍
-             <option data-i18n value="all" selected>All error types</option>␍
-             <option data-i18n value="miscut">Miscut</option>␍
-             <option data-i18n value="ink">Ink error</option>␍
-             <option data-i18n value="holo">Holo shift</option>␍
-         </select></label>␍
-         <button data-i18n type="submit" :disabled="reportsLoading" class="btn-primary grow sm:grow-0">Search</button>␍
-         ␍
-     </form>␍
- ␍
-     <p data-i18n x-show="reportsLoading" x-cloak role="status" aria-live="polite" class="text-sm text-zinc-600 dark:text-zinc-300">Loading reports…</p>␍
-     <p data-i18n x-show="reportsError" x-cloak x-text="reportsError" role="alert" class="rounded-xl border border-red-500/40 bg-red-950/70 p-3 text-sm text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-     <p id="misprint-results" tabindex="-1" class="text-sm text-zinc-600 dark:text-zinc-300"><span data-i18n>Showing</span> 0 <span data-i18n>reports</span>.</p>␍
- ␍
-     <div class="grid grid-cols-1 md:grid-cols-2 gap-4" :aria-busy="reportsLoading">␍
-         ␍
-         <div class="col-span-full py-1 sm:py-12">␍
-             <div class="empty-state" role="status" aria-live="polite">␍
-             <div class="empty-state-icon">␍
-                 <span class="material-symbols-outlined text-3xl">find_in_page</span>␍
-             </div>␍
-             ␍
-             <h3 data-i18n class="font-display text-xl font-bold text-zinc-100">Nothing documented yet</h3>␍
-             <p data-i18n class="mt-2 max-w-sm text-sm leading-6 text-zinc-600 dark:text-zinc-300">Share a printing error you have found. Your report will appear in the public community catalog.</p>␍
-             ␍
-             <button data-i18n type="button" x-ref="submitErrorTrigger" class="btn-primary mt-6" @click="submitError = ''; showSubmitErrorModal = true; $nextTick(() => $refs.errorCardId.focus())"><span class="material-symbols-outlined" aria-hidden="true">add</span>Add the first report</button>␍
-             ␍
-             ␍
-             </div>␍
-         </div>␍
-         ␍
-     </div>␍
- ␍
-     ␍
- ␍
-     ␍
-     <div x-show="showSubmitErrorModal" x-cloak @keydown.escape.window="if (showSubmitErrorModal) { showSubmitErrorModal = false; $nextTick(() => $refs.submitErrorTrigger?.focus()) }"␍
-         class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm" role="dialog" aria-modal="true" aria-labelledby="submit-error-title">␍
-         <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 max-h-[90dvh] overflow-y-auto"␍
-             style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))"␍
-             @click.outside="showSubmitErrorModal = false; $nextTick(() => $refs.submitErrorTrigger?.focus())">␍
-             <div class="flex items-center justify-between">␍
-                 <div><h3 data-i18n id="submit-error-title" class="font-display text-xl font-bold text-zinc-100">Report a misprint</h3></div>␍
-                 <button data-i18n-attrs="aria-label" type="button" @click="showSubmitErrorModal = false; $nextTick(() => $refs.submitErrorTrigger?.focus())" aria-label="Close submission dialog"␍
-                     class="btn-ghost -mr-2 min-h-11 px-2">␍
-                     <span class="material-symbols-outlined text-lg">close</span>␍
-                 </button>␍
-             </div>␍
-             <form hx-post="/errors/submit" hx-swap="none" @htmx:before-request="submitError = ''"␍
-                 @htmx:after-request="if ($event.detail.successful) { showSubmitErrorModal = false; const reportsURL = window.location.pathname === '/errors' ? window.location.pathname + window.location.search : '/errors'; htmx.ajax('GET', reportsURL, { target: '#main-content', source: document.body }); $nextTick(() => $refs.submitErrorTrigger?.focus()) } else { submitError = $event.detail.xhr.responseText.trim() || 'Unable to submit misprint' }"␍
-                 class="mt-5 space-y-4">␍
-                 <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-                 <p data-i18n x-show="submitError" x-text="submitError" role="alert" aria-live="assertive"␍
-                     class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-                 <div>␍
-                     <label data-i18n for="error-card-id" class="label">Exact catalog ID</label>␍
-                     <input data-i18n-attrs="placeholder" id="error-card-id" x-ref="errorCardId" type="text" name="card_id" required placeholder="e.g. swsh4-19" aria-describedby="error-card-id-help" class="input">␍
-                     <p data-i18n id="error-card-id-help" class="mt-2 text-sm text-zinc-600 dark:text-zinc-300">Use the ID shown with your scan result. A card name alone will not identify its printing.</p>␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="error-type" class="label">Error type</label>␍
-                     <input data-i18n-attrs="placeholder" id="error-type" name="error_type" required placeholder="Miscut, ink error, holoshift…"␍
-                         class="input">␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="error-description" class="label">Description</label>␍
-                     <textarea data-i18n-attrs="placeholder" id="error-description" name="description" required rows="3" maxlength="800" placeholder="Describe what differs from a standard copy"␍
-                         class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="error-multiplier" class="label">Estimated market multiplier</label>␍
-                     <input id="error-multiplier" type="number" name="multiplier" value="1" min="0.01" max="100" step="0.01" required␍
-                         class="input">␍
-                 </div>␍
-                 <p data-i18n class="rounded-xl bg-amber-950/40 border border-amber-500/30 px-3 py-2 text-sm leading-6 text-amber-300"><strong data-i18n>This report becomes public immediately.</strong> Check the card ID, compare with a standard copy, and describe what differs. Reports are not reviewed before publication.</p>␍
-                 <button data-i18n type="submit" class="btn-primary w-full min-h-12 text-base">Publish report</button>␍
-             </form>␍
-         </div>␍
-     </div>␍
-     ␍
- </div>␍
- ␍
-     </main>␍
-     <div x-data="{ toasts: [] }" x-cloak role="status" aria-live="polite" aria-atomic="true"␍
-         @notify.window="toasts.push({ id: Date.now(), msg: $event.detail.msg, type: $event.detail.type }); setTimeout(() => toasts.shift(), 3000)"␍
-         class="fixed top-4 inset-x-4 z-[100] flex flex-col items-center gap-2 pointer-events-none">␍
-         <template x-for="toast in toasts" :key="toast.id">␍
-             <div x-transition.duration.300ms class="card px-4 py-3 shadow-lg flex items-center gap-3 w-full max-w-sm"␍
-                 :class="toast.type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-                 <span class="material-symbols-outlined text-lg"␍
-                     :class="toast.type === 'error' ? 'text-red-500' : 'text-red-400'"␍
-                     x-text="toast.type === 'error' ? 'error' : 'check_circle'"></span>␍
-                 <p data-i18n class="text-sm font-semibold" x-text="toast.msg"></p>␍
-             </div>␍
-         </template>␍
-     </div>␍
- </body>␍
- ␍
- </html>␍
+ Not implemented
```

### 042-binder-create

Arguments: `POST /binders/create`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header cache-control (missing key)

header cache-control:

```diff
- no-cache
(missing)
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at body, line 1, column 1, char 0: expected "⟨<⟩div class=\"app-p…", got "⟨N⟩ot implemented"

body:

```diff
- <div class="app-page" x-data="{␍
-     showNewBinderModal: false,␍
-     createError: '',␍
-     sortBinders(mode) {␍
-         const cards = [...this.$refs.binderGrid.querySelectorAll('[data-binder-card]')];␍
-         cards.sort((a, b) => mode === 'count'␍
-             ? Number(b.dataset.count) - Number(a.dataset.count)␍
-             : a.dataset.name.localeCompare(b.dataset.name));␍
-         cards.forEach(card => this.$refs.binderGrid.appendChild(card));␍
-     }␍
- }" x-init="$nextTick(() => sortBinders('name'))">␍
-     ␍
-     <div class="page-header">␍
-         <div>␍
-             <h2 data-i18n class="page-title">Binders</h2>␍
-             <p data-i18n class="page-description">Group your cards by set, collection, deck, or any system that works for you.</p>␍
-         </div>␍
-         ␍
-         <button data-i18n type="button" x-ref="newBinderTrigger" @click="createError = ''; showNewBinderModal = true; $nextTick(() => $refs.binderName.focus())"␍
-                 class="btn-primary w-full sm:w-auto">␍
-             <span class="material-symbols-outlined text-[20px]">book</span>␍
-             New binder␍
-         </button>␍
-         ␍
-     </div>␍
- ␍
-     ␍
-     ␍
-     <div class="binder-sort-row">␍
-         <p class="text-sm font-semibold text-zinc-600 dark:text-zinc-300">2 <span data-i18n>binders</span></p>␍
-         <label data-i18n class="binder-sort text-xs font-bold text-zinc-600 dark:text-zinc-300">Sort␍
-             <select data-i18n-attrs="aria-label" class="form-control min-h-11 min-w-0 flex-1 py-0 pr-9" @change="sortBinders($event.target.value)" aria-label="Sort binders">␍
-                 <option data-i18n value="name">Name</option><option data-i18n value="count">Most cards</option>␍
-             </select>␍
-         </label>␍
-     </div>␍
-     ␍
-     <div x-ref="binderGrid" class="grid grid-cols-1 gap-3 sm:grid-cols-2">␍
-         ␍
-         <button type="button" hx-get="/binders/[..]" hx-target="#main-content"␍
-              hx-push-url="/?view=binders&amp;binder=[..]"␍
-              data-binder-card data-name="New binder" data-count="0"␍
-              class="card group flex min-h-28 w-full items-center gap-4 overflow-hidden p-4 text-left transition hover:border-red-500/50 hover:shadow-[0_0_16px_rgba(239,68,68,0.2)]">␍
- ␍
-             ␍
-             <div class="flex size-14 shrink-0 items-center justify-center rounded-2xl bg-red-950/50 border border-red-500/30 text-red-400 shadow-[0_0_10px_rgba(239,68,68,0.2)] transition-transform group-hover:scale-105">␍
-                 <span class="material-symbols-outlined text-2xl">auto_stories</span>␍
-             </div>␍
-             <div class="min-w-0 flex-1">␍
-                 <h3 class="truncate text-base font-bold text-zinc-100 transition-colors group-hover:text-red-400 font-mono">New binder</h3>␍
-                 <p class="mt-1 line-clamp-2 text-xs leading-5 text-zinc-600 dark:text-zinc-300">d</p>␍
-                 <span class="status-badge mt-2 border-red-500/30 bg-red-950/40 text-red-300">0 <span data-i18n>cards</span></span>␍
-             </div>␍
-             <span class="material-symbols-outlined flex size-11 shrink-0 items-center justify-center rounded-xl bg-[#121216] border border-red-500/20 text-red-400 transition group-hover:bg-red-600 group-hover:shadow-[0_0_12px_rgba(239,68,68,0.5)] group-hover:text-white">arrow_forward</span>␍
-         </button>␍
-         ␍
-         <button type="button" hx-get="/binders/[..]" hx-target="#main-content"␍
-              hx-push-url="/?view=binders&amp;binder=[..]"␍
-              data-binder-card data-name="Holo binder" data-count="1"␍
-              class="card group flex min-h-28 w-full items-center gap-4 overflow-hidden p-4 text-left transition hover:border-red-500/50 hover:shadow-[0_0_16px_rgba(239,68,68,0.2)]">␍
- ␍
-             ␍
-             <div class="flex size-14 shrink-0 items-center justify-center rounded-2xl bg-red-950/50 border border-red-500/30 text-red-400 shadow-[0_0_10px_rgba(239,68,68,0.2)] transition-transform group-hover:scale-105">␍
-                 <span class="material-symbols-outlined text-2xl">auto_stories</span>␍
-             </div>␍
-             <div class="min-w-0 flex-1">␍
-                 <h3 class="truncate text-base font-bold text-zinc-100 transition-colors group-hover:text-red-400 font-mono">Holo binder</h3>␍
-                 <p class="mt-1 line-clamp-2 text-xs leading-5 text-zinc-600 dark:text-zinc-300">Shiny things</p>␍
-                 <span class="status-badge mt-2 border-red-500/30 bg-red-950/40 text-red-300">1 <span data-i18n>card</span></span>␍
-             </div>␍
-             <span class="material-symbols-outlined flex size-11 shrink-0 items-center justify-center rounded-xl bg-[#121216] border border-red-500/20 text-red-400 transition group-hover:bg-red-600 group-hover:shadow-[0_0_12px_rgba(239,68,68,0.5)] group-hover:text-white">arrow_forward</span>␍
-         </button>␍
-         ␍
-     </div>␍
- ␍
-     ␍
-     <div x-show="showNewBinderModal" role="dialog" aria-modal="true" aria-labelledby="new-binder-title"␍
-          @keydown.escape.window="if (showNewBinderModal) { showNewBinderModal = false; $nextTick(() => $refs.newBinderTrigger?.focus()) }"␍
-          x-transition:enter="transition ease-out duration-300"␍
-          x-transition:enter-start="opacity-0 translate-y-10"␍
-          x-transition:enter-end="opacity-100 translate-y-0"␍
-          class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm"␍
-          x-cloak>␍
-          <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 space-y-4 max-h-[90dvh] overflow-y-auto"␍
-               style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))" @click.away="showNewBinderModal = false; $nextTick(() => $refs.newBinderTrigger?.focus())">␍
-             <div class="flex justify-between items-center">␍
-                  <h3 data-i18n id="new-binder-title" class="font-display text-xl font-bold text-zinc-100">New binder</h3>␍
-                  <button data-i18n-attrs="aria-label" type="button" aria-label="Close new binder dialog" @click="showNewBinderModal = false; $nextTick(() => $refs.newBinderTrigger?.focus())" class="btn-ghost min-h-11 px-2.5 -mr-2 -mt-1">␍
-                     <span class="material-symbols-outlined">close</span>␍
-                 </button>␍
-             </div>␍
- ␍
-             <form hx-post="/binders/create" hx-target="#main-content"␍
-                 @htmx:before-request="createError = ''"␍
-                 @htmx:after-request="if ($event.detail.successful) { showNewBinderModal = false; $nextTick(() => $refs.newBinderTrigger?.focus()) } else { createError = $event.detail.xhr.responseText.trim() || 'Unable to create binder' }"␍
-                 class="space-y-4">␍
-                 <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-                 <p data-i18n x-show="createError" x-text="createError" role="alert" aria-live="assertive"␍
-                     class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
- ␍
-                 <div>␍
-                     <label data-i18n for="new-binder-name" class="label">Binder name</label>␍
-                     <input data-i18n-attrs="placeholder" id="new-binder-name" x-ref="binderName" type="text" name="name" required maxlength="80" placeholder="e.g. Base Set master set"␍
-                            class="input">␍
-                 </div>␍
- ␍
-                 <div>␍
-                     <label data-i18n for="new-binder-description" class="label">Description <span data-i18n class="normal-case tracking-normal text-zinc-400 dark:text-zinc-300">(optional)</span></label>␍
-                     <textarea data-i18n-attrs="placeholder" id="new-binder-description" name="description" maxlength="240" placeholder="What belongs in this binder?" rows="3"␍
-                               class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
- ␍
-                 <button data-i18n type="submit" class="btn-primary w-full min-h-12 text-base">␍
-                     <span class="material-symbols-outlined text-[20px]">bookmark_add</span>␍
-                     Create binder␍
-                 </button>␍
-             </form>␍
-         </div>␍
-     </div>␍
- </div>␍
+ Not implemented
```

at effects (lines missing), line 5, length 373 expected, 348 got

effects:

```diff
  ⋮
  users|admin@example.test|t|0|Novice Collector||f|USD|0
  users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
  portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
  wantlist|swsh45-19|99.50|want "quotes" & amp
  ⋮
```

### 043-binders-after-create

Arguments: `GET /binders`

at effects (lines missing), line 5, length 373 expected, 348 got

effects:

```diff
  ⋮
  users|admin@example.test|t|0|Novice Collector||f|USD|0
  users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
  portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
  wantlist|swsh45-19|99.50|want "quotes" & amp
  ⋮
```

### 043b-binders-view-after

Arguments: `GET '/?view=binders'`

at effects (lines missing), line 5, length 373 expected, 348 got

effects:

```diff
  ⋮
  users|admin@example.test|t|0|Novice Collector||f|USD|0
  users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
  portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
  wantlist|swsh45-19|99.50|want "quotes" & amp
  ⋮
```

### 044-wantlist-add

Arguments: `POST /wantlist/add`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header cache-control (missing key)

header cache-control:

```diff
- no-cache
(missing)
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header hx-trigger (missing key)

header hx-trigger:

```diff
- {"notify": {"msg": "Identify Success: Grail added to Hunt", "type": "success"}}
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩div class=\"app-p…", got "⟨N⟩ot implemented"

body:

```diff
- <div class="app-page" x-data="{ showAddGrailModal: false, addError: '', mutationError: '' }">␍
-     ␍
-     <div class="page-header">␍
-         <div>␍
-             <h2 data-i18n class="page-title">Grails</h2>␍
-             <p data-i18n class="page-description">Track the cards you’re hunting and see when market prices meet your target.</p>␍
-         </div>␍
-         ␍
-         <button data-i18n type="button" x-ref="addGrailTrigger" @click="addError = ''; showAddGrailModal = true; $nextTick(() => $refs.grailCardId.focus())"␍
-             class="btn-primary w-full sm:w-auto">␍
-             <span class="material-symbols-outlined text-[20px]">add_circle</span>␍
-             Add grail␍
-         </button>␍
-         ␍
-     </div>␍
-     <p data-i18n x-show="mutationError" x-text="mutationError" role="alert" aria-live="assertive"␍
-         class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
- ␍
-     ␍
-     <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">␍
-         ␍
-         ␍
-         ␍
-         <article class="card flex flex-col p-4 sm:p-5">␍
-             <div class="card-summary">␍
-                 ␍
-                 <div␍
-                     class="card-summary-image aspect-[3/4] rounded-xl overflow-hidden bg-[#0a0a0c] border border-red-500/20">␍
-                     <img src="https://images.pokemontcg.io/swsh45/19_hires.png" alt="Charizard VMAX" class="w-full h-full object-contain" loading="lazy">␍
-                 </div>␍
- ␍
-                 ␍
-                 <div class="card-summary-body flex flex-col justify-between py-0.5">␍
-                     <div>␍
-                         <p class="text-zinc-600 dark:text-zinc-300 text-xs font-medium mb-1">Shining Fates␍
-                         </p>␍
-                         <h3 class="text-base font-bold text-zinc-100">␍
-                             Charizard VMAX</h3>␍
-                     </div>␍
- ␍
-                     <div class="space-y-2 mt-3">␍
-                         <div class="flex flex-col">␍
-                             <span data-i18n class="text-xs text-zinc-600 dark:text-zinc-300 font-medium">Your target</span>␍
-                             <span class="text-xl font-bold text-red-400 font-mono tracking-tight">€99.50</span>␍
-                         </div>␍
-                         <div class="flex flex-wrap gap-x-2 items-center justify-between text-xs">␍
-                             <span data-i18n class="text-zinc-600 dark:text-zinc-300 font-medium">Market price</span>␍
-                             <span class="text-zinc-100 font-mono font-semibold">␍
-                                 ␍
-                                 €␍
-                                 110.00␍
-                                 ␍
-                                 ␍
-                             </span>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-             ␍
-             <div class="mt-4">␍
-                 <div class="flex justify-between items-center mb-1.5">␍
-                     <span data-i18n class="text-xs font-medium text-zinc-600 dark:text-zinc-300">Market / target</span>␍
-                     <span class="text-xs font-semibold text-red-400 font-mono">111%</span>␍
-                 </div>␍
-                 <div class="h-2 w-full bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                     <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full transition-all duration-700"␍
-                         x-init="$el.style.width = Math.min(110.55276381909547, 100) + '%'"></div>␍
-                 </div>␍
-             </div>␍
-             ␍
-             <details class="mt-4 border-t border-red-500/25 pt-3">␍
-                 <summary data-i18n class="flex min-h-11 cursor-pointer items-center justify-between text-sm font-bold text-zinc-700 dark:text-zinc-200">Edit target and notes<span class="material-symbols-outlined">expand_more</span></summary>␍
-             <form hx-post="/wantlist/edit" hx-target="#main-content" @htmx:before-request="mutationError = ''"␍
-                 @htmx:after-request="if (!$event.detail.successful) mutationError = $event.detail.xhr.responseText.trim() || 'Unable to update grail'"␍
-                 class="grid grid-cols-2 gap-2 pt-3">␍
-                 <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-                 <input type="hidden" name="item_id" value="[..]">␍
-                 <label data-i18n class="block text-xs font-medium text-zinc-600 dark:text-zinc-300">Target␍
-                     <input type="number" name="target_price" min="0" step="0.01" value="99.5" required␍
-                         class="input mt-1">␍
-                 </label>␍
-                 <label data-i18n class="block text-xs font-medium text-zinc-600 dark:text-zinc-300">Notes␍
-                     <input type="text" name="notes" value="want &#34;quotes&#34; &amp; amp"␍
-                         class="input mt-1">␍
-                 </label>␍
-                 <button data-i18n type="submit" class="btn-primary">Save</button>␍
-                 <button data-i18n type="button" hx-post="/wantlist/delete" hx-target="#main-content" data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your wantlist?"␍
-                     @htmx:before-request="mutationError = ''"␍
-                     @htmx:after-request="if (!$event.detail.successful) mutationError = $event.detail.xhr.responseText.trim() || 'Unable to remove grail'"␍
-                     hx-vals='{"item_id":"[..]"}' class="btn-danger">Remove</button>␍
-             </form>␍
-             </details>␍
-         </article>␍
-         ␍
-         ␍
-         ␍
-         <article class="card flex flex-col p-4 sm:p-5">␍
-             <div class="card-summary">␍
-                 ␍
-                 <div␍
-                     class="card-summary-image aspect-[3/4] rounded-xl overflow-hidden bg-[#0a0a0c] border border-red-500/20">␍
-                     <img src="https://example.com/op01-016.png" alt="Nami" class="w-full h-full object-contain" loading="lazy">␍
-                 </div>␍
- ␍
-                 ␍
-                 <div class="card-summary-body flex flex-col justify-between py-0.5">␍
-                     <div>␍
-                         <p class="text-zinc-600 dark:text-zinc-300 text-xs font-medium mb-1">Romance Dawn␍
-                         </p>␍
-                         <h3 class="text-base font-bold text-zinc-100">␍
-                             Nami</h3>␍
-                     </div>␍
- ␍
-                     <div class="space-y-2 mt-3">␍
-                         <div class="flex flex-col">␍
-                             <span data-i18n class="text-xs text-zinc-600 dark:text-zinc-300 font-medium">Your target</span>␍
-                             <span class="text-xl font-bold text-red-400 font-mono tracking-tight">€12.50</span>␍
-                         </div>␍
-                         <div class="flex flex-wrap gap-x-2 items-center justify-between text-xs">␍
-                             <span data-i18n class="text-zinc-600 dark:text-zinc-300 font-medium">Market price</span>␍
-                             <span class="text-zinc-100 font-mono font-semibold">␍
-                                 ␍
-                                 €␍
-                                 14.00␍
-                                 ␍
-                                 ␍
-                             </span>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-             ␍
-             <div class="mt-4">␍
-                 <div class="flex justify-between items-center mb-1.5">␍
-                     <span data-i18n class="text-xs font-medium text-zinc-600 dark:text-zinc-300">Market / target</span>␍
-                     <span class="text-xs font-semibold text-red-400 font-mono">112%</span>␍
-                 </div>␍
-                 <div class="h-2 w-full bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                     <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full transition-all duration-700"␍
-                         x-init="$el.style.width = Math.min(112.00000000000001, 100) + '%'"></div>␍
-                 </div>␍
-             </div>␍
-             ␍
-             <details class="mt-4 border-t border-red-500/25 pt-3">␍
-                 <summary data-i18n class="flex min-h-11 cursor-pointer items-center justify-between text-sm font-bold text-zinc-700 dark:text-zinc-200">Edit target and notes<span class="material-symbols-outlined">expand_more</span></summary>␍
-             <form hx-post="/wantlist/edit" hx-target="#main-content" @htmx:before-request="mutationError = ''"␍
-                 @htmx:after-request="if (!$event.detail.successful) mutationError = $event.detail.xhr.responseText.trim() || 'Unable to update grail'"␍
-                 class="grid grid-cols-2 gap-2 pt-3">␍
-                 <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-                 <input type="hidden" name="item_id" value="[..]">␍
-                 <label data-i18n class="block text-xs font-medium text-zinc-600 dark:text-zinc-300">Target␍
-                     <input type="number" name="target_price" min="0" step="0.01" value="12.5" required␍
-                         class="input mt-1">␍
-                 </label>␍
-                 <label data-i18n class="block text-xs font-medium text-zinc-600 dark:text-zinc-300">Notes␍
-                     <input type="text" name="notes" value="n"␍
-                         class="input mt-1">␍
-                 </label>␍
-                 <button data-i18n type="submit" class="btn-primary">Save</button>␍
-                 <button data-i18n type="button" hx-post="/wantlist/delete" hx-target="#main-content" data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your wantlist?"␍
-                     @htmx:before-request="mutationError = ''"␍
-                     @htmx:after-request="if (!$event.detail.successful) mutationError = $event.detail.xhr.responseText.trim() || 'Unable to remove grail'"␍
-                     hx-vals='{"item_id":"[..]"}' class="btn-danger">Remove</button>␍
-             </form>␍
-             </details>␍
-         </article>␍
-         ␍
-     </div>␍
- ␍
-     ␍
-     <div x-show="showAddGrailModal" x-transition:enter="transition ease-out duration-300"␍
-         role="dialog" aria-modal="true" aria-labelledby="add-grail-title"␍
-         @keydown.escape.window="if (showAddGrailModal) { showAddGrailModal = false; $nextTick(() => $refs.addGrailTrigger?.focus()) }"␍
-         x-transition:enter-start="opacity-0 translate-y-10"␍
-         x-transition:enter-end="opacity-100 translate-y-0"␍
-         class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm"␍
-         x-cloak>␍
-         <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 space-y-4 max-h-[90dvh] overflow-y-auto"␍
-             style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))"␍
-             @click.away="showAddGrailModal = false; $nextTick(() => $refs.addGrailTrigger?.focus())">␍
-             <div class="flex justify-between items-center">␍
-                 <h3 data-i18n id="add-grail-title" class="font-display text-xl font-bold text-zinc-100">Add a grail</h3>␍
-                 <button data-i18n-attrs="aria-label" type="button" aria-label="Close add grail dialog" @click="showAddGrailModal = false; $nextTick(() => $refs.addGrailTrigger?.focus())"␍
-                     class="btn-ghost min-h-11 px-2 -mr-2">␍
-                     <span class="material-symbols-outlined">close</span>␍
-                 </button>␍
-             </div>␍
- ␍
-             <form hx-post="/wantlist/add" hx-target="#main-content" @htmx:before-request="addError = ''"␍
-                 @htmx:after-request="if ($event.detail.successful) { showAddGrailModal = false; $nextTick(() => $refs.addGrailTrigger?.focus()) } else { addError = $event.detail.xhr.responseText.trim() || 'Unable to add grail' }"␍
-                 class="space-y-4">␍
-                 <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-                 <p data-i18n x-show="addError" x-text="addError" role="alert" aria-live="assertive"␍
-                     class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
- ␍
-                 <div>␍
-                     <label data-i18n for="grail-card-id" class="label">Catalog card ID</label>␍
-                     <input data-i18n-attrs="placeholder" id="grail-card-id" x-ref="grailCardId" type="text" name="card_id" required placeholder="e.g. swsh4-19"␍
-                         class="input">␍
-                     <p data-i18n class="mt-1.5 text-xs text-zinc-500 dark:text-zinc-400">Use the ID shown after scanning or in the card catalog.</p>␍
-                 </div>␍
- ␍
-                 <div>␍
-                     <label data-i18n for="grail-target-price" class="label">Target acquisition price (€)</label>␍
-                     <div class="relative">␍
-                         <span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-red-400 font-mono font-semibold pointer-events-none">€</span>␍
-                         <input id="grail-target-price" type="number" min="0" step="0.01" inputmode="decimal" name="target_price" required placeholder="0.00"␍
-                             class="input pl-9 font-semibold">␍
-                     </div>␍
-                 </div>␍
- ␍
-                 <div>␍
-                     <label data-i18n for="grail-notes" class="label">Notes</label>␍
-                     <textarea data-i18n-attrs="placeholder" id="grail-notes" name="notes" placeholder="Condition, seller, or priority..." rows="3"␍
-                         class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
- ␍
-                 <button data-i18n type="submit" class="btn-primary w-full min-h-12 text-base">␍
-                     <span class="material-symbols-outlined text-[20px]">target</span>␍
-                     Start tracking␍
-                 </button>␍
-             </form>␍
-         </div>␍
-     </div>␍
- </div>␍
+ Not implemented
```

at effects (lines missing), line 5, length 399 expected, 348 got

effects:

```diff
  ⋮
  users|admin@example.test|t|0|Novice Collector||f|USD|0
  users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
  portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
  wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 045-wantlist-edit

Arguments: `POST /wantlist/edit`

at status (400→501)

status:

```diff
expected 400, got 501
```

at body, line 1, column 1, char 0: expected "⟨i⟩tem_id is requir…", got "⟨N⟩ot implemented"

body:

```diff
- item_id is required
+ Not implemented
```

at effects (lines missing), line 5, length 399 expected, 348 got

effects:

```diff
  ⋮
  users|admin@example.test|t|0|Novice Collector||f|USD|0
  users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
  portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
  wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 045b-wantlist-edit-ok

Arguments: `POST /wantlist/edit`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header cache-control (missing key)

header cache-control:

```diff
- no-cache
(missing)
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header hx-trigger (missing key)

header hx-trigger:

```diff
- {"notify": {"msg": "Wantlist item updated", "type": "success"}}
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩div class=\"app-p…", got "⟨N⟩ot implemented"

body:

```diff
- <div class="app-page" x-data="{ showAddGrailModal: false, addError: '', mutationError: '' }">␍
-     ␍
-     <div class="page-header">␍
-         <div>␍
-             <h2 data-i18n class="page-title">Grails</h2>␍
-             <p data-i18n class="page-description">Track the cards you’re hunting and see when market prices meet your target.</p>␍
-         </div>␍
-         ␍
-         <button data-i18n type="button" x-ref="addGrailTrigger" @click="addError = ''; showAddGrailModal = true; $nextTick(() => $refs.grailCardId.focus())"␍
-             class="btn-primary w-full sm:w-auto">␍
-             <span class="material-symbols-outlined text-[20px]">add_circle</span>␍
-             Add grail␍
-         </button>␍
-         ␍
-     </div>␍
-     <p data-i18n x-show="mutationError" x-text="mutationError" role="alert" aria-live="assertive"␍
-         class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
- ␍
-     ␍
-     <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">␍
-         ␍
-         ␍
-         ␍
-         <article class="card flex flex-col p-4 sm:p-5">␍
-             <div class="card-summary">␍
-                 ␍
-                 <div␍
-                     class="card-summary-image aspect-[3/4] rounded-xl overflow-hidden bg-[#0a0a0c] border border-red-500/20">␍
-                     <img src="https://example.com/op01-016.png" alt="Nami" class="w-full h-full object-contain" loading="lazy">␍
-                 </div>␍
- ␍
-                 ␍
-                 <div class="card-summary-body flex flex-col justify-between py-0.5">␍
-                     <div>␍
-                         <p class="text-zinc-600 dark:text-zinc-300 text-xs font-medium mb-1">Romance Dawn␍
-                         </p>␍
-                         <h3 class="text-base font-bold text-zinc-100">␍
-                             Nami</h3>␍
-                     </div>␍
- ␍
-                     <div class="space-y-2 mt-3">␍
-                         <div class="flex flex-col">␍
-                             <span data-i18n class="text-xs text-zinc-600 dark:text-zinc-300 font-medium">Your target</span>␍
-                             <span class="text-xl font-bold text-red-400 font-mono tracking-tight">€12.50</span>␍
-                         </div>␍
-                         <div class="flex flex-wrap gap-x-2 items-center justify-between text-xs">␍
-                             <span data-i18n class="text-zinc-600 dark:text-zinc-300 font-medium">Market price</span>␍
-                             <span class="text-zinc-100 font-mono font-semibold">␍
-                                 ␍
-                                 €␍
-                                 14.00␍
-                                 ␍
-                                 ␍
-                             </span>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-             ␍
-             <div class="mt-4">␍
-                 <div class="flex justify-between items-center mb-1.5">␍
-                     <span data-i18n class="text-xs font-medium text-zinc-600 dark:text-zinc-300">Market / target</span>␍
-                     <span class="text-xs font-semibold text-red-400 font-mono">112%</span>␍
-                 </div>␍
-                 <div class="h-2 w-full bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                     <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full transition-all duration-700"␍
-                         x-init="$el.style.width = Math.min(112.00000000000001, 100) + '%'"></div>␍
-                 </div>␍
-             </div>␍
-             ␍
-             <details class="mt-4 border-t border-red-500/25 pt-3">␍
-                 <summary data-i18n class="flex min-h-11 cursor-pointer items-center justify-between text-sm font-bold text-zinc-700 dark:text-zinc-200">Edit target and notes<span class="material-symbols-outlined">expand_more</span></summary>␍
-             <form hx-post="/wantlist/edit" hx-target="#main-content" @htmx:before-request="mutationError = ''"␍
-                 @htmx:after-request="if (!$event.detail.successful) mutationError = $event.detail.xhr.responseText.trim() || 'Unable to update grail'"␍
-                 class="grid grid-cols-2 gap-2 pt-3">␍
-                 <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-                 <input type="hidden" name="item_id" value="[..]">␍
-                 <label data-i18n class="block text-xs font-medium text-zinc-600 dark:text-zinc-300">Target␍
-                     <input type="number" name="target_price" min="0" step="0.01" value="12.5" required␍
-                         class="input mt-1">␍
-                 </label>␍
-                 <label data-i18n class="block text-xs font-medium text-zinc-600 dark:text-zinc-300">Notes␍
-                     <input type="text" name="notes" value="n"␍
-                         class="input mt-1">␍
-                 </label>␍
-                 <button data-i18n type="submit" class="btn-primary">Save</button>␍
-                 <button data-i18n type="button" hx-post="/wantlist/delete" hx-target="#main-content" data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your wantlist?"␍
-                     @htmx:before-request="mutationError = ''"␍
-                     @htmx:after-request="if (!$event.detail.successful) mutationError = $event.detail.xhr.responseText.trim() || 'Unable to remove grail'"␍
-                     hx-vals='{"item_id":"[..]"}' class="btn-danger">Remove</button>␍
-             </form>␍
-             </details>␍
-         </article>␍
-         ␍
-         ␍
-         ␍
-         <article class="card flex flex-col p-4 sm:p-5">␍
-             <div class="card-summary">␍
-                 ␍
-                 <div␍
-                     class="card-summary-image aspect-[3/4] rounded-xl overflow-hidden bg-[#0a0a0c] border border-red-500/20">␍
-                     <img src="https://images.pokemontcg.io/swsh45/19_hires.png" alt="Charizard VMAX" class="w-full h-full object-contain" loading="lazy">␍
-                 </div>␍
- ␍
-                 ␍
-                 <div class="card-summary-body flex flex-col justify-between py-0.5">␍
-                     <div>␍
-                         <p class="text-zinc-600 dark:text-zinc-300 text-xs font-medium mb-1">Shining Fates␍
-                         </p>␍
-                         <h3 class="text-base font-bold text-zinc-100">␍
-                             Charizard VMAX</h3>␍
-                     </div>␍
- ␍
-                     <div class="space-y-2 mt-3">␍
-                         <div class="flex flex-col">␍
-                             <span data-i18n class="text-xs text-zinc-600 dark:text-zinc-300 font-medium">Your target</span>␍
-                             <span class="text-xl font-bold text-red-400 font-mono tracking-tight">€80.00</span>␍
-                         </div>␍
-                         <div class="flex flex-wrap gap-x-2 items-center justify-between text-xs">␍
-                             <span data-i18n class="text-zinc-600 dark:text-zinc-300 font-medium">Market price</span>␍
-                             <span class="text-zinc-100 font-mono font-semibold">␍
-                                 ␍
-                                 €␍
-                                 110.00␍
-                                 ␍
-                                 ␍
-                             </span>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-             ␍
-             <div class="mt-4">␍
-                 <div class="flex justify-between items-center mb-1.5">␍
-                     <span data-i18n class="text-xs font-medium text-zinc-600 dark:text-zinc-300">Market / target</span>␍
-                     <span class="text-xs font-semibold text-red-400 font-mono">138%</span>␍
-                 </div>␍
-                 <div class="h-2 w-full bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                     <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full transition-all duration-700"␍
-                         x-init="$el.style.width = Math.min(137.5, 100) + '%'"></div>␍
-                 </div>␍
-             </div>␍
-             ␍
-             <details class="mt-4 border-t border-red-500/25 pt-3">␍
-                 <summary data-i18n class="flex min-h-11 cursor-pointer items-center justify-between text-sm font-bold text-zinc-700 dark:text-zinc-200">Edit target and notes<span class="material-symbols-outlined">expand_more</span></summary>␍
-             <form hx-post="/wantlist/edit" hx-target="#main-content" @htmx:before-request="mutationError = ''"␍
-                 @htmx:after-request="if (!$event.detail.successful) mutationError = $event.detail.xhr.responseText.trim() || 'Unable to update grail'"␍
-                 class="grid grid-cols-2 gap-2 pt-3">␍
-                 <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-                 <input type="hidden" name="item_id" value="[..]">␍
-                 <label data-i18n class="block text-xs font-medium text-zinc-600 dark:text-zinc-300">Target␍
-                     <input type="number" name="target_price" min="0" step="0.01" value="80" required␍
-                         class="input mt-1">␍
-                 </label>␍
-                 <label data-i18n class="block text-xs font-medium text-zinc-600 dark:text-zinc-300">Notes␍
-                     <input type="text" name="notes" value="edited"␍
-                         class="input mt-1">␍
-                 </label>␍
-                 <button data-i18n type="submit" class="btn-primary">Save</button>␍
-                 <button data-i18n type="button" hx-post="/wantlist/delete" hx-target="#main-content" data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your wantlist?"␍
-                     @htmx:before-request="mutationError = ''"␍
-                     @htmx:after-request="if (!$event.detail.successful) mutationError = $event.detail.xhr.responseText.trim() || 'Unable to remove grail'"␍
-                     hx-vals='{"item_id":"[..]"}' class="btn-danger">Remove</button>␍
-             </form>␍
-             </details>␍
-         </article>␍
-         ␍
-     </div>␍
- ␍
-     ␍
-     <div x-show="showAddGrailModal" x-transition:enter="transition ease-out duration-300"␍
-         role="dialog" aria-modal="true" aria-labelledby="add-grail-title"␍
-         @keydown.escape.window="if (showAddGrailModal) { showAddGrailModal = false; $nextTick(() => $refs.addGrailTrigger?.focus()) }"␍
-         x-transition:enter-start="opacity-0 translate-y-10"␍
-         x-transition:enter-end="opacity-100 translate-y-0"␍
-         class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm"␍
-         x-cloak>␍
-         <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 space-y-4 max-h-[90dvh] overflow-y-auto"␍
-             style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))"␍
-             @click.away="showAddGrailModal = false; $nextTick(() => $refs.addGrailTrigger?.focus())">␍
-             <div class="flex justify-between items-center">␍
-                 <h3 data-i18n id="add-grail-title" class="font-display text-xl font-bold text-zinc-100">Add a grail</h3>␍
-                 <button data-i18n-attrs="aria-label" type="button" aria-label="Close add grail dialog" @click="showAddGrailModal = false; $nextTick(() => $refs.addGrailTrigger?.focus())"␍
-                     class="btn-ghost min-h-11 px-2 -mr-2">␍
-                     <span class="material-symbols-outlined">close</span>␍
-                 </button>␍
-             </div>␍
- ␍
-             <form hx-post="/wantlist/add" hx-target="#main-content" @htmx:before-request="addError = ''"␍
-                 @htmx:after-request="if ($event.detail.successful) { showAddGrailModal = false; $nextTick(() => $refs.addGrailTrigger?.focus()) } else { addError = $event.detail.xhr.responseText.trim() || 'Unable to add grail' }"␍
-                 class="space-y-4">␍
-                 <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-                 <p data-i18n x-show="addError" x-text="addError" role="alert" aria-live="assertive"␍
-                     class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
- ␍
-                 <div>␍
-                     <label data-i18n for="grail-card-id" class="label">Catalog card ID</label>␍
-                     <input data-i18n-attrs="placeholder" id="grail-card-id" x-ref="grailCardId" type="text" name="card_id" required placeholder="e.g. swsh4-19"␍
-                         class="input">␍
-                     <p data-i18n class="mt-1.5 text-xs text-zinc-500 dark:text-zinc-400">Use the ID shown after scanning or in the card catalog.</p>␍
-                 </div>␍
- ␍
-                 <div>␍
-                     <label data-i18n for="grail-target-price" class="label">Target acquisition price (€)</label>␍
-                     <div class="relative">␍
-                         <span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-red-400 font-mono font-semibold pointer-events-none">€</span>␍
-                         <input id="grail-target-price" type="number" min="0" step="0.01" inputmode="decimal" name="target_price" required placeholder="0.00"␍
-                             class="input pl-9 font-semibold">␍
-                     </div>␍
-                 </div>␍
- ␍
-                 <div>␍
-                     <label data-i18n for="grail-notes" class="label">Notes</label>␍
-                     <textarea data-i18n-attrs="placeholder" id="grail-notes" name="notes" placeholder="Condition, seller, or priority..." rows="3"␍
-                         class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
- ␍
-                 <button data-i18n type="submit" class="btn-primary w-full min-h-12 text-base">␍
-                     <span class="material-symbols-outlined text-[20px]">target</span>␍
-                     Start tracking␍
-                 </button>␍
-             </form>␍
-         </div>␍
-     </div>␍
- </div>␍
+ Not implemented
```

at effects (lines missing), line 5, length 386 expected, 348 got

effects:

```diff
  ⋮
  users|admin@example.test|t|0|Novice Collector||f|USD|0
  users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
  portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
+ wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 046-wantlist-after

Arguments: `GET /wantlist`

at effects (lines missing), line 5, length 386 expected, 348 got

effects:

```diff
  ⋮
  users|admin@example.test|t|0|Novice Collector||f|USD|0
  users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
  portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
+ wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 046b-wantlist-view-after

Arguments: `GET '/?view=wantlist'`

at effects (lines missing), line 5, length 386 expected, 348 got

effects:

```diff
  ⋮
  users|admin@example.test|t|0|Novice Collector||f|USD|0
  users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
  portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
+ wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 047-portfolio-add

Arguments: `POST /portfolio/add`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header hx-trigger (missing key)

header hx-trigger:

```diff
- {"notify": {"msg": "Asset Secured: Card added to Vault (+100 XP)", "type": "success"}}
(missing)
```

at header content-type (extra key)

header content-type:

```diff
the original did not send it, the build sent `text/plain; charset=utf-8`
```

at body (lines added), line 1, length 0 expected, 16 got

body:

```diff
+ Not implemented
```

at effects, line 3, column 30, char 87: expected "…@example.test|t|⟨2⟩70|Novice Collec…", got "…@example.test|t|⟨1⟩20|Novice Collec…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|270|Novice Collector|harness-vault|t|EUR|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
  portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
+ wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 048-portfolio-edit

Arguments: `POST /portfolio/edit`

at status (400→501)

status:

```diff
expected 400, got 501
```

at body, line 1, column 1, char 0: expected "⟨i⟩tem_id is requir…", got "⟨N⟩ot implemented"

body:

```diff
- item_id is required
+ Not implemented
```

at effects, line 3, column 30, char 87: expected "…@example.test|t|⟨2⟩70|Novice Collec…", got "…@example.test|t|⟨1⟩20|Novice Collec…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|270|Novice Collector|harness-vault|t|EUR|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
  portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
+ wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 048b-portfolio-edit-ok

Arguments: `POST /portfolio/edit`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header hx-trigger (missing key)

header hx-trigger:

```diff
- {"notify":{"msg":"Card details saved","type":"success"}}
(missing)
```

at body, line 1, column 1, char 0: expected "⟨I⟩tem updated succ…", got "⟨N⟩ot implemented"

body:

```diff
- Item updated successfully!
+ Not implemented
(trailing newline: expected false, got true)
```

at effects, line 3, column 30, char 87: expected "…@example.test|t|⟨2⟩70|Novice Collec…", got "…@example.test|t|⟨1⟩20|Novice Collec…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|270|Novice Collector|harness-vault|t|EUR|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|f
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
+ wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 049-portfolio-binder

Arguments: `POST /portfolio/binder`

at status (400→501)

status:

```diff
expected 400, got 501
```

at body, line 1, column 1, char 0: expected "⟨i⟩tem_id is requir…", got "⟨N⟩ot implemented"

body:

```diff
- item_id is required
+ Not implemented
```

at effects, line 3, column 30, char 87: expected "…@example.test|t|⟨2⟩70|Novice Collec…", got "…@example.test|t|⟨1⟩20|Novice Collec…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|270|Novice Collector|harness-vault|t|EUR|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|f
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
+ wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 049b-portfolio-binder-ok

Arguments: `POST /portfolio/binder`

at status (204→501)

status:

```diff
expected 204, got 501
```

at header hx-trigger (missing key)

header hx-trigger:

```diff
- {"notify":{"msg":"Card moved to selected archive","type":"success"}}
(missing)
```

at header content-type (extra key)

header content-type:

```diff
the original did not send it, the build sent `text/plain; charset=utf-8`
```

at body (lines added), line 1, length 0 expected, 16 got

body:

```diff
+ Not implemented
```

at effects, line 3, column 30, char 87: expected "…@example.test|t|⟨2⟩70|Novice Collec…", got "…@example.test|t|⟨1⟩20|Novice Collec…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|270|Novice Collector|harness-vault|t|EUR|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
+ wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 050-portfolio-visibility

Arguments: `POST /portfolio/toggle-visibility`

at status (400→501)

status:

```diff
expected 400, got 501
```

at body, line 1, column 1, char 0: expected "⟨i⟩tem_id is requir…", got "⟨N⟩ot implemented"

body:

```diff
- item_id is required
+ Not implemented
```

at effects, line 3, column 30, char 87: expected "…@example.test|t|⟨2⟩70|Novice Collec…", got "…@example.test|t|⟨1⟩20|Novice Collec…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|270|Novice Collector|harness-vault|t|EUR|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
+ wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 050b-portfolio-visibility-ok

Arguments: `POST /portfolio/toggle-visibility`

at status (200→501)

status:

```diff
expected 200, got 501
```

at body (lines added), line 1, length 0 expected, 16 got

body:

```diff
+ Not implemented
```

at effects, line 3, column 30, char 87: expected "…@example.test|t|⟨2⟩70|Novice Collec…", got "…@example.test|t|⟨1⟩20|Novice Collec…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|270|Novice Collector|harness-vault|t|EUR|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
+ wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 051-dashboard-after

Arguments: `GET /dashboard`

at effects, line 3, column 30, char 87: expected "…@example.test|t|⟨2⟩70|Novice Collec…", got "…@example.test|t|⟨1⟩20|Novice Collec…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|270|Novice Collector|harness-vault|t|EUR|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
+ wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 051b-home-after

Arguments: `GET '/?view=home'`

at body, line 115, column 56, char 6650: expected "….style.width = '⟨5⟩4%'\"></div>\r", got "….style.width = '⟨2⟩4%'\"></div>\r"

body:

```diff
  ⋮
                      <span class="text-xs font-semibold uppercase tracking-wider text-red-400 font-mono">Novice Collector</span>␍
                      <div class="w-24 h-1.5 bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
                          <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full"␍
-                             x-init="$el.style.width = '54%'"></div>␍
+                             x-init="$el.style.width = '24%'"></div>␍
                      </div>␍
                  </div>␍
                  ␍
  ⋮
```

at effects, line 3, column 30, char 87: expected "…@example.test|t|⟨2⟩70|Novice Collec…", got "…@example.test|t|⟨1⟩20|Novice Collec…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|270|Novice Collector|harness-vault|t|EUR|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
+ wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 052-public-profile

Arguments: `POST /settings/public-profile`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header cache-control (missing key)

header cache-control:

```diff
- no-cache
(missing)
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header hx-trigger (missing key)

header hx-trigger:

```diff
- {"notify": {"msg": "Public profile updated", "type": "success"}}
(missing)
```

at body, line 1, column 1, char 0: expected "⟨\r⟩", got "⟨N⟩ot implemented"

body:

```diff
- ␍
- ␍
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="UTF-8">␍
-     <meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">␍
-     <title data-i18n>Settings | Rcard</title>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
- </head>␍
- ␍
- <body class="min-h-dvh text-zinc-900 dark:text-zinc-100 overflow-x-hidden">␍
-     <div class="w-full max-w-3xl mx-auto px-4 py-6 space-y-6"␍
-         style="padding-top: max(1.5rem, env(safe-area-inset-top)); padding-bottom: max(1.5rem, env(safe-area-inset-bottom))">␍
-         ␍
-         <header class="flex items-center gap-2">␍
-             <a data-i18n-attrs="aria-label" href="/" class="btn-ghost -ml-2 min-h-11 px-2" aria-label="Back to vault">␍
-                 <span class="material-symbols-outlined">arrow_back</span>␍
-             </a>␍
-             <h1 data-i18n class="text-lg font-bold text-zinc-900 dark:text-zinc-100">Rcard</h1>␍
-         </header>␍
- ␍
-         ␍
- <div id="settings-content" class="app-page max-w-3xl">␍
-     <div class="page-header">␍
-         <div><h2 data-i18n class="page-title">Settings</h2><p data-i18n class="page-description">Manage your display preferences, sharing, and account.</p></div>␍
-     </div>␍
-     <div class="card p-5 sm:p-6">␍
-         <h3 data-i18n class="text-lg font-bold text-zinc-100 mb-2">Appearance</h3>␍
-         <p data-i18n id="theme-description" class="text-sm text-zinc-500 dark:text-zinc-400 mb-4 leading-relaxed">Follow your device’s appearance or choose a theme. Your selection is saved in this browser.</p>␍
-         <label data-i18n for="theme-select" class="label">Theme</label>␍
-         <select id="theme-select" data-theme-select class="input" aria-describedby="theme-description">␍
-             <option data-i18n value="system" selected>System</option>␍
-             <option data-i18n value="light">Light</option>␍
-             <option data-i18n value="dark">Dark</option>␍
-         </select>␍
-     </div>␍
-     <div class="card p-5 sm:p-6">␍
-         <h3 data-i18n class="text-lg font-bold text-zinc-100 mb-2">Language</h3>␍
-         <p data-i18n id="language-description" class="text-sm text-zinc-500 dark:text-zinc-400 mb-4 leading-relaxed">Choose the app language. Card names and your own content stay unchanged.</p>␍
-         <label data-i18n for="language-select" class="label">App language</label>␍
-         <select id="language-select" data-language-select class="input" aria-describedby="language-description">␍
-             <option value="de" lang="de" selected>Deutsch</option>␍
-             <option value="en" lang="en">English</option>␍
-         </select>␍
-     </div>␍
-     <div class="card p-5 sm:p-6">␍
-         <h3 data-i18n class="text-lg font-bold text-zinc-100 mb-2">Display currency</h3>␍
-         <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mb-6 leading-relaxed">Select your primary currency for market valuations and price display. This affects all portfolios and binders.</p>␍
- ␍
-         <form hx-post="/settings" hx-target="#settings-content" hx-swap="outerHTML" class="space-y-4">␍
-             <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-             <div class="currency-options">␍
-                 <label class="relative cursor-pointer group">␍
-                     <input type="radio" name="currency" value="EUR" class="peer sr-only" checked>␍
-                     <div class="p-4 rounded-xl border border-red-500/25 bg-[#0a0a0c]/85 transition-colors group-hover:border-red-500/50 group-hover:bg-red-950/20 peer-checked:border-red-500 peer-checked:bg-red-950/50 peer-checked:shadow-[0_0_12px_rgba(239,68,68,0.25)] peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-red-500">␍
-                         <div class="currency-option-content">␍
-                             <span class="text-2xl font-bold text-red-400 font-mono">€</span>␍
-                             <div>␍
-                                 <p data-i18n class="text-sm font-bold text-zinc-100">Euro</p>␍
-                                 <p data-i18n class="text-xs text-zinc-400 dark:text-zinc-300">Default</p>␍
-                             </div>␍
-                         </div>␍
-                     </div>␍
-                 </label>␍
- ␍
-                 <label class="relative cursor-pointer group">␍
-                     <input type="radio" name="currency" value="USD" class="peer sr-only" >␍
-                     <div class="p-4 rounded-xl border border-red-500/25 bg-[#0a0a0c]/85 transition-colors group-hover:border-red-500/50 group-hover:bg-red-950/20 peer-checked:border-red-500 peer-checked:bg-red-950/50 peer-checked:shadow-[0_0_12px_rgba(239,68,68,0.25)] peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-red-500">␍
-                         <div class="currency-option-content">␍
-                             <span class="text-2xl font-bold text-zinc-400">$</span>␍
-                             <div>␍
-                                 <p data-i18n class="text-sm font-bold text-zinc-100">US Dollar</p>␍
-                                 <p data-i18n class="text-xs text-zinc-400 dark:text-zinc-300">International</p>␍
-                             </div>␍
-                         </div>␍
-                     </div>␍
-                 </label>␍
-             </div>␍
- ␍
-             <button data-i18n type="submit" class="btn-primary w-full min-h-12 text-base">␍
-                 Save currency␍
-             </button>␍
-         </form>␍
-     </div>␍
- ␍
-     <div class="card p-5 sm:p-6">␍
-         <h3 data-i18n class="text-lg font-bold text-zinc-100 mb-2">Public vault</h3>␍
-         <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mb-4">Share only portfolio cards you explicitly mark public.</p>␍
-         <form hx-post="/settings/public-profile" hx-target="#settings-content" hx-swap="outerHTML" class="space-y-4">␍
-             <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-             <label data-i18n class="flex items-center gap-2.5 min-h-11 text-sm font-semibold text-zinc-700 dark:text-zinc-200 cursor-pointer">␍
-                 <input type="checkbox" name="is_public_profile" value="true" ␍
-                     class="w-5 h-5 accent-red-600">␍
-                 Enable public profile␍
-             </label>␍
-             ␍
-             <button data-i18n type="submit" class="btn-secondary w-full">Save sharing settings</button>␍
-         </form>␍
-     </div>␍
- ␍
-     <div class="card p-5 sm:p-6">␍
-         <h3 data-i18n class="text-lg font-bold text-zinc-100 mb-2">Account</h3>␍
-         <p class="text-sm text-zinc-500 dark:text-zinc-400 mb-4 break-words"><span data-i18n>Signed in as</span> harness@example.test</p>␍
-         <form hx-post="/settings/change-password" hx-swap="none" class="space-y-4"␍
-             hx-on::response-error="this.querySelector('[role=alert]').textContent = event.detail.xhr.responseText">␍
-             <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-             <div>␍
-                 <label data-i18n for="current-password" class="label">Current password</label>␍
-                 <input id="current-password" type="password" name="current_password" autocomplete="current-password" required␍
-                     class="input">␍
-             </div>␍
-             <div>␍
-                 <label data-i18n for="new-password" class="label">New password</label>␍
-                 <input id="new-password" type="password" name="new_password" autocomplete="new-password" minlength="12" required␍
-                     class="input">␍
-             </div>␍
-             <div>␍
-                 <label data-i18n for="confirm-password" class="label">Confirm new password</label>␍
-                 <input id="confirm-password" type="password" name="confirm_password" autocomplete="new-password" required␍
-                     class="input">␍
-             </div>␍
-             <p data-i18n role="alert" aria-live="assertive" class="empty:hidden rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-             <button data-i18n type="submit" class="btn-secondary w-full">␍
-                 Change password␍
-             </button>␍
-         </form>␍
-     </div>␍
- ␍
-     <div class="card p-5 sm:p-6">␍
-         <h3 data-i18n class="text-lg font-bold text-zinc-100 mb-2">Delete account</h3>␍
-         <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mb-4">This permanently removes your account, collection, wantlist and photos. It cannot be undone.</p>␍
-         <form hx-post="/settings/delete-account" hx-swap="none" class="space-y-4"␍
-             data-i18n-attrs="hx-confirm" hx-confirm="Delete your account and all of its data?"␍
-             hx-on::response-error="this.querySelector('[role=alert]').textContent = event.detail.xhr.responseText">␍
-             <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-             <div>␍
-                 <label data-i18n for="delete-password" class="label">Current password</label>␍
-                 <input id="delete-password" type="password" name="current_password" autocomplete="current-password" required␍
-                     class="input">␍
-             </div>␍
-             <p data-i18n role="alert" aria-live="assertive" class="empty:hidden rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-             <button data-i18n type="submit" class="btn-danger w-full">␍
-                 Delete account␍
-             </button>␍
-         </form>␍
-     </div>␍
- </div>␍
- ␍
-     </div>␍
- ␍
-     ␍
-     <div x-data="{ toasts: [] }" x-cloak role="status" aria-live="polite" aria-atomic="true"␍
-          @notify.window="toasts.push({ id: Date.now(), msg: $event.detail.msg, type: $event.detail.type }); setTimeout(() => toasts.shift(), 3000)"␍
-          class="fixed top-4 inset-x-4 z-[100] flex flex-col items-center gap-2 pointer-events-none">␍
-         <template x-for="toast in toasts" :key="toast.id">␍
-             <div x-transition.duration.300ms class="card px-4 py-3 shadow-lg flex items-center gap-3 border-l-4 w-full max-w-sm"␍
-                 :class="toast.type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-                 <span class="material-symbols-outlined text-lg"␍
-                     :class="toast.type === 'error' ? 'text-red-600 dark:text-red-300' : 'text-red-400 font-mono'"␍
-                     x-text="toast.type === 'error' ? 'error' : 'check_circle'"></span>␍
-                 <p data-i18n class="text-sm font-semibold" x-text="toast.msg"></p>␍
-             </div>␍
-         </template>␍
-     </div>␍
- </body>␍
- ␍
- </html>␍
+ Not implemented
```

at effects, line 3, column 30, char 87: expected "…@example.test|t|⟨2⟩70|Novice Collec…", got "…@example.test|t|⟨1⟩20|Novice Collec…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|270|Novice Collector||f|EUR|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
+ wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 053-settings-currency

Arguments: `POST /settings`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header cache-control (missing key)

header cache-control:

```diff
- no-cache
(missing)
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header hx-trigger (missing key)

header hx-trigger:

```diff
- {"notify": {"msg": "Settings Updated", "type": "success"}}
(missing)
```

at body, line 1, column 1, char 0: expected "⟨\r⟩", got "⟨N⟩ot implemented"

body:

```diff
- ␍
- ␍
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="UTF-8">␍
-     <meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">␍
-     <title data-i18n>Settings | Rcard</title>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
- </head>␍
- ␍
- <body class="min-h-dvh text-zinc-900 dark:text-zinc-100 overflow-x-hidden">␍
-     <div class="w-full max-w-3xl mx-auto px-4 py-6 space-y-6"␍
-         style="padding-top: max(1.5rem, env(safe-area-inset-top)); padding-bottom: max(1.5rem, env(safe-area-inset-bottom))">␍
-         ␍
-         <header class="flex items-center gap-2">␍
-             <a data-i18n-attrs="aria-label" href="/" class="btn-ghost -ml-2 min-h-11 px-2" aria-label="Back to vault">␍
-                 <span class="material-symbols-outlined">arrow_back</span>␍
-             </a>␍
-             <h1 data-i18n class="text-lg font-bold text-zinc-900 dark:text-zinc-100">Rcard</h1>␍
-         </header>␍
- ␍
-         ␍
- <div id="settings-content" class="app-page max-w-3xl">␍
-     <div class="page-header">␍
-         <div><h2 data-i18n class="page-title">Settings</h2><p data-i18n class="page-description">Manage your display preferences, sharing, and account.</p></div>␍
-     </div>␍
-     <div class="card p-5 sm:p-6">␍
-         <h3 data-i18n class="text-lg font-bold text-zinc-100 mb-2">Appearance</h3>␍
-         <p data-i18n id="theme-description" class="text-sm text-zinc-500 dark:text-zinc-400 mb-4 leading-relaxed">Follow your device’s appearance or choose a theme. Your selection is saved in this browser.</p>␍
-         <label data-i18n for="theme-select" class="label">Theme</label>␍
-         <select id="theme-select" data-theme-select class="input" aria-describedby="theme-description">␍
-             <option data-i18n value="system" selected>System</option>␍
-             <option data-i18n value="light">Light</option>␍
-             <option data-i18n value="dark">Dark</option>␍
-         </select>␍
-     </div>␍
-     <div class="card p-5 sm:p-6">␍
-         <h3 data-i18n class="text-lg font-bold text-zinc-100 mb-2">Language</h3>␍
-         <p data-i18n id="language-description" class="text-sm text-zinc-500 dark:text-zinc-400 mb-4 leading-relaxed">Choose the app language. Card names and your own content stay unchanged.</p>␍
-         <label data-i18n for="language-select" class="label">App language</label>␍
-         <select id="language-select" data-language-select class="input" aria-describedby="language-description">␍
-             <option value="de" lang="de" selected>Deutsch</option>␍
-             <option value="en" lang="en">English</option>␍
-         </select>␍
-     </div>␍
-     <div class="card p-5 sm:p-6">␍
-         <h3 data-i18n class="text-lg font-bold text-zinc-100 mb-2">Display currency</h3>␍
-         <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mb-6 leading-relaxed">Select your primary currency for market valuations and price display. This affects all portfolios and binders.</p>␍
- ␍
-         <form hx-post="/settings" hx-target="#settings-content" hx-swap="outerHTML" class="space-y-4">␍
-             <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-             <div class="currency-options">␍
-                 <label class="relative cursor-pointer group">␍
-                     <input type="radio" name="currency" value="EUR" class="peer sr-only" >␍
-                     <div class="p-4 rounded-xl border border-red-500/25 bg-[#0a0a0c]/85 transition-colors group-hover:border-red-500/50 group-hover:bg-red-950/20 peer-checked:border-red-500 peer-checked:bg-red-950/50 peer-checked:shadow-[0_0_12px_rgba(239,68,68,0.25)] peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-red-500">␍
-                         <div class="currency-option-content">␍
-                             <span class="text-2xl font-bold text-zinc-400">€</span>␍
-                             <div>␍
-                                 <p data-i18n class="text-sm font-bold text-zinc-100">Euro</p>␍
-                                 <p data-i18n class="text-xs text-zinc-400 dark:text-zinc-300">Default</p>␍
-                             </div>␍
-                         </div>␍
-                     </div>␍
-                 </label>␍
- ␍
-                 <label class="relative cursor-pointer group">␍
-                     <input type="radio" name="currency" value="USD" class="peer sr-only" checked>␍
-                     <div class="p-4 rounded-xl border border-red-500/25 bg-[#0a0a0c]/85 transition-colors group-hover:border-red-500/50 group-hover:bg-red-950/20 peer-checked:border-red-500 peer-checked:bg-red-950/50 peer-checked:shadow-[0_0_12px_rgba(239,68,68,0.25)] peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-red-500">␍
-                         <div class="currency-option-content">␍
-                             <span class="text-2xl font-bold text-red-400 font-mono">$</span>␍
-                             <div>␍
-                                 <p data-i18n class="text-sm font-bold text-zinc-100">US Dollar</p>␍
-                                 <p data-i18n class="text-xs text-zinc-400 dark:text-zinc-300">International</p>␍
-                             </div>␍
-                         </div>␍
-                     </div>␍
-                 </label>␍
-             </div>␍
- ␍
-             <button data-i18n type="submit" class="btn-primary w-full min-h-12 text-base">␍
-                 Save currency␍
-             </button>␍
-         </form>␍
-     </div>␍
- ␍
-     <div class="card p-5 sm:p-6">␍
-         <h3 data-i18n class="text-lg font-bold text-zinc-100 mb-2">Public vault</h3>␍
-         <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mb-4">Share only portfolio cards you explicitly mark public.</p>␍
-         <form hx-post="/settings/public-profile" hx-target="#settings-content" hx-swap="outerHTML" class="space-y-4">␍
-             <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-             <label data-i18n class="flex items-center gap-2.5 min-h-11 text-sm font-semibold text-zinc-700 dark:text-zinc-200 cursor-pointer">␍
-                 <input type="checkbox" name="is_public_profile" value="true" ␍
-                     class="w-5 h-5 accent-red-600">␍
-                 Enable public profile␍
-             </label>␍
-             ␍
-             <button data-i18n type="submit" class="btn-secondary w-full">Save sharing settings</button>␍
-         </form>␍
-     </div>␍
- ␍
-     <div class="card p-5 sm:p-6">␍
-         <h3 data-i18n class="text-lg font-bold text-zinc-100 mb-2">Account</h3>␍
-         <p class="text-sm text-zinc-500 dark:text-zinc-400 mb-4 break-words"><span data-i18n>Signed in as</span> harness@example.test</p>␍
-         <form hx-post="/settings/change-password" hx-swap="none" class="space-y-4"␍
-             hx-on::response-error="this.querySelector('[role=alert]').textContent = event.detail.xhr.responseText">␍
-             <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-             <div>␍
-                 <label data-i18n for="current-password" class="label">Current password</label>␍
-                 <input id="current-password" type="password" name="current_password" autocomplete="current-password" required␍
-                     class="input">␍
-             </div>␍
-             <div>␍
-                 <label data-i18n for="new-password" class="label">New password</label>␍
-                 <input id="new-password" type="password" name="new_password" autocomplete="new-password" minlength="12" required␍
-                     class="input">␍
-             </div>␍
-             <div>␍
-                 <label data-i18n for="confirm-password" class="label">Confirm new password</label>␍
-                 <input id="confirm-password" type="password" name="confirm_password" autocomplete="new-password" required␍
-                     class="input">␍
-             </div>␍
-             <p data-i18n role="alert" aria-live="assertive" class="empty:hidden rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-             <button data-i18n type="submit" class="btn-secondary w-full">␍
-                 Change password␍
-             </button>␍
-         </form>␍
-     </div>␍
- ␍
-     <div class="card p-5 sm:p-6">␍
-         <h3 data-i18n class="text-lg font-bold text-zinc-100 mb-2">Delete account</h3>␍
-         <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mb-4">This permanently removes your account, collection, wantlist and photos. It cannot be undone.</p>␍
-         <form hx-post="/settings/delete-account" hx-swap="none" class="space-y-4"␍
-             data-i18n-attrs="hx-confirm" hx-confirm="Delete your account and all of its data?"␍
-             hx-on::response-error="this.querySelector('[role=alert]').textContent = event.detail.xhr.responseText">␍
-             <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-             <div>␍
-                 <label data-i18n for="delete-password" class="label">Current password</label>␍
-                 <input id="delete-password" type="password" name="current_password" autocomplete="current-password" required␍
-                     class="input">␍
-             </div>␍
-             <p data-i18n role="alert" aria-live="assertive" class="empty:hidden rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-             <button data-i18n type="submit" class="btn-danger w-full">␍
-                 Delete account␍
-             </button>␍
-         </form>␍
-     </div>␍
- </div>␍
- ␍
-     </div>␍
- ␍
-     ␍
-     <div x-data="{ toasts: [] }" x-cloak role="status" aria-live="polite" aria-atomic="true"␍
-          @notify.window="toasts.push({ id: Date.now(), msg: $event.detail.msg, type: $event.detail.type }); setTimeout(() => toasts.shift(), 3000)"␍
-          class="fixed top-4 inset-x-4 z-[100] flex flex-col items-center gap-2 pointer-events-none">␍
-         <template x-for="toast in toasts" :key="toast.id">␍
-             <div x-transition.duration.300ms class="card px-4 py-3 shadow-lg flex items-center gap-3 border-l-4 w-full max-w-sm"␍
-                 :class="toast.type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-                 <span class="material-symbols-outlined text-lg"␍
-                     :class="toast.type === 'error' ? 'text-red-600 dark:text-red-300' : 'text-red-400 font-mono'"␍
-                     x-text="toast.type === 'error' ? 'error' : 'check_circle'"></span>␍
-                 <p data-i18n class="text-sm font-semibold" x-text="toast.msg"></p>␍
-             </div>␍
-         </template>␍
-     </div>␍
- </body>␍
- ␍
- </html>␍
+ Not implemented
```

at effects, line 3, column 30, char 87: expected "…@example.test|t|⟨2⟩70|Novice Collec…", got "…@example.test|t|⟨1⟩20|Novice Collec…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|270|Novice Collector||f|USD|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
+ wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 054-heartbeat

Arguments: `POST /api/gamification/heartbeat`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header content-type, line 1, column 1, char 0: expected "⟨a⟩pplication/json", got "⟨t⟩ext/plain; chars…"

header content-type:

```diff
- application/json
+ text/plain; charset=utf-8
```

at body, line 1, column 1, char 0: expected "⟨{⟩\"rank\":\"Novice C…", got "⟨N⟩ot implemented"

body:

```diff
- {"rank":"Novice Collector","xp":271}
+ Not implemented
```

at effects, line 3, column 30, char 87: expected "…@example.test|t|⟨2⟩71|Novice Collec…", got "…@example.test|t|⟨1⟩20|Novice Collec…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|271|Novice Collector||f|USD|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
+ wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 055-errors-submit

Arguments: `POST /errors/submit`

at status (400→501)

status:

```diff
expected 400, got 501
```

at body, line 1, column 1, char 0: expected "⟨c⟩ard_id, error_ty…", got "⟨N⟩ot implemented"

body:

```diff
- card_id, error_type and description are required
+ Not implemented
```

at effects, line 3, column 30, char 87: expected "…@example.test|t|⟨2⟩71|Novice Collec…", got "…@example.test|t|⟨1⟩20|Novice Collec…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|271|Novice Collector||f|USD|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
+ wantlist|swsh45-19|99.50|want "quotes" & amp
  error_cards|0
```

### 055b-errors-submit-ok

Arguments: `POST /errors/submit`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header hx-trigger (missing key)

header hx-trigger:

```diff
- {"notify":{"msg":"Misprint published","type":"success"}}
(missing)
```

at header content-type (extra key)

header content-type:

```diff
the original did not send it, the build sent `text/plain; charset=utf-8`
```

at body (lines added), line 1, length 0 expected, 16 got

body:

```diff
+ Not implemented
```

at effects, line 3, column 30, char 87: expected "…@example.test|t|⟨2⟩71|Novice Collec…", got "…@example.test|t|⟨1⟩20|Novice Collec…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|271|Novice Collector||f|USD|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
- error_cards|1
+ wantlist|swsh45-19|99.50|want "quotes" & amp
+ error_cards|0
```

### 056-portfolio-delete

Arguments: `POST /portfolio/delete`

at status (400→501)

status:

```diff
expected 400, got 501
```

at body, line 1, column 1, char 0: expected "⟨i⟩tem_id is requir…", got "⟨N⟩ot implemented"

body:

```diff
- item_id is required
+ Not implemented
```

at effects, line 3, column 30, char 87: expected "…@example.test|t|⟨2⟩71|Novice Collec…", got "…@example.test|t|⟨1⟩20|Novice Collec…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|271|Novice Collector||f|USD|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
  portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
- error_cards|1
+ wantlist|swsh45-19|99.50|want "quotes" & amp
+ error_cards|0
```

### 056b-portfolio-delete-ok

Arguments: `POST /portfolio/delete`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header hx-trigger (missing key)

header hx-trigger:

```diff
- {"notify":{"msg":"Card removed from vault","type":"success"}}
(missing)
```

at body, line 1, column 1, char 0: expected "⟨I⟩tem deleted succ…", got "⟨N⟩ot implemented"

body:

```diff
- Item deleted successfully!
+ Not implemented
(trailing newline: expected false, got true)
```

at effects, line 3, column 31, char 88: expected "…example.test|t|1⟨7⟩1|Novice Collect…", got "…example.test|t|1⟨2⟩0|Novice Collect…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|171|Novice Collector||f|USD|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
- error_cards|1
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
+ portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
+ wantlist|swsh45-19|99.50|want "quotes" & amp
+ error_cards|0
```

### 056c-portfolio-delete-foreign

Arguments: `POST /portfolio/delete`

at status (404→501)

status:

```diff
expected 404, got 501
```

at body, line 1, column 1, char 0: expected "⟨P⟩ortfolio item no…", got "⟨N⟩ot implemented"

body:

```diff
- Portfolio item not found
+ Not implemented
```

at effects, line 3, column 31, char 88: expected "…example.test|t|1⟨7⟩1|Novice Collect…", got "…example.test|t|1⟨2⟩0|Novice Collect…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|171|Novice Collector||f|USD|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
- error_cards|1
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
+ portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
+ wantlist|swsh45-19|99.50|want "quotes" & amp
+ error_cards|0
```

### 057-wantlist-delete

Arguments: `POST /wantlist/delete`

at status (400→501)

status:

```diff
expected 400, got 501
```

at body, line 1, column 1, char 0: expected "⟨i⟩tem_id is requir…", got "⟨N⟩ot implemented"

body:

```diff
- item_id is required
+ Not implemented
```

at effects, line 3, column 31, char 88: expected "…example.test|t|1⟨7⟩1|Novice Collect…", got "…example.test|t|1⟨2⟩0|Novice Collect…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|171|Novice Collector||f|USD|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
- wantlist|op01-016|12.50|n
- wantlist|swsh45-19|80.00|edited
- error_cards|1
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
+ portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
+ wantlist|swsh45-19|99.50|want "quotes" & amp
+ error_cards|0
```

### 057b-wantlist-delete-ok

Arguments: `POST /wantlist/delete`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header cache-control (missing key)

header cache-control:

```diff
- no-cache
(missing)
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header hx-trigger (missing key)

header hx-trigger:

```diff
- {"notify": {"msg": "Wantlist item removed", "type": "success"}}
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩div class=\"app-p…", got "⟨N⟩ot implemented"

body:

```diff
- <div class="app-page" x-data="{ showAddGrailModal: false, addError: '', mutationError: '' }">␍
-     ␍
-     <div class="page-header">␍
-         <div>␍
-             <h2 data-i18n class="page-title">Grails</h2>␍
-             <p data-i18n class="page-description">Track the cards you’re hunting and see when market prices meet your target.</p>␍
-         </div>␍
-         ␍
-         <button data-i18n type="button" x-ref="addGrailTrigger" @click="addError = ''; showAddGrailModal = true; $nextTick(() => $refs.grailCardId.focus())"␍
-             class="btn-primary w-full sm:w-auto">␍
-             <span class="material-symbols-outlined text-[20px]">add_circle</span>␍
-             Add grail␍
-         </button>␍
-         ␍
-     </div>␍
-     <p data-i18n x-show="mutationError" x-text="mutationError" role="alert" aria-live="assertive"␍
-         class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
- ␍
-     ␍
-     <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">␍
-         ␍
-         ␍
-         ␍
-         <article class="card flex flex-col p-4 sm:p-5">␍
-             <div class="card-summary">␍
-                 ␍
-                 <div␍
-                     class="card-summary-image aspect-[3/4] rounded-xl overflow-hidden bg-[#0a0a0c] border border-red-500/20">␍
-                     <img src="https://example.com/op01-016.png" alt="Nami" class="w-full h-full object-contain" loading="lazy">␍
-                 </div>␍
- ␍
-                 ␍
-                 <div class="card-summary-body flex flex-col justify-between py-0.5">␍
-                     <div>␍
-                         <p class="text-zinc-600 dark:text-zinc-300 text-xs font-medium mb-1">Romance Dawn␍
-                         </p>␍
-                         <h3 class="text-base font-bold text-zinc-100">␍
-                             Nami</h3>␍
-                     </div>␍
- ␍
-                     <div class="space-y-2 mt-3">␍
-                         <div class="flex flex-col">␍
-                             <span data-i18n class="text-xs text-zinc-600 dark:text-zinc-300 font-medium">Your target</span>␍
-                             <span class="text-xl font-bold text-red-400 font-mono tracking-tight">$12.50</span>␍
-                         </div>␍
-                         <div class="flex flex-wrap gap-x-2 items-center justify-between text-xs">␍
-                             <span data-i18n class="text-zinc-600 dark:text-zinc-300 font-medium">Market price</span>␍
-                             <span class="text-zinc-100 font-mono font-semibold">␍
-                                 ␍
-                                 $␍
-                                 15.00␍
-                                 ␍
-                                 ␍
-                             </span>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-             ␍
-             <div class="mt-4">␍
-                 <div class="flex justify-between items-center mb-1.5">␍
-                     <span data-i18n class="text-xs font-medium text-zinc-600 dark:text-zinc-300">Market / target</span>␍
-                     <span class="text-xs font-semibold text-red-400 font-mono">120%</span>␍
-                 </div>␍
-                 <div class="h-2 w-full bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                     <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full transition-all duration-700"␍
-                         x-init="$el.style.width = Math.min(120, 100) + '%'"></div>␍
-                 </div>␍
-             </div>␍
-             ␍
-             <details class="mt-4 border-t border-red-500/25 pt-3">␍
-                 <summary data-i18n class="flex min-h-11 cursor-pointer items-center justify-between text-sm font-bold text-zinc-700 dark:text-zinc-200">Edit target and notes<span class="material-symbols-outlined">expand_more</span></summary>␍
-             <form hx-post="/wantlist/edit" hx-target="#main-content" @htmx:before-request="mutationError = ''"␍
-                 @htmx:after-request="if (!$event.detail.successful) mutationError = $event.detail.xhr.responseText.trim() || 'Unable to update grail'"␍
-                 class="grid grid-cols-2 gap-2 pt-3">␍
-                 <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-                 <input type="hidden" name="item_id" value="[..]">␍
-                 <label data-i18n class="block text-xs font-medium text-zinc-600 dark:text-zinc-300">Target␍
-                     <input type="number" name="target_price" min="0" step="0.01" value="12.5" required␍
-                         class="input mt-1">␍
-                 </label>␍
-                 <label data-i18n class="block text-xs font-medium text-zinc-600 dark:text-zinc-300">Notes␍
-                     <input type="text" name="notes" value="n"␍
-                         class="input mt-1">␍
-                 </label>␍
-                 <button data-i18n type="submit" class="btn-primary">Save</button>␍
-                 <button data-i18n type="button" hx-post="/wantlist/delete" hx-target="#main-content" data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your wantlist?"␍
-                     @htmx:before-request="mutationError = ''"␍
-                     @htmx:after-request="if (!$event.detail.successful) mutationError = $event.detail.xhr.responseText.trim() || 'Unable to remove grail'"␍
-                     hx-vals='{"item_id":"[..]"}' class="btn-danger">Remove</button>␍
-             </form>␍
-             </details>␍
-         </article>␍
-         ␍
-     </div>␍
- ␍
-     ␍
-     <div x-show="showAddGrailModal" x-transition:enter="transition ease-out duration-300"␍
-         role="dialog" aria-modal="true" aria-labelledby="add-grail-title"␍
-         @keydown.escape.window="if (showAddGrailModal) { showAddGrailModal = false; $nextTick(() => $refs.addGrailTrigger?.focus()) }"␍
-         x-transition:enter-start="opacity-0 translate-y-10"␍
-         x-transition:enter-end="opacity-100 translate-y-0"␍
-         class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm"␍
-         x-cloak>␍
-         <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 space-y-4 max-h-[90dvh] overflow-y-auto"␍
-             style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))"␍
-             @click.away="showAddGrailModal = false; $nextTick(() => $refs.addGrailTrigger?.focus())">␍
-             <div class="flex justify-between items-center">␍
-                 <h3 data-i18n id="add-grail-title" class="font-display text-xl font-bold text-zinc-100">Add a grail</h3>␍
-                 <button data-i18n-attrs="aria-label" type="button" aria-label="Close add grail dialog" @click="showAddGrailModal = false; $nextTick(() => $refs.addGrailTrigger?.focus())"␍
-                     class="btn-ghost min-h-11 px-2 -mr-2">␍
-                     <span class="material-symbols-outlined">close</span>␍
-                 </button>␍
-             </div>␍
- ␍
-             <form hx-post="/wantlist/add" hx-target="#main-content" @htmx:before-request="addError = ''"␍
-                 @htmx:after-request="if ($event.detail.successful) { showAddGrailModal = false; $nextTick(() => $refs.addGrailTrigger?.focus()) } else { addError = $event.detail.xhr.responseText.trim() || 'Unable to add grail' }"␍
-                 class="space-y-4">␍
-                 <input type="hidden" name="gorilla.csrf.Token" value="[..]">␍
-                 <p data-i18n x-show="addError" x-text="addError" role="alert" aria-live="assertive"␍
-                     class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
- ␍
-                 <div>␍
-                     <label data-i18n for="grail-card-id" class="label">Catalog card ID</label>␍
-                     <input data-i18n-attrs="placeholder" id="grail-card-id" x-ref="grailCardId" type="text" name="card_id" required placeholder="e.g. swsh4-19"␍
-                         class="input">␍
-                     <p data-i18n class="mt-1.5 text-xs text-zinc-500 dark:text-zinc-400">Use the ID shown after scanning or in the card catalog.</p>␍
-                 </div>␍
- ␍
-                 <div>␍
-                     <label data-i18n for="grail-target-price" class="label">Target acquisition price ($)</label>␍
-                     <div class="relative">␍
-                         <span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-red-400 font-mono font-semibold pointer-events-none">$</span>␍
-                         <input id="grail-target-price" type="number" min="0" step="0.01" inputmode="decimal" name="target_price" required placeholder="0.00"␍
-                             class="input pl-9 font-semibold">␍
-                     </div>␍
-                 </div>␍
- ␍
-                 <div>␍
-                     <label data-i18n for="grail-notes" class="label">Notes</label>␍
-                     <textarea data-i18n-attrs="placeholder" id="grail-notes" name="notes" placeholder="Condition, seller, or priority..." rows="3"␍
-                         class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
- ␍
-                 <button data-i18n type="submit" class="btn-primary w-full min-h-12 text-base">␍
-                     <span class="material-symbols-outlined text-[20px]">target</span>␍
-                     Start tracking␍
-                 </button>␍
-             </form>␍
-         </div>␍
-     </div>␍
- </div>␍
+ Not implemented
```

at effects, line 3, column 31, char 88: expected "…example.test|t|1⟨7⟩1|Novice Collect…", got "…example.test|t|1⟨2⟩0|Novice Collect…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|171|Novice Collector||f|USD|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
- wantlist|op01-016|12.50|n
- error_cards|1
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
+ portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
+ wantlist|swsh45-19|99.50|want "quotes" & amp
+ error_cards|0
```

### 058-export-after

Arguments: `GET /portfolio/export`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header cache-control (missing key)

header cache-control:

```diff
- no-cache, no-store, must-revalidate
(missing)
```

at header content-disposition (missing key)

header content-disposition:

```diff
- attachment; filename="rcard-vault-2026-12-19.csv"
(missing)
```

at header content-type, line 1, column 6, char 5: expected "text/⟨c⟩sv; charset=utf-…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/csv; charset=utf-8
+ text/plain; charset=utf-8
```

at body, line 1, column 1, char 0: expected "⟨C⟩ard Name,Game,Se…", got "⟨N⟩ot implemented"

body:

```diff
- Card Name,Game,Set,Set Code,Collector Number,Condition,Grade,Grading Company,Custom Price,Market Price,Currency,Notes,Binder,Public,Added At
- Charizard VMAX,pokemon,Shining Fates,,,Near Mint,,,,120.50,USD,,,No,[..]
- Shanks,one_piece,Romance Dawn,,,LP,9.5,,222.50,250.00,USD,edited,Holo binder,No,[..]
+ Not implemented
```

at effects, line 3, column 31, char 88: expected "…example.test|t|1⟨7⟩1|Novice Collect…", got "…example.test|t|1⟨2⟩0|Novice Collect…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|171|Novice Collector||f|USD|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
- wantlist|op01-016|12.50|n
- error_cards|1
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
+ portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
+ wantlist|swsh45-19|99.50|want "quotes" & amp
+ error_cards|0
```

### 059-scan-empty

Arguments: `POST /api/scan`

at status (415→501)

status:

```diff
expected 415, got 501
```

at header x-scan-id (missing key)

header x-scan-id:

```diff
- [..]
(missing)
```

at body, line 1, column 1, char 0: expected "⟨C⟩ard scan require…", got "⟨N⟩ot implemented"

body:

```diff
- Card scan requires multipart form data
+ Not implemented
```

at effects, line 3, column 31, char 88: expected "…example.test|t|1⟨7⟩1|Novice Collect…", got "…example.test|t|1⟨2⟩0|Novice Collect…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|171|Novice Collector||f|USD|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
- wantlist|op01-016|12.50|n
- error_cards|1
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
+ portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
+ wantlist|swsh45-19|99.50|want "quotes" & amp
+ error_cards|0
```

### 060-admin-forbidden

Arguments: `POST /api/admin/refresh-cache`

at effects, line 3, column 31, char 88: expected "…example.test|t|1⟨7⟩1|Novice Collect…", got "…example.test|t|1⟨2⟩0|Novice Collect…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|171|Novice Collector||f|USD|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
- wantlist|op01-016|12.50|n
- error_cards|1
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
+ portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
+ wantlist|swsh45-19|99.50|want "quotes" & amp
+ error_cards|0
```

### 061-change-password-short

Arguments: `POST /settings/change-password`

at status (400→501)

status:

```diff
expected 400, got 501
```

at body, line 1, column 1, char 0: expected "⟨P⟩assword must be …", got "⟨N⟩ot implemented"

body:

```diff
- Password must be at least 12 characters
+ Not implemented
```

at effects, line 3, column 31, char 88: expected "…example.test|t|1⟨7⟩1|Novice Collect…", got "…example.test|t|1⟨2⟩0|Novice Collect…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|171|Novice Collector||f|USD|0
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|0
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
- wantlist|op01-016|12.50|n
- error_cards|1
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
+ portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
+ wantlist|swsh45-19|99.50|want "quotes" & amp
+ error_cards|0
```

### 062-logout

Arguments: `POST /auth/logout`

at effects, line 3, column 31, char 88: expected "…example.test|t|1⟨7⟩1|Novice Collect…", got "…example.test|t|1⟨2⟩0|Novice Collect…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|171|Novice Collector||f|USD|1
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|1
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
- wantlist|op01-016|12.50|n
- error_cards|1
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
+ portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
+ wantlist|swsh45-19|99.50|want "quotes" & amp
+ error_cards|0
```

### 063-after-logout

Arguments: `GET /dashboard`

at effects, line 3, column 31, char 88: expected "…example.test|t|1⟨7⟩1|Novice Collect…", got "…example.test|t|1⟨2⟩0|Novice Collect…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|171|Novice Collector||f|USD|1
+ users|harness@example.test|t|120|Novice Collector|harness-vault|t|EUR|1
  binders|Holo binder|Shiny things|f|f
- binders|New binder|d|f|f
- portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja|edited|t
- portfolio|swsh45-19|Near Mint|Raw||USD|Normal|f|en||f
- wantlist|op01-016|12.50|n
- error_cards|1
+ portfolio|op01-120|LP|Graded|200.00|USD|SEC|f|ja||f
+ portfolio|swsh7-215|NM|Raw|500.00|EUR|Alt Art|t|en|<b>escape me</b>|t
+ wantlist|swsh45-19|99.50|want "quotes" & amp
+ error_cards|0
```
