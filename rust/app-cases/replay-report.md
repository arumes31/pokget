# App replay

Build: `/harness/run-rust.sh`

Passed: 9/83

Fallback rate: not reported by this build

## Distinct differences

| Cases | Id | Where | Kind |
| ---: | --- | --- | --- |
| 71 | `f03acce3` | `header vary` | missing key |
| 68 | `6b521040` | `body` | text |
| 47 | `0da8054c` | `header content-type` | text |
| 34 | `59f5f378` | `status` | 200→404 |
| 28 | `9f91c5a6` | `header cache-control` | missing key |
| 25 | `6d7a78c6` | `effects` | text |
| 20 | `7b8a785d` | `status` | 303→404 |
| 20 | `946b26c3` | `header location` | missing key |
| 15 | `8c61cde7` | `header set-cookie` | missing key |
| 10 | `8cda7d2d` | `header hx-trigger` | missing key |
| 8 | `e636aa60` | `effects` | lines missing |
| 8 | `ea00de59` | `status` | 400→404 |
| 6 | `5a352777` | `body` | lines added |
| 5 | `5f51edc9` | `header content-type` | extra key |
| 3 | `4cb102ff` | `status` | 401→404 |
| 3 | `bf07e579` | `status` | 403→404 |
| 2 | `00c26cb1` | `header content-disposition` | missing key |
| 1 | `451c2498` | `status` | 204→404 |
| 1 | `863292d4` | `status` | 415→404 |
| 1 | `082b7342` | `header x-scan-id` | missing key |

## Failing cases

### 009-anon-auth

Arguments: `GET /auth`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header set-cookie (missing key)

header set-cookie:

```diff
- _gorilla_csrf=[..]; Expires=Sat, 19 Dec 2026 [..] GMT; Max-Age=43200; HttpOnly; SameSite=Lax
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="UTF-8">␍
-     <meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">␍
-     <title data-i18n>Rcard | Sign in</title>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <link rel="stylesheet" href="/static/css/auth.css?[..]">␍
-     <meta name="theme-color" content="#050505">␍
-     <link rel="manifest" href="/static/manifest.json?[..]">␍
-     <meta name="mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">␍
-     <meta name="apple-mobile-web-app-title" content="Rcard">␍
-     <script>␍
-         if ('serviceWorker' in navigator) {␍
-             window.addEventListener('load', () => {␍
-                 navigator.serviceWorker.register('/sw.js?[..]', { scope: '/' })␍
-                     .catch((error) => console.warn('Service worker registration failed', error));␍
-             });␍
-         }␍
-     </script>␍
- </head>␍
- ␍
- <body class="auth-page">␍
-     <main id="main-content" class="auth-main">␍
-         <link rel="stylesheet" href="/static/css/auth.css?[..]">␍
- <link rel="stylesheet" href="/static/css/auth-pack.css?[..]">␍
- <link rel="stylesheet" href="/static/css/pack-navigation.css?[..]">␍
- <script src="/static/js/auth.js?[..]" defer></script>␍
- <script src="/static/js/auth-art.js?[..]" defer></script>␍
- <script src="/static/js/pack-navigation.js?[..]" defer></script>␍
- <script src="/static/js/auth-pack.js?[..]" defer></script>␍
- ␍
- <template id="auth-pack-template">␍
-     <section data-i18n-attrs="aria-label" class="pack-opening" data-pack-opening role="dialog" aria-modal="true" aria-label="Entering your collection" tabindex="-1">␍
-         <div class="pack-backdrop" aria-hidden="true"></div>␍
-         <p data-i18n class="pack-status" role="status">Welcome back. Entering your collection.</p>␍
-         <div class="pack-stage" aria-hidden="true">␍
-             <div class="pack-aura"></div>␍
-             <div class="pack-position pack-stack">␍
-                 <div class="pack-card pack-side pack-card-one">␍
- <div class="pack-card-back"><div class="pack-back-border"></div><img src="/static/img/logo-128.webp?[..]" alt="" width="64" height="64"><span data-i18n>Rcard</span></div>␍
- </div>␍
-                 <div class="pack-card pack-side pack-card-two">␍
- <div class="pack-card-back"><div class="pack-back-border"></div><img src="/static/img/logo-128.webp?[..]" alt="" width="64" height="64"><span data-i18n>Rcard</span></div>␍
- </div>␍
-                 <div class="pack-card pack-side pack-card-four">␍
- <div class="pack-card-back"><div class="pack-back-border"></div><img src="/static/img/logo-128.webp?[..]" alt="" width="64" height="64"><span data-i18n>Rcard</span></div>␍
- </div>␍
-                 <div class="pack-card pack-side pack-card-five">␍
- <div class="pack-card-back"><div class="pack-back-border"></div><img src="/static/img/logo-128.webp?[..]" alt="" width="64" height="64"><span data-i18n>Rcard</span></div>␍
- </div>␍
-                 <div class="pack-card pack-hero"><div class="pack-flipper">␍
-                     ␍
- <div class="pack-card-back"><div class="pack-back-border"></div><img src="/static/img/logo-128.webp?[..]" alt="" width="64" height="64"><span data-i18n>Rcard</span></div>␍
- ␍
-                     <div class="pack-card-front"><div class="pack-hero-art"></div><div class="pack-welcome"><span data-i18n>Welcome back</span><strong data-i18n>Your collection<br>awaits.</strong></div><div class="pack-hero-foil"></div></div>␍
-                 </div></div>␍
-             </div>␍
-             <div class="pack-position"><div class="pack-wrapper">␍
-                 <div class="pack-piece pack-body-left">␍
- <div class="pack-print">␍
-     <span class="pack-seal pack-seal-top"></span>␍
-     <div data-i18n class="pack-wordmark"><img src="/static/img/logo-128.webp?[..]" alt="" width="22" height="22">Rcard</div>␍
-     <div class="pack-illustration"></div>␍
-     <div class="pack-lettering"><strong data-i18n>Your collection<br>awaits.</strong><span data-i18n>THE COLLECTOR’S ENTRANCE</span></div>␍
-     <span class="pack-holo-strip"></span>␍
-     <span class="pack-seal pack-seal-bottom"></span>␍
-     <span class="pack-specular"></span>␍
- </div>␍
- </div>␍
-                 <div class="pack-piece pack-body-right">␍
- <div class="pack-print">␍
-     <span class="pack-seal pack-seal-top"></span>␍
-     <div data-i18n class="pack-wordmark"><img src="/static/img/logo-128.webp?[..]" alt="" width="22" height="22">Rcard</div>␍
-     <div class="pack-illustration"></div>␍
-     <div class="pack-lettering"><strong data-i18n>Your collection<br>awaits.</strong><span data-i18n>THE COLLECTOR’S ENTRANCE</span></div>␍
-     <span class="pack-holo-strip"></span>␍
-     <span class="pack-seal pack-seal-bottom"></span>␍
-     <span class="pack-specular"></span>␍
- </div>␍
- </div>␍
-                 <div class="pack-piece pack-top">␍
- <div class="pack-print">␍
-     <span class="pack-seal pack-seal-top"></span>␍
-     <div data-i18n class="pack-wordmark"><img src="/static/img/logo-128.webp?[..]" alt="" width="22" height="22">Rcard</div>␍
-     <div class="pack-illustration"></div>␍
-     <div class="pack-lettering"><strong data-i18n>Your collection<br>awaits.</strong><span data-i18n>THE COLLECTOR’S ENTRANCE</span></div>␍
-     <span class="pack-holo-strip"></span>␍
-     <span class="pack-seal pack-seal-bottom"></span>␍
-     <span class="pack-specular"></span>␍
- </div>␍
- </div>␍
-                 <div class="pack-tear-light"></div>␍
-             </div></div>␍
-             <div class="pack-fragments">␍
-                 <i style="--x:-115px;--y:-145px;--r:-130deg"></i><i style="--x:100px;--y:-160px;--r:160deg"></i>␍
-                 <i style="--x:-130px;--y:-65px;--r:80deg"></i><i style="--x:125px;--y:-80px;--r:-100deg"></i>␍
-                 <i style="--x:-85px;--y:70px;--r:210deg"></i><i style="--x:105px;--y:100px;--r:260deg"></i>␍
-                 <i style="--x:-50px;--y:-180px;--r:-220deg"></i><i style="--x:60px;--y:-125px;--r:300deg"></i>␍
-             </div>␍
-             <div class="pack-impact"></div>␍
-         </div>␍
-         <p data-i18n class="pack-caption">Entering your collection<span data-i18n class="pack-escape-hint">Press Esc to skip</span></p>␍
-     </section>␍
- </template>␍
- ␍
- <div class="auth-experience" x-data="{ mode: 'login', signupAttempted: false, resendDisabled: false, countdown: 0 }">␍
-     <section data-i18n-attrs="aria-label" class="auth-showcase" aria-label="Your collection starts here">␍
-         <div class="auth-card-scene" data-foil-scene aria-hidden="true">␍
-             <div class="auth-orbit"></div>␍
-             <span class="auth-dust auth-dust-one"></span><span class="auth-dust auth-dust-two"></span>␍
-             <div class="auth-collectible auth-card-left">␍
-                 <div class="auth-card-face">␍
-                     <div class="auth-card-art" data-art-position="0"></div>␍
-                     <div class="auth-card-top"><span data-i18n>NO. 018</span><span data-i18n>RARE</span></div>␍
-                     <div class="auth-card-caption">␍
-                         <span data-i18n data-card-name="0">Tidal prism</span>␍
-                         <small data-i18n>RCARD ORIGINALS <svg viewBox="0 0 20 12" fill="none" stroke="currentColor" stroke-width=".8"><path d="m10 1 5 5-5 5-5-5Z"/><path d="m4 3-3 3 3 3m12-6 3 3-3 3"/></svg></small>␍
-                     </div>␍
-                     <div class="auth-card-reflection"></div>␍
-                 </div>␍
-             </div>␍
-             <div class="auth-collectible auth-card-right">␍
-                 <div class="auth-card-face">␍
-                     <div class="auth-card-art" data-art-position="2"></div>␍
-                     <div class="auth-card-top"><span data-i18n>NO. 032</span><span data-i18n>EPIC</span></div>␍
-                     <div class="auth-card-caption">␍
-                         <span data-i18n data-card-name="2">Solstice</span>␍
-                         <small data-i18n>RCARD ORIGINALS <svg viewBox="0 0 20 12" fill="none" stroke="currentColor" stroke-width=".8"><path d="m10 1 5 5-5 5-5-5Z"/><path d="m4 3-3 3 3 3m12-6 3 3-3 3"/></svg></small>␍
-                     </div>␍
-                     <div class="auth-card-reflection"></div>␍
-                 </div>␍
-             </div>␍
-             <div class="auth-collectible auth-card-hero">␍
-                 <div class="auth-card-face">␍
-                     <div class="auth-card-art" data-art-position="1"></div>␍
-                     <div class="auth-card-top"><span data-i18n>NO. 001</span><span data-i18n>LEGENDARY</span></div>␍
-                     <div class="auth-card-caption">␍
-                         <span data-i18n data-card-name="1">Aurora shard</span>␍
-                         <small data-i18n>RCARD ORIGINALS <svg viewBox="0 0 20 12" fill="none" stroke="currentColor" stroke-width=".8"><path d="m10 1 5 5-5 5-5-5Z"/><path d="m4 3-3 3 3 3m12-6 3 3-3 3"/></svg></small>␍
-                     </div>␍
-                     <div class="auth-card-reflection"></div>␍
-                 </div>␍
-             </div>␍
-         </div>␍
-         <div class="auth-showcase-copy">␍
-             <h2 data-i18n>Every card.<br>A new discovery.</h2>␍
-             <p data-i18n>The thrill of the find. The joy of a complete set.<br>A home for the cards that mean something to you.</p>␍
-             <div data-i18n class="auth-series-note"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.2" aria-hidden="true"><path d="m12 3 3 6 6 3-6 3-3 6-3-6-6-3 6-3Z"/></svg>Collect. Discover. Complete.</div>␍
-         </div>␍
-     </section>␍
-     <section class="auth-panel" aria-labelledby="auth-title">␍
-         <header class="auth-brand">␍
-             <div class="auth-wordmark"><img src="/static/img/logo-128.webp?[..]" alt="" width="56" height="56"><span data-i18n>Rcard</span></div>␍
-             <p data-i18n>Your collection, in your pocket.</p>␍
-         </header>␍
-         <div class="auth-heading"><h1 data-i18n id="auth-title" x-text="mode === 'login' ? 'Welcome back.' : 'Start your collection.'">Welcome back.</h1><p data-i18n x-text="mode === 'login' ? 'Sign in. Pick up where you left off.' : 'A home for every card you collect.'">Sign in. Pick up where you left off.</p></div>␍
-         ␍
-         <div data-i18n-attrs="aria-label" class="auth-tabs" role="tablist"␍
-             aria-label="Account access">␍
-             <button data-i18n type="button" id="login-tab" role="tab" aria-controls="login-panel"␍
-                 :tabindex="mode === 'login' ? 0 : -1"␍
-                 @keydown.arrow-right.prevent="mode = 'register'; $nextTick(() => document.getElementById('register-tab').focus())"␍
-                 @keydown.arrow-left.prevent="mode = 'register'; $nextTick(() => document.getElementById('register-tab').focus())"␍
-                 :aria-selected="(mode === 'login').toString()"␍
-                 @click="mode = 'login'; signupAttempted = false"␍
-                 class="auth-tab"␍
-                 :class="mode === 'login' ? 'is-active' : ''">␍
-                 Sign in␍
-             </button>␍
-             <button data-i18n type="button" id="register-tab" role="tab" aria-controls="register-panel"␍
-                 :tabindex="mode === 'register' ? 0 : -1"␍
-                 @keydown.arrow-right.prevent="mode = 'login'; $nextTick(() => document.getElementById('login-tab').focus())"␍
-                 @keydown.arrow-left.prevent="mode = 'login'; $nextTick(() => document.getElementById('login-tab').focus())"␍
-                 :aria-selected="(mode === 'register').toString()"␍
-                 @click="mode = 'register'"␍
-                 class="auth-tab"␍
-                 :class="mode === 'register' ? 'is-active' : ''">␍
-                 Create account␍
-             </button>␍
-         </div>␍
- ␍
-         <form id="login-panel" role="tabpanel" aria-labelledby="login-tab" x-show="mode === 'login'" hx-post="/auth/login" hx-target="#main-content" hx-sync="this:drop" hx-disabled-elt="find button[type='submit']" hx-request='{"timeout":30000}' data-auth-form aria-busy="false" class="auth-form">␍
-             <input type="hidden" name="gorilla.csrf.Token" value="[..]&#43;[..]&#43;[..]==">␍
-             <div data-i18n id="auth-error" role="alert" aria-live="assertive" tabindex="-1" class="auth-error"></div>␍
-             <div class="auth-field">␍
-  <input id="login-email" class="input" placeholder=" " type="email" inputmode="email" autocapitalize="none" spellcheck="false" autocomplete="username" enterkeyhint="next" name="email" required />␍
-  <label data-i18n for="login-email">Email address</label>␍
- ␍
-             </div>␍
-             <div class="auth-field" x-data="{ show: false }">␍
-  <input id="login-password" class="input" placeholder=" " type="password" :type="show ? 'text' : 'password'" autocomplete="current-password" enterkeyhint="send" name="password" required />␍
-  <label data-i18n for="login-password">Password</label>␍
-  <button data-i18n-attrs="aria-label" type="button" class="auth-password-toggle" @click="show = !show" :aria-label="show ? 'Hide password' : 'Show password'" :aria-pressed="show.toString()" aria-controls="login-password" aria-label="Show password"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/><path x-show="show" d="m3 3 18 18"/></svg></button>␍
-             </div>␍
-             <label class="auth-remember"><input type="checkbox" name="remember"><span data-i18n>Remember me</span></label>␍
-             <button type="submit" class="btn-primary auth-submit">␍
-  <span data-i18n class="auth-submit-idle">Sign in<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" aria-hidden="true"><path d="M5 12h14m-5-5 5 5-5 5"/></svg></span>␍
-  <span data-i18n class="auth-submit-pending" role="status"><span class="auth-spinner" aria-hidden="true"></span>Signing in…</span>␍
-  <span data-i18n class="auth-submit-success"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="m5 12 4 4L19 6"/></svg>Welcome back</span>␍
-             </button>␍
-             <p data-i18n class="auth-switch">New collector? <button data-i18n type="button" @click="mode = 'register'; $nextTick(() => document.getElementById('register-email').focus())">Create account</button></p>␍
-         </form>␍
-         <form id="register-panel" role="tabpanel" aria-labelledby="register-tab" x-show="mode === 'register'" x-cloak hx-post="/auth/register" hx-target="#main-content" hx-sync="this:drop" hx-disabled-elt="find button[type='submit']" hx-request='{"timeout":30000}' data-auth-form aria-busy="false" class="auth-form">␍
-             <input type="hidden" name="gorilla.csrf.Token" value="[..]&#43;[..]&#43;[..]==">␍
-             <div data-i18n id="auth-register-error" role="alert" aria-live="assertive" tabindex="-1" class="auth-error"></div>␍
-             <div class="auth-field">␍
-  <input id="register-email" class="input" placeholder=" " type="email" inputmode="email" autocapitalize="none" spellcheck="false" autocomplete="email" enterkeyhint="next" name="email" required />␍
-  <label data-i18n for="register-email">Email address</label>␍
- ␍
-             </div>␍
-             <div class="auth-field" x-data="{ show: false }">␍
-  <input id="register-password" class="input" placeholder=" " type="password" :type="show ? 'text' : 'password'" autocomplete="new-password" enterkeyhint="next" name="password" minlength="12" required />␍
-  <label data-i18n for="register-password">Password</label>␍
-  <button data-i18n-attrs="aria-label" type="button" class="auth-password-toggle" @click="show = !show" :aria-label="show ? 'Hide password' : 'Show password'" :aria-pressed="show.toString()" aria-controls="register-password" aria-label="Show password"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/><path x-show="show" d="m3 3 18 18"/></svg></button>␍
-             </div>␍
-             <div class="auth-field" x-data="{ show: false }">␍
-  <input id="register-confirm-password" class="input" placeholder=" " type="password" :type="show ? 'text' : 'password'" autocomplete="new-password" enterkeyhint="send" name="confirm_password" required />␍
-  <label data-i18n for="register-confirm-password">Confirm password</label>␍
-  <button data-i18n-attrs="aria-label" type="button" class="auth-password-toggle" @click="show = !show" :aria-label="show ? 'Hide password' : 'Show password'" :aria-pressed="show.toString()" aria-controls="register-confirm-password" aria-label="Show password"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/><path x-show="show" d="m3 3 18 18"/></svg></button>␍
-             </div>␍
-             <button type="submit" class="btn-primary auth-submit" @click="signupAttempted = true">␍
-  <span data-i18n class="auth-submit-idle">Create account<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" aria-hidden="true"><path d="M5 12h14m-5-5 5 5-5 5"/></svg></span>␍
-  <span data-i18n class="auth-submit-pending" role="status"><span class="auth-spinner" aria-hidden="true"></span>Creating account…</span>␍
-             </button>␍
-             <p data-i18n class="auth-switch">Already a collector? <button data-i18n type="button" @click="mode = 'login'; signupAttempted = false; $nextTick(() => document.getElementById('login-email').focus())">Sign in</button></p>␍
-         </form>␍
-         ␍
-         <div x-show="signupAttempted && mode === 'register'" x-cloak class="mt-4 text-center">␍
-             <p data-i18n class="auth-muted">Didn't receive the email?</p>␍
-             <button @click="␍
-                 if (!resendDisabled) {␍
-                     resendDisabled = true;␍
-                     countdown = 300;␍
-                     let timer = setInterval(() => {␍
-                         countdown--;␍
-                         if (countdown <= 0) {␍
-                             clearInterval(timer);␍
-                             resendDisabled = false;␍
-                         }␍
-                     }, 1000);␍
- ␍
-                     const emailInput = document.getElementById('register-email');␍
-                     const csrfToken = document.getElementsByName('gorilla.csrf.Token')[0]?.value;␍
-                     const formData = new FormData();␍
-                     formData.append('email', emailInput ? emailInput.value : '');␍
-                     if (csrfToken) formData.append('gorilla.csrf.Token', csrfToken);␍
-                     fetch('/auth/resend', { method: 'POST', body: formData }).then(res => {␍
-                         if (res.ok) {␍
-                             $dispatch('notify', { msg: 'Verification email re-sent', type: 'success' });␍
-                         } else {␍
-                             $dispatch('notify', { msg: 'Rate limit reached, try later', type: 'error' });␍
-                         }␍
-                     });␍
-                 }"␍
-                 :disabled="resendDisabled"␍
-                 class="btn-ghost auth-text-action">␍
-                 <span data-i18n␍
-                     x-text="resendDisabled ? 'Retry in ' + Math.floor(countdown/60) + ':' + (countdown%60).toString().padStart(2, '0') : 'Resend email'"></span>␍
-             </button>␍
-         </div>␍
-     </section>␍
-     <footer class="auth-footer"><span data-i18n>© 2026 Rcard</span><span data-i18n>Made for the love of collecting.</span></footer>␍
- </div>␍
- ␍
- ␍
-     </main>␍
- ␍
-     ␍
-     <div x-data="{ show: false, msg: '', type: 'info' }"␍
-         @notify.window="show = true; msg = $event.detail.msg; type = $event.detail.type; setTimeout(() => show = false, 3000)"␍
-         x-show="show" x-transition x-cloak␍
-         class="fixed bottom-6 inset-x-4 z-50 flex justify-center pointer-events-none">␍
-         <div class="card px-4 py-3 shadow-lg"␍
-             :class="type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-             <p data-i18n class="text-sm font-semibold text-zinc-100" role="status" x-text="msg"></p>␍
-         </div>␍
-     </div>␍
- </body>␍
- ␍
- </html>␍
+ 404 page not found
```

### 010-anon-auth-mode-register

Arguments: `GET '/auth?mode=register'`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header set-cookie (missing key)

header set-cookie:

```diff
- _gorilla_csrf=[..]; Expires=Sat, 19 Dec 2026 [..] GMT; Max-Age=43200; HttpOnly; SameSite=Lax
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="UTF-8">␍
-     <meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">␍
-     <title data-i18n>Rcard | Sign in</title>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <link rel="stylesheet" href="/static/css/auth.css?[..]">␍
-     <meta name="theme-color" content="#050505">␍
-     <link rel="manifest" href="/static/manifest.json?[..]">␍
-     <meta name="mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">␍
-     <meta name="apple-mobile-web-app-title" content="Rcard">␍
-     <script>␍
-         if ('serviceWorker' in navigator) {␍
-             window.addEventListener('load', () => {␍
-                 navigator.serviceWorker.register('/sw.js?[..]', { scope: '/' })␍
-                     .catch((error) => console.warn('Service worker registration failed', error));␍
-             });␍
-         }␍
-     </script>␍
- </head>␍
- ␍
- <body class="auth-page">␍
-     <main id="main-content" class="auth-main">␍
-         <link rel="stylesheet" href="/static/css/auth.css?[..]">␍
- <link rel="stylesheet" href="/static/css/auth-pack.css?[..]">␍
- <link rel="stylesheet" href="/static/css/pack-navigation.css?[..]">␍
- <script src="/static/js/auth.js?[..]" defer></script>␍
- <script src="/static/js/auth-art.js?[..]" defer></script>␍
- <script src="/static/js/pack-navigation.js?[..]" defer></script>␍
- <script src="/static/js/auth-pack.js?[..]" defer></script>␍
- ␍
- <template id="auth-pack-template">␍
-     <section data-i18n-attrs="aria-label" class="pack-opening" data-pack-opening role="dialog" aria-modal="true" aria-label="Entering your collection" tabindex="-1">␍
-         <div class="pack-backdrop" aria-hidden="true"></div>␍
-         <p data-i18n class="pack-status" role="status">Welcome back. Entering your collection.</p>␍
-         <div class="pack-stage" aria-hidden="true">␍
-             <div class="pack-aura"></div>␍
-             <div class="pack-position pack-stack">␍
-                 <div class="pack-card pack-side pack-card-one">␍
- <div class="pack-card-back"><div class="pack-back-border"></div><img src="/static/img/logo-128.webp?[..]" alt="" width="64" height="64"><span data-i18n>Rcard</span></div>␍
- </div>␍
-                 <div class="pack-card pack-side pack-card-two">␍
- <div class="pack-card-back"><div class="pack-back-border"></div><img src="/static/img/logo-128.webp?[..]" alt="" width="64" height="64"><span data-i18n>Rcard</span></div>␍
- </div>␍
-                 <div class="pack-card pack-side pack-card-four">␍
- <div class="pack-card-back"><div class="pack-back-border"></div><img src="/static/img/logo-128.webp?[..]" alt="" width="64" height="64"><span data-i18n>Rcard</span></div>␍
- </div>␍
-                 <div class="pack-card pack-side pack-card-five">␍
- <div class="pack-card-back"><div class="pack-back-border"></div><img src="/static/img/logo-128.webp?[..]" alt="" width="64" height="64"><span data-i18n>Rcard</span></div>␍
- </div>␍
-                 <div class="pack-card pack-hero"><div class="pack-flipper">␍
-                     ␍
- <div class="pack-card-back"><div class="pack-back-border"></div><img src="/static/img/logo-128.webp?[..]" alt="" width="64" height="64"><span data-i18n>Rcard</span></div>␍
- ␍
-                     <div class="pack-card-front"><div class="pack-hero-art"></div><div class="pack-welcome"><span data-i18n>Welcome back</span><strong data-i18n>Your collection<br>awaits.</strong></div><div class="pack-hero-foil"></div></div>␍
-                 </div></div>␍
-             </div>␍
-             <div class="pack-position"><div class="pack-wrapper">␍
-                 <div class="pack-piece pack-body-left">␍
- <div class="pack-print">␍
-     <span class="pack-seal pack-seal-top"></span>␍
-     <div data-i18n class="pack-wordmark"><img src="/static/img/logo-128.webp?[..]" alt="" width="22" height="22">Rcard</div>␍
-     <div class="pack-illustration"></div>␍
-     <div class="pack-lettering"><strong data-i18n>Your collection<br>awaits.</strong><span data-i18n>THE COLLECTOR’S ENTRANCE</span></div>␍
-     <span class="pack-holo-strip"></span>␍
-     <span class="pack-seal pack-seal-bottom"></span>␍
-     <span class="pack-specular"></span>␍
- </div>␍
- </div>␍
-                 <div class="pack-piece pack-body-right">␍
- <div class="pack-print">␍
-     <span class="pack-seal pack-seal-top"></span>␍
-     <div data-i18n class="pack-wordmark"><img src="/static/img/logo-128.webp?[..]" alt="" width="22" height="22">Rcard</div>␍
-     <div class="pack-illustration"></div>␍
-     <div class="pack-lettering"><strong data-i18n>Your collection<br>awaits.</strong><span data-i18n>THE COLLECTOR’S ENTRANCE</span></div>␍
-     <span class="pack-holo-strip"></span>␍
-     <span class="pack-seal pack-seal-bottom"></span>␍
-     <span class="pack-specular"></span>␍
- </div>␍
- </div>␍
-                 <div class="pack-piece pack-top">␍
- <div class="pack-print">␍
-     <span class="pack-seal pack-seal-top"></span>␍
-     <div data-i18n class="pack-wordmark"><img src="/static/img/logo-128.webp?[..]" alt="" width="22" height="22">Rcard</div>␍
-     <div class="pack-illustration"></div>␍
-     <div class="pack-lettering"><strong data-i18n>Your collection<br>awaits.</strong><span data-i18n>THE COLLECTOR’S ENTRANCE</span></div>␍
-     <span class="pack-holo-strip"></span>␍
-     <span class="pack-seal pack-seal-bottom"></span>␍
-     <span class="pack-specular"></span>␍
- </div>␍
- </div>␍
-                 <div class="pack-tear-light"></div>␍
-             </div></div>␍
-             <div class="pack-fragments">␍
-                 <i style="--x:-115px;--y:-145px;--r:-130deg"></i><i style="--x:100px;--y:-160px;--r:160deg"></i>␍
-                 <i style="--x:-130px;--y:-65px;--r:80deg"></i><i style="--x:125px;--y:-80px;--r:-100deg"></i>␍
-                 <i style="--x:-85px;--y:70px;--r:210deg"></i><i style="--x:105px;--y:100px;--r:260deg"></i>␍
-                 <i style="--x:-50px;--y:-180px;--r:-220deg"></i><i style="--x:60px;--y:-125px;--r:300deg"></i>␍
-             </div>␍
-             <div class="pack-impact"></div>␍
-         </div>␍
-         <p data-i18n class="pack-caption">Entering your collection<span data-i18n class="pack-escape-hint">Press Esc to skip</span></p>␍
-     </section>␍
- </template>␍
- ␍
- <div class="auth-experience" x-data="{ mode: 'login', signupAttempted: false, resendDisabled: false, countdown: 0 }">␍
-     <section data-i18n-attrs="aria-label" class="auth-showcase" aria-label="Your collection starts here">␍
-         <div class="auth-card-scene" data-foil-scene aria-hidden="true">␍
-             <div class="auth-orbit"></div>␍
-             <span class="auth-dust auth-dust-one"></span><span class="auth-dust auth-dust-two"></span>␍
-             <div class="auth-collectible auth-card-left">␍
-                 <div class="auth-card-face">␍
-                     <div class="auth-card-art" data-art-position="0"></div>␍
-                     <div class="auth-card-top"><span data-i18n>NO. 018</span><span data-i18n>RARE</span></div>␍
-                     <div class="auth-card-caption">␍
-                         <span data-i18n data-card-name="0">Tidal prism</span>␍
-                         <small data-i18n>RCARD ORIGINALS <svg viewBox="0 0 20 12" fill="none" stroke="currentColor" stroke-width=".8"><path d="m10 1 5 5-5 5-5-5Z"/><path d="m4 3-3 3 3 3m12-6 3 3-3 3"/></svg></small>␍
-                     </div>␍
-                     <div class="auth-card-reflection"></div>␍
-                 </div>␍
-             </div>␍
-             <div class="auth-collectible auth-card-right">␍
-                 <div class="auth-card-face">␍
-                     <div class="auth-card-art" data-art-position="2"></div>␍
-                     <div class="auth-card-top"><span data-i18n>NO. 032</span><span data-i18n>EPIC</span></div>␍
-                     <div class="auth-card-caption">␍
-                         <span data-i18n data-card-name="2">Solstice</span>␍
-                         <small data-i18n>RCARD ORIGINALS <svg viewBox="0 0 20 12" fill="none" stroke="currentColor" stroke-width=".8"><path d="m10 1 5 5-5 5-5-5Z"/><path d="m4 3-3 3 3 3m12-6 3 3-3 3"/></svg></small>␍
-                     </div>␍
-                     <div class="auth-card-reflection"></div>␍
-                 </div>␍
-             </div>␍
-             <div class="auth-collectible auth-card-hero">␍
-                 <div class="auth-card-face">␍
-                     <div class="auth-card-art" data-art-position="1"></div>␍
-                     <div class="auth-card-top"><span data-i18n>NO. 001</span><span data-i18n>LEGENDARY</span></div>␍
-                     <div class="auth-card-caption">␍
-                         <span data-i18n data-card-name="1">Aurora shard</span>␍
-                         <small data-i18n>RCARD ORIGINALS <svg viewBox="0 0 20 12" fill="none" stroke="currentColor" stroke-width=".8"><path d="m10 1 5 5-5 5-5-5Z"/><path d="m4 3-3 3 3 3m12-6 3 3-3 3"/></svg></small>␍
-                     </div>␍
-                     <div class="auth-card-reflection"></div>␍
-                 </div>␍
-             </div>␍
-         </div>␍
-         <div class="auth-showcase-copy">␍
-             <h2 data-i18n>Every card.<br>A new discovery.</h2>␍
-             <p data-i18n>The thrill of the find. The joy of a complete set.<br>A home for the cards that mean something to you.</p>␍
-             <div data-i18n class="auth-series-note"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.2" aria-hidden="true"><path d="m12 3 3 6 6 3-6 3-3 6-3-6-6-3 6-3Z"/></svg>Collect. Discover. Complete.</div>␍
-         </div>␍
-     </section>␍
-     <section class="auth-panel" aria-labelledby="auth-title">␍
-         <header class="auth-brand">␍
-             <div class="auth-wordmark"><img src="/static/img/logo-128.webp?[..]" alt="" width="56" height="56"><span data-i18n>Rcard</span></div>␍
-             <p data-i18n>Your collection, in your pocket.</p>␍
-         </header>␍
-         <div class="auth-heading"><h1 data-i18n id="auth-title" x-text="mode === 'login' ? 'Welcome back.' : 'Start your collection.'">Welcome back.</h1><p data-i18n x-text="mode === 'login' ? 'Sign in. Pick up where you left off.' : 'A home for every card you collect.'">Sign in. Pick up where you left off.</p></div>␍
-         ␍
-         <div data-i18n-attrs="aria-label" class="auth-tabs" role="tablist"␍
-             aria-label="Account access">␍
-             <button data-i18n type="button" id="login-tab" role="tab" aria-controls="login-panel"␍
-                 :tabindex="mode === 'login' ? 0 : -1"␍
-                 @keydown.arrow-right.prevent="mode = 'register'; $nextTick(() => document.getElementById('register-tab').focus())"␍
-                 @keydown.arrow-left.prevent="mode = 'register'; $nextTick(() => document.getElementById('register-tab').focus())"␍
-                 :aria-selected="(mode === 'login').toString()"␍
-                 @click="mode = 'login'; signupAttempted = false"␍
-                 class="auth-tab"␍
-                 :class="mode === 'login' ? 'is-active' : ''">␍
-                 Sign in␍
-             </button>␍
-             <button data-i18n type="button" id="register-tab" role="tab" aria-controls="register-panel"␍
-                 :tabindex="mode === 'register' ? 0 : -1"␍
-                 @keydown.arrow-right.prevent="mode = 'login'; $nextTick(() => document.getElementById('login-tab').focus())"␍
-                 @keydown.arrow-left.prevent="mode = 'login'; $nextTick(() => document.getElementById('login-tab').focus())"␍
-                 :aria-selected="(mode === 'register').toString()"␍
-                 @click="mode = 'register'"␍
-                 class="auth-tab"␍
-                 :class="mode === 'register' ? 'is-active' : ''">␍
-                 Create account␍
-             </button>␍
-         </div>␍
- ␍
-         <form id="login-panel" role="tabpanel" aria-labelledby="login-tab" x-show="mode === 'login'" hx-post="/auth/login" hx-target="#main-content" hx-sync="this:drop" hx-disabled-elt="find button[type='submit']" hx-request='{"timeout":30000}' data-auth-form aria-busy="false" class="auth-form">␍
-             <input type="hidden" name="gorilla.csrf.Token" value="[..][..]">␍
-             <div data-i18n id="auth-error" role="alert" aria-live="assertive" tabindex="-1" class="auth-error"></div>␍
-             <div class="auth-field">␍
-  <input id="login-email" class="input" placeholder=" " type="email" inputmode="email" autocapitalize="none" spellcheck="false" autocomplete="username" enterkeyhint="next" name="email" required />␍
-  <label data-i18n for="login-email">Email address</label>␍
- ␍
-             </div>␍
-             <div class="auth-field" x-data="{ show: false }">␍
-  <input id="login-password" class="input" placeholder=" " type="password" :type="show ? 'text' : 'password'" autocomplete="current-password" enterkeyhint="send" name="password" required />␍
-  <label data-i18n for="login-password">Password</label>␍
-  <button data-i18n-attrs="aria-label" type="button" class="auth-password-toggle" @click="show = !show" :aria-label="show ? 'Hide password' : 'Show password'" :aria-pressed="show.toString()" aria-controls="login-password" aria-label="Show password"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/><path x-show="show" d="m3 3 18 18"/></svg></button>␍
-             </div>␍
-             <label class="auth-remember"><input type="checkbox" name="remember"><span data-i18n>Remember me</span></label>␍
-             <button type="submit" class="btn-primary auth-submit">␍
-  <span data-i18n class="auth-submit-idle">Sign in<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" aria-hidden="true"><path d="M5 12h14m-5-5 5 5-5 5"/></svg></span>␍
-  <span data-i18n class="auth-submit-pending" role="status"><span class="auth-spinner" aria-hidden="true"></span>Signing in…</span>␍
-  <span data-i18n class="auth-submit-success"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"><path d="m5 12 4 4L19 6"/></svg>Welcome back</span>␍
-             </button>␍
-             <p data-i18n class="auth-switch">New collector? <button data-i18n type="button" @click="mode = 'register'; $nextTick(() => document.getElementById('register-email').focus())">Create account</button></p>␍
-         </form>␍
-         <form id="register-panel" role="tabpanel" aria-labelledby="register-tab" x-show="mode === 'register'" x-cloak hx-post="/auth/register" hx-target="#main-content" hx-sync="this:drop" hx-disabled-elt="find button[type='submit']" hx-request='{"timeout":30000}' data-auth-form aria-busy="false" class="auth-form">␍
-             <input type="hidden" name="gorilla.csrf.Token" value="[..][..]">␍
-             <div data-i18n id="auth-register-error" role="alert" aria-live="assertive" tabindex="-1" class="auth-error"></div>␍
-             <div class="auth-field">␍
-  <input id="register-email" class="input" placeholder=" " type="email" inputmode="email" autocapitalize="none" spellcheck="false" autocomplete="email" enterkeyhint="next" name="email" required />␍
-  <label data-i18n for="register-email">Email address</label>␍
- ␍
-             </div>␍
-             <div class="auth-field" x-data="{ show: false }">␍
-  <input id="register-password" class="input" placeholder=" " type="password" :type="show ? 'text' : 'password'" autocomplete="new-password" enterkeyhint="next" name="password" minlength="12" required />␍
-  <label data-i18n for="register-password">Password</label>␍
-  <button data-i18n-attrs="aria-label" type="button" class="auth-password-toggle" @click="show = !show" :aria-label="show ? 'Hide password' : 'Show password'" :aria-pressed="show.toString()" aria-controls="register-password" aria-label="Show password"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/><path x-show="show" d="m3 3 18 18"/></svg></button>␍
-             </div>␍
-             <div class="auth-field" x-data="{ show: false }">␍
-  <input id="register-confirm-password" class="input" placeholder=" " type="password" :type="show ? 'text' : 'password'" autocomplete="new-password" enterkeyhint="send" name="confirm_password" required />␍
-  <label data-i18n for="register-confirm-password">Confirm password</label>␍
-  <button data-i18n-attrs="aria-label" type="button" class="auth-password-toggle" @click="show = !show" :aria-label="show ? 'Hide password' : 'Show password'" :aria-pressed="show.toString()" aria-controls="register-confirm-password" aria-label="Show password"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/><path x-show="show" d="m3 3 18 18"/></svg></button>␍
-             </div>␍
-             <button type="submit" class="btn-primary auth-submit" @click="signupAttempted = true">␍
-  <span data-i18n class="auth-submit-idle">Create account<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" aria-hidden="true"><path d="M5 12h14m-5-5 5 5-5 5"/></svg></span>␍
-  <span data-i18n class="auth-submit-pending" role="status"><span class="auth-spinner" aria-hidden="true"></span>Creating account…</span>␍
-             </button>␍
-             <p data-i18n class="auth-switch">Already a collector? <button data-i18n type="button" @click="mode = 'login'; signupAttempted = false; $nextTick(() => document.getElementById('login-email').focus())">Sign in</button></p>␍
-         </form>␍
-         ␍
-         <div x-show="signupAttempted && mode === 'register'" x-cloak class="mt-4 text-center">␍
-             <p data-i18n class="auth-muted">Didn't receive the email?</p>␍
-             <button @click="␍
-                 if (!resendDisabled) {␍
-                     resendDisabled = true;␍
-                     countdown = 300;␍
-                     let timer = setInterval(() => {␍
-                         countdown--;␍
-                         if (countdown <= 0) {␍
-                             clearInterval(timer);␍
-                             resendDisabled = false;␍
-                         }␍
-                     }, 1000);␍
- ␍
-                     const emailInput = document.getElementById('register-email');␍
-                     const csrfToken = document.getElementsByName('gorilla.csrf.Token')[0]?.value;␍
-                     const formData = new FormData();␍
-                     formData.append('email', emailInput ? emailInput.value : '');␍
-                     if (csrfToken) formData.append('gorilla.csrf.Token', csrfToken);␍
-                     fetch('/auth/resend', { method: 'POST', body: formData }).then(res => {␍
-                         if (res.ok) {␍
-                             $dispatch('notify', { msg: 'Verification email re-sent', type: 'success' });␍
-                         } else {␍
-                             $dispatch('notify', { msg: 'Rate limit reached, try later', type: 'error' });␍
-                         }␍
-                     });␍
-                 }"␍
-                 :disabled="resendDisabled"␍
-                 class="btn-ghost auth-text-action">␍
-                 <span data-i18n␍
-                     x-text="resendDisabled ? 'Retry in ' + Math.floor(countdown/60) + ':' + (countdown%60).toString().padStart(2, '0') : 'Resend email'"></span>␍
-             </button>␍
-         </div>␍
-     </section>␍
-     <footer class="auth-footer"><span data-i18n>© 2026 Rcard</span><span data-i18n>Made for the love of collecting.</span></footer>␍
- </div>␍
- ␍
- ␍
-     </main>␍
- ␍
-     ␍
-     <div x-data="{ show: false, msg: '', type: 'info' }"␍
-         @notify.window="show = true; msg = $event.detail.msg; type = $event.detail.type; setTimeout(() => show = false, 3000)"␍
-         x-show="show" x-transition x-cloak␍
-         class="fixed bottom-6 inset-x-4 z-50 flex justify-center pointer-events-none">␍
-         <div class="card px-4 py-3 shadow-lg"␍
-             :class="type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-             <p data-i18n class="text-sm font-semibold text-zinc-100" role="status" x-text="msg"></p>␍
-         </div>␍
-     </div>␍
- </body>␍
- ␍
- </html>␍
+ 404 page not found
```

### 011-anon-vault-harness-vault

Arguments: `GET /vault/harness-vault`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header set-cookie (missing key)

header set-cookie:

```diff
- _gorilla_csrf=[..]; Expires=Sat, 19 Dec 2026 [..] GMT; Max-Age=43200; HttpOnly; SameSite=Lax
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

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
+ 404 page not found
```

### 012-anon-vault-missing

Arguments: `GET /vault/missing`

at header set-cookie (missing key)

header set-cookie:

```diff
- _gorilla_csrf=[..]; Expires=Sat, 19 Dec 2026 [..] GMT; Max-Age=43200; HttpOnly; SameSite=Lax
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨V⟩ault not found", got "⟨4⟩04 page not foun…"

body:

```diff
- Vault not found
+ 404 page not found
```

### 013-anon-errors

Arguments: `GET /errors`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header set-cookie (missing key)

header set-cookie:

```diff
- _gorilla_csrf=[..]; Expires=Sat, 19 Dec 2026 [..] GMT; Max-Age=43200; HttpOnly; SameSite=Lax
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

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
+ 404 page not found
```

### 015-anon-redirect

Arguments: `GET /`

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /auth
(missing)
```

at header set-cookie (missing key)

header set-cookie:

```diff
- _gorilla_csrf=[..]; Expires=Sat, 19 Dec 2026 [..] GMT; Max-Age=43200; HttpOnly; SameSite=Lax, session=[..]; Path=/; Expires=Thu, 01 Jan 1970 [..] GMT; Max-Age=0; Secure; SameSite=None
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/auth\">S…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/auth">See Other</a>.
- 
+ 404 page not found
```

### 016-anon-redirect-dashboard

Arguments: `GET /dashboard`

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /auth
(missing)
```

at header set-cookie (missing key)

header set-cookie:

```diff
- _gorilla_csrf=[..]; Expires=Sat, 19 Dec 2026 [..] GMT; Max-Age=43200; HttpOnly; SameSite=Lax, session=[..]; Path=/; Expires=Thu, 01 Jan 1970 [..] GMT; Max-Age=0; Secure; SameSite=None
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/auth\">S…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/auth">See Other</a>.
- 
+ 404 page not found
```

### 017-anon-redirect-binders

Arguments: `GET /binders`

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /auth
(missing)
```

at header set-cookie (missing key)

header set-cookie:

```diff
- _gorilla_csrf=[..]; Expires=Sat, 19 Dec 2026 [..] GMT; Max-Age=43200; HttpOnly; SameSite=Lax, session=[..]; Path=/; Expires=Thu, 01 Jan 1970 [..] GMT; Max-Age=0; Secure; SameSite=None
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/auth\">S…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/auth">See Other</a>.
- 
+ 404 page not found
```

### 018-anon-redirect-wantlist

Arguments: `GET /wantlist`

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /auth
(missing)
```

at header set-cookie (missing key)

header set-cookie:

```diff
- _gorilla_csrf=[..]; Expires=Sat, 19 Dec 2026 [..] GMT; Max-Age=43200; HttpOnly; SameSite=Lax, session=[..]; Path=/; Expires=Thu, 01 Jan 1970 [..] GMT; Max-Age=0; Secure; SameSite=None
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/auth\">S…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/auth">See Other</a>.
- 
+ 404 page not found
```

### 019-anon-redirect-settings

Arguments: `GET /settings`

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /auth
(missing)
```

at header set-cookie (missing key)

header set-cookie:

```diff
- _gorilla_csrf=[..]; Expires=Sat, 19 Dec 2026 [..] GMT; Max-Age=43200; HttpOnly; SameSite=Lax, session=[..]; Path=/; Expires=Thu, 01 Jan 1970 [..] GMT; Max-Age=0; Secure; SameSite=None
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/auth\">S…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/auth">See Other</a>.
- 
+ 404 page not found
```

### 020-anon-redirect-portfolio-editor-metadata

Arguments: `GET /portfolio/editor-metadata`

at status (401→404)

status:

```diff
expected 401, got 404
```

at header set-cookie (missing key)

header set-cookie:

```diff
- _gorilla_csrf=[..]; Expires=Sat, 19 Dec 2026 [..] GMT; Max-Age=43200; HttpOnly; SameSite=Lax, session=[..]; Path=/; Expires=Thu, 01 Jan 1970 [..] GMT; Max-Age=0; Secure; SameSite=None
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨U⟩nauthorized", got "⟨4⟩04 page not foun…"

body:

```diff
- Unauthorized
+ 404 page not found
```

### 021-anon-redirect-api-price-card-id-swsh7-215

Arguments: `GET '/api/cards/price?id=swsh7-215'`

at status (401→404)

status:

```diff
expected 401, got 404
```

at header set-cookie (missing key)

header set-cookie:

```diff
- session=[..]; Path=/; Expires=Thu, 01 Jan 1970 [..] GMT; Max-Age=0; Secure; SameSite=None
(missing)
```

at body, line 1, column 1, char 0: expected "⟨U⟩nauthorized", got "⟨4⟩04 page not foun…"

body:

```diff
- Unauthorized
+ 404 page not found
```

### 021b-auth-view-binders

Arguments: `GET '/?view=binders'`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="utf-8" />␍
-     <meta content="width=device-width, initial-scale=1, viewport-fit=cover" name="viewport" />␍
-     <title data-i18n>Rcard — Your TCG Collection</title>␍
-     <link rel="stylesheet" href="/static/css/pack-navigation.css?[..]">␍
-     <script src="/static/js/pack-navigation.js?[..]"></script>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/scanner.js?[..]" defer></script>␍
-     <script src="/static/js/measure.js?[..]" defer></script>␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <script src="/static/js/vault.js?[..]" defer></script>␍
-     <script src="/static/js/dialogs.js?[..]" defer></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <link rel="stylesheet" href="/static/css/measure.css?[..]">␍
-     <link rel="manifest" href="/static/manifest.json?[..]">␍
-     <meta name="mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">␍
-     <meta name="apple-mobile-web-app-title" content="Rcard">␍
-     <meta name="theme-color" content="#050505">␍
-     <meta name="csrf-token" content="[..]">␍
-     <script>␍
-         if ('serviceWorker' in navigator) {␍
-             window.addEventListener('load', () => {␍
-                 navigator.serviceWorker.register('/sw.js?[..]', { scope: '/' })␍
-                     .catch((error) => console.warn('Service worker registration failed', error));␍
-             });␍
-         }␍
-     </script>␍
- </head>␍
- ␍
- <body class="min-h-dvh overflow-x-hidden" :class="{ 'scanner-active': scannerLoaded }" x-data="{␍
-           activeTab: 'binders',␍
-           scannerLoaded: false,␍
-           navigationError: '',␍
-           moreOpen: false,␍
-           showEditModal: false,␍
-           editItemId: '',␍
-           editNotes: '',␍
-           editCustomPrice: '',␍
-           editGrade: '',␍
-           editIsPublic: false,␍
-           editBinderId: '',␍
-           editError: '',␍
-           editLoading: false,␍
-           editReady: false,␍
-           editCurrencySymbol: '',␍
-           editBinders: [],␍
-           editMetadataEpoch: 0,␍
-           async refreshEditorMetadata() {␍
-               const epoch = ++this.editMetadataEpoch;␍
-               this.editReady = false;␍
-               this.editLoading = true;␍
-               this.editError = '';␍
-               try {␍
-                   const response = await fetch('/portfolio/editor-metadata', { cache: 'no-store', headers: { Accept: 'application/json' } });␍
-                   if (!response.ok) throw new Error('Metadata unavailable');␍
-                   const data = await response.json();␍
-                   const symbol = { EUR: '€', USD: '$' }[data.currency];␍
-                   if (!symbol || data.currency_symbol !== symbol || !Array.isArray(data.binders) || data.binders.some(binder => typeof binder.id !== 'string' || typeof binder.name !== 'string')) throw new Error('Invalid metadata');␍
-                   if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                   this.editBinders = data.binders;␍
-                   this.editCurrencySymbol = symbol;␍
-                   this.editReady = true;␍
-                   this.$nextTick(() => {␍
-                       if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                       this.$refs.editBinder.value = this.editBinderId;␍
-                       requestAnimationFrame(() => {␍
-                           if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.$refs.editPrice.focus();␍
-                       });␍
-                   });␍
-               } catch {␍
-                   if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.editError = 'Could not load current binders and currency. Try again.';␍
-               } finally {␍
-                   if (epoch === this.editMetadataEpoch) this.editLoading = false;␍
-               }␍
-           },␍
-           editTrigger: null,␍
-           deferredPrompt: null,␍
-           showPwaPrompt: false,␍
-           isIOS: /iPad|iPhone|iPod/.test(navigator.userAgent) && !window.MSStream,␍
-           isPwaInstalled: window.matchMedia('(display-mode: standalone)').matches␍
-       }" @beforeinstallprompt.window="$event.preventDefault(); deferredPrompt = $event"␍
-     hx-history="false"␍
-     hx-headers='{"X-CSRF-Token": "[..]"}'␍
-     @open-edit-modal.window="showEditModal = true; editItemId = $event.detail.id; editNotes = $event.detail.notes; editCustomPrice = $event.detail.price; editGrade = $event.detail.grade; editIsPublic = $event.detail.isPublic; editBinderId = $event.detail.binderId; editCurrencySymbol = ''; editBinders = []; editTrigger = $event.detail.trigger; $nextTick(() => requestAnimationFrame(() => { if (showEditModal &amp;&amp; !editReady) $refs.editCancel.focus(); })); refreshEditorMetadata()"␍
-     @rcard-view-change.window="activeTab = $event.detail.view; moreOpen = false"␍
-     @rcard-scanner-state.window="scannerLoaded = $event.detail.loaded"␍
-     @rcard-navigation-error.window="navigationError = $event.detail.message"␍
-     @rcard-navigation-clear.window="navigationError = ''">␍
- ␍
-     <a data-i18n href="#main-content" class="skip-link">Skip to content</a>␍
- ␍
-     ␍
-     <header class="app-header"␍
-         style="padding-top: env(safe-area-inset-top)">␍
-         <div class="flex h-16 w-full max-w-6xl items-center justify-between px-4 mx-auto sm:px-6">␍
-             <div class="flex min-w-0 items-center gap-2.5">␍
-                 <img src="/static/img/logo-128.webp?[..]" alt="" class="size-8 object-contain" width="32" height="32">␍
-                 <h1 data-i18n class="font-display text-xl font-extrabold tracking-[-0.035em] text-zinc-100">Rcard</h1>␍
-             </div>␍
-             <div class="flex items-center gap-3">␍
-                 ␍
-                 <div class="hidden sm:flex flex-col items-end gap-1.5">␍
-                     <span class="text-xs font-semibold uppercase tracking-wider text-red-400 font-mono">Novice Collector</span>␍
-                     <div class="w-24 h-1.5 bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                         <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full"␍
-                             x-init="$el.style.width = '24%'"></div>␍
-                     </div>␍
-                 </div>␍
-                 ␍
-                 <div class="relative" x-data="{ open: false }">␍
-                     <button data-i18n-attrs="aria-label" type="button" @click="open = !open" @keydown.escape="open = false"␍
-                         :aria-expanded="open.toString()" aria-haspopup="menu" aria-label="Open account menu"␍
-                     class="flex size-11 min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-2xl border border-red-500/30 bg-red-950/40 text-red-400 transition-colors hover:bg-red-900/60 hover:text-red-300 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-500">␍
-                         <span class="material-symbols-outlined">account_circle</span>␍
-                     </button>␍
- ␍
-                     ␍
-                     <div data-i18n-attrs="aria-label" x-show="open" @click.away="open = false" x-transition:enter="transition ease-out duration-100"␍
-                         role="menu" aria-label="Account actions"␍
-                         x-transition:enter-start="transform opacity-0 scale-95"␍
-                         x-transition:enter-end="transform opacity-100 scale-100"␍
-                         x-transition:leave="transition ease-in duration-75"␍
-                         x-transition:leave-start="transform opacity-100 scale-100"␍
-                         x-transition:leave-end="transform opacity-0 scale-95"␍
-                         class="absolute right-0 mt-2 w-52 card shadow-lg z-[60] overflow-hidden"␍
-                         x-cloak>␍
-                         <div class="px-4 py-3 border-b border-red-500/20">␍
-                             <p class="text-xs font-semibold text-red-400 font-mono uppercase tracking-wider">Novice Collector␍
-                             </p>␍
-                             <p data-i18n class="text-sm font-semibold text-zinc-100 truncate">My account</p>␍
-                         </div>␍
-                         <div class="p-1.5">␍
-                             <a href="/?view=settings" hx-get="/settings" hx-target="#main-content"␍
-                                 role="menuitem"␍
-                                 hx-push-url="/?view=settings" @click="activeTab = 'settings'; open = false"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:bg-red-500/15 hover:text-red-400 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">person</span>␍
-                                 <span data-i18n>Settings</span>␍
-                             </a>␍
-                             <button type="button" role="menuitem" hx-post="/auth/logout"␍
-                                 @click="try { localStorage.removeItem('htmx-history-cache'); } catch (_) {}"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:text-red-400 hover:bg-red-950/60 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">logout</span>␍
-                                 <span data-i18n>Log out</span>␍
-                             </button>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-         </div>␍
-     </header>␍
- ␍
-     <aside data-i18n-attrs="aria-label" class="app-sidebar" aria-label="Collection workspace" hx-sync="#main-content:replace">␍
-         <a data-i18n class="sidebar-link sidebar-scan" href="/?view=scan" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan" @click="activeTab = 'scan'"><span class="material-symbols-outlined" aria-hidden="true">center_focus_strong</span>Scan a card</a>␍
-         <nav data-i18n-attrs="aria-label" aria-label="Desktop navigation">␍
-             <a data-i18n class="sidebar-link" href="/?view=home" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home" @click="activeTab = 'home'" :aria-current="activeTab === 'home' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">style</span>My collection</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=wantlist" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist" @click="activeTab = 'wantlist'" :aria-current="activeTab === 'wantlist' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">favorite</span>Grails</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=binders" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders" @click="activeTab = 'binders'" :aria-current="activeTab === 'binders' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">folder</span>Binders</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=trade" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade" @click="activeTab = 'trade'" :aria-current="activeTab === 'trade' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">swap_horiz</span>Trade analyzer</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=errors" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors" @click="activeTab = 'errors'" :aria-current="activeTab === 'errors' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">warning</span>Misprints</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=settings" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings" @click="activeTab = 'settings'" :aria-current="activeTab === 'settings' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">settings</span>Settings</a>␍
-         </nav>␍
-         <p data-i18n class="mt-auto px-3 pt-6 text-xs leading-5 text-zinc-500 dark:text-zinc-400">Your cards.<br>Your collection.</p>␍
-     </aside>␍
- ␍
-     <div data-i18n x-show="navigationError" x-cloak role="alert" data-testid="navigation-error"␍
-         class="fixed inset-x-4 top-[max(1rem,env(safe-area-inset-top))] z-[90] mx-auto max-w-md rounded-xl border border-red-500/40 bg-[#0c0d12]/95 p-4 text-sm text-red-200 shadow-[0_0_20px_rgba(239,68,68,0.25)]">␍
-         <p data-i18n x-text="navigationError"></p>␍
-         <div class="mt-3 flex flex-wrap gap-2">␍
-             <button data-i18n type="button" class="btn-primary" onclick="retryNavigation()" data-testid="navigation-retry">Try again</button>␍
-             <button data-i18n type="button" class="btn-secondary" @click="navigationError = ''">Dismiss</button>␍
-         </div>␍
-     </div>␍
- ␍
-     <main id="main-content" tabindex="-1" class="app-main"␍
-         hx-get="/binders" hx-trigger="load" hx-sync="this:replace">␍
-         ␍
-         ␍
-         <div class="space-y-6 htmx-indicator" id="dashboard-skeleton">␍
-             <div class="card p-6 h-44 skeleton"></div>␍
-             <div class="flex gap-4 overflow-hidden">␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[200px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-             </div>␍
-             <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-             </div>␍
-         </div>␍
-     </main>␍
- ␍
-     ␍
-     <nav data-i18n-attrs="aria-label" hx-sync="#main-content:replace" class="app-bottom-nav" aria-label="Primary">␍
-         <div class="relative mx-auto flex w-full max-w-lg items-stretch gap-0.5 px-2">␍
-             <button data-nav-item @click="activeTab = 'home'; moreOpen = false" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'home' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'home' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'home' && 'fill-icon'">home</span>␍
-                 <span data-i18n class="nav-label">Vault</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'wantlist'; moreOpen = false" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'wantlist' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'wantlist' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'wantlist' && 'fill-icon'">favorite</span>␍
-                 <span data-i18n class="nav-label">Grails</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'scan'; moreOpen = false" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'scan' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'scan' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon rounded-xl bg-red-600 px-2 py-1 text-white shadow-md shadow-red-950/40" aria-hidden="true">center_focus_strong</span>␍
-                 <span data-i18n class="nav-label">Scan</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'binders'; moreOpen = false" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'binders' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'binders' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'binders' && 'fill-icon'">style</span>␍
-                 <span data-i18n class="nav-label">Binders</span>␍
-             </button>␍
-             <button data-nav-item type="button" @click="moreOpen = !moreOpen"␍
-                 class="nav-item min-h-11 min-w-11" :class="(activeTab === 'errors' || activeTab === 'trade' || moreOpen) && 'nav-item-active'"␍
-                 :aria-expanded="moreOpen.toString()" aria-controls="more-navigation">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true">more_horiz</span>␍
-                 <span data-i18n class="nav-label">More</span>␍
-             </button>␍
- ␍
-             <div data-i18n-attrs="aria-label" id="more-navigation" data-testid="more-navigation" x-show="moreOpen" x-cloak␍
-                 @click.outside="moreOpen = false" @keydown.escape.window="moreOpen = false"␍
-                 x-transition.origin.bottom.right␍
-                 class="card absolute bottom-[calc(4.5rem+env(safe-area-inset-bottom))] right-3 z-[70] w-56 overflow-hidden p-2 shadow-xl"␍
-                 role="menu" aria-label="More destinations">␍
-                 <button role="menuitem" @click="activeTab = 'errors'; moreOpen = false" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">warning</span><span data-i18n>Misprints</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'trade'; moreOpen = false" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">swap_horiz</span><span data-i18n>Trade analyzer</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'settings'; moreOpen = false" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">settings</span><span data-i18n>Settings</span>␍
-                 </button>␍
-                 <button role="menuitem" x-show="deferredPrompt || (isIOS && !isPwaInstalled)" @click="moreOpen = false; showPwaPrompt = true"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">install_mobile</span><span data-i18n>Install app</span>␍
-                 </button>␍
-             </div>␍
-         </div>␍
-     </nav>␍
- ␍
-     ␍
-     <div x-data="{ toasts: [] }" x-cloak role="status" aria-live="polite" aria-atomic="true"␍
-         @notify.window="toasts.push({ id: Date.now(), msg: $event.detail.msg, type: $event.detail.type }); setTimeout(() => toasts.shift(), 3000)"␍
-         class="fixed top-4 inset-x-4 z-[100] flex flex-col items-center gap-2 pointer-events-none">␍
-         <template x-for="toast in toasts" :key="toast.id">␍
-             <div x-transition.duration.300ms class="card px-4 py-3 shadow-lg flex items-center gap-3 w-full max-w-sm"␍
-                 :class="toast.type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-                 <span class="material-symbols-outlined text-lg"␍
-                     :class="toast.type === 'error' ? 'text-red-600 dark:text-red-300' : 'text-red-400 font-mono'"␍
-                     x-text="toast.type === 'error' ? 'error' : 'check_circle'"></span>␍
-                 <p data-i18n class="text-sm font-semibold" x-text="toast.msg"></p>␍
-             </div>␍
-         </template>␍
-     </div>␍
- ␍
-     ␍
-     <div id="edit-modal" x-show="showEditModal" x-cloak role="dialog" aria-modal="true"␍
-         aria-labelledby="edit-modal-title" @keydown.escape.window="if (showEditModal) { showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) }"␍
-         class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm"␍
-         @click.self="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">␍
-         <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 space-y-4 max-h-[90dvh] overflow-y-auto"␍
-             style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))">␍
-             <h3 data-i18n id="edit-modal-title" class="text-xl font-bold text-zinc-100">Edit Card Details</h3>␍
-             <p data-i18n x-show="editLoading" role="status" class="text-sm text-zinc-600 dark:text-zinc-300">Loading current binders and currency…</p>␍
-             <p data-i18n x-show="editError" x-text="editError" role="alert" aria-live="assertive"␍
-                 class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-             <button data-i18n type="button" x-show="!editReady &amp;&amp; !editLoading" @click="refreshEditorMetadata()"␍
-                 data-testid="edit-metadata-retry" class="btn-secondary">Try again</button>␍
-             <form id="edit-form" hx-post="/portfolio/edit" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to save card details' }"␍
-                 class="space-y-4">␍
-                 <input id="edit-item-id" type="hidden" name="item_id" :value="editItemId">␍
-                 <div>␍
-                     <label data-i18n for="edit-custom-price" class="label">Custom price override <span x-show="editCurrencySymbol">(<span x-text="editCurrencySymbol"></span>)</span></label>␍
-                     <input id="edit-custom-price" x-ref="editPrice" :disabled="!editReady" type="number" step="0.01" name="custom_price" :value="editCustomPrice"␍
-                         @input="editCustomPrice = $event.target.value"␍
-                         class="input">␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-notes" class="label">Private notes (e.g. miscut, error)</label>␍
-                     <textarea id="edit-notes" :disabled="!editReady" name="notes" :value="editNotes" @input="editNotes = $event.target.value"␍
-                         class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-grade" class="label">Grade</label>␍
-                     <input data-i18n-attrs="placeholder" id="edit-grade" :disabled="!editReady" type="text" name="grade" x-model="editGrade" placeholder="e.g. 9.5"␍
-                         class="input">␍
-                 </div>␍
-                 <label data-i18n class="flex items-center gap-2.5 min-h-11 text-sm text-zinc-700 dark:text-zinc-200 cursor-pointer">␍
-                     <input type="checkbox" :disabled="!editReady" name="is_public" value="true" x-model="editIsPublic"␍
-                         class="w-5 h-5 accent-red-600">␍
-                     Show this card in my public vault␍
-                 </label>␍
-                 <div class="flex gap-3">␍
-                     <button data-i18n type="button" x-ref="editCancel" class="btn-secondary flex-1"␍
-                         @click="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">Cancel</button>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary flex-1">Save changes</button>␍
-                 </div>␍
-             </form>␍
-             <form hx-post="/portfolio/binder" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to move card' }"␍
-                 class="space-y-3 border-t border-red-500/25 pt-4">␍
-                 <input type="hidden" name="item_id" :value="editItemId">␍
-                 <label data-i18n for="edit-binder" class="label">Binder</label>␍
-                 <div class="flex gap-3">␍
-                     <select id="edit-binder" x-ref="editBinder" :disabled="!editReady" name="binder_id" x-model="editBinderId"␍
-                         class="input flex-1">␍
-                         <option data-i18n value="">Main vault (unfiled)</option>␍
-                         <template x-for="binder in editBinders" :key="binder.id">␍
-                             <option :value="binder.id" x-text="binder.name"></option>␍
-                         </template>␍
-                     </select>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary">Move</button>␍
-                 </div>␍
-             </form>␍
-             <button data-i18n type="button" :disabled="!editReady" hx-post="/portfolio/delete" hx-include="#edit-item-id" hx-swap="none"␍
-                 data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your vault?"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to remove card' }"␍
-                 class="btn-danger w-full">␍
-                 Remove from vault␍
-             </button>␍
-         </div>␍
-     </div>␍
- ␍
-     ␍
-     <div x-show="showPwaPrompt" x-transition:enter="transition ease-out duration-500"␍
-         x-transition:enter-start="translate-y-full opacity-0" x-transition:enter-end="translate-y-0 opacity-100"␍
-         class="fixed bottom-24 inset-x-4 z-[110] sm:max-w-md sm:left-auto sm:right-4" x-cloak>␍
-         <div class="card p-5 shadow-xl border-red-500/30">␍
-             <div class="flex items-start gap-4">␍
-                 <div␍
-                     class="w-12 h-12 rounded-2xl bg-red-950/40 border border-red-500/30 text-red-400 flex items-center justify-center flex-shrink-0">␍
-                     <img data-i18n-attrs="alt" src="/static/img/logo-128.webp?[..]" alt="Rcard" class="w-8 h-8">␍
-                 </div>␍
-                 <div class="flex-1">␍
-                     <h4 data-i18n class="text-base font-bold text-zinc-100 tracking-tight">Add to home screen</h4>␍
-                     <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mt-1 leading-relaxed">Install Rcard as an app␍
-                         for the fastest collection experience.</p>␍
-                 </div>␍
-                 <button data-i18n-attrs="aria-label" @click="showPwaPrompt = false" class="btn-ghost min-h-11 px-2 -mr-2 -mt-1"␍
-                     aria-label="Dismiss install prompt">␍
-                     <span class="material-symbols-outlined text-lg">close</span>␍
-                 </button>␍
-             </div>␍
- ␍
-             <div class="mt-4 flex gap-3">␍
-                 <template x-if="!isIOS">␍
-                     <button data-i18n @click="␍
-                         if (deferredPrompt) {␍
-                             deferredPrompt.prompt();␍
-                             deferredPrompt.userChoice.then((choiceResult) => {␍
-                                 if (choiceResult.outcome === 'accepted') {␍
-                                     showPwaPrompt = false;␍
-                                 }␍
-                                 deferredPrompt = null;␍
-                             });␍
-                         }"␍
-                         class="btn-primary flex-1">␍
-                         Install now␍
-                     </button>␍
-                 </template>␍
- ␍
-                 <template x-if="isIOS">␍
-                     <div class="flex-1 flex flex-col gap-3">␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">ios_share</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Tap Share</span>␍
-                         </div>␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">add_box</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Add to Home Screen</span>␍
-                         </div>␍
-                         <button data-i18n @click="showPwaPrompt = false"␍
-                             class="btn-ghost self-center text-sm">I'll do it later</button>␍
-                     </div>␍
-                 </template>␍
-             </div>␍
-         </div>␍
-     </div>␍
- ␍
-     <script>␍
-         function openEditModalFromButton(button) {␍
-             window.dispatchEvent(new CustomEvent('open-edit-modal', {␍
-                 detail: {␍
-                     id: button.dataset.id,␍
-                     notes: button.dataset.notes,␍
-                     price: button.dataset.price,␍
-                     grade: button.dataset.grade,␍
-                     isPublic: button.dataset.public === 'true',␍
-                     binderId: button.dataset.binderId,␍
-                     trigger: button␍
-                 }␍
-             }));␍
-         }␍
-     </script>␍
- </body>␍
- ␍
- </html>␍
+ 404 page not found
```

### 021b-auth-view-collection

Arguments: `GET '/?view=collection'`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="utf-8" />␍
-     <meta content="width=device-width, initial-scale=1, viewport-fit=cover" name="viewport" />␍
-     <title data-i18n>Rcard — Your TCG Collection</title>␍
-     <link rel="stylesheet" href="/static/css/pack-navigation.css?[..]">␍
-     <script src="/static/js/pack-navigation.js?[..]"></script>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/scanner.js?[..]" defer></script>␍
-     <script src="/static/js/measure.js?[..]" defer></script>␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <script src="/static/js/vault.js?[..]" defer></script>␍
-     <script src="/static/js/dialogs.js?[..]" defer></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <link rel="stylesheet" href="/static/css/measure.css?[..]">␍
-     <link rel="manifest" href="/static/manifest.json?[..]">␍
-     <meta name="mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">␍
-     <meta name="apple-mobile-web-app-title" content="Rcard">␍
-     <meta name="theme-color" content="#050505">␍
-     <meta name="csrf-token" content="[..][..]">␍
-     <script>␍
-         if ('serviceWorker' in navigator) {␍
-             window.addEventListener('load', () => {␍
-                 navigator.serviceWorker.register('/sw.js?[..]', { scope: '/' })␍
-                     .catch((error) => console.warn('Service worker registration failed', error));␍
-             });␍
-         }␍
-     </script>␍
- </head>␍
- ␍
- <body class="min-h-dvh overflow-x-hidden" :class="{ 'scanner-active': scannerLoaded }" x-data="{␍
-           activeTab: 'home',␍
-           scannerLoaded: false,␍
-           navigationError: '',␍
-           moreOpen: false,␍
-           showEditModal: false,␍
-           editItemId: '',␍
-           editNotes: '',␍
-           editCustomPrice: '',␍
-           editGrade: '',␍
-           editIsPublic: false,␍
-           editBinderId: '',␍
-           editError: '',␍
-           editLoading: false,␍
-           editReady: false,␍
-           editCurrencySymbol: '',␍
-           editBinders: [],␍
-           editMetadataEpoch: 0,␍
-           async refreshEditorMetadata() {␍
-               const epoch = ++this.editMetadataEpoch;␍
-               this.editReady = false;␍
-               this.editLoading = true;␍
-               this.editError = '';␍
-               try {␍
-                   const response = await fetch('/portfolio/editor-metadata', { cache: 'no-store', headers: { Accept: 'application/json' } });␍
-                   if (!response.ok) throw new Error('Metadata unavailable');␍
-                   const data = await response.json();␍
-                   const symbol = { EUR: '€', USD: '$' }[data.currency];␍
-                   if (!symbol || data.currency_symbol !== symbol || !Array.isArray(data.binders) || data.binders.some(binder => typeof binder.id !== 'string' || typeof binder.name !== 'string')) throw new Error('Invalid metadata');␍
-                   if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                   this.editBinders = data.binders;␍
-                   this.editCurrencySymbol = symbol;␍
-                   this.editReady = true;␍
-                   this.$nextTick(() => {␍
-                       if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                       this.$refs.editBinder.value = this.editBinderId;␍
-                       requestAnimationFrame(() => {␍
-                           if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.$refs.editPrice.focus();␍
-                       });␍
-                   });␍
-               } catch {␍
-                   if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.editError = 'Could not load current binders and currency. Try again.';␍
-               } finally {␍
-                   if (epoch === this.editMetadataEpoch) this.editLoading = false;␍
-               }␍
-           },␍
-           editTrigger: null,␍
-           deferredPrompt: null,␍
-           showPwaPrompt: false,␍
-           isIOS: /iPad|iPhone|iPod/.test(navigator.userAgent) && !window.MSStream,␍
-           isPwaInstalled: window.matchMedia('(display-mode: standalone)').matches␍
-       }" @beforeinstallprompt.window="$event.preventDefault(); deferredPrompt = $event"␍
-     hx-history="false"␍
-     hx-headers='{"X-CSRF-Token": "[..][..]"}'␍
-     @open-edit-modal.window="showEditModal = true; editItemId = $event.detail.id; editNotes = $event.detail.notes; editCustomPrice = $event.detail.price; editGrade = $event.detail.grade; editIsPublic = $event.detail.isPublic; editBinderId = $event.detail.binderId; editCurrencySymbol = ''; editBinders = []; editTrigger = $event.detail.trigger; $nextTick(() => requestAnimationFrame(() => { if (showEditModal &amp;&amp; !editReady) $refs.editCancel.focus(); })); refreshEditorMetadata()"␍
-     @rcard-view-change.window="activeTab = $event.detail.view; moreOpen = false"␍
-     @rcard-scanner-state.window="scannerLoaded = $event.detail.loaded"␍
-     @rcard-navigation-error.window="navigationError = $event.detail.message"␍
-     @rcard-navigation-clear.window="navigationError = ''">␍
- ␍
-     <a data-i18n href="#main-content" class="skip-link">Skip to content</a>␍
- ␍
-     ␍
-     <header class="app-header"␍
-         style="padding-top: env(safe-area-inset-top)">␍
-         <div class="flex h-16 w-full max-w-6xl items-center justify-between px-4 mx-auto sm:px-6">␍
-             <div class="flex min-w-0 items-center gap-2.5">␍
-                 <img src="/static/img/logo-128.webp?[..]" alt="" class="size-8 object-contain" width="32" height="32">␍
-                 <h1 data-i18n class="font-display text-xl font-extrabold tracking-[-0.035em] text-zinc-100">Rcard</h1>␍
-             </div>␍
-             <div class="flex items-center gap-3">␍
-                 ␍
-                 <div class="hidden sm:flex flex-col items-end gap-1.5">␍
-                     <span class="text-xs font-semibold uppercase tracking-wider text-red-400 font-mono">Novice Collector</span>␍
-                     <div class="w-24 h-1.5 bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                         <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full"␍
-                             x-init="$el.style.width = '24%'"></div>␍
-                     </div>␍
-                 </div>␍
-                 ␍
-                 <div class="relative" x-data="{ open: false }">␍
-                     <button data-i18n-attrs="aria-label" type="button" @click="open = !open" @keydown.escape="open = false"␍
-                         :aria-expanded="open.toString()" aria-haspopup="menu" aria-label="Open account menu"␍
-                     class="flex size-11 min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-2xl border border-red-500/30 bg-red-950/40 text-red-400 transition-colors hover:bg-red-900/60 hover:text-red-300 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-500">␍
-                         <span class="material-symbols-outlined">account_circle</span>␍
-                     </button>␍
- ␍
-                     ␍
-                     <div data-i18n-attrs="aria-label" x-show="open" @click.away="open = false" x-transition:enter="transition ease-out duration-100"␍
-                         role="menu" aria-label="Account actions"␍
-                         x-transition:enter-start="transform opacity-0 scale-95"␍
-                         x-transition:enter-end="transform opacity-100 scale-100"␍
-                         x-transition:leave="transition ease-in duration-75"␍
-                         x-transition:leave-start="transform opacity-100 scale-100"␍
-                         x-transition:leave-end="transform opacity-0 scale-95"␍
-                         class="absolute right-0 mt-2 w-52 card shadow-lg z-[60] overflow-hidden"␍
-                         x-cloak>␍
-                         <div class="px-4 py-3 border-b border-red-500/20">␍
-                             <p class="text-xs font-semibold text-red-400 font-mono uppercase tracking-wider">Novice Collector␍
-                             </p>␍
-                             <p data-i18n class="text-sm font-semibold text-zinc-100 truncate">My account</p>␍
-                         </div>␍
-                         <div class="p-1.5">␍
-                             <a href="/?view=settings" hx-get="/settings" hx-target="#main-content"␍
-                                 role="menuitem"␍
-                                 hx-push-url="/?view=settings" @click="activeTab = 'settings'; open = false"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:bg-red-500/15 hover:text-red-400 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">person</span>␍
-                                 <span data-i18n>Settings</span>␍
-                             </a>␍
-                             <button type="button" role="menuitem" hx-post="/auth/logout"␍
-                                 @click="try { localStorage.removeItem('htmx-history-cache'); } catch (_) {}"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:text-red-400 hover:bg-red-950/60 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">logout</span>␍
-                                 <span data-i18n>Log out</span>␍
-                             </button>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-         </div>␍
-     </header>␍
- ␍
-     <aside data-i18n-attrs="aria-label" class="app-sidebar" aria-label="Collection workspace" hx-sync="#main-content:replace">␍
-         <a data-i18n class="sidebar-link sidebar-scan" href="/?view=scan" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan" @click="activeTab = 'scan'"><span class="material-symbols-outlined" aria-hidden="true">center_focus_strong</span>Scan a card</a>␍
-         <nav data-i18n-attrs="aria-label" aria-label="Desktop navigation">␍
-             <a data-i18n class="sidebar-link" href="/?view=home" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home" @click="activeTab = 'home'" :aria-current="activeTab === 'home' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">style</span>My collection</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=wantlist" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist" @click="activeTab = 'wantlist'" :aria-current="activeTab === 'wantlist' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">favorite</span>Grails</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=binders" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders" @click="activeTab = 'binders'" :aria-current="activeTab === 'binders' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">folder</span>Binders</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=trade" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade" @click="activeTab = 'trade'" :aria-current="activeTab === 'trade' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">swap_horiz</span>Trade analyzer</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=errors" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors" @click="activeTab = 'errors'" :aria-current="activeTab === 'errors' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">warning</span>Misprints</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=settings" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings" @click="activeTab = 'settings'" :aria-current="activeTab === 'settings' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">settings</span>Settings</a>␍
-         </nav>␍
-         <p data-i18n class="mt-auto px-3 pt-6 text-xs leading-5 text-zinc-500 dark:text-zinc-400">Your cards.<br>Your collection.</p>␍
-     </aside>␍
- ␍
-     <div data-i18n x-show="navigationError" x-cloak role="alert" data-testid="navigation-error"␍
-         class="fixed inset-x-4 top-[max(1rem,env(safe-area-inset-top))] z-[90] mx-auto max-w-md rounded-xl border border-red-500/40 bg-[#0c0d12]/95 p-4 text-sm text-red-200 shadow-[0_0_20px_rgba(239,68,68,0.25)]">␍
-         <p data-i18n x-text="navigationError"></p>␍
-         <div class="mt-3 flex flex-wrap gap-2">␍
-             <button data-i18n type="button" class="btn-primary" onclick="retryNavigation()" data-testid="navigation-retry">Try again</button>␍
-             <button data-i18n type="button" class="btn-secondary" @click="navigationError = ''">Dismiss</button>␍
-         </div>␍
-     </div>␍
- ␍
-     <main id="main-content" tabindex="-1" class="app-main"␍
-         hx-get="/dashboard" hx-trigger="load" hx-sync="this:replace">␍
-         ␍
-         ␍
-         <div class="space-y-6 htmx-indicator" id="dashboard-skeleton">␍
-             <div class="card p-6 h-44 skeleton"></div>␍
-             <div class="flex gap-4 overflow-hidden">␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[200px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-             </div>␍
-             <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-             </div>␍
-         </div>␍
-     </main>␍
- ␍
-     ␍
-     <nav data-i18n-attrs="aria-label" hx-sync="#main-content:replace" class="app-bottom-nav" aria-label="Primary">␍
-         <div class="relative mx-auto flex w-full max-w-lg items-stretch gap-0.5 px-2">␍
-             <button data-nav-item @click="activeTab = 'home'; moreOpen = false" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'home' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'home' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'home' && 'fill-icon'">home</span>␍
-                 <span data-i18n class="nav-label">Vault</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'wantlist'; moreOpen = false" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'wantlist' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'wantlist' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'wantlist' && 'fill-icon'">favorite</span>␍
-                 <span data-i18n class="nav-label">Grails</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'scan'; moreOpen = false" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'scan' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'scan' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon rounded-xl bg-red-600 px-2 py-1 text-white shadow-md shadow-red-950/40" aria-hidden="true">center_focus_strong</span>␍
-                 <span data-i18n class="nav-label">Scan</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'binders'; moreOpen = false" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'binders' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'binders' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'binders' && 'fill-icon'">style</span>␍
-                 <span data-i18n class="nav-label">Binders</span>␍
-             </button>␍
-             <button data-nav-item type="button" @click="moreOpen = !moreOpen"␍
-                 class="nav-item min-h-11 min-w-11" :class="(activeTab === 'errors' || activeTab === 'trade' || moreOpen) && 'nav-item-active'"␍
-                 :aria-expanded="moreOpen.toString()" aria-controls="more-navigation">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true">more_horiz</span>␍
-                 <span data-i18n class="nav-label">More</span>␍
-             </button>␍
- ␍
-             <div data-i18n-attrs="aria-label" id="more-navigation" data-testid="more-navigation" x-show="moreOpen" x-cloak␍
-                 @click.outside="moreOpen = false" @keydown.escape.window="moreOpen = false"␍
-                 x-transition.origin.bottom.right␍
-                 class="card absolute bottom-[calc(4.5rem+env(safe-area-inset-bottom))] right-3 z-[70] w-56 overflow-hidden p-2 shadow-xl"␍
-                 role="menu" aria-label="More destinations">␍
-                 <button role="menuitem" @click="activeTab = 'errors'; moreOpen = false" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">warning</span><span data-i18n>Misprints</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'trade'; moreOpen = false" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">swap_horiz</span><span data-i18n>Trade analyzer</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'settings'; moreOpen = false" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">settings</span><span data-i18n>Settings</span>␍
-                 </button>␍
-                 <button role="menuitem" x-show="deferredPrompt || (isIOS && !isPwaInstalled)" @click="moreOpen = false; showPwaPrompt = true"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">install_mobile</span><span data-i18n>Install app</span>␍
-                 </button>␍
-             </div>␍
-         </div>␍
-     </nav>␍
- ␍
-     ␍
-     <div x-data="{ toasts: [] }" x-cloak role="status" aria-live="polite" aria-atomic="true"␍
-         @notify.window="toasts.push({ id: Date.now(), msg: $event.detail.msg, type: $event.detail.type }); setTimeout(() => toasts.shift(), 3000)"␍
-         class="fixed top-4 inset-x-4 z-[100] flex flex-col items-center gap-2 pointer-events-none">␍
-         <template x-for="toast in toasts" :key="toast.id">␍
-             <div x-transition.duration.300ms class="card px-4 py-3 shadow-lg flex items-center gap-3 w-full max-w-sm"␍
-                 :class="toast.type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-                 <span class="material-symbols-outlined text-lg"␍
-                     :class="toast.type === 'error' ? 'text-red-600 dark:text-red-300' : 'text-red-400 font-mono'"␍
-                     x-text="toast.type === 'error' ? 'error' : 'check_circle'"></span>␍
-                 <p data-i18n class="text-sm font-semibold" x-text="toast.msg"></p>␍
-             </div>␍
-         </template>␍
-     </div>␍
- ␍
-     ␍
-     <div id="edit-modal" x-show="showEditModal" x-cloak role="dialog" aria-modal="true"␍
-         aria-labelledby="edit-modal-title" @keydown.escape.window="if (showEditModal) { showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) }"␍
-         class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm"␍
-         @click.self="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">␍
-         <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 space-y-4 max-h-[90dvh] overflow-y-auto"␍
-             style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))">␍
-             <h3 data-i18n id="edit-modal-title" class="text-xl font-bold text-zinc-100">Edit Card Details</h3>␍
-             <p data-i18n x-show="editLoading" role="status" class="text-sm text-zinc-600 dark:text-zinc-300">Loading current binders and currency…</p>␍
-             <p data-i18n x-show="editError" x-text="editError" role="alert" aria-live="assertive"␍
-                 class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-             <button data-i18n type="button" x-show="!editReady &amp;&amp; !editLoading" @click="refreshEditorMetadata()"␍
-                 data-testid="edit-metadata-retry" class="btn-secondary">Try again</button>␍
-             <form id="edit-form" hx-post="/portfolio/edit" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to save card details' }"␍
-                 class="space-y-4">␍
-                 <input id="edit-item-id" type="hidden" name="item_id" :value="editItemId">␍
-                 <div>␍
-                     <label data-i18n for="edit-custom-price" class="label">Custom price override <span x-show="editCurrencySymbol">(<span x-text="editCurrencySymbol"></span>)</span></label>␍
-                     <input id="edit-custom-price" x-ref="editPrice" :disabled="!editReady" type="number" step="0.01" name="custom_price" :value="editCustomPrice"␍
-                         @input="editCustomPrice = $event.target.value"␍
-                         class="input">␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-notes" class="label">Private notes (e.g. miscut, error)</label>␍
-                     <textarea id="edit-notes" :disabled="!editReady" name="notes" :value="editNotes" @input="editNotes = $event.target.value"␍
-                         class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-grade" class="label">Grade</label>␍
-                     <input data-i18n-attrs="placeholder" id="edit-grade" :disabled="!editReady" type="text" name="grade" x-model="editGrade" placeholder="e.g. 9.5"␍
-                         class="input">␍
-                 </div>␍
-                 <label data-i18n class="flex items-center gap-2.5 min-h-11 text-sm text-zinc-700 dark:text-zinc-200 cursor-pointer">␍
-                     <input type="checkbox" :disabled="!editReady" name="is_public" value="true" x-model="editIsPublic"␍
-                         class="w-5 h-5 accent-red-600">␍
-                     Show this card in my public vault␍
-                 </label>␍
-                 <div class="flex gap-3">␍
-                     <button data-i18n type="button" x-ref="editCancel" class="btn-secondary flex-1"␍
-                         @click="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">Cancel</button>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary flex-1">Save changes</button>␍
-                 </div>␍
-             </form>␍
-             <form hx-post="/portfolio/binder" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to move card' }"␍
-                 class="space-y-3 border-t border-red-500/25 pt-4">␍
-                 <input type="hidden" name="item_id" :value="editItemId">␍
-                 <label data-i18n for="edit-binder" class="label">Binder</label>␍
-                 <div class="flex gap-3">␍
-                     <select id="edit-binder" x-ref="editBinder" :disabled="!editReady" name="binder_id" x-model="editBinderId"␍
-                         class="input flex-1">␍
-                         <option data-i18n value="">Main vault (unfiled)</option>␍
-                         <template x-for="binder in editBinders" :key="binder.id">␍
-                             <option :value="binder.id" x-text="binder.name"></option>␍
-                         </template>␍
-                     </select>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary">Move</button>␍
-                 </div>␍
-             </form>␍
-             <button data-i18n type="button" :disabled="!editReady" hx-post="/portfolio/delete" hx-include="#edit-item-id" hx-swap="none"␍
-                 data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your vault?"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to remove card' }"␍
-                 class="btn-danger w-full">␍
-                 Remove from vault␍
-             </button>␍
-         </div>␍
-     </div>␍
- ␍
-     ␍
-     <div x-show="showPwaPrompt" x-transition:enter="transition ease-out duration-500"␍
-         x-transition:enter-start="translate-y-full opacity-0" x-transition:enter-end="translate-y-0 opacity-100"␍
-         class="fixed bottom-24 inset-x-4 z-[110] sm:max-w-md sm:left-auto sm:right-4" x-cloak>␍
-         <div class="card p-5 shadow-xl border-red-500/30">␍
-             <div class="flex items-start gap-4">␍
-                 <div␍
-                     class="w-12 h-12 rounded-2xl bg-red-950/40 border border-red-500/30 text-red-400 flex items-center justify-center flex-shrink-0">␍
-                     <img data-i18n-attrs="alt" src="/static/img/logo-128.webp?[..]" alt="Rcard" class="w-8 h-8">␍
-                 </div>␍
-                 <div class="flex-1">␍
-                     <h4 data-i18n class="text-base font-bold text-zinc-100 tracking-tight">Add to home screen</h4>␍
-                     <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mt-1 leading-relaxed">Install Rcard as an app␍
-                         for the fastest collection experience.</p>␍
-                 </div>␍
-                 <button data-i18n-attrs="aria-label" @click="showPwaPrompt = false" class="btn-ghost min-h-11 px-2 -mr-2 -mt-1"␍
-                     aria-label="Dismiss install prompt">␍
-                     <span class="material-symbols-outlined text-lg">close</span>␍
-                 </button>␍
-             </div>␍
- ␍
-             <div class="mt-4 flex gap-3">␍
-                 <template x-if="!isIOS">␍
-                     <button data-i18n @click="␍
-                         if (deferredPrompt) {␍
-                             deferredPrompt.prompt();␍
-                             deferredPrompt.userChoice.then((choiceResult) => {␍
-                                 if (choiceResult.outcome === 'accepted') {␍
-                                     showPwaPrompt = false;␍
-                                 }␍
-                                 deferredPrompt = null;␍
-                             });␍
-                         }"␍
-                         class="btn-primary flex-1">␍
-                         Install now␍
-                     </button>␍
-                 </template>␍
- ␍
-                 <template x-if="isIOS">␍
-                     <div class="flex-1 flex flex-col gap-3">␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">ios_share</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Tap Share</span>␍
-                         </div>␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">add_box</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Add to Home Screen</span>␍
-                         </div>␍
-                         <button data-i18n @click="showPwaPrompt = false"␍
-                             class="btn-ghost self-center text-sm">I'll do it later</button>␍
-                     </div>␍
-                 </template>␍
-             </div>␍
-         </div>␍
-     </div>␍
- ␍
-     <script>␍
-         function openEditModalFromButton(button) {␍
-             window.dispatchEvent(new CustomEvent('open-edit-modal', {␍
-                 detail: {␍
-                     id: button.dataset.id,␍
-                     notes: button.dataset.notes,␍
-                     price: button.dataset.price,␍
-                     grade: button.dataset.grade,␍
-                     isPublic: button.dataset.public === 'true',␍
-                     binderId: button.dataset.binderId,␍
-                     trigger: button␍
-                 }␍
-             }));␍
-         }␍
-     </script>␍
- </body>␍
- ␍
- </html>␍
+ 404 page not found
```

### 021b-auth-view-errors

Arguments: `GET '/?view=errors'`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="utf-8" />␍
-     <meta content="width=device-width, initial-scale=1, viewport-fit=cover" name="viewport" />␍
-     <title data-i18n>Rcard — Your TCG Collection</title>␍
-     <link rel="stylesheet" href="/static/css/pack-navigation.css?[..]">␍
-     <script src="/static/js/pack-navigation.js?[..]"></script>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/scanner.js?[..]" defer></script>␍
-     <script src="/static/js/measure.js?[..]" defer></script>␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <script src="/static/js/vault.js?[..]" defer></script>␍
-     <script src="/static/js/dialogs.js?[..]" defer></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <link rel="stylesheet" href="/static/css/measure.css?[..]">␍
-     <link rel="manifest" href="/static/manifest.json?[..]">␍
-     <meta name="mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">␍
-     <meta name="apple-mobile-web-app-title" content="Rcard">␍
-     <meta name="theme-color" content="#050505">␍
-     <meta name="csrf-token" content="[..]==">␍
-     <script>␍
-         if ('serviceWorker' in navigator) {␍
-             window.addEventListener('load', () => {␍
-                 navigator.serviceWorker.register('/sw.js?[..]', { scope: '/' })␍
-                     .catch((error) => console.warn('Service worker registration failed', error));␍
-             });␍
-         }␍
-     </script>␍
- </head>␍
- ␍
- <body class="min-h-dvh overflow-x-hidden" :class="{ 'scanner-active': scannerLoaded }" x-data="{␍
-           activeTab: 'errors',␍
-           scannerLoaded: false,␍
-           navigationError: '',␍
-           moreOpen: false,␍
-           showEditModal: false,␍
-           editItemId: '',␍
-           editNotes: '',␍
-           editCustomPrice: '',␍
-           editGrade: '',␍
-           editIsPublic: false,␍
-           editBinderId: '',␍
-           editError: '',␍
-           editLoading: false,␍
-           editReady: false,␍
-           editCurrencySymbol: '',␍
-           editBinders: [],␍
-           editMetadataEpoch: 0,␍
-           async refreshEditorMetadata() {␍
-               const epoch = ++this.editMetadataEpoch;␍
-               this.editReady = false;␍
-               this.editLoading = true;␍
-               this.editError = '';␍
-               try {␍
-                   const response = await fetch('/portfolio/editor-metadata', { cache: 'no-store', headers: { Accept: 'application/json' } });␍
-                   if (!response.ok) throw new Error('Metadata unavailable');␍
-                   const data = await response.json();␍
-                   const symbol = { EUR: '€', USD: '$' }[data.currency];␍
-                   if (!symbol || data.currency_symbol !== symbol || !Array.isArray(data.binders) || data.binders.some(binder => typeof binder.id !== 'string' || typeof binder.name !== 'string')) throw new Error('Invalid metadata');␍
-                   if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                   this.editBinders = data.binders;␍
-                   this.editCurrencySymbol = symbol;␍
-                   this.editReady = true;␍
-                   this.$nextTick(() => {␍
-                       if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                       this.$refs.editBinder.value = this.editBinderId;␍
-                       requestAnimationFrame(() => {␍
-                           if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.$refs.editPrice.focus();␍
-                       });␍
-                   });␍
-               } catch {␍
-                   if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.editError = 'Could not load current binders and currency. Try again.';␍
-               } finally {␍
-                   if (epoch === this.editMetadataEpoch) this.editLoading = false;␍
-               }␍
-           },␍
-           editTrigger: null,␍
-           deferredPrompt: null,␍
-           showPwaPrompt: false,␍
-           isIOS: /iPad|iPhone|iPod/.test(navigator.userAgent) && !window.MSStream,␍
-           isPwaInstalled: window.matchMedia('(display-mode: standalone)').matches␍
-       }" @beforeinstallprompt.window="$event.preventDefault(); deferredPrompt = $event"␍
-     hx-history="false"␍
-     hx-headers='{"X-CSRF-Token": "[..]=="}'␍
-     @open-edit-modal.window="showEditModal = true; editItemId = $event.detail.id; editNotes = $event.detail.notes; editCustomPrice = $event.detail.price; editGrade = $event.detail.grade; editIsPublic = $event.detail.isPublic; editBinderId = $event.detail.binderId; editCurrencySymbol = ''; editBinders = []; editTrigger = $event.detail.trigger; $nextTick(() => requestAnimationFrame(() => { if (showEditModal &amp;&amp; !editReady) $refs.editCancel.focus(); })); refreshEditorMetadata()"␍
-     @rcard-view-change.window="activeTab = $event.detail.view; moreOpen = false"␍
-     @rcard-scanner-state.window="scannerLoaded = $event.detail.loaded"␍
-     @rcard-navigation-error.window="navigationError = $event.detail.message"␍
-     @rcard-navigation-clear.window="navigationError = ''">␍
- ␍
-     <a data-i18n href="#main-content" class="skip-link">Skip to content</a>␍
- ␍
-     ␍
-     <header class="app-header"␍
-         style="padding-top: env(safe-area-inset-top)">␍
-         <div class="flex h-16 w-full max-w-6xl items-center justify-between px-4 mx-auto sm:px-6">␍
-             <div class="flex min-w-0 items-center gap-2.5">␍
-                 <img src="/static/img/logo-128.webp?[..]" alt="" class="size-8 object-contain" width="32" height="32">␍
-                 <h1 data-i18n class="font-display text-xl font-extrabold tracking-[-0.035em] text-zinc-100">Rcard</h1>␍
-             </div>␍
-             <div class="flex items-center gap-3">␍
-                 ␍
-                 <div class="hidden sm:flex flex-col items-end gap-1.5">␍
-                     <span class="text-xs font-semibold uppercase tracking-wider text-red-400 font-mono">Novice Collector</span>␍
-                     <div class="w-24 h-1.5 bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                         <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full"␍
-                             x-init="$el.style.width = '24%'"></div>␍
-                     </div>␍
-                 </div>␍
-                 ␍
-                 <div class="relative" x-data="{ open: false }">␍
-                     <button data-i18n-attrs="aria-label" type="button" @click="open = !open" @keydown.escape="open = false"␍
-                         :aria-expanded="open.toString()" aria-haspopup="menu" aria-label="Open account menu"␍
-                     class="flex size-11 min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-2xl border border-red-500/30 bg-red-950/40 text-red-400 transition-colors hover:bg-red-900/60 hover:text-red-300 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-500">␍
-                         <span class="material-symbols-outlined">account_circle</span>␍
-                     </button>␍
- ␍
-                     ␍
-                     <div data-i18n-attrs="aria-label" x-show="open" @click.away="open = false" x-transition:enter="transition ease-out duration-100"␍
-                         role="menu" aria-label="Account actions"␍
-                         x-transition:enter-start="transform opacity-0 scale-95"␍
-                         x-transition:enter-end="transform opacity-100 scale-100"␍
-                         x-transition:leave="transition ease-in duration-75"␍
-                         x-transition:leave-start="transform opacity-100 scale-100"␍
-                         x-transition:leave-end="transform opacity-0 scale-95"␍
-                         class="absolute right-0 mt-2 w-52 card shadow-lg z-[60] overflow-hidden"␍
-                         x-cloak>␍
-                         <div class="px-4 py-3 border-b border-red-500/20">␍
-                             <p class="text-xs font-semibold text-red-400 font-mono uppercase tracking-wider">Novice Collector␍
-                             </p>␍
-                             <p data-i18n class="text-sm font-semibold text-zinc-100 truncate">My account</p>␍
-                         </div>␍
-                         <div class="p-1.5">␍
-                             <a href="/?view=settings" hx-get="/settings" hx-target="#main-content"␍
-                                 role="menuitem"␍
-                                 hx-push-url="/?view=settings" @click="activeTab = 'settings'; open = false"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:bg-red-500/15 hover:text-red-400 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">person</span>␍
-                                 <span data-i18n>Settings</span>␍
-                             </a>␍
-                             <button type="button" role="menuitem" hx-post="/auth/logout"␍
-                                 @click="try { localStorage.removeItem('htmx-history-cache'); } catch (_) {}"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:text-red-400 hover:bg-red-950/60 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">logout</span>␍
-                                 <span data-i18n>Log out</span>␍
-                             </button>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-         </div>␍
-     </header>␍
- ␍
-     <aside data-i18n-attrs="aria-label" class="app-sidebar" aria-label="Collection workspace" hx-sync="#main-content:replace">␍
-         <a data-i18n class="sidebar-link sidebar-scan" href="/?view=scan" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan" @click="activeTab = 'scan'"><span class="material-symbols-outlined" aria-hidden="true">center_focus_strong</span>Scan a card</a>␍
-         <nav data-i18n-attrs="aria-label" aria-label="Desktop navigation">␍
-             <a data-i18n class="sidebar-link" href="/?view=home" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home" @click="activeTab = 'home'" :aria-current="activeTab === 'home' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">style</span>My collection</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=wantlist" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist" @click="activeTab = 'wantlist'" :aria-current="activeTab === 'wantlist' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">favorite</span>Grails</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=binders" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders" @click="activeTab = 'binders'" :aria-current="activeTab === 'binders' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">folder</span>Binders</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=trade" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade" @click="activeTab = 'trade'" :aria-current="activeTab === 'trade' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">swap_horiz</span>Trade analyzer</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=errors" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors" @click="activeTab = 'errors'" :aria-current="activeTab === 'errors' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">warning</span>Misprints</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=settings" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings" @click="activeTab = 'settings'" :aria-current="activeTab === 'settings' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">settings</span>Settings</a>␍
-         </nav>␍
-         <p data-i18n class="mt-auto px-3 pt-6 text-xs leading-5 text-zinc-500 dark:text-zinc-400">Your cards.<br>Your collection.</p>␍
-     </aside>␍
- ␍
-     <div data-i18n x-show="navigationError" x-cloak role="alert" data-testid="navigation-error"␍
-         class="fixed inset-x-4 top-[max(1rem,env(safe-area-inset-top))] z-[90] mx-auto max-w-md rounded-xl border border-red-500/40 bg-[#0c0d12]/95 p-4 text-sm text-red-200 shadow-[0_0_20px_rgba(239,68,68,0.25)]">␍
-         <p data-i18n x-text="navigationError"></p>␍
-         <div class="mt-3 flex flex-wrap gap-2">␍
-             <button data-i18n type="button" class="btn-primary" onclick="retryNavigation()" data-testid="navigation-retry">Try again</button>␍
-             <button data-i18n type="button" class="btn-secondary" @click="navigationError = ''">Dismiss</button>␍
-         </div>␍
-     </div>␍
- ␍
-     <main id="main-content" tabindex="-1" class="app-main"␍
-         hx-get="/errors" hx-trigger="load" hx-sync="this:replace">␍
-         ␍
-         ␍
-         <div class="space-y-6 htmx-indicator" id="dashboard-skeleton">␍
-             <div class="card p-6 h-44 skeleton"></div>␍
-             <div class="flex gap-4 overflow-hidden">␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[200px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-             </div>␍
-             <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-             </div>␍
-         </div>␍
-     </main>␍
- ␍
-     ␍
-     <nav data-i18n-attrs="aria-label" hx-sync="#main-content:replace" class="app-bottom-nav" aria-label="Primary">␍
-         <div class="relative mx-auto flex w-full max-w-lg items-stretch gap-0.5 px-2">␍
-             <button data-nav-item @click="activeTab = 'home'; moreOpen = false" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'home' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'home' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'home' && 'fill-icon'">home</span>␍
-                 <span data-i18n class="nav-label">Vault</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'wantlist'; moreOpen = false" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'wantlist' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'wantlist' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'wantlist' && 'fill-icon'">favorite</span>␍
-                 <span data-i18n class="nav-label">Grails</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'scan'; moreOpen = false" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'scan' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'scan' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon rounded-xl bg-red-600 px-2 py-1 text-white shadow-md shadow-red-950/40" aria-hidden="true">center_focus_strong</span>␍
-                 <span data-i18n class="nav-label">Scan</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'binders'; moreOpen = false" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'binders' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'binders' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'binders' && 'fill-icon'">style</span>␍
-                 <span data-i18n class="nav-label">Binders</span>␍
-             </button>␍
-             <button data-nav-item type="button" @click="moreOpen = !moreOpen"␍
-                 class="nav-item min-h-11 min-w-11" :class="(activeTab === 'errors' || activeTab === 'trade' || moreOpen) && 'nav-item-active'"␍
-                 :aria-expanded="moreOpen.toString()" aria-controls="more-navigation">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true">more_horiz</span>␍
-                 <span data-i18n class="nav-label">More</span>␍
-             </button>␍
- ␍
-             <div data-i18n-attrs="aria-label" id="more-navigation" data-testid="more-navigation" x-show="moreOpen" x-cloak␍
-                 @click.outside="moreOpen = false" @keydown.escape.window="moreOpen = false"␍
-                 x-transition.origin.bottom.right␍
-                 class="card absolute bottom-[calc(4.5rem+env(safe-area-inset-bottom))] right-3 z-[70] w-56 overflow-hidden p-2 shadow-xl"␍
-                 role="menu" aria-label="More destinations">␍
-                 <button role="menuitem" @click="activeTab = 'errors'; moreOpen = false" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">warning</span><span data-i18n>Misprints</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'trade'; moreOpen = false" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">swap_horiz</span><span data-i18n>Trade analyzer</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'settings'; moreOpen = false" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">settings</span><span data-i18n>Settings</span>␍
-                 </button>␍
-                 <button role="menuitem" x-show="deferredPrompt || (isIOS && !isPwaInstalled)" @click="moreOpen = false; showPwaPrompt = true"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">install_mobile</span><span data-i18n>Install app</span>␍
-                 </button>␍
-             </div>␍
-         </div>␍
-     </nav>␍
- ␍
-     ␍
-     <div x-data="{ toasts: [] }" x-cloak role="status" aria-live="polite" aria-atomic="true"␍
-         @notify.window="toasts.push({ id: Date.now(), msg: $event.detail.msg, type: $event.detail.type }); setTimeout(() => toasts.shift(), 3000)"␍
-         class="fixed top-4 inset-x-4 z-[100] flex flex-col items-center gap-2 pointer-events-none">␍
-         <template x-for="toast in toasts" :key="toast.id">␍
-             <div x-transition.duration.300ms class="card px-4 py-3 shadow-lg flex items-center gap-3 w-full max-w-sm"␍
-                 :class="toast.type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-                 <span class="material-symbols-outlined text-lg"␍
-                     :class="toast.type === 'error' ? 'text-red-600 dark:text-red-300' : 'text-red-400 font-mono'"␍
-                     x-text="toast.type === 'error' ? 'error' : 'check_circle'"></span>␍
-                 <p data-i18n class="text-sm font-semibold" x-text="toast.msg"></p>␍
-             </div>␍
-         </template>␍
-     </div>␍
- ␍
-     ␍
-     <div id="edit-modal" x-show="showEditModal" x-cloak role="dialog" aria-modal="true"␍
-         aria-labelledby="edit-modal-title" @keydown.escape.window="if (showEditModal) { showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) }"␍
-         class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm"␍
-         @click.self="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">␍
-         <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 space-y-4 max-h-[90dvh] overflow-y-auto"␍
-             style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))">␍
-             <h3 data-i18n id="edit-modal-title" class="text-xl font-bold text-zinc-100">Edit Card Details</h3>␍
-             <p data-i18n x-show="editLoading" role="status" class="text-sm text-zinc-600 dark:text-zinc-300">Loading current binders and currency…</p>␍
-             <p data-i18n x-show="editError" x-text="editError" role="alert" aria-live="assertive"␍
-                 class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-             <button data-i18n type="button" x-show="!editReady &amp;&amp; !editLoading" @click="refreshEditorMetadata()"␍
-                 data-testid="edit-metadata-retry" class="btn-secondary">Try again</button>␍
-             <form id="edit-form" hx-post="/portfolio/edit" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to save card details' }"␍
-                 class="space-y-4">␍
-                 <input id="edit-item-id" type="hidden" name="item_id" :value="editItemId">␍
-                 <div>␍
-                     <label data-i18n for="edit-custom-price" class="label">Custom price override <span x-show="editCurrencySymbol">(<span x-text="editCurrencySymbol"></span>)</span></label>␍
-                     <input id="edit-custom-price" x-ref="editPrice" :disabled="!editReady" type="number" step="0.01" name="custom_price" :value="editCustomPrice"␍
-                         @input="editCustomPrice = $event.target.value"␍
-                         class="input">␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-notes" class="label">Private notes (e.g. miscut, error)</label>␍
-                     <textarea id="edit-notes" :disabled="!editReady" name="notes" :value="editNotes" @input="editNotes = $event.target.value"␍
-                         class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-grade" class="label">Grade</label>␍
-                     <input data-i18n-attrs="placeholder" id="edit-grade" :disabled="!editReady" type="text" name="grade" x-model="editGrade" placeholder="e.g. 9.5"␍
-                         class="input">␍
-                 </div>␍
-                 <label data-i18n class="flex items-center gap-2.5 min-h-11 text-sm text-zinc-700 dark:text-zinc-200 cursor-pointer">␍
-                     <input type="checkbox" :disabled="!editReady" name="is_public" value="true" x-model="editIsPublic"␍
-                         class="w-5 h-5 accent-red-600">␍
-                     Show this card in my public vault␍
-                 </label>␍
-                 <div class="flex gap-3">␍
-                     <button data-i18n type="button" x-ref="editCancel" class="btn-secondary flex-1"␍
-                         @click="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">Cancel</button>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary flex-1">Save changes</button>␍
-                 </div>␍
-             </form>␍
-             <form hx-post="/portfolio/binder" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to move card' }"␍
-                 class="space-y-3 border-t border-red-500/25 pt-4">␍
-                 <input type="hidden" name="item_id" :value="editItemId">␍
-                 <label data-i18n for="edit-binder" class="label">Binder</label>␍
-                 <div class="flex gap-3">␍
-                     <select id="edit-binder" x-ref="editBinder" :disabled="!editReady" name="binder_id" x-model="editBinderId"␍
-                         class="input flex-1">␍
-                         <option data-i18n value="">Main vault (unfiled)</option>␍
-                         <template x-for="binder in editBinders" :key="binder.id">␍
-                             <option :value="binder.id" x-text="binder.name"></option>␍
-                         </template>␍
-                     </select>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary">Move</button>␍
-                 </div>␍
-             </form>␍
-             <button data-i18n type="button" :disabled="!editReady" hx-post="/portfolio/delete" hx-include="#edit-item-id" hx-swap="none"␍
-                 data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your vault?"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to remove card' }"␍
-                 class="btn-danger w-full">␍
-                 Remove from vault␍
-             </button>␍
-         </div>␍
-     </div>␍
- ␍
-     ␍
-     <div x-show="showPwaPrompt" x-transition:enter="transition ease-out duration-500"␍
-         x-transition:enter-start="translate-y-full opacity-0" x-transition:enter-end="translate-y-0 opacity-100"␍
-         class="fixed bottom-24 inset-x-4 z-[110] sm:max-w-md sm:left-auto sm:right-4" x-cloak>␍
-         <div class="card p-5 shadow-xl border-red-500/30">␍
-             <div class="flex items-start gap-4">␍
-                 <div␍
-                     class="w-12 h-12 rounded-2xl bg-red-950/40 border border-red-500/30 text-red-400 flex items-center justify-center flex-shrink-0">␍
-                     <img data-i18n-attrs="alt" src="/static/img/logo-128.webp?[..]" alt="Rcard" class="w-8 h-8">␍
-                 </div>␍
-                 <div class="flex-1">␍
-                     <h4 data-i18n class="text-base font-bold text-zinc-100 tracking-tight">Add to home screen</h4>␍
-                     <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mt-1 leading-relaxed">Install Rcard as an app␍
-                         for the fastest collection experience.</p>␍
-                 </div>␍
-                 <button data-i18n-attrs="aria-label" @click="showPwaPrompt = false" class="btn-ghost min-h-11 px-2 -mr-2 -mt-1"␍
-                     aria-label="Dismiss install prompt">␍
-                     <span class="material-symbols-outlined text-lg">close</span>␍
-                 </button>␍
-             </div>␍
- ␍
-             <div class="mt-4 flex gap-3">␍
-                 <template x-if="!isIOS">␍
-                     <button data-i18n @click="␍
-                         if (deferredPrompt) {␍
-                             deferredPrompt.prompt();␍
-                             deferredPrompt.userChoice.then((choiceResult) => {␍
-                                 if (choiceResult.outcome === 'accepted') {␍
-                                     showPwaPrompt = false;␍
-                                 }␍
-                                 deferredPrompt = null;␍
-                             });␍
-                         }"␍
-                         class="btn-primary flex-1">␍
-                         Install now␍
-                     </button>␍
-                 </template>␍
- ␍
-                 <template x-if="isIOS">␍
-                     <div class="flex-1 flex flex-col gap-3">␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">ios_share</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Tap Share</span>␍
-                         </div>␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">add_box</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Add to Home Screen</span>␍
-                         </div>␍
-                         <button data-i18n @click="showPwaPrompt = false"␍
-                             class="btn-ghost self-center text-sm">I'll do it later</button>␍
-                     </div>␍
-                 </template>␍
-             </div>␍
-         </div>␍
-     </div>␍
- ␍
-     <script>␍
-         function openEditModalFromButton(button) {␍
-             window.dispatchEvent(new CustomEvent('open-edit-modal', {␍
-                 detail: {␍
-                     id: button.dataset.id,␍
-                     notes: button.dataset.notes,␍
-                     price: button.dataset.price,␍
-                     grade: button.dataset.grade,␍
-                     isPublic: button.dataset.public === 'true',␍
-                     binderId: button.dataset.binderId,␍
-                     trigger: button␍
-                 }␍
-             }));␍
-         }␍
-     </script>␍
- </body>␍
- ␍
- </html>␍
+ 404 page not found
```

### 021b-auth-view-home

Arguments: `GET '/?view=home'`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="utf-8" />␍
-     <meta content="width=device-width, initial-scale=1, viewport-fit=cover" name="viewport" />␍
-     <title data-i18n>Rcard — Your TCG Collection</title>␍
-     <link rel="stylesheet" href="/static/css/pack-navigation.css?[..]">␍
-     <script src="/static/js/pack-navigation.js?[..]"></script>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/scanner.js?[..]" defer></script>␍
-     <script src="/static/js/measure.js?[..]" defer></script>␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <script src="/static/js/vault.js?[..]" defer></script>␍
-     <script src="/static/js/dialogs.js?[..]" defer></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <link rel="stylesheet" href="/static/css/measure.css?[..]">␍
-     <link rel="manifest" href="/static/manifest.json?[..]">␍
-     <meta name="mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">␍
-     <meta name="apple-mobile-web-app-title" content="Rcard">␍
-     <meta name="theme-color" content="#050505">␍
-     <meta name="csrf-token" content="[..]">␍
-     <script>␍
-         if ('serviceWorker' in navigator) {␍
-             window.addEventListener('load', () => {␍
-                 navigator.serviceWorker.register('/sw.js?[..]', { scope: '/' })␍
-                     .catch((error) => console.warn('Service worker registration failed', error));␍
-             });␍
-         }␍
-     </script>␍
- </head>␍
- ␍
- <body class="min-h-dvh overflow-x-hidden" :class="{ 'scanner-active': scannerLoaded }" x-data="{␍
-           activeTab: 'home',␍
-           scannerLoaded: false,␍
-           navigationError: '',␍
-           moreOpen: false,␍
-           showEditModal: false,␍
-           editItemId: '',␍
-           editNotes: '',␍
-           editCustomPrice: '',␍
-           editGrade: '',␍
-           editIsPublic: false,␍
-           editBinderId: '',␍
-           editError: '',␍
-           editLoading: false,␍
-           editReady: false,␍
-           editCurrencySymbol: '',␍
-           editBinders: [],␍
-           editMetadataEpoch: 0,␍
-           async refreshEditorMetadata() {␍
-               const epoch = ++this.editMetadataEpoch;␍
-               this.editReady = false;␍
-               this.editLoading = true;␍
-               this.editError = '';␍
-               try {␍
-                   const response = await fetch('/portfolio/editor-metadata', { cache: 'no-store', headers: { Accept: 'application/json' } });␍
-                   if (!response.ok) throw new Error('Metadata unavailable');␍
-                   const data = await response.json();␍
-                   const symbol = { EUR: '€', USD: '$' }[data.currency];␍
-                   if (!symbol || data.currency_symbol !== symbol || !Array.isArray(data.binders) || data.binders.some(binder => typeof binder.id !== 'string' || typeof binder.name !== 'string')) throw new Error('Invalid metadata');␍
-                   if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                   this.editBinders = data.binders;␍
-                   this.editCurrencySymbol = symbol;␍
-                   this.editReady = true;␍
-                   this.$nextTick(() => {␍
-                       if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                       this.$refs.editBinder.value = this.editBinderId;␍
-                       requestAnimationFrame(() => {␍
-                           if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.$refs.editPrice.focus();␍
-                       });␍
-                   });␍
-               } catch {␍
-                   if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.editError = 'Could not load current binders and currency. Try again.';␍
-               } finally {␍
-                   if (epoch === this.editMetadataEpoch) this.editLoading = false;␍
-               }␍
-           },␍
-           editTrigger: null,␍
-           deferredPrompt: null,␍
-           showPwaPrompt: false,␍
-           isIOS: /iPad|iPhone|iPod/.test(navigator.userAgent) && !window.MSStream,␍
-           isPwaInstalled: window.matchMedia('(display-mode: standalone)').matches␍
-       }" @beforeinstallprompt.window="$event.preventDefault(); deferredPrompt = $event"␍
-     hx-history="false"␍
-     hx-headers='{"X-CSRF-Token": "[..]"}'␍
-     @open-edit-modal.window="showEditModal = true; editItemId = $event.detail.id; editNotes = $event.detail.notes; editCustomPrice = $event.detail.price; editGrade = $event.detail.grade; editIsPublic = $event.detail.isPublic; editBinderId = $event.detail.binderId; editCurrencySymbol = ''; editBinders = []; editTrigger = $event.detail.trigger; $nextTick(() => requestAnimationFrame(() => { if (showEditModal &amp;&amp; !editReady) $refs.editCancel.focus(); })); refreshEditorMetadata()"␍
-     @rcard-view-change.window="activeTab = $event.detail.view; moreOpen = false"␍
-     @rcard-scanner-state.window="scannerLoaded = $event.detail.loaded"␍
-     @rcard-navigation-error.window="navigationError = $event.detail.message"␍
-     @rcard-navigation-clear.window="navigationError = ''">␍
- ␍
-     <a data-i18n href="#main-content" class="skip-link">Skip to content</a>␍
- ␍
-     ␍
-     <header class="app-header"␍
-         style="padding-top: env(safe-area-inset-top)">␍
-         <div class="flex h-16 w-full max-w-6xl items-center justify-between px-4 mx-auto sm:px-6">␍
-             <div class="flex min-w-0 items-center gap-2.5">␍
-                 <img src="/static/img/logo-128.webp?[..]" alt="" class="size-8 object-contain" width="32" height="32">␍
-                 <h1 data-i18n class="font-display text-xl font-extrabold tracking-[-0.035em] text-zinc-100">Rcard</h1>␍
-             </div>␍
-             <div class="flex items-center gap-3">␍
-                 ␍
-                 <div class="hidden sm:flex flex-col items-end gap-1.5">␍
-                     <span class="text-xs font-semibold uppercase tracking-wider text-red-400 font-mono">Novice Collector</span>␍
-                     <div class="w-24 h-1.5 bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                         <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full"␍
-                             x-init="$el.style.width = '24%'"></div>␍
-                     </div>␍
-                 </div>␍
-                 ␍
-                 <div class="relative" x-data="{ open: false }">␍
-                     <button data-i18n-attrs="aria-label" type="button" @click="open = !open" @keydown.escape="open = false"␍
-                         :aria-expanded="open.toString()" aria-haspopup="menu" aria-label="Open account menu"␍
-                     class="flex size-11 min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-2xl border border-red-500/30 bg-red-950/40 text-red-400 transition-colors hover:bg-red-900/60 hover:text-red-300 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-500">␍
-                         <span class="material-symbols-outlined">account_circle</span>␍
-                     </button>␍
- ␍
-                     ␍
-                     <div data-i18n-attrs="aria-label" x-show="open" @click.away="open = false" x-transition:enter="transition ease-out duration-100"␍
-                         role="menu" aria-label="Account actions"␍
-                         x-transition:enter-start="transform opacity-0 scale-95"␍
-                         x-transition:enter-end="transform opacity-100 scale-100"␍
-                         x-transition:leave="transition ease-in duration-75"␍
-                         x-transition:leave-start="transform opacity-100 scale-100"␍
-                         x-transition:leave-end="transform opacity-0 scale-95"␍
-                         class="absolute right-0 mt-2 w-52 card shadow-lg z-[60] overflow-hidden"␍
-                         x-cloak>␍
-                         <div class="px-4 py-3 border-b border-red-500/20">␍
-                             <p class="text-xs font-semibold text-red-400 font-mono uppercase tracking-wider">Novice Collector␍
-                             </p>␍
-                             <p data-i18n class="text-sm font-semibold text-zinc-100 truncate">My account</p>␍
-                         </div>␍
-                         <div class="p-1.5">␍
-                             <a href="/?view=settings" hx-get="/settings" hx-target="#main-content"␍
-                                 role="menuitem"␍
-                                 hx-push-url="/?view=settings" @click="activeTab = 'settings'; open = false"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:bg-red-500/15 hover:text-red-400 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">person</span>␍
-                                 <span data-i18n>Settings</span>␍
-                             </a>␍
-                             <button type="button" role="menuitem" hx-post="/auth/logout"␍
-                                 @click="try { localStorage.removeItem('htmx-history-cache'); } catch (_) {}"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:text-red-400 hover:bg-red-950/60 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">logout</span>␍
-                                 <span data-i18n>Log out</span>␍
-                             </button>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-         </div>␍
-     </header>␍
- ␍
-     <aside data-i18n-attrs="aria-label" class="app-sidebar" aria-label="Collection workspace" hx-sync="#main-content:replace">␍
-         <a data-i18n class="sidebar-link sidebar-scan" href="/?view=scan" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan" @click="activeTab = 'scan'"><span class="material-symbols-outlined" aria-hidden="true">center_focus_strong</span>Scan a card</a>␍
-         <nav data-i18n-attrs="aria-label" aria-label="Desktop navigation">␍
-             <a data-i18n class="sidebar-link" href="/?view=home" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home" @click="activeTab = 'home'" :aria-current="activeTab === 'home' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">style</span>My collection</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=wantlist" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist" @click="activeTab = 'wantlist'" :aria-current="activeTab === 'wantlist' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">favorite</span>Grails</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=binders" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders" @click="activeTab = 'binders'" :aria-current="activeTab === 'binders' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">folder</span>Binders</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=trade" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade" @click="activeTab = 'trade'" :aria-current="activeTab === 'trade' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">swap_horiz</span>Trade analyzer</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=errors" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors" @click="activeTab = 'errors'" :aria-current="activeTab === 'errors' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">warning</span>Misprints</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=settings" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings" @click="activeTab = 'settings'" :aria-current="activeTab === 'settings' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">settings</span>Settings</a>␍
-         </nav>␍
-         <p data-i18n class="mt-auto px-3 pt-6 text-xs leading-5 text-zinc-500 dark:text-zinc-400">Your cards.<br>Your collection.</p>␍
-     </aside>␍
- ␍
-     <div data-i18n x-show="navigationError" x-cloak role="alert" data-testid="navigation-error"␍
-         class="fixed inset-x-4 top-[max(1rem,env(safe-area-inset-top))] z-[90] mx-auto max-w-md rounded-xl border border-red-500/40 bg-[#0c0d12]/95 p-4 text-sm text-red-200 shadow-[0_0_20px_rgba(239,68,68,0.25)]">␍
-         <p data-i18n x-text="navigationError"></p>␍
-         <div class="mt-3 flex flex-wrap gap-2">␍
-             <button data-i18n type="button" class="btn-primary" onclick="retryNavigation()" data-testid="navigation-retry">Try again</button>␍
-             <button data-i18n type="button" class="btn-secondary" @click="navigationError = ''">Dismiss</button>␍
-         </div>␍
-     </div>␍
- ␍
-     <main id="main-content" tabindex="-1" class="app-main"␍
-         hx-get="/dashboard" hx-trigger="load" hx-sync="this:replace">␍
-         ␍
-         ␍
-         <div class="space-y-6 htmx-indicator" id="dashboard-skeleton">␍
-             <div class="card p-6 h-44 skeleton"></div>␍
-             <div class="flex gap-4 overflow-hidden">␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[200px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-             </div>␍
-             <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-             </div>␍
-         </div>␍
-     </main>␍
- ␍
-     ␍
-     <nav data-i18n-attrs="aria-label" hx-sync="#main-content:replace" class="app-bottom-nav" aria-label="Primary">␍
-         <div class="relative mx-auto flex w-full max-w-lg items-stretch gap-0.5 px-2">␍
-             <button data-nav-item @click="activeTab = 'home'; moreOpen = false" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'home' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'home' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'home' && 'fill-icon'">home</span>␍
-                 <span data-i18n class="nav-label">Vault</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'wantlist'; moreOpen = false" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'wantlist' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'wantlist' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'wantlist' && 'fill-icon'">favorite</span>␍
-                 <span data-i18n class="nav-label">Grails</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'scan'; moreOpen = false" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'scan' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'scan' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon rounded-xl bg-red-600 px-2 py-1 text-white shadow-md shadow-red-950/40" aria-hidden="true">center_focus_strong</span>␍
-                 <span data-i18n class="nav-label">Scan</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'binders'; moreOpen = false" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'binders' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'binders' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'binders' && 'fill-icon'">style</span>␍
-                 <span data-i18n class="nav-label">Binders</span>␍
-             </button>␍
-             <button data-nav-item type="button" @click="moreOpen = !moreOpen"␍
-                 class="nav-item min-h-11 min-w-11" :class="(activeTab === 'errors' || activeTab === 'trade' || moreOpen) && 'nav-item-active'"␍
-                 :aria-expanded="moreOpen.toString()" aria-controls="more-navigation">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true">more_horiz</span>␍
-                 <span data-i18n class="nav-label">More</span>␍
-             </button>␍
- ␍
-             <div data-i18n-attrs="aria-label" id="more-navigation" data-testid="more-navigation" x-show="moreOpen" x-cloak␍
-                 @click.outside="moreOpen = false" @keydown.escape.window="moreOpen = false"␍
-                 x-transition.origin.bottom.right␍
-                 class="card absolute bottom-[calc(4.5rem+env(safe-area-inset-bottom))] right-3 z-[70] w-56 overflow-hidden p-2 shadow-xl"␍
-                 role="menu" aria-label="More destinations">␍
-                 <button role="menuitem" @click="activeTab = 'errors'; moreOpen = false" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">warning</span><span data-i18n>Misprints</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'trade'; moreOpen = false" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">swap_horiz</span><span data-i18n>Trade analyzer</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'settings'; moreOpen = false" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">settings</span><span data-i18n>Settings</span>␍
-                 </button>␍
-                 <button role="menuitem" x-show="deferredPrompt || (isIOS && !isPwaInstalled)" @click="moreOpen = false; showPwaPrompt = true"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">install_mobile</span><span data-i18n>Install app</span>␍
-                 </button>␍
-             </div>␍
-         </div>␍
-     </nav>␍
- ␍
-     ␍
-     <div x-data="{ toasts: [] }" x-cloak role="status" aria-live="polite" aria-atomic="true"␍
-         @notify.window="toasts.push({ id: Date.now(), msg: $event.detail.msg, type: $event.detail.type }); setTimeout(() => toasts.shift(), 3000)"␍
-         class="fixed top-4 inset-x-4 z-[100] flex flex-col items-center gap-2 pointer-events-none">␍
-         <template x-for="toast in toasts" :key="toast.id">␍
-             <div x-transition.duration.300ms class="card px-4 py-3 shadow-lg flex items-center gap-3 w-full max-w-sm"␍
-                 :class="toast.type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-                 <span class="material-symbols-outlined text-lg"␍
-                     :class="toast.type === 'error' ? 'text-red-600 dark:text-red-300' : 'text-red-400 font-mono'"␍
-                     x-text="toast.type === 'error' ? 'error' : 'check_circle'"></span>␍
-                 <p data-i18n class="text-sm font-semibold" x-text="toast.msg"></p>␍
-             </div>␍
-         </template>␍
-     </div>␍
- ␍
-     ␍
-     <div id="edit-modal" x-show="showEditModal" x-cloak role="dialog" aria-modal="true"␍
-         aria-labelledby="edit-modal-title" @keydown.escape.window="if (showEditModal) { showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) }"␍
-         class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm"␍
-         @click.self="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">␍
-         <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 space-y-4 max-h-[90dvh] overflow-y-auto"␍
-             style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))">␍
-             <h3 data-i18n id="edit-modal-title" class="text-xl font-bold text-zinc-100">Edit Card Details</h3>␍
-             <p data-i18n x-show="editLoading" role="status" class="text-sm text-zinc-600 dark:text-zinc-300">Loading current binders and currency…</p>␍
-             <p data-i18n x-show="editError" x-text="editError" role="alert" aria-live="assertive"␍
-                 class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-             <button data-i18n type="button" x-show="!editReady &amp;&amp; !editLoading" @click="refreshEditorMetadata()"␍
-                 data-testid="edit-metadata-retry" class="btn-secondary">Try again</button>␍
-             <form id="edit-form" hx-post="/portfolio/edit" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to save card details' }"␍
-                 class="space-y-4">␍
-                 <input id="edit-item-id" type="hidden" name="item_id" :value="editItemId">␍
-                 <div>␍
-                     <label data-i18n for="edit-custom-price" class="label">Custom price override <span x-show="editCurrencySymbol">(<span x-text="editCurrencySymbol"></span>)</span></label>␍
-                     <input id="edit-custom-price" x-ref="editPrice" :disabled="!editReady" type="number" step="0.01" name="custom_price" :value="editCustomPrice"␍
-                         @input="editCustomPrice = $event.target.value"␍
-                         class="input">␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-notes" class="label">Private notes (e.g. miscut, error)</label>␍
-                     <textarea id="edit-notes" :disabled="!editReady" name="notes" :value="editNotes" @input="editNotes = $event.target.value"␍
-                         class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-grade" class="label">Grade</label>␍
-                     <input data-i18n-attrs="placeholder" id="edit-grade" :disabled="!editReady" type="text" name="grade" x-model="editGrade" placeholder="e.g. 9.5"␍
-                         class="input">␍
-                 </div>␍
-                 <label data-i18n class="flex items-center gap-2.5 min-h-11 text-sm text-zinc-700 dark:text-zinc-200 cursor-pointer">␍
-                     <input type="checkbox" :disabled="!editReady" name="is_public" value="true" x-model="editIsPublic"␍
-                         class="w-5 h-5 accent-red-600">␍
-                     Show this card in my public vault␍
-                 </label>␍
-                 <div class="flex gap-3">␍
-                     <button data-i18n type="button" x-ref="editCancel" class="btn-secondary flex-1"␍
-                         @click="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">Cancel</button>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary flex-1">Save changes</button>␍
-                 </div>␍
-             </form>␍
-             <form hx-post="/portfolio/binder" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to move card' }"␍
-                 class="space-y-3 border-t border-red-500/25 pt-4">␍
-                 <input type="hidden" name="item_id" :value="editItemId">␍
-                 <label data-i18n for="edit-binder" class="label">Binder</label>␍
-                 <div class="flex gap-3">␍
-                     <select id="edit-binder" x-ref="editBinder" :disabled="!editReady" name="binder_id" x-model="editBinderId"␍
-                         class="input flex-1">␍
-                         <option data-i18n value="">Main vault (unfiled)</option>␍
-                         <template x-for="binder in editBinders" :key="binder.id">␍
-                             <option :value="binder.id" x-text="binder.name"></option>␍
-                         </template>␍
-                     </select>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary">Move</button>␍
-                 </div>␍
-             </form>␍
-             <button data-i18n type="button" :disabled="!editReady" hx-post="/portfolio/delete" hx-include="#edit-item-id" hx-swap="none"␍
-                 data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your vault?"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to remove card' }"␍
-                 class="btn-danger w-full">␍
-                 Remove from vault␍
-             </button>␍
-         </div>␍
-     </div>␍
- ␍
-     ␍
-     <div x-show="showPwaPrompt" x-transition:enter="transition ease-out duration-500"␍
-         x-transition:enter-start="translate-y-full opacity-0" x-transition:enter-end="translate-y-0 opacity-100"␍
-         class="fixed bottom-24 inset-x-4 z-[110] sm:max-w-md sm:left-auto sm:right-4" x-cloak>␍
-         <div class="card p-5 shadow-xl border-red-500/30">␍
-             <div class="flex items-start gap-4">␍
-                 <div␍
-                     class="w-12 h-12 rounded-2xl bg-red-950/40 border border-red-500/30 text-red-400 flex items-center justify-center flex-shrink-0">␍
-                     <img data-i18n-attrs="alt" src="/static/img/logo-128.webp?[..]" alt="Rcard" class="w-8 h-8">␍
-                 </div>␍
-                 <div class="flex-1">␍
-                     <h4 data-i18n class="text-base font-bold text-zinc-100 tracking-tight">Add to home screen</h4>␍
-                     <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mt-1 leading-relaxed">Install Rcard as an app␍
-                         for the fastest collection experience.</p>␍
-                 </div>␍
-                 <button data-i18n-attrs="aria-label" @click="showPwaPrompt = false" class="btn-ghost min-h-11 px-2 -mr-2 -mt-1"␍
-                     aria-label="Dismiss install prompt">␍
-                     <span class="material-symbols-outlined text-lg">close</span>␍
-                 </button>␍
-             </div>␍
- ␍
-             <div class="mt-4 flex gap-3">␍
-                 <template x-if="!isIOS">␍
-                     <button data-i18n @click="␍
-                         if (deferredPrompt) {␍
-                             deferredPrompt.prompt();␍
-                             deferredPrompt.userChoice.then((choiceResult) => {␍
-                                 if (choiceResult.outcome === 'accepted') {␍
-                                     showPwaPrompt = false;␍
-                                 }␍
-                                 deferredPrompt = null;␍
-                             });␍
-                         }"␍
-                         class="btn-primary flex-1">␍
-                         Install now␍
-                     </button>␍
-                 </template>␍
- ␍
-                 <template x-if="isIOS">␍
-                     <div class="flex-1 flex flex-col gap-3">␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">ios_share</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Tap Share</span>␍
-                         </div>␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">add_box</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Add to Home Screen</span>␍
-                         </div>␍
-                         <button data-i18n @click="showPwaPrompt = false"␍
-                             class="btn-ghost self-center text-sm">I'll do it later</button>␍
-                     </div>␍
-                 </template>␍
-             </div>␍
-         </div>␍
-     </div>␍
- ␍
-     <script>␍
-         function openEditModalFromButton(button) {␍
-             window.dispatchEvent(new CustomEvent('open-edit-modal', {␍
-                 detail: {␍
-                     id: button.dataset.id,␍
-                     notes: button.dataset.notes,␍
-                     price: button.dataset.price,␍
-                     grade: button.dataset.grade,␍
-                     isPublic: button.dataset.public === 'true',␍
-                     binderId: button.dataset.binderId,␍
-                     trigger: button␍
-                 }␍
-             }));␍
-         }␍
-     </script>␍
- </body>␍
- ␍
- </html>␍
+ 404 page not found
```

### 021b-auth-view-scan

Arguments: `GET '/?view=scan'`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="utf-8" />␍
-     <meta content="width=device-width, initial-scale=1, viewport-fit=cover" name="viewport" />␍
-     <title data-i18n>Rcard — Your TCG Collection</title>␍
-     <link rel="stylesheet" href="/static/css/pack-navigation.css?[..]">␍
-     <script src="/static/js/pack-navigation.js?[..]"></script>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/scanner.js?[..]" defer></script>␍
-     <script src="/static/js/measure.js?[..]" defer></script>␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <script src="/static/js/vault.js?[..]" defer></script>␍
-     <script src="/static/js/dialogs.js?[..]" defer></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <link rel="stylesheet" href="/static/css/measure.css?[..]">␍
-     <link rel="manifest" href="/static/manifest.json?[..]">␍
-     <meta name="mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">␍
-     <meta name="apple-mobile-web-app-title" content="Rcard">␍
-     <meta name="theme-color" content="#050505">␍
-     <meta name="csrf-token" content="[..]==">␍
-     <script>␍
-         if ('serviceWorker' in navigator) {␍
-             window.addEventListener('load', () => {␍
-                 navigator.serviceWorker.register('/sw.js?[..]', { scope: '/' })␍
-                     .catch((error) => console.warn('Service worker registration failed', error));␍
-             });␍
-         }␍
-     </script>␍
- </head>␍
- ␍
- <body class="min-h-dvh overflow-x-hidden" :class="{ 'scanner-active': scannerLoaded }" x-data="{␍
-           activeTab: 'scan',␍
-           scannerLoaded: false,␍
-           navigationError: '',␍
-           moreOpen: false,␍
-           showEditModal: false,␍
-           editItemId: '',␍
-           editNotes: '',␍
-           editCustomPrice: '',␍
-           editGrade: '',␍
-           editIsPublic: false,␍
-           editBinderId: '',␍
-           editError: '',␍
-           editLoading: false,␍
-           editReady: false,␍
-           editCurrencySymbol: '',␍
-           editBinders: [],␍
-           editMetadataEpoch: 0,␍
-           async refreshEditorMetadata() {␍
-               const epoch = ++this.editMetadataEpoch;␍
-               this.editReady = false;␍
-               this.editLoading = true;␍
-               this.editError = '';␍
-               try {␍
-                   const response = await fetch('/portfolio/editor-metadata', { cache: 'no-store', headers: { Accept: 'application/json' } });␍
-                   if (!response.ok) throw new Error('Metadata unavailable');␍
-                   const data = await response.json();␍
-                   const symbol = { EUR: '€', USD: '$' }[data.currency];␍
-                   if (!symbol || data.currency_symbol !== symbol || !Array.isArray(data.binders) || data.binders.some(binder => typeof binder.id !== 'string' || typeof binder.name !== 'string')) throw new Error('Invalid metadata');␍
-                   if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                   this.editBinders = data.binders;␍
-                   this.editCurrencySymbol = symbol;␍
-                   this.editReady = true;␍
-                   this.$nextTick(() => {␍
-                       if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                       this.$refs.editBinder.value = this.editBinderId;␍
-                       requestAnimationFrame(() => {␍
-                           if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.$refs.editPrice.focus();␍
-                       });␍
-                   });␍
-               } catch {␍
-                   if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.editError = 'Could not load current binders and currency. Try again.';␍
-               } finally {␍
-                   if (epoch === this.editMetadataEpoch) this.editLoading = false;␍
-               }␍
-           },␍
-           editTrigger: null,␍
-           deferredPrompt: null,␍
-           showPwaPrompt: false,␍
-           isIOS: /iPad|iPhone|iPod/.test(navigator.userAgent) && !window.MSStream,␍
-           isPwaInstalled: window.matchMedia('(display-mode: standalone)').matches␍
-       }" @beforeinstallprompt.window="$event.preventDefault(); deferredPrompt = $event"␍
-     hx-history="false"␍
-     hx-headers='{"X-CSRF-Token": "[..]=="}'␍
-     @open-edit-modal.window="showEditModal = true; editItemId = $event.detail.id; editNotes = $event.detail.notes; editCustomPrice = $event.detail.price; editGrade = $event.detail.grade; editIsPublic = $event.detail.isPublic; editBinderId = $event.detail.binderId; editCurrencySymbol = ''; editBinders = []; editTrigger = $event.detail.trigger; $nextTick(() => requestAnimationFrame(() => { if (showEditModal &amp;&amp; !editReady) $refs.editCancel.focus(); })); refreshEditorMetadata()"␍
-     @rcard-view-change.window="activeTab = $event.detail.view; moreOpen = false"␍
-     @rcard-scanner-state.window="scannerLoaded = $event.detail.loaded"␍
-     @rcard-navigation-error.window="navigationError = $event.detail.message"␍
-     @rcard-navigation-clear.window="navigationError = ''">␍
- ␍
-     <a data-i18n href="#main-content" class="skip-link">Skip to content</a>␍
- ␍
-     ␍
-     <header class="app-header"␍
-         style="padding-top: env(safe-area-inset-top)">␍
-         <div class="flex h-16 w-full max-w-6xl items-center justify-between px-4 mx-auto sm:px-6">␍
-             <div class="flex min-w-0 items-center gap-2.5">␍
-                 <img src="/static/img/logo-128.webp?[..]" alt="" class="size-8 object-contain" width="32" height="32">␍
-                 <h1 data-i18n class="font-display text-xl font-extrabold tracking-[-0.035em] text-zinc-100">Rcard</h1>␍
-             </div>␍
-             <div class="flex items-center gap-3">␍
-                 ␍
-                 <div class="hidden sm:flex flex-col items-end gap-1.5">␍
-                     <span class="text-xs font-semibold uppercase tracking-wider text-red-400 font-mono">Novice Collector</span>␍
-                     <div class="w-24 h-1.5 bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                         <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full"␍
-                             x-init="$el.style.width = '24%'"></div>␍
-                     </div>␍
-                 </div>␍
-                 ␍
-                 <div class="relative" x-data="{ open: false }">␍
-                     <button data-i18n-attrs="aria-label" type="button" @click="open = !open" @keydown.escape="open = false"␍
-                         :aria-expanded="open.toString()" aria-haspopup="menu" aria-label="Open account menu"␍
-                     class="flex size-11 min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-2xl border border-red-500/30 bg-red-950/40 text-red-400 transition-colors hover:bg-red-900/60 hover:text-red-300 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-500">␍
-                         <span class="material-symbols-outlined">account_circle</span>␍
-                     </button>␍
- ␍
-                     ␍
-                     <div data-i18n-attrs="aria-label" x-show="open" @click.away="open = false" x-transition:enter="transition ease-out duration-100"␍
-                         role="menu" aria-label="Account actions"␍
-                         x-transition:enter-start="transform opacity-0 scale-95"␍
-                         x-transition:enter-end="transform opacity-100 scale-100"␍
-                         x-transition:leave="transition ease-in duration-75"␍
-                         x-transition:leave-start="transform opacity-100 scale-100"␍
-                         x-transition:leave-end="transform opacity-0 scale-95"␍
-                         class="absolute right-0 mt-2 w-52 card shadow-lg z-[60] overflow-hidden"␍
-                         x-cloak>␍
-                         <div class="px-4 py-3 border-b border-red-500/20">␍
-                             <p class="text-xs font-semibold text-red-400 font-mono uppercase tracking-wider">Novice Collector␍
-                             </p>␍
-                             <p data-i18n class="text-sm font-semibold text-zinc-100 truncate">My account</p>␍
-                         </div>␍
-                         <div class="p-1.5">␍
-                             <a href="/?view=settings" hx-get="/settings" hx-target="#main-content"␍
-                                 role="menuitem"␍
-                                 hx-push-url="/?view=settings" @click="activeTab = 'settings'; open = false"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:bg-red-500/15 hover:text-red-400 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">person</span>␍
-                                 <span data-i18n>Settings</span>␍
-                             </a>␍
-                             <button type="button" role="menuitem" hx-post="/auth/logout"␍
-                                 @click="try { localStorage.removeItem('htmx-history-cache'); } catch (_) {}"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:text-red-400 hover:bg-red-950/60 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">logout</span>␍
-                                 <span data-i18n>Log out</span>␍
-                             </button>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-         </div>␍
-     </header>␍
- ␍
-     <aside data-i18n-attrs="aria-label" class="app-sidebar" aria-label="Collection workspace" hx-sync="#main-content:replace">␍
-         <a data-i18n class="sidebar-link sidebar-scan" href="/?view=scan" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan" @click="activeTab = 'scan'"><span class="material-symbols-outlined" aria-hidden="true">center_focus_strong</span>Scan a card</a>␍
-         <nav data-i18n-attrs="aria-label" aria-label="Desktop navigation">␍
-             <a data-i18n class="sidebar-link" href="/?view=home" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home" @click="activeTab = 'home'" :aria-current="activeTab === 'home' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">style</span>My collection</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=wantlist" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist" @click="activeTab = 'wantlist'" :aria-current="activeTab === 'wantlist' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">favorite</span>Grails</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=binders" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders" @click="activeTab = 'binders'" :aria-current="activeTab === 'binders' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">folder</span>Binders</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=trade" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade" @click="activeTab = 'trade'" :aria-current="activeTab === 'trade' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">swap_horiz</span>Trade analyzer</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=errors" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors" @click="activeTab = 'errors'" :aria-current="activeTab === 'errors' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">warning</span>Misprints</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=settings" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings" @click="activeTab = 'settings'" :aria-current="activeTab === 'settings' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">settings</span>Settings</a>␍
-         </nav>␍
-         <p data-i18n class="mt-auto px-3 pt-6 text-xs leading-5 text-zinc-500 dark:text-zinc-400">Your cards.<br>Your collection.</p>␍
-     </aside>␍
- ␍
-     <div data-i18n x-show="navigationError" x-cloak role="alert" data-testid="navigation-error"␍
-         class="fixed inset-x-4 top-[max(1rem,env(safe-area-inset-top))] z-[90] mx-auto max-w-md rounded-xl border border-red-500/40 bg-[#0c0d12]/95 p-4 text-sm text-red-200 shadow-[0_0_20px_rgba(239,68,68,0.25)]">␍
-         <p data-i18n x-text="navigationError"></p>␍
-         <div class="mt-3 flex flex-wrap gap-2">␍
-             <button data-i18n type="button" class="btn-primary" onclick="retryNavigation()" data-testid="navigation-retry">Try again</button>␍
-             <button data-i18n type="button" class="btn-secondary" @click="navigationError = ''">Dismiss</button>␍
-         </div>␍
-     </div>␍
- ␍
-     <main id="main-content" tabindex="-1" class="app-main"␍
-         hx-get="/centering" hx-trigger="load" hx-sync="this:replace">␍
-         ␍
-         ␍
-         <div class="space-y-6 htmx-indicator" id="dashboard-skeleton">␍
-             <div class="card p-6 h-44 skeleton"></div>␍
-             <div class="flex gap-4 overflow-hidden">␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[200px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-             </div>␍
-             <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-             </div>␍
-         </div>␍
-     </main>␍
- ␍
-     ␍
-     <nav data-i18n-attrs="aria-label" hx-sync="#main-content:replace" class="app-bottom-nav" aria-label="Primary">␍
-         <div class="relative mx-auto flex w-full max-w-lg items-stretch gap-0.5 px-2">␍
-             <button data-nav-item @click="activeTab = 'home'; moreOpen = false" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'home' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'home' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'home' && 'fill-icon'">home</span>␍
-                 <span data-i18n class="nav-label">Vault</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'wantlist'; moreOpen = false" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'wantlist' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'wantlist' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'wantlist' && 'fill-icon'">favorite</span>␍
-                 <span data-i18n class="nav-label">Grails</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'scan'; moreOpen = false" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'scan' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'scan' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon rounded-xl bg-red-600 px-2 py-1 text-white shadow-md shadow-red-950/40" aria-hidden="true">center_focus_strong</span>␍
-                 <span data-i18n class="nav-label">Scan</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'binders'; moreOpen = false" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'binders' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'binders' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'binders' && 'fill-icon'">style</span>␍
-                 <span data-i18n class="nav-label">Binders</span>␍
-             </button>␍
-             <button data-nav-item type="button" @click="moreOpen = !moreOpen"␍
-                 class="nav-item min-h-11 min-w-11" :class="(activeTab === 'errors' || activeTab === 'trade' || moreOpen) && 'nav-item-active'"␍
-                 :aria-expanded="moreOpen.toString()" aria-controls="more-navigation">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true">more_horiz</span>␍
-                 <span data-i18n class="nav-label">More</span>␍
-             </button>␍
- ␍
-             <div data-i18n-attrs="aria-label" id="more-navigation" data-testid="more-navigation" x-show="moreOpen" x-cloak␍
-                 @click.outside="moreOpen = false" @keydown.escape.window="moreOpen = false"␍
-                 x-transition.origin.bottom.right␍
-                 class="card absolute bottom-[calc(4.5rem+env(safe-area-inset-bottom))] right-3 z-[70] w-56 overflow-hidden p-2 shadow-xl"␍
-                 role="menu" aria-label="More destinations">␍
-                 <button role="menuitem" @click="activeTab = 'errors'; moreOpen = false" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">warning</span><span data-i18n>Misprints</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'trade'; moreOpen = false" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">swap_horiz</span><span data-i18n>Trade analyzer</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'settings'; moreOpen = false" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">settings</span><span data-i18n>Settings</span>␍
-                 </button>␍
-                 <button role="menuitem" x-show="deferredPrompt || (isIOS && !isPwaInstalled)" @click="moreOpen = false; showPwaPrompt = true"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">install_mobile</span><span data-i18n>Install app</span>␍
-                 </button>␍
-             </div>␍
-         </div>␍
-     </nav>␍
- ␍
-     ␍
-     <div x-data="{ toasts: [] }" x-cloak role="status" aria-live="polite" aria-atomic="true"␍
-         @notify.window="toasts.push({ id: Date.now(), msg: $event.detail.msg, type: $event.detail.type }); setTimeout(() => toasts.shift(), 3000)"␍
-         class="fixed top-4 inset-x-4 z-[100] flex flex-col items-center gap-2 pointer-events-none">␍
-         <template x-for="toast in toasts" :key="toast.id">␍
-             <div x-transition.duration.300ms class="card px-4 py-3 shadow-lg flex items-center gap-3 w-full max-w-sm"␍
-                 :class="toast.type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-                 <span class="material-symbols-outlined text-lg"␍
-                     :class="toast.type === 'error' ? 'text-red-600 dark:text-red-300' : 'text-red-400 font-mono'"␍
-                     x-text="toast.type === 'error' ? 'error' : 'check_circle'"></span>␍
-                 <p data-i18n class="text-sm font-semibold" x-text="toast.msg"></p>␍
-             </div>␍
-         </template>␍
-     </div>␍
- ␍
-     ␍
-     <div id="edit-modal" x-show="showEditModal" x-cloak role="dialog" aria-modal="true"␍
-         aria-labelledby="edit-modal-title" @keydown.escape.window="if (showEditModal) { showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) }"␍
-         class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm"␍
-         @click.self="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">␍
-         <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 space-y-4 max-h-[90dvh] overflow-y-auto"␍
-             style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))">␍
-             <h3 data-i18n id="edit-modal-title" class="text-xl font-bold text-zinc-100">Edit Card Details</h3>␍
-             <p data-i18n x-show="editLoading" role="status" class="text-sm text-zinc-600 dark:text-zinc-300">Loading current binders and currency…</p>␍
-             <p data-i18n x-show="editError" x-text="editError" role="alert" aria-live="assertive"␍
-                 class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-             <button data-i18n type="button" x-show="!editReady &amp;&amp; !editLoading" @click="refreshEditorMetadata()"␍
-                 data-testid="edit-metadata-retry" class="btn-secondary">Try again</button>␍
-             <form id="edit-form" hx-post="/portfolio/edit" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to save card details' }"␍
-                 class="space-y-4">␍
-                 <input id="edit-item-id" type="hidden" name="item_id" :value="editItemId">␍
-                 <div>␍
-                     <label data-i18n for="edit-custom-price" class="label">Custom price override <span x-show="editCurrencySymbol">(<span x-text="editCurrencySymbol"></span>)</span></label>␍
-                     <input id="edit-custom-price" x-ref="editPrice" :disabled="!editReady" type="number" step="0.01" name="custom_price" :value="editCustomPrice"␍
-                         @input="editCustomPrice = $event.target.value"␍
-                         class="input">␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-notes" class="label">Private notes (e.g. miscut, error)</label>␍
-                     <textarea id="edit-notes" :disabled="!editReady" name="notes" :value="editNotes" @input="editNotes = $event.target.value"␍
-                         class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-grade" class="label">Grade</label>␍
-                     <input data-i18n-attrs="placeholder" id="edit-grade" :disabled="!editReady" type="text" name="grade" x-model="editGrade" placeholder="e.g. 9.5"␍
-                         class="input">␍
-                 </div>␍
-                 <label data-i18n class="flex items-center gap-2.5 min-h-11 text-sm text-zinc-700 dark:text-zinc-200 cursor-pointer">␍
-                     <input type="checkbox" :disabled="!editReady" name="is_public" value="true" x-model="editIsPublic"␍
-                         class="w-5 h-5 accent-red-600">␍
-                     Show this card in my public vault␍
-                 </label>␍
-                 <div class="flex gap-3">␍
-                     <button data-i18n type="button" x-ref="editCancel" class="btn-secondary flex-1"␍
-                         @click="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">Cancel</button>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary flex-1">Save changes</button>␍
-                 </div>␍
-             </form>␍
-             <form hx-post="/portfolio/binder" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to move card' }"␍
-                 class="space-y-3 border-t border-red-500/25 pt-4">␍
-                 <input type="hidden" name="item_id" :value="editItemId">␍
-                 <label data-i18n for="edit-binder" class="label">Binder</label>␍
-                 <div class="flex gap-3">␍
-                     <select id="edit-binder" x-ref="editBinder" :disabled="!editReady" name="binder_id" x-model="editBinderId"␍
-                         class="input flex-1">␍
-                         <option data-i18n value="">Main vault (unfiled)</option>␍
-                         <template x-for="binder in editBinders" :key="binder.id">␍
-                             <option :value="binder.id" x-text="binder.name"></option>␍
-                         </template>␍
-                     </select>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary">Move</button>␍
-                 </div>␍
-             </form>␍
-             <button data-i18n type="button" :disabled="!editReady" hx-post="/portfolio/delete" hx-include="#edit-item-id" hx-swap="none"␍
-                 data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your vault?"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to remove card' }"␍
-                 class="btn-danger w-full">␍
-                 Remove from vault␍
-             </button>␍
-         </div>␍
-     </div>␍
- ␍
-     ␍
-     <div x-show="showPwaPrompt" x-transition:enter="transition ease-out duration-500"␍
-         x-transition:enter-start="translate-y-full opacity-0" x-transition:enter-end="translate-y-0 opacity-100"␍
-         class="fixed bottom-24 inset-x-4 z-[110] sm:max-w-md sm:left-auto sm:right-4" x-cloak>␍
-         <div class="card p-5 shadow-xl border-red-500/30">␍
-             <div class="flex items-start gap-4">␍
-                 <div␍
-                     class="w-12 h-12 rounded-2xl bg-red-950/40 border border-red-500/30 text-red-400 flex items-center justify-center flex-shrink-0">␍
-                     <img data-i18n-attrs="alt" src="/static/img/logo-128.webp?[..]" alt="Rcard" class="w-8 h-8">␍
-                 </div>␍
-                 <div class="flex-1">␍
-                     <h4 data-i18n class="text-base font-bold text-zinc-100 tracking-tight">Add to home screen</h4>␍
-                     <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mt-1 leading-relaxed">Install Rcard as an app␍
-                         for the fastest collection experience.</p>␍
-                 </div>␍
-                 <button data-i18n-attrs="aria-label" @click="showPwaPrompt = false" class="btn-ghost min-h-11 px-2 -mr-2 -mt-1"␍
-                     aria-label="Dismiss install prompt">␍
-                     <span class="material-symbols-outlined text-lg">close</span>␍
-                 </button>␍
-             </div>␍
- ␍
-             <div class="mt-4 flex gap-3">␍
-                 <template x-if="!isIOS">␍
-                     <button data-i18n @click="␍
-                         if (deferredPrompt) {␍
-                             deferredPrompt.prompt();␍
-                             deferredPrompt.userChoice.then((choiceResult) => {␍
-                                 if (choiceResult.outcome === 'accepted') {␍
-                                     showPwaPrompt = false;␍
-                                 }␍
-                                 deferredPrompt = null;␍
-                             });␍
-                         }"␍
-                         class="btn-primary flex-1">␍
-                         Install now␍
-                     </button>␍
-                 </template>␍
- ␍
-                 <template x-if="isIOS">␍
-                     <div class="flex-1 flex flex-col gap-3">␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">ios_share</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Tap Share</span>␍
-                         </div>␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">add_box</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Add to Home Screen</span>␍
-                         </div>␍
-                         <button data-i18n @click="showPwaPrompt = false"␍
-                             class="btn-ghost self-center text-sm">I'll do it later</button>␍
-                     </div>␍
-                 </template>␍
-             </div>␍
-         </div>␍
-     </div>␍
- ␍
-     <script>␍
-         function openEditModalFromButton(button) {␍
-             window.dispatchEvent(new CustomEvent('open-edit-modal', {␍
-                 detail: {␍
-                     id: button.dataset.id,␍
-                     notes: button.dataset.notes,␍
-                     price: button.dataset.price,␍
-                     grade: button.dataset.grade,␍
-                     isPublic: button.dataset.public === 'true',␍
-                     binderId: button.dataset.binderId,␍
-                     trigger: button␍
-                 }␍
-             }));␍
-         }␍
-     </script>␍
- </body>␍
- ␍
- </html>␍
+ 404 page not found
```

### 021b-auth-view-settings

Arguments: `GET '/?view=settings'`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="utf-8" />␍
-     <meta content="width=device-width, initial-scale=1, viewport-fit=cover" name="viewport" />␍
-     <title data-i18n>Rcard — Your TCG Collection</title>␍
-     <link rel="stylesheet" href="/static/css/pack-navigation.css?[..]">␍
-     <script src="/static/js/pack-navigation.js?[..]"></script>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/scanner.js?[..]" defer></script>␍
-     <script src="/static/js/measure.js?[..]" defer></script>␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <script src="/static/js/vault.js?[..]" defer></script>␍
-     <script src="/static/js/dialogs.js?[..]" defer></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <link rel="stylesheet" href="/static/css/measure.css?[..]">␍
-     <link rel="manifest" href="/static/manifest.json?[..]">␍
-     <meta name="mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">␍
-     <meta name="apple-mobile-web-app-title" content="Rcard">␍
-     <meta name="theme-color" content="#050505">␍
-     <meta name="csrf-token" content="[..]">␍
-     <script>␍
-         if ('serviceWorker' in navigator) {␍
-             window.addEventListener('load', () => {␍
-                 navigator.serviceWorker.register('/sw.js?[..]', { scope: '/' })␍
-                     .catch((error) => console.warn('Service worker registration failed', error));␍
-             });␍
-         }␍
-     </script>␍
- </head>␍
- ␍
- <body class="min-h-dvh overflow-x-hidden" :class="{ 'scanner-active': scannerLoaded }" x-data="{␍
-           activeTab: 'settings',␍
-           scannerLoaded: false,␍
-           navigationError: '',␍
-           moreOpen: false,␍
-           showEditModal: false,␍
-           editItemId: '',␍
-           editNotes: '',␍
-           editCustomPrice: '',␍
-           editGrade: '',␍
-           editIsPublic: false,␍
-           editBinderId: '',␍
-           editError: '',␍
-           editLoading: false,␍
-           editReady: false,␍
-           editCurrencySymbol: '',␍
-           editBinders: [],␍
-           editMetadataEpoch: 0,␍
-           async refreshEditorMetadata() {␍
-               const epoch = ++this.editMetadataEpoch;␍
-               this.editReady = false;␍
-               this.editLoading = true;␍
-               this.editError = '';␍
-               try {␍
-                   const response = await fetch('/portfolio/editor-metadata', { cache: 'no-store', headers: { Accept: 'application/json' } });␍
-                   if (!response.ok) throw new Error('Metadata unavailable');␍
-                   const data = await response.json();␍
-                   const symbol = { EUR: '€', USD: '$' }[data.currency];␍
-                   if (!symbol || data.currency_symbol !== symbol || !Array.isArray(data.binders) || data.binders.some(binder => typeof binder.id !== 'string' || typeof binder.name !== 'string')) throw new Error('Invalid metadata');␍
-                   if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                   this.editBinders = data.binders;␍
-                   this.editCurrencySymbol = symbol;␍
-                   this.editReady = true;␍
-                   this.$nextTick(() => {␍
-                       if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                       this.$refs.editBinder.value = this.editBinderId;␍
-                       requestAnimationFrame(() => {␍
-                           if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.$refs.editPrice.focus();␍
-                       });␍
-                   });␍
-               } catch {␍
-                   if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.editError = 'Could not load current binders and currency. Try again.';␍
-               } finally {␍
-                   if (epoch === this.editMetadataEpoch) this.editLoading = false;␍
-               }␍
-           },␍
-           editTrigger: null,␍
-           deferredPrompt: null,␍
-           showPwaPrompt: false,␍
-           isIOS: /iPad|iPhone|iPod/.test(navigator.userAgent) && !window.MSStream,␍
-           isPwaInstalled: window.matchMedia('(display-mode: standalone)').matches␍
-       }" @beforeinstallprompt.window="$event.preventDefault(); deferredPrompt = $event"␍
-     hx-history="false"␍
-     hx-headers='{"X-CSRF-Token": "[..]"}'␍
-     @open-edit-modal.window="showEditModal = true; editItemId = $event.detail.id; editNotes = $event.detail.notes; editCustomPrice = $event.detail.price; editGrade = $event.detail.grade; editIsPublic = $event.detail.isPublic; editBinderId = $event.detail.binderId; editCurrencySymbol = ''; editBinders = []; editTrigger = $event.detail.trigger; $nextTick(() => requestAnimationFrame(() => { if (showEditModal &amp;&amp; !editReady) $refs.editCancel.focus(); })); refreshEditorMetadata()"␍
-     @rcard-view-change.window="activeTab = $event.detail.view; moreOpen = false"␍
-     @rcard-scanner-state.window="scannerLoaded = $event.detail.loaded"␍
-     @rcard-navigation-error.window="navigationError = $event.detail.message"␍
-     @rcard-navigation-clear.window="navigationError = ''">␍
- ␍
-     <a data-i18n href="#main-content" class="skip-link">Skip to content</a>␍
- ␍
-     ␍
-     <header class="app-header"␍
-         style="padding-top: env(safe-area-inset-top)">␍
-         <div class="flex h-16 w-full max-w-6xl items-center justify-between px-4 mx-auto sm:px-6">␍
-             <div class="flex min-w-0 items-center gap-2.5">␍
-                 <img src="/static/img/logo-128.webp?[..]" alt="" class="size-8 object-contain" width="32" height="32">␍
-                 <h1 data-i18n class="font-display text-xl font-extrabold tracking-[-0.035em] text-zinc-100">Rcard</h1>␍
-             </div>␍
-             <div class="flex items-center gap-3">␍
-                 ␍
-                 <div class="hidden sm:flex flex-col items-end gap-1.5">␍
-                     <span class="text-xs font-semibold uppercase tracking-wider text-red-400 font-mono">Novice Collector</span>␍
-                     <div class="w-24 h-1.5 bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                         <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full"␍
-                             x-init="$el.style.width = '24%'"></div>␍
-                     </div>␍
-                 </div>␍
-                 ␍
-                 <div class="relative" x-data="{ open: false }">␍
-                     <button data-i18n-attrs="aria-label" type="button" @click="open = !open" @keydown.escape="open = false"␍
-                         :aria-expanded="open.toString()" aria-haspopup="menu" aria-label="Open account menu"␍
-                     class="flex size-11 min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-2xl border border-red-500/30 bg-red-950/40 text-red-400 transition-colors hover:bg-red-900/60 hover:text-red-300 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-500">␍
-                         <span class="material-symbols-outlined">account_circle</span>␍
-                     </button>␍
- ␍
-                     ␍
-                     <div data-i18n-attrs="aria-label" x-show="open" @click.away="open = false" x-transition:enter="transition ease-out duration-100"␍
-                         role="menu" aria-label="Account actions"␍
-                         x-transition:enter-start="transform opacity-0 scale-95"␍
-                         x-transition:enter-end="transform opacity-100 scale-100"␍
-                         x-transition:leave="transition ease-in duration-75"␍
-                         x-transition:leave-start="transform opacity-100 scale-100"␍
-                         x-transition:leave-end="transform opacity-0 scale-95"␍
-                         class="absolute right-0 mt-2 w-52 card shadow-lg z-[60] overflow-hidden"␍
-                         x-cloak>␍
-                         <div class="px-4 py-3 border-b border-red-500/20">␍
-                             <p class="text-xs font-semibold text-red-400 font-mono uppercase tracking-wider">Novice Collector␍
-                             </p>␍
-                             <p data-i18n class="text-sm font-semibold text-zinc-100 truncate">My account</p>␍
-                         </div>␍
-                         <div class="p-1.5">␍
-                             <a href="/?view=settings" hx-get="/settings" hx-target="#main-content"␍
-                                 role="menuitem"␍
-                                 hx-push-url="/?view=settings" @click="activeTab = 'settings'; open = false"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:bg-red-500/15 hover:text-red-400 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">person</span>␍
-                                 <span data-i18n>Settings</span>␍
-                             </a>␍
-                             <button type="button" role="menuitem" hx-post="/auth/logout"␍
-                                 @click="try { localStorage.removeItem('htmx-history-cache'); } catch (_) {}"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:text-red-400 hover:bg-red-950/60 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">logout</span>␍
-                                 <span data-i18n>Log out</span>␍
-                             </button>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-         </div>␍
-     </header>␍
- ␍
-     <aside data-i18n-attrs="aria-label" class="app-sidebar" aria-label="Collection workspace" hx-sync="#main-content:replace">␍
-         <a data-i18n class="sidebar-link sidebar-scan" href="/?view=scan" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan" @click="activeTab = 'scan'"><span class="material-symbols-outlined" aria-hidden="true">center_focus_strong</span>Scan a card</a>␍
-         <nav data-i18n-attrs="aria-label" aria-label="Desktop navigation">␍
-             <a data-i18n class="sidebar-link" href="/?view=home" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home" @click="activeTab = 'home'" :aria-current="activeTab === 'home' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">style</span>My collection</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=wantlist" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist" @click="activeTab = 'wantlist'" :aria-current="activeTab === 'wantlist' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">favorite</span>Grails</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=binders" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders" @click="activeTab = 'binders'" :aria-current="activeTab === 'binders' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">folder</span>Binders</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=trade" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade" @click="activeTab = 'trade'" :aria-current="activeTab === 'trade' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">swap_horiz</span>Trade analyzer</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=errors" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors" @click="activeTab = 'errors'" :aria-current="activeTab === 'errors' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">warning</span>Misprints</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=settings" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings" @click="activeTab = 'settings'" :aria-current="activeTab === 'settings' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">settings</span>Settings</a>␍
-         </nav>␍
-         <p data-i18n class="mt-auto px-3 pt-6 text-xs leading-5 text-zinc-500 dark:text-zinc-400">Your cards.<br>Your collection.</p>␍
-     </aside>␍
- ␍
-     <div data-i18n x-show="navigationError" x-cloak role="alert" data-testid="navigation-error"␍
-         class="fixed inset-x-4 top-[max(1rem,env(safe-area-inset-top))] z-[90] mx-auto max-w-md rounded-xl border border-red-500/40 bg-[#0c0d12]/95 p-4 text-sm text-red-200 shadow-[0_0_20px_rgba(239,68,68,0.25)]">␍
-         <p data-i18n x-text="navigationError"></p>␍
-         <div class="mt-3 flex flex-wrap gap-2">␍
-             <button data-i18n type="button" class="btn-primary" onclick="retryNavigation()" data-testid="navigation-retry">Try again</button>␍
-             <button data-i18n type="button" class="btn-secondary" @click="navigationError = ''">Dismiss</button>␍
-         </div>␍
-     </div>␍
- ␍
-     <main id="main-content" tabindex="-1" class="app-main"␍
-         hx-get="/settings" hx-trigger="load" hx-sync="this:replace">␍
-         ␍
-         ␍
-         <div class="space-y-6 htmx-indicator" id="dashboard-skeleton">␍
-             <div class="card p-6 h-44 skeleton"></div>␍
-             <div class="flex gap-4 overflow-hidden">␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[200px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-             </div>␍
-             <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-             </div>␍
-         </div>␍
-     </main>␍
- ␍
-     ␍
-     <nav data-i18n-attrs="aria-label" hx-sync="#main-content:replace" class="app-bottom-nav" aria-label="Primary">␍
-         <div class="relative mx-auto flex w-full max-w-lg items-stretch gap-0.5 px-2">␍
-             <button data-nav-item @click="activeTab = 'home'; moreOpen = false" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'home' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'home' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'home' && 'fill-icon'">home</span>␍
-                 <span data-i18n class="nav-label">Vault</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'wantlist'; moreOpen = false" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'wantlist' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'wantlist' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'wantlist' && 'fill-icon'">favorite</span>␍
-                 <span data-i18n class="nav-label">Grails</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'scan'; moreOpen = false" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'scan' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'scan' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon rounded-xl bg-red-600 px-2 py-1 text-white shadow-md shadow-red-950/40" aria-hidden="true">center_focus_strong</span>␍
-                 <span data-i18n class="nav-label">Scan</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'binders'; moreOpen = false" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'binders' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'binders' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'binders' && 'fill-icon'">style</span>␍
-                 <span data-i18n class="nav-label">Binders</span>␍
-             </button>␍
-             <button data-nav-item type="button" @click="moreOpen = !moreOpen"␍
-                 class="nav-item min-h-11 min-w-11" :class="(activeTab === 'errors' || activeTab === 'trade' || moreOpen) && 'nav-item-active'"␍
-                 :aria-expanded="moreOpen.toString()" aria-controls="more-navigation">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true">more_horiz</span>␍
-                 <span data-i18n class="nav-label">More</span>␍
-             </button>␍
- ␍
-             <div data-i18n-attrs="aria-label" id="more-navigation" data-testid="more-navigation" x-show="moreOpen" x-cloak␍
-                 @click.outside="moreOpen = false" @keydown.escape.window="moreOpen = false"␍
-                 x-transition.origin.bottom.right␍
-                 class="card absolute bottom-[calc(4.5rem+env(safe-area-inset-bottom))] right-3 z-[70] w-56 overflow-hidden p-2 shadow-xl"␍
-                 role="menu" aria-label="More destinations">␍
-                 <button role="menuitem" @click="activeTab = 'errors'; moreOpen = false" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">warning</span><span data-i18n>Misprints</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'trade'; moreOpen = false" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">swap_horiz</span><span data-i18n>Trade analyzer</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'settings'; moreOpen = false" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">settings</span><span data-i18n>Settings</span>␍
-                 </button>␍
-                 <button role="menuitem" x-show="deferredPrompt || (isIOS && !isPwaInstalled)" @click="moreOpen = false; showPwaPrompt = true"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">install_mobile</span><span data-i18n>Install app</span>␍
-                 </button>␍
-             </div>␍
-         </div>␍
-     </nav>␍
- ␍
-     ␍
-     <div x-data="{ toasts: [] }" x-cloak role="status" aria-live="polite" aria-atomic="true"␍
-         @notify.window="toasts.push({ id: Date.now(), msg: $event.detail.msg, type: $event.detail.type }); setTimeout(() => toasts.shift(), 3000)"␍
-         class="fixed top-4 inset-x-4 z-[100] flex flex-col items-center gap-2 pointer-events-none">␍
-         <template x-for="toast in toasts" :key="toast.id">␍
-             <div x-transition.duration.300ms class="card px-4 py-3 shadow-lg flex items-center gap-3 w-full max-w-sm"␍
-                 :class="toast.type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-                 <span class="material-symbols-outlined text-lg"␍
-                     :class="toast.type === 'error' ? 'text-red-600 dark:text-red-300' : 'text-red-400 font-mono'"␍
-                     x-text="toast.type === 'error' ? 'error' : 'check_circle'"></span>␍
-                 <p data-i18n class="text-sm font-semibold" x-text="toast.msg"></p>␍
-             </div>␍
-         </template>␍
-     </div>␍
- ␍
-     ␍
-     <div id="edit-modal" x-show="showEditModal" x-cloak role="dialog" aria-modal="true"␍
-         aria-labelledby="edit-modal-title" @keydown.escape.window="if (showEditModal) { showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) }"␍
-         class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm"␍
-         @click.self="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">␍
-         <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 space-y-4 max-h-[90dvh] overflow-y-auto"␍
-             style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))">␍
-             <h3 data-i18n id="edit-modal-title" class="text-xl font-bold text-zinc-100">Edit Card Details</h3>␍
-             <p data-i18n x-show="editLoading" role="status" class="text-sm text-zinc-600 dark:text-zinc-300">Loading current binders and currency…</p>␍
-             <p data-i18n x-show="editError" x-text="editError" role="alert" aria-live="assertive"␍
-                 class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-             <button data-i18n type="button" x-show="!editReady &amp;&amp; !editLoading" @click="refreshEditorMetadata()"␍
-                 data-testid="edit-metadata-retry" class="btn-secondary">Try again</button>␍
-             <form id="edit-form" hx-post="/portfolio/edit" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to save card details' }"␍
-                 class="space-y-4">␍
-                 <input id="edit-item-id" type="hidden" name="item_id" :value="editItemId">␍
-                 <div>␍
-                     <label data-i18n for="edit-custom-price" class="label">Custom price override <span x-show="editCurrencySymbol">(<span x-text="editCurrencySymbol"></span>)</span></label>␍
-                     <input id="edit-custom-price" x-ref="editPrice" :disabled="!editReady" type="number" step="0.01" name="custom_price" :value="editCustomPrice"␍
-                         @input="editCustomPrice = $event.target.value"␍
-                         class="input">␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-notes" class="label">Private notes (e.g. miscut, error)</label>␍
-                     <textarea id="edit-notes" :disabled="!editReady" name="notes" :value="editNotes" @input="editNotes = $event.target.value"␍
-                         class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-grade" class="label">Grade</label>␍
-                     <input data-i18n-attrs="placeholder" id="edit-grade" :disabled="!editReady" type="text" name="grade" x-model="editGrade" placeholder="e.g. 9.5"␍
-                         class="input">␍
-                 </div>␍
-                 <label data-i18n class="flex items-center gap-2.5 min-h-11 text-sm text-zinc-700 dark:text-zinc-200 cursor-pointer">␍
-                     <input type="checkbox" :disabled="!editReady" name="is_public" value="true" x-model="editIsPublic"␍
-                         class="w-5 h-5 accent-red-600">␍
-                     Show this card in my public vault␍
-                 </label>␍
-                 <div class="flex gap-3">␍
-                     <button data-i18n type="button" x-ref="editCancel" class="btn-secondary flex-1"␍
-                         @click="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">Cancel</button>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary flex-1">Save changes</button>␍
-                 </div>␍
-             </form>␍
-             <form hx-post="/portfolio/binder" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to move card' }"␍
-                 class="space-y-3 border-t border-red-500/25 pt-4">␍
-                 <input type="hidden" name="item_id" :value="editItemId">␍
-                 <label data-i18n for="edit-binder" class="label">Binder</label>␍
-                 <div class="flex gap-3">␍
-                     <select id="edit-binder" x-ref="editBinder" :disabled="!editReady" name="binder_id" x-model="editBinderId"␍
-                         class="input flex-1">␍
-                         <option data-i18n value="">Main vault (unfiled)</option>␍
-                         <template x-for="binder in editBinders" :key="binder.id">␍
-                             <option :value="binder.id" x-text="binder.name"></option>␍
-                         </template>␍
-                     </select>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary">Move</button>␍
-                 </div>␍
-             </form>␍
-             <button data-i18n type="button" :disabled="!editReady" hx-post="/portfolio/delete" hx-include="#edit-item-id" hx-swap="none"␍
-                 data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your vault?"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to remove card' }"␍
-                 class="btn-danger w-full">␍
-                 Remove from vault␍
-             </button>␍
-         </div>␍
-     </div>␍
- ␍
-     ␍
-     <div x-show="showPwaPrompt" x-transition:enter="transition ease-out duration-500"␍
-         x-transition:enter-start="translate-y-full opacity-0" x-transition:enter-end="translate-y-0 opacity-100"␍
-         class="fixed bottom-24 inset-x-4 z-[110] sm:max-w-md sm:left-auto sm:right-4" x-cloak>␍
-         <div class="card p-5 shadow-xl border-red-500/30">␍
-             <div class="flex items-start gap-4">␍
-                 <div␍
-                     class="w-12 h-12 rounded-2xl bg-red-950/40 border border-red-500/30 text-red-400 flex items-center justify-center flex-shrink-0">␍
-                     <img data-i18n-attrs="alt" src="/static/img/logo-128.webp?[..]" alt="Rcard" class="w-8 h-8">␍
-                 </div>␍
-                 <div class="flex-1">␍
-                     <h4 data-i18n class="text-base font-bold text-zinc-100 tracking-tight">Add to home screen</h4>␍
-                     <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mt-1 leading-relaxed">Install Rcard as an app␍
-                         for the fastest collection experience.</p>␍
-                 </div>␍
-                 <button data-i18n-attrs="aria-label" @click="showPwaPrompt = false" class="btn-ghost min-h-11 px-2 -mr-2 -mt-1"␍
-                     aria-label="Dismiss install prompt">␍
-                     <span class="material-symbols-outlined text-lg">close</span>␍
-                 </button>␍
-             </div>␍
- ␍
-             <div class="mt-4 flex gap-3">␍
-                 <template x-if="!isIOS">␍
-                     <button data-i18n @click="␍
-                         if (deferredPrompt) {␍
-                             deferredPrompt.prompt();␍
-                             deferredPrompt.userChoice.then((choiceResult) => {␍
-                                 if (choiceResult.outcome === 'accepted') {␍
-                                     showPwaPrompt = false;␍
-                                 }␍
-                                 deferredPrompt = null;␍
-                             });␍
-                         }"␍
-                         class="btn-primary flex-1">␍
-                         Install now␍
-                     </button>␍
-                 </template>␍
- ␍
-                 <template x-if="isIOS">␍
-                     <div class="flex-1 flex flex-col gap-3">␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">ios_share</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Tap Share</span>␍
-                         </div>␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">add_box</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Add to Home Screen</span>␍
-                         </div>␍
-                         <button data-i18n @click="showPwaPrompt = false"␍
-                             class="btn-ghost self-center text-sm">I'll do it later</button>␍
-                     </div>␍
-                 </template>␍
-             </div>␍
-         </div>␍
-     </div>␍
- ␍
-     <script>␍
-         function openEditModalFromButton(button) {␍
-             window.dispatchEvent(new CustomEvent('open-edit-modal', {␍
-                 detail: {␍
-                     id: button.dataset.id,␍
-                     notes: button.dataset.notes,␍
-                     price: button.dataset.price,␍
-                     grade: button.dataset.grade,␍
-                     isPublic: button.dataset.public === 'true',␍
-                     binderId: button.dataset.binderId,␍
-                     trigger: button␍
-                 }␍
-             }));␍
-         }␍
-     </script>␍
- </body>␍
- ␍
- </html>␍
+ 404 page not found
```

### 021b-auth-view-trade

Arguments: `GET '/?view=trade'`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="utf-8" />␍
-     <meta content="width=device-width, initial-scale=1, viewport-fit=cover" name="viewport" />␍
-     <title data-i18n>Rcard — Your TCG Collection</title>␍
-     <link rel="stylesheet" href="/static/css/pack-navigation.css?[..]">␍
-     <script src="/static/js/pack-navigation.js?[..]"></script>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/scanner.js?[..]" defer></script>␍
-     <script src="/static/js/measure.js?[..]" defer></script>␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <script src="/static/js/vault.js?[..]" defer></script>␍
-     <script src="/static/js/dialogs.js?[..]" defer></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <link rel="stylesheet" href="/static/css/measure.css?[..]">␍
-     <link rel="manifest" href="/static/manifest.json?[..]">␍
-     <meta name="mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">␍
-     <meta name="apple-mobile-web-app-title" content="Rcard">␍
-     <meta name="theme-color" content="#050505">␍
-     <meta name="csrf-token" content="[..]">␍
-     <script>␍
-         if ('serviceWorker' in navigator) {␍
-             window.addEventListener('load', () => {␍
-                 navigator.serviceWorker.register('/sw.js?[..]', { scope: '/' })␍
-                     .catch((error) => console.warn('Service worker registration failed', error));␍
-             });␍
-         }␍
-     </script>␍
- </head>␍
- ␍
- <body class="min-h-dvh overflow-x-hidden" :class="{ 'scanner-active': scannerLoaded }" x-data="{␍
-           activeTab: 'trade',␍
-           scannerLoaded: false,␍
-           navigationError: '',␍
-           moreOpen: false,␍
-           showEditModal: false,␍
-           editItemId: '',␍
-           editNotes: '',␍
-           editCustomPrice: '',␍
-           editGrade: '',␍
-           editIsPublic: false,␍
-           editBinderId: '',␍
-           editError: '',␍
-           editLoading: false,␍
-           editReady: false,␍
-           editCurrencySymbol: '',␍
-           editBinders: [],␍
-           editMetadataEpoch: 0,␍
-           async refreshEditorMetadata() {␍
-               const epoch = ++this.editMetadataEpoch;␍
-               this.editReady = false;␍
-               this.editLoading = true;␍
-               this.editError = '';␍
-               try {␍
-                   const response = await fetch('/portfolio/editor-metadata', { cache: 'no-store', headers: { Accept: 'application/json' } });␍
-                   if (!response.ok) throw new Error('Metadata unavailable');␍
-                   const data = await response.json();␍
-                   const symbol = { EUR: '€', USD: '$' }[data.currency];␍
-                   if (!symbol || data.currency_symbol !== symbol || !Array.isArray(data.binders) || data.binders.some(binder => typeof binder.id !== 'string' || typeof binder.name !== 'string')) throw new Error('Invalid metadata');␍
-                   if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                   this.editBinders = data.binders;␍
-                   this.editCurrencySymbol = symbol;␍
-                   this.editReady = true;␍
-                   this.$nextTick(() => {␍
-                       if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                       this.$refs.editBinder.value = this.editBinderId;␍
-                       requestAnimationFrame(() => {␍
-                           if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.$refs.editPrice.focus();␍
-                       });␍
-                   });␍
-               } catch {␍
-                   if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.editError = 'Could not load current binders and currency. Try again.';␍
-               } finally {␍
-                   if (epoch === this.editMetadataEpoch) this.editLoading = false;␍
-               }␍
-           },␍
-           editTrigger: null,␍
-           deferredPrompt: null,␍
-           showPwaPrompt: false,␍
-           isIOS: /iPad|iPhone|iPod/.test(navigator.userAgent) && !window.MSStream,␍
-           isPwaInstalled: window.matchMedia('(display-mode: standalone)').matches␍
-       }" @beforeinstallprompt.window="$event.preventDefault(); deferredPrompt = $event"␍
-     hx-history="false"␍
-     hx-headers='{"X-CSRF-Token": "[..]"}'␍
-     @open-edit-modal.window="showEditModal = true; editItemId = $event.detail.id; editNotes = $event.detail.notes; editCustomPrice = $event.detail.price; editGrade = $event.detail.grade; editIsPublic = $event.detail.isPublic; editBinderId = $event.detail.binderId; editCurrencySymbol = ''; editBinders = []; editTrigger = $event.detail.trigger; $nextTick(() => requestAnimationFrame(() => { if (showEditModal &amp;&amp; !editReady) $refs.editCancel.focus(); })); refreshEditorMetadata()"␍
-     @rcard-view-change.window="activeTab = $event.detail.view; moreOpen = false"␍
-     @rcard-scanner-state.window="scannerLoaded = $event.detail.loaded"␍
-     @rcard-navigation-error.window="navigationError = $event.detail.message"␍
-     @rcard-navigation-clear.window="navigationError = ''">␍
- ␍
-     <a data-i18n href="#main-content" class="skip-link">Skip to content</a>␍
- ␍
-     ␍
-     <header class="app-header"␍
-         style="padding-top: env(safe-area-inset-top)">␍
-         <div class="flex h-16 w-full max-w-6xl items-center justify-between px-4 mx-auto sm:px-6">␍
-             <div class="flex min-w-0 items-center gap-2.5">␍
-                 <img src="/static/img/logo-128.webp?[..]" alt="" class="size-8 object-contain" width="32" height="32">␍
-                 <h1 data-i18n class="font-display text-xl font-extrabold tracking-[-0.035em] text-zinc-100">Rcard</h1>␍
-             </div>␍
-             <div class="flex items-center gap-3">␍
-                 ␍
-                 <div class="hidden sm:flex flex-col items-end gap-1.5">␍
-                     <span class="text-xs font-semibold uppercase tracking-wider text-red-400 font-mono">Novice Collector</span>␍
-                     <div class="w-24 h-1.5 bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                         <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full"␍
-                             x-init="$el.style.width = '24%'"></div>␍
-                     </div>␍
-                 </div>␍
-                 ␍
-                 <div class="relative" x-data="{ open: false }">␍
-                     <button data-i18n-attrs="aria-label" type="button" @click="open = !open" @keydown.escape="open = false"␍
-                         :aria-expanded="open.toString()" aria-haspopup="menu" aria-label="Open account menu"␍
-                     class="flex size-11 min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-2xl border border-red-500/30 bg-red-950/40 text-red-400 transition-colors hover:bg-red-900/60 hover:text-red-300 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-500">␍
-                         <span class="material-symbols-outlined">account_circle</span>␍
-                     </button>␍
- ␍
-                     ␍
-                     <div data-i18n-attrs="aria-label" x-show="open" @click.away="open = false" x-transition:enter="transition ease-out duration-100"␍
-                         role="menu" aria-label="Account actions"␍
-                         x-transition:enter-start="transform opacity-0 scale-95"␍
-                         x-transition:enter-end="transform opacity-100 scale-100"␍
-                         x-transition:leave="transition ease-in duration-75"␍
-                         x-transition:leave-start="transform opacity-100 scale-100"␍
-                         x-transition:leave-end="transform opacity-0 scale-95"␍
-                         class="absolute right-0 mt-2 w-52 card shadow-lg z-[60] overflow-hidden"␍
-                         x-cloak>␍
-                         <div class="px-4 py-3 border-b border-red-500/20">␍
-                             <p class="text-xs font-semibold text-red-400 font-mono uppercase tracking-wider">Novice Collector␍
-                             </p>␍
-                             <p data-i18n class="text-sm font-semibold text-zinc-100 truncate">My account</p>␍
-                         </div>␍
-                         <div class="p-1.5">␍
-                             <a href="/?view=settings" hx-get="/settings" hx-target="#main-content"␍
-                                 role="menuitem"␍
-                                 hx-push-url="/?view=settings" @click="activeTab = 'settings'; open = false"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:bg-red-500/15 hover:text-red-400 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">person</span>␍
-                                 <span data-i18n>Settings</span>␍
-                             </a>␍
-                             <button type="button" role="menuitem" hx-post="/auth/logout"␍
-                                 @click="try { localStorage.removeItem('htmx-history-cache'); } catch (_) {}"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:text-red-400 hover:bg-red-950/60 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">logout</span>␍
-                                 <span data-i18n>Log out</span>␍
-                             </button>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-         </div>␍
-     </header>␍
- ␍
-     <aside data-i18n-attrs="aria-label" class="app-sidebar" aria-label="Collection workspace" hx-sync="#main-content:replace">␍
-         <a data-i18n class="sidebar-link sidebar-scan" href="/?view=scan" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan" @click="activeTab = 'scan'"><span class="material-symbols-outlined" aria-hidden="true">center_focus_strong</span>Scan a card</a>␍
-         <nav data-i18n-attrs="aria-label" aria-label="Desktop navigation">␍
-             <a data-i18n class="sidebar-link" href="/?view=home" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home" @click="activeTab = 'home'" :aria-current="activeTab === 'home' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">style</span>My collection</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=wantlist" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist" @click="activeTab = 'wantlist'" :aria-current="activeTab === 'wantlist' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">favorite</span>Grails</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=binders" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders" @click="activeTab = 'binders'" :aria-current="activeTab === 'binders' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">folder</span>Binders</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=trade" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade" @click="activeTab = 'trade'" :aria-current="activeTab === 'trade' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">swap_horiz</span>Trade analyzer</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=errors" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors" @click="activeTab = 'errors'" :aria-current="activeTab === 'errors' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">warning</span>Misprints</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=settings" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings" @click="activeTab = 'settings'" :aria-current="activeTab === 'settings' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">settings</span>Settings</a>␍
-         </nav>␍
-         <p data-i18n class="mt-auto px-3 pt-6 text-xs leading-5 text-zinc-500 dark:text-zinc-400">Your cards.<br>Your collection.</p>␍
-     </aside>␍
- ␍
-     <div data-i18n x-show="navigationError" x-cloak role="alert" data-testid="navigation-error"␍
-         class="fixed inset-x-4 top-[max(1rem,env(safe-area-inset-top))] z-[90] mx-auto max-w-md rounded-xl border border-red-500/40 bg-[#0c0d12]/95 p-4 text-sm text-red-200 shadow-[0_0_20px_rgba(239,68,68,0.25)]">␍
-         <p data-i18n x-text="navigationError"></p>␍
-         <div class="mt-3 flex flex-wrap gap-2">␍
-             <button data-i18n type="button" class="btn-primary" onclick="retryNavigation()" data-testid="navigation-retry">Try again</button>␍
-             <button data-i18n type="button" class="btn-secondary" @click="navigationError = ''">Dismiss</button>␍
-         </div>␍
-     </div>␍
- ␍
-     <main id="main-content" tabindex="-1" class="app-main"␍
-         hx-get="/trade" hx-trigger="load" hx-sync="this:replace">␍
-         ␍
-         ␍
-         <div class="space-y-6 htmx-indicator" id="dashboard-skeleton">␍
-             <div class="card p-6 h-44 skeleton"></div>␍
-             <div class="flex gap-4 overflow-hidden">␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[200px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-             </div>␍
-             <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-             </div>␍
-         </div>␍
-     </main>␍
- ␍
-     ␍
-     <nav data-i18n-attrs="aria-label" hx-sync="#main-content:replace" class="app-bottom-nav" aria-label="Primary">␍
-         <div class="relative mx-auto flex w-full max-w-lg items-stretch gap-0.5 px-2">␍
-             <button data-nav-item @click="activeTab = 'home'; moreOpen = false" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'home' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'home' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'home' && 'fill-icon'">home</span>␍
-                 <span data-i18n class="nav-label">Vault</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'wantlist'; moreOpen = false" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'wantlist' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'wantlist' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'wantlist' && 'fill-icon'">favorite</span>␍
-                 <span data-i18n class="nav-label">Grails</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'scan'; moreOpen = false" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'scan' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'scan' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon rounded-xl bg-red-600 px-2 py-1 text-white shadow-md shadow-red-950/40" aria-hidden="true">center_focus_strong</span>␍
-                 <span data-i18n class="nav-label">Scan</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'binders'; moreOpen = false" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'binders' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'binders' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'binders' && 'fill-icon'">style</span>␍
-                 <span data-i18n class="nav-label">Binders</span>␍
-             </button>␍
-             <button data-nav-item type="button" @click="moreOpen = !moreOpen"␍
-                 class="nav-item min-h-11 min-w-11" :class="(activeTab === 'errors' || activeTab === 'trade' || moreOpen) && 'nav-item-active'"␍
-                 :aria-expanded="moreOpen.toString()" aria-controls="more-navigation">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true">more_horiz</span>␍
-                 <span data-i18n class="nav-label">More</span>␍
-             </button>␍
- ␍
-             <div data-i18n-attrs="aria-label" id="more-navigation" data-testid="more-navigation" x-show="moreOpen" x-cloak␍
-                 @click.outside="moreOpen = false" @keydown.escape.window="moreOpen = false"␍
-                 x-transition.origin.bottom.right␍
-                 class="card absolute bottom-[calc(4.5rem+env(safe-area-inset-bottom))] right-3 z-[70] w-56 overflow-hidden p-2 shadow-xl"␍
-                 role="menu" aria-label="More destinations">␍
-                 <button role="menuitem" @click="activeTab = 'errors'; moreOpen = false" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">warning</span><span data-i18n>Misprints</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'trade'; moreOpen = false" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">swap_horiz</span><span data-i18n>Trade analyzer</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'settings'; moreOpen = false" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">settings</span><span data-i18n>Settings</span>␍
-                 </button>␍
-                 <button role="menuitem" x-show="deferredPrompt || (isIOS && !isPwaInstalled)" @click="moreOpen = false; showPwaPrompt = true"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">install_mobile</span><span data-i18n>Install app</span>␍
-                 </button>␍
-             </div>␍
-         </div>␍
-     </nav>␍
- ␍
-     ␍
-     <div x-data="{ toasts: [] }" x-cloak role="status" aria-live="polite" aria-atomic="true"␍
-         @notify.window="toasts.push({ id: Date.now(), msg: $event.detail.msg, type: $event.detail.type }); setTimeout(() => toasts.shift(), 3000)"␍
-         class="fixed top-4 inset-x-4 z-[100] flex flex-col items-center gap-2 pointer-events-none">␍
-         <template x-for="toast in toasts" :key="toast.id">␍
-             <div x-transition.duration.300ms class="card px-4 py-3 shadow-lg flex items-center gap-3 w-full max-w-sm"␍
-                 :class="toast.type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-                 <span class="material-symbols-outlined text-lg"␍
-                     :class="toast.type === 'error' ? 'text-red-600 dark:text-red-300' : 'text-red-400 font-mono'"␍
-                     x-text="toast.type === 'error' ? 'error' : 'check_circle'"></span>␍
-                 <p data-i18n class="text-sm font-semibold" x-text="toast.msg"></p>␍
-             </div>␍
-         </template>␍
-     </div>␍
- ␍
-     ␍
-     <div id="edit-modal" x-show="showEditModal" x-cloak role="dialog" aria-modal="true"␍
-         aria-labelledby="edit-modal-title" @keydown.escape.window="if (showEditModal) { showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) }"␍
-         class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm"␍
-         @click.self="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">␍
-         <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 space-y-4 max-h-[90dvh] overflow-y-auto"␍
-             style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))">␍
-             <h3 data-i18n id="edit-modal-title" class="text-xl font-bold text-zinc-100">Edit Card Details</h3>␍
-             <p data-i18n x-show="editLoading" role="status" class="text-sm text-zinc-600 dark:text-zinc-300">Loading current binders and currency…</p>␍
-             <p data-i18n x-show="editError" x-text="editError" role="alert" aria-live="assertive"␍
-                 class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-             <button data-i18n type="button" x-show="!editReady &amp;&amp; !editLoading" @click="refreshEditorMetadata()"␍
-                 data-testid="edit-metadata-retry" class="btn-secondary">Try again</button>␍
-             <form id="edit-form" hx-post="/portfolio/edit" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to save card details' }"␍
-                 class="space-y-4">␍
-                 <input id="edit-item-id" type="hidden" name="item_id" :value="editItemId">␍
-                 <div>␍
-                     <label data-i18n for="edit-custom-price" class="label">Custom price override <span x-show="editCurrencySymbol">(<span x-text="editCurrencySymbol"></span>)</span></label>␍
-                     <input id="edit-custom-price" x-ref="editPrice" :disabled="!editReady" type="number" step="0.01" name="custom_price" :value="editCustomPrice"␍
-                         @input="editCustomPrice = $event.target.value"␍
-                         class="input">␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-notes" class="label">Private notes (e.g. miscut, error)</label>␍
-                     <textarea id="edit-notes" :disabled="!editReady" name="notes" :value="editNotes" @input="editNotes = $event.target.value"␍
-                         class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-grade" class="label">Grade</label>␍
-                     <input data-i18n-attrs="placeholder" id="edit-grade" :disabled="!editReady" type="text" name="grade" x-model="editGrade" placeholder="e.g. 9.5"␍
-                         class="input">␍
-                 </div>␍
-                 <label data-i18n class="flex items-center gap-2.5 min-h-11 text-sm text-zinc-700 dark:text-zinc-200 cursor-pointer">␍
-                     <input type="checkbox" :disabled="!editReady" name="is_public" value="true" x-model="editIsPublic"␍
-                         class="w-5 h-5 accent-red-600">␍
-                     Show this card in my public vault␍
-                 </label>␍
-                 <div class="flex gap-3">␍
-                     <button data-i18n type="button" x-ref="editCancel" class="btn-secondary flex-1"␍
-                         @click="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">Cancel</button>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary flex-1">Save changes</button>␍
-                 </div>␍
-             </form>␍
-             <form hx-post="/portfolio/binder" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to move card' }"␍
-                 class="space-y-3 border-t border-red-500/25 pt-4">␍
-                 <input type="hidden" name="item_id" :value="editItemId">␍
-                 <label data-i18n for="edit-binder" class="label">Binder</label>␍
-                 <div class="flex gap-3">␍
-                     <select id="edit-binder" x-ref="editBinder" :disabled="!editReady" name="binder_id" x-model="editBinderId"␍
-                         class="input flex-1">␍
-                         <option data-i18n value="">Main vault (unfiled)</option>␍
-                         <template x-for="binder in editBinders" :key="binder.id">␍
-                             <option :value="binder.id" x-text="binder.name"></option>␍
-                         </template>␍
-                     </select>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary">Move</button>␍
-                 </div>␍
-             </form>␍
-             <button data-i18n type="button" :disabled="!editReady" hx-post="/portfolio/delete" hx-include="#edit-item-id" hx-swap="none"␍
-                 data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your vault?"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to remove card' }"␍
-                 class="btn-danger w-full">␍
-                 Remove from vault␍
-             </button>␍
-         </div>␍
-     </div>␍
- ␍
-     ␍
-     <div x-show="showPwaPrompt" x-transition:enter="transition ease-out duration-500"␍
-         x-transition:enter-start="translate-y-full opacity-0" x-transition:enter-end="translate-y-0 opacity-100"␍
-         class="fixed bottom-24 inset-x-4 z-[110] sm:max-w-md sm:left-auto sm:right-4" x-cloak>␍
-         <div class="card p-5 shadow-xl border-red-500/30">␍
-             <div class="flex items-start gap-4">␍
-                 <div␍
-                     class="w-12 h-12 rounded-2xl bg-red-950/40 border border-red-500/30 text-red-400 flex items-center justify-center flex-shrink-0">␍
-                     <img data-i18n-attrs="alt" src="/static/img/logo-128.webp?[..]" alt="Rcard" class="w-8 h-8">␍
-                 </div>␍
-                 <div class="flex-1">␍
-                     <h4 data-i18n class="text-base font-bold text-zinc-100 tracking-tight">Add to home screen</h4>␍
-                     <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mt-1 leading-relaxed">Install Rcard as an app␍
-                         for the fastest collection experience.</p>␍
-                 </div>␍
-                 <button data-i18n-attrs="aria-label" @click="showPwaPrompt = false" class="btn-ghost min-h-11 px-2 -mr-2 -mt-1"␍
-                     aria-label="Dismiss install prompt">␍
-                     <span class="material-symbols-outlined text-lg">close</span>␍
-                 </button>␍
-             </div>␍
- ␍
-             <div class="mt-4 flex gap-3">␍
-                 <template x-if="!isIOS">␍
-                     <button data-i18n @click="␍
-                         if (deferredPrompt) {␍
-                             deferredPrompt.prompt();␍
-                             deferredPrompt.userChoice.then((choiceResult) => {␍
-                                 if (choiceResult.outcome === 'accepted') {␍
-                                     showPwaPrompt = false;␍
-                                 }␍
-                                 deferredPrompt = null;␍
-                             });␍
-                         }"␍
-                         class="btn-primary flex-1">␍
-                         Install now␍
-                     </button>␍
-                 </template>␍
- ␍
-                 <template x-if="isIOS">␍
-                     <div class="flex-1 flex flex-col gap-3">␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">ios_share</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Tap Share</span>␍
-                         </div>␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">add_box</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Add to Home Screen</span>␍
-                         </div>␍
-                         <button data-i18n @click="showPwaPrompt = false"␍
-                             class="btn-ghost self-center text-sm">I'll do it later</button>␍
-                     </div>␍
-                 </template>␍
-             </div>␍
-         </div>␍
-     </div>␍
- ␍
-     <script>␍
-         function openEditModalFromButton(button) {␍
-             window.dispatchEvent(new CustomEvent('open-edit-modal', {␍
-                 detail: {␍
-                     id: button.dataset.id,␍
-                     notes: button.dataset.notes,␍
-                     price: button.dataset.price,␍
-                     grade: button.dataset.grade,␍
-                     isPublic: button.dataset.public === 'true',␍
-                     binderId: button.dataset.binderId,␍
-                     trigger: button␍
-                 }␍
-             }));␍
-         }␍
-     </script>␍
- </body>␍
- ␍
- </html>␍
+ 404 page not found
```

### 021b-auth-view-wantlist

Arguments: `GET '/?view=wantlist'`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="utf-8" />␍
-     <meta content="width=device-width, initial-scale=1, viewport-fit=cover" name="viewport" />␍
-     <title data-i18n>Rcard — Your TCG Collection</title>␍
-     <link rel="stylesheet" href="/static/css/pack-navigation.css?[..]">␍
-     <script src="/static/js/pack-navigation.js?[..]"></script>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/scanner.js?[..]" defer></script>␍
-     <script src="/static/js/measure.js?[..]" defer></script>␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <script src="/static/js/vault.js?[..]" defer></script>␍
-     <script src="/static/js/dialogs.js?[..]" defer></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <link rel="stylesheet" href="/static/css/measure.css?[..]">␍
-     <link rel="manifest" href="/static/manifest.json?[..]">␍
-     <meta name="mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">␍
-     <meta name="apple-mobile-web-app-title" content="Rcard">␍
-     <meta name="theme-color" content="#050505">␍
-     <meta name="csrf-token" content="[..][..]">␍
-     <script>␍
-         if ('serviceWorker' in navigator) {␍
-             window.addEventListener('load', () => {␍
-                 navigator.serviceWorker.register('/sw.js?[..]', { scope: '/' })␍
-                     .catch((error) => console.warn('Service worker registration failed', error));␍
-             });␍
-         }␍
-     </script>␍
- </head>␍
- ␍
- <body class="min-h-dvh overflow-x-hidden" :class="{ 'scanner-active': scannerLoaded }" x-data="{␍
-           activeTab: 'wantlist',␍
-           scannerLoaded: false,␍
-           navigationError: '',␍
-           moreOpen: false,␍
-           showEditModal: false,␍
-           editItemId: '',␍
-           editNotes: '',␍
-           editCustomPrice: '',␍
-           editGrade: '',␍
-           editIsPublic: false,␍
-           editBinderId: '',␍
-           editError: '',␍
-           editLoading: false,␍
-           editReady: false,␍
-           editCurrencySymbol: '',␍
-           editBinders: [],␍
-           editMetadataEpoch: 0,␍
-           async refreshEditorMetadata() {␍
-               const epoch = ++this.editMetadataEpoch;␍
-               this.editReady = false;␍
-               this.editLoading = true;␍
-               this.editError = '';␍
-               try {␍
-                   const response = await fetch('/portfolio/editor-metadata', { cache: 'no-store', headers: { Accept: 'application/json' } });␍
-                   if (!response.ok) throw new Error('Metadata unavailable');␍
-                   const data = await response.json();␍
-                   const symbol = { EUR: '€', USD: '$' }[data.currency];␍
-                   if (!symbol || data.currency_symbol !== symbol || !Array.isArray(data.binders) || data.binders.some(binder => typeof binder.id !== 'string' || typeof binder.name !== 'string')) throw new Error('Invalid metadata');␍
-                   if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                   this.editBinders = data.binders;␍
-                   this.editCurrencySymbol = symbol;␍
-                   this.editReady = true;␍
-                   this.$nextTick(() => {␍
-                       if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                       this.$refs.editBinder.value = this.editBinderId;␍
-                       requestAnimationFrame(() => {␍
-                           if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.$refs.editPrice.focus();␍
-                       });␍
-                   });␍
-               } catch {␍
-                   if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.editError = 'Could not load current binders and currency. Try again.';␍
-               } finally {␍
-                   if (epoch === this.editMetadataEpoch) this.editLoading = false;␍
-               }␍
-           },␍
-           editTrigger: null,␍
-           deferredPrompt: null,␍
-           showPwaPrompt: false,␍
-           isIOS: /iPad|iPhone|iPod/.test(navigator.userAgent) && !window.MSStream,␍
-           isPwaInstalled: window.matchMedia('(display-mode: standalone)').matches␍
-       }" @beforeinstallprompt.window="$event.preventDefault(); deferredPrompt = $event"␍
-     hx-history="false"␍
-     hx-headers='{"X-CSRF-Token": "[..][..]"}'␍
-     @open-edit-modal.window="showEditModal = true; editItemId = $event.detail.id; editNotes = $event.detail.notes; editCustomPrice = $event.detail.price; editGrade = $event.detail.grade; editIsPublic = $event.detail.isPublic; editBinderId = $event.detail.binderId; editCurrencySymbol = ''; editBinders = []; editTrigger = $event.detail.trigger; $nextTick(() => requestAnimationFrame(() => { if (showEditModal &amp;&amp; !editReady) $refs.editCancel.focus(); })); refreshEditorMetadata()"␍
-     @rcard-view-change.window="activeTab = $event.detail.view; moreOpen = false"␍
-     @rcard-scanner-state.window="scannerLoaded = $event.detail.loaded"␍
-     @rcard-navigation-error.window="navigationError = $event.detail.message"␍
-     @rcard-navigation-clear.window="navigationError = ''">␍
- ␍
-     <a data-i18n href="#main-content" class="skip-link">Skip to content</a>␍
- ␍
-     ␍
-     <header class="app-header"␍
-         style="padding-top: env(safe-area-inset-top)">␍
-         <div class="flex h-16 w-full max-w-6xl items-center justify-between px-4 mx-auto sm:px-6">␍
-             <div class="flex min-w-0 items-center gap-2.5">␍
-                 <img src="/static/img/logo-128.webp?[..]" alt="" class="size-8 object-contain" width="32" height="32">␍
-                 <h1 data-i18n class="font-display text-xl font-extrabold tracking-[-0.035em] text-zinc-100">Rcard</h1>␍
-             </div>␍
-             <div class="flex items-center gap-3">␍
-                 ␍
-                 <div class="hidden sm:flex flex-col items-end gap-1.5">␍
-                     <span class="text-xs font-semibold uppercase tracking-wider text-red-400 font-mono">Novice Collector</span>␍
-                     <div class="w-24 h-1.5 bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                         <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full"␍
-                             x-init="$el.style.width = '24%'"></div>␍
-                     </div>␍
-                 </div>␍
-                 ␍
-                 <div class="relative" x-data="{ open: false }">␍
-                     <button data-i18n-attrs="aria-label" type="button" @click="open = !open" @keydown.escape="open = false"␍
-                         :aria-expanded="open.toString()" aria-haspopup="menu" aria-label="Open account menu"␍
-                     class="flex size-11 min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-2xl border border-red-500/30 bg-red-950/40 text-red-400 transition-colors hover:bg-red-900/60 hover:text-red-300 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-500">␍
-                         <span class="material-symbols-outlined">account_circle</span>␍
-                     </button>␍
- ␍
-                     ␍
-                     <div data-i18n-attrs="aria-label" x-show="open" @click.away="open = false" x-transition:enter="transition ease-out duration-100"␍
-                         role="menu" aria-label="Account actions"␍
-                         x-transition:enter-start="transform opacity-0 scale-95"␍
-                         x-transition:enter-end="transform opacity-100 scale-100"␍
-                         x-transition:leave="transition ease-in duration-75"␍
-                         x-transition:leave-start="transform opacity-100 scale-100"␍
-                         x-transition:leave-end="transform opacity-0 scale-95"␍
-                         class="absolute right-0 mt-2 w-52 card shadow-lg z-[60] overflow-hidden"␍
-                         x-cloak>␍
-                         <div class="px-4 py-3 border-b border-red-500/20">␍
-                             <p class="text-xs font-semibold text-red-400 font-mono uppercase tracking-wider">Novice Collector␍
-                             </p>␍
-                             <p data-i18n class="text-sm font-semibold text-zinc-100 truncate">My account</p>␍
-                         </div>␍
-                         <div class="p-1.5">␍
-                             <a href="/?view=settings" hx-get="/settings" hx-target="#main-content"␍
-                                 role="menuitem"␍
-                                 hx-push-url="/?view=settings" @click="activeTab = 'settings'; open = false"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:bg-red-500/15 hover:text-red-400 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">person</span>␍
-                                 <span data-i18n>Settings</span>␍
-                             </a>␍
-                             <button type="button" role="menuitem" hx-post="/auth/logout"␍
-                                 @click="try { localStorage.removeItem('htmx-history-cache'); } catch (_) {}"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:text-red-400 hover:bg-red-950/60 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">logout</span>␍
-                                 <span data-i18n>Log out</span>␍
-                             </button>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-         </div>␍
-     </header>␍
- ␍
-     <aside data-i18n-attrs="aria-label" class="app-sidebar" aria-label="Collection workspace" hx-sync="#main-content:replace">␍
-         <a data-i18n class="sidebar-link sidebar-scan" href="/?view=scan" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan" @click="activeTab = 'scan'"><span class="material-symbols-outlined" aria-hidden="true">center_focus_strong</span>Scan a card</a>␍
-         <nav data-i18n-attrs="aria-label" aria-label="Desktop navigation">␍
-             <a data-i18n class="sidebar-link" href="/?view=home" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home" @click="activeTab = 'home'" :aria-current="activeTab === 'home' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">style</span>My collection</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=wantlist" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist" @click="activeTab = 'wantlist'" :aria-current="activeTab === 'wantlist' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">favorite</span>Grails</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=binders" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders" @click="activeTab = 'binders'" :aria-current="activeTab === 'binders' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">folder</span>Binders</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=trade" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade" @click="activeTab = 'trade'" :aria-current="activeTab === 'trade' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">swap_horiz</span>Trade analyzer</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=errors" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors" @click="activeTab = 'errors'" :aria-current="activeTab === 'errors' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">warning</span>Misprints</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=settings" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings" @click="activeTab = 'settings'" :aria-current="activeTab === 'settings' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">settings</span>Settings</a>␍
-         </nav>␍
-         <p data-i18n class="mt-auto px-3 pt-6 text-xs leading-5 text-zinc-500 dark:text-zinc-400">Your cards.<br>Your collection.</p>␍
-     </aside>␍
- ␍
-     <div data-i18n x-show="navigationError" x-cloak role="alert" data-testid="navigation-error"␍
-         class="fixed inset-x-4 top-[max(1rem,env(safe-area-inset-top))] z-[90] mx-auto max-w-md rounded-xl border border-red-500/40 bg-[#0c0d12]/95 p-4 text-sm text-red-200 shadow-[0_0_20px_rgba(239,68,68,0.25)]">␍
-         <p data-i18n x-text="navigationError"></p>␍
-         <div class="mt-3 flex flex-wrap gap-2">␍
-             <button data-i18n type="button" class="btn-primary" onclick="retryNavigation()" data-testid="navigation-retry">Try again</button>␍
-             <button data-i18n type="button" class="btn-secondary" @click="navigationError = ''">Dismiss</button>␍
-         </div>␍
-     </div>␍
- ␍
-     <main id="main-content" tabindex="-1" class="app-main"␍
-         hx-get="/wantlist" hx-trigger="load" hx-sync="this:replace">␍
-         ␍
-         ␍
-         <div class="space-y-6 htmx-indicator" id="dashboard-skeleton">␍
-             <div class="card p-6 h-44 skeleton"></div>␍
-             <div class="flex gap-4 overflow-hidden">␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[200px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-             </div>␍
-             <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-             </div>␍
-         </div>␍
-     </main>␍
- ␍
-     ␍
-     <nav data-i18n-attrs="aria-label" hx-sync="#main-content:replace" class="app-bottom-nav" aria-label="Primary">␍
-         <div class="relative mx-auto flex w-full max-w-lg items-stretch gap-0.5 px-2">␍
-             <button data-nav-item @click="activeTab = 'home'; moreOpen = false" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'home' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'home' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'home' && 'fill-icon'">home</span>␍
-                 <span data-i18n class="nav-label">Vault</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'wantlist'; moreOpen = false" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'wantlist' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'wantlist' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'wantlist' && 'fill-icon'">favorite</span>␍
-                 <span data-i18n class="nav-label">Grails</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'scan'; moreOpen = false" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'scan' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'scan' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon rounded-xl bg-red-600 px-2 py-1 text-white shadow-md shadow-red-950/40" aria-hidden="true">center_focus_strong</span>␍
-                 <span data-i18n class="nav-label">Scan</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'binders'; moreOpen = false" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'binders' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'binders' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'binders' && 'fill-icon'">style</span>␍
-                 <span data-i18n class="nav-label">Binders</span>␍
-             </button>␍
-             <button data-nav-item type="button" @click="moreOpen = !moreOpen"␍
-                 class="nav-item min-h-11 min-w-11" :class="(activeTab === 'errors' || activeTab === 'trade' || moreOpen) && 'nav-item-active'"␍
-                 :aria-expanded="moreOpen.toString()" aria-controls="more-navigation">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true">more_horiz</span>␍
-                 <span data-i18n class="nav-label">More</span>␍
-             </button>␍
- ␍
-             <div data-i18n-attrs="aria-label" id="more-navigation" data-testid="more-navigation" x-show="moreOpen" x-cloak␍
-                 @click.outside="moreOpen = false" @keydown.escape.window="moreOpen = false"␍
-                 x-transition.origin.bottom.right␍
-                 class="card absolute bottom-[calc(4.5rem+env(safe-area-inset-bottom))] right-3 z-[70] w-56 overflow-hidden p-2 shadow-xl"␍
-                 role="menu" aria-label="More destinations">␍
-                 <button role="menuitem" @click="activeTab = 'errors'; moreOpen = false" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">warning</span><span data-i18n>Misprints</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'trade'; moreOpen = false" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">swap_horiz</span><span data-i18n>Trade analyzer</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'settings'; moreOpen = false" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">settings</span><span data-i18n>Settings</span>␍
-                 </button>␍
-                 <button role="menuitem" x-show="deferredPrompt || (isIOS && !isPwaInstalled)" @click="moreOpen = false; showPwaPrompt = true"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">install_mobile</span><span data-i18n>Install app</span>␍
-                 </button>␍
-             </div>␍
-         </div>␍
-     </nav>␍
- ␍
-     ␍
-     <div x-data="{ toasts: [] }" x-cloak role="status" aria-live="polite" aria-atomic="true"␍
-         @notify.window="toasts.push({ id: Date.now(), msg: $event.detail.msg, type: $event.detail.type }); setTimeout(() => toasts.shift(), 3000)"␍
-         class="fixed top-4 inset-x-4 z-[100] flex flex-col items-center gap-2 pointer-events-none">␍
-         <template x-for="toast in toasts" :key="toast.id">␍
-             <div x-transition.duration.300ms class="card px-4 py-3 shadow-lg flex items-center gap-3 w-full max-w-sm"␍
-                 :class="toast.type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-                 <span class="material-symbols-outlined text-lg"␍
-                     :class="toast.type === 'error' ? 'text-red-600 dark:text-red-300' : 'text-red-400 font-mono'"␍
-                     x-text="toast.type === 'error' ? 'error' : 'check_circle'"></span>␍
-                 <p data-i18n class="text-sm font-semibold" x-text="toast.msg"></p>␍
-             </div>␍
-         </template>␍
-     </div>␍
- ␍
-     ␍
-     <div id="edit-modal" x-show="showEditModal" x-cloak role="dialog" aria-modal="true"␍
-         aria-labelledby="edit-modal-title" @keydown.escape.window="if (showEditModal) { showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) }"␍
-         class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm"␍
-         @click.self="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">␍
-         <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 space-y-4 max-h-[90dvh] overflow-y-auto"␍
-             style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))">␍
-             <h3 data-i18n id="edit-modal-title" class="text-xl font-bold text-zinc-100">Edit Card Details</h3>␍
-             <p data-i18n x-show="editLoading" role="status" class="text-sm text-zinc-600 dark:text-zinc-300">Loading current binders and currency…</p>␍
-             <p data-i18n x-show="editError" x-text="editError" role="alert" aria-live="assertive"␍
-                 class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-             <button data-i18n type="button" x-show="!editReady &amp;&amp; !editLoading" @click="refreshEditorMetadata()"␍
-                 data-testid="edit-metadata-retry" class="btn-secondary">Try again</button>␍
-             <form id="edit-form" hx-post="/portfolio/edit" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to save card details' }"␍
-                 class="space-y-4">␍
-                 <input id="edit-item-id" type="hidden" name="item_id" :value="editItemId">␍
-                 <div>␍
-                     <label data-i18n for="edit-custom-price" class="label">Custom price override <span x-show="editCurrencySymbol">(<span x-text="editCurrencySymbol"></span>)</span></label>␍
-                     <input id="edit-custom-price" x-ref="editPrice" :disabled="!editReady" type="number" step="0.01" name="custom_price" :value="editCustomPrice"␍
-                         @input="editCustomPrice = $event.target.value"␍
-                         class="input">␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-notes" class="label">Private notes (e.g. miscut, error)</label>␍
-                     <textarea id="edit-notes" :disabled="!editReady" name="notes" :value="editNotes" @input="editNotes = $event.target.value"␍
-                         class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-grade" class="label">Grade</label>␍
-                     <input data-i18n-attrs="placeholder" id="edit-grade" :disabled="!editReady" type="text" name="grade" x-model="editGrade" placeholder="e.g. 9.5"␍
-                         class="input">␍
-                 </div>␍
-                 <label data-i18n class="flex items-center gap-2.5 min-h-11 text-sm text-zinc-700 dark:text-zinc-200 cursor-pointer">␍
-                     <input type="checkbox" :disabled="!editReady" name="is_public" value="true" x-model="editIsPublic"␍
-                         class="w-5 h-5 accent-red-600">␍
-                     Show this card in my public vault␍
-                 </label>␍
-                 <div class="flex gap-3">␍
-                     <button data-i18n type="button" x-ref="editCancel" class="btn-secondary flex-1"␍
-                         @click="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">Cancel</button>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary flex-1">Save changes</button>␍
-                 </div>␍
-             </form>␍
-             <form hx-post="/portfolio/binder" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to move card' }"␍
-                 class="space-y-3 border-t border-red-500/25 pt-4">␍
-                 <input type="hidden" name="item_id" :value="editItemId">␍
-                 <label data-i18n for="edit-binder" class="label">Binder</label>␍
-                 <div class="flex gap-3">␍
-                     <select id="edit-binder" x-ref="editBinder" :disabled="!editReady" name="binder_id" x-model="editBinderId"␍
-                         class="input flex-1">␍
-                         <option data-i18n value="">Main vault (unfiled)</option>␍
-                         <template x-for="binder in editBinders" :key="binder.id">␍
-                             <option :value="binder.id" x-text="binder.name"></option>␍
-                         </template>␍
-                     </select>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary">Move</button>␍
-                 </div>␍
-             </form>␍
-             <button data-i18n type="button" :disabled="!editReady" hx-post="/portfolio/delete" hx-include="#edit-item-id" hx-swap="none"␍
-                 data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your vault?"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to remove card' }"␍
-                 class="btn-danger w-full">␍
-                 Remove from vault␍
-             </button>␍
-         </div>␍
-     </div>␍
- ␍
-     ␍
-     <div x-show="showPwaPrompt" x-transition:enter="transition ease-out duration-500"␍
-         x-transition:enter-start="translate-y-full opacity-0" x-transition:enter-end="translate-y-0 opacity-100"␍
-         class="fixed bottom-24 inset-x-4 z-[110] sm:max-w-md sm:left-auto sm:right-4" x-cloak>␍
-         <div class="card p-5 shadow-xl border-red-500/30">␍
-             <div class="flex items-start gap-4">␍
-                 <div␍
-                     class="w-12 h-12 rounded-2xl bg-red-950/40 border border-red-500/30 text-red-400 flex items-center justify-center flex-shrink-0">␍
-                     <img data-i18n-attrs="alt" src="/static/img/logo-128.webp?[..]" alt="Rcard" class="w-8 h-8">␍
-                 </div>␍
-                 <div class="flex-1">␍
-                     <h4 data-i18n class="text-base font-bold text-zinc-100 tracking-tight">Add to home screen</h4>␍
-                     <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mt-1 leading-relaxed">Install Rcard as an app␍
-                         for the fastest collection experience.</p>␍
-                 </div>␍
-                 <button data-i18n-attrs="aria-label" @click="showPwaPrompt = false" class="btn-ghost min-h-11 px-2 -mr-2 -mt-1"␍
-                     aria-label="Dismiss install prompt">␍
-                     <span class="material-symbols-outlined text-lg">close</span>␍
-                 </button>␍
-             </div>␍
- ␍
-             <div class="mt-4 flex gap-3">␍
-                 <template x-if="!isIOS">␍
-                     <button data-i18n @click="␍
-                         if (deferredPrompt) {␍
-                             deferredPrompt.prompt();␍
-                             deferredPrompt.userChoice.then((choiceResult) => {␍
-                                 if (choiceResult.outcome === 'accepted') {␍
-                                     showPwaPrompt = false;␍
-                                 }␍
-                                 deferredPrompt = null;␍
-                             });␍
-                         }"␍
-                         class="btn-primary flex-1">␍
-                         Install now␍
-                     </button>␍
-                 </template>␍
- ␍
-                 <template x-if="isIOS">␍
-                     <div class="flex-1 flex flex-col gap-3">␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">ios_share</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Tap Share</span>␍
-                         </div>␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">add_box</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Add to Home Screen</span>␍
-                         </div>␍
-                         <button data-i18n @click="showPwaPrompt = false"␍
-                             class="btn-ghost self-center text-sm">I'll do it later</button>␍
-                     </div>␍
-                 </template>␍
-             </div>␍
-         </div>␍
-     </div>␍
- ␍
-     <script>␍
-         function openEditModalFromButton(button) {␍
-             window.dispatchEvent(new CustomEvent('open-edit-modal', {␍
-                 detail: {␍
-                     id: button.dataset.id,␍
-                     notes: button.dataset.notes,␍
-                     price: button.dataset.price,␍
-                     grade: button.dataset.grade,␍
-                     isPublic: button.dataset.public === 'true',␍
-                     binderId: button.dataset.binderId,␍
-                     trigger: button␍
-                 }␍
-             }));␍
-         }␍
-     </script>␍
- </body>␍
- ␍
- </html>␍
+ 404 page not found
```

### 021c-auth-view-binder-detail

Arguments: `GET '/?view=binders&binder=00000000-0000-4000-8000-0000000000b1'`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="utf-8" />␍
-     <meta content="width=device-width, initial-scale=1, viewport-fit=cover" name="viewport" />␍
-     <title data-i18n>Rcard — Your TCG Collection</title>␍
-     <link rel="stylesheet" href="/static/css/pack-navigation.css?[..]">␍
-     <script src="/static/js/pack-navigation.js?[..]"></script>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/scanner.js?[..]" defer></script>␍
-     <script src="/static/js/measure.js?[..]" defer></script>␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <script src="/static/js/vault.js?[..]" defer></script>␍
-     <script src="/static/js/dialogs.js?[..]" defer></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <link rel="stylesheet" href="/static/css/measure.css?[..]">␍
-     <link rel="manifest" href="/static/manifest.json?[..]">␍
-     <meta name="mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">␍
-     <meta name="apple-mobile-web-app-title" content="Rcard">␍
-     <meta name="theme-color" content="#050505">␍
-     <meta name="csrf-token" content="[..]">␍
-     <script>␍
-         if ('serviceWorker' in navigator) {␍
-             window.addEventListener('load', () => {␍
-                 navigator.serviceWorker.register('/sw.js?[..]', { scope: '/' })␍
-                     .catch((error) => console.warn('Service worker registration failed', error));␍
-             });␍
-         }␍
-     </script>␍
- </head>␍
- ␍
- <body class="min-h-dvh overflow-x-hidden" :class="{ 'scanner-active': scannerLoaded }" x-data="{␍
-           activeTab: 'binders',␍
-           scannerLoaded: false,␍
-           navigationError: '',␍
-           moreOpen: false,␍
-           showEditModal: false,␍
-           editItemId: '',␍
-           editNotes: '',␍
-           editCustomPrice: '',␍
-           editGrade: '',␍
-           editIsPublic: false,␍
-           editBinderId: '',␍
-           editError: '',␍
-           editLoading: false,␍
-           editReady: false,␍
-           editCurrencySymbol: '',␍
-           editBinders: [],␍
-           editMetadataEpoch: 0,␍
-           async refreshEditorMetadata() {␍
-               const epoch = ++this.editMetadataEpoch;␍
-               this.editReady = false;␍
-               this.editLoading = true;␍
-               this.editError = '';␍
-               try {␍
-                   const response = await fetch('/portfolio/editor-metadata', { cache: 'no-store', headers: { Accept: 'application/json' } });␍
-                   if (!response.ok) throw new Error('Metadata unavailable');␍
-                   const data = await response.json();␍
-                   const symbol = { EUR: '€', USD: '$' }[data.currency];␍
-                   if (!symbol || data.currency_symbol !== symbol || !Array.isArray(data.binders) || data.binders.some(binder => typeof binder.id !== 'string' || typeof binder.name !== 'string')) throw new Error('Invalid metadata');␍
-                   if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                   this.editBinders = data.binders;␍
-                   this.editCurrencySymbol = symbol;␍
-                   this.editReady = true;␍
-                   this.$nextTick(() => {␍
-                       if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                       this.$refs.editBinder.value = this.editBinderId;␍
-                       requestAnimationFrame(() => {␍
-                           if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.$refs.editPrice.focus();␍
-                       });␍
-                   });␍
-               } catch {␍
-                   if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.editError = 'Could not load current binders and currency. Try again.';␍
-               } finally {␍
-                   if (epoch === this.editMetadataEpoch) this.editLoading = false;␍
-               }␍
-           },␍
-           editTrigger: null,␍
-           deferredPrompt: null,␍
-           showPwaPrompt: false,␍
-           isIOS: /iPad|iPhone|iPod/.test(navigator.userAgent) && !window.MSStream,␍
-           isPwaInstalled: window.matchMedia('(display-mode: standalone)').matches␍
-       }" @beforeinstallprompt.window="$event.preventDefault(); deferredPrompt = $event"␍
-     hx-history="false"␍
-     hx-headers='{"X-CSRF-Token": "[..]"}'␍
-     @open-edit-modal.window="showEditModal = true; editItemId = $event.detail.id; editNotes = $event.detail.notes; editCustomPrice = $event.detail.price; editGrade = $event.detail.grade; editIsPublic = $event.detail.isPublic; editBinderId = $event.detail.binderId; editCurrencySymbol = ''; editBinders = []; editTrigger = $event.detail.trigger; $nextTick(() => requestAnimationFrame(() => { if (showEditModal &amp;&amp; !editReady) $refs.editCancel.focus(); })); refreshEditorMetadata()"␍
-     @rcard-view-change.window="activeTab = $event.detail.view; moreOpen = false"␍
-     @rcard-scanner-state.window="scannerLoaded = $event.detail.loaded"␍
-     @rcard-navigation-error.window="navigationError = $event.detail.message"␍
-     @rcard-navigation-clear.window="navigationError = ''">␍
- ␍
-     <a data-i18n href="#main-content" class="skip-link">Skip to content</a>␍
- ␍
-     ␍
-     <header class="app-header"␍
-         style="padding-top: env(safe-area-inset-top)">␍
-         <div class="flex h-16 w-full max-w-6xl items-center justify-between px-4 mx-auto sm:px-6">␍
-             <div class="flex min-w-0 items-center gap-2.5">␍
-                 <img src="/static/img/logo-128.webp?[..]" alt="" class="size-8 object-contain" width="32" height="32">␍
-                 <h1 data-i18n class="font-display text-xl font-extrabold tracking-[-0.035em] text-zinc-100">Rcard</h1>␍
-             </div>␍
-             <div class="flex items-center gap-3">␍
-                 ␍
-                 <div class="hidden sm:flex flex-col items-end gap-1.5">␍
-                     <span class="text-xs font-semibold uppercase tracking-wider text-red-400 font-mono">Novice Collector</span>␍
-                     <div class="w-24 h-1.5 bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                         <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full"␍
-                             x-init="$el.style.width = '24%'"></div>␍
-                     </div>␍
-                 </div>␍
-                 ␍
-                 <div class="relative" x-data="{ open: false }">␍
-                     <button data-i18n-attrs="aria-label" type="button" @click="open = !open" @keydown.escape="open = false"␍
-                         :aria-expanded="open.toString()" aria-haspopup="menu" aria-label="Open account menu"␍
-                     class="flex size-11 min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-2xl border border-red-500/30 bg-red-950/40 text-red-400 transition-colors hover:bg-red-900/60 hover:text-red-300 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-500">␍
-                         <span class="material-symbols-outlined">account_circle</span>␍
-                     </button>␍
- ␍
-                     ␍
-                     <div data-i18n-attrs="aria-label" x-show="open" @click.away="open = false" x-transition:enter="transition ease-out duration-100"␍
-                         role="menu" aria-label="Account actions"␍
-                         x-transition:enter-start="transform opacity-0 scale-95"␍
-                         x-transition:enter-end="transform opacity-100 scale-100"␍
-                         x-transition:leave="transition ease-in duration-75"␍
-                         x-transition:leave-start="transform opacity-100 scale-100"␍
-                         x-transition:leave-end="transform opacity-0 scale-95"␍
-                         class="absolute right-0 mt-2 w-52 card shadow-lg z-[60] overflow-hidden"␍
-                         x-cloak>␍
-                         <div class="px-4 py-3 border-b border-red-500/20">␍
-                             <p class="text-xs font-semibold text-red-400 font-mono uppercase tracking-wider">Novice Collector␍
-                             </p>␍
-                             <p data-i18n class="text-sm font-semibold text-zinc-100 truncate">My account</p>␍
-                         </div>␍
-                         <div class="p-1.5">␍
-                             <a href="/?view=settings" hx-get="/settings" hx-target="#main-content"␍
-                                 role="menuitem"␍
-                                 hx-push-url="/?view=settings" @click="activeTab = 'settings'; open = false"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:bg-red-500/15 hover:text-red-400 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">person</span>␍
-                                 <span data-i18n>Settings</span>␍
-                             </a>␍
-                             <button type="button" role="menuitem" hx-post="/auth/logout"␍
-                                 @click="try { localStorage.removeItem('htmx-history-cache'); } catch (_) {}"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:text-red-400 hover:bg-red-950/60 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">logout</span>␍
-                                 <span data-i18n>Log out</span>␍
-                             </button>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-         </div>␍
-     </header>␍
- ␍
-     <aside data-i18n-attrs="aria-label" class="app-sidebar" aria-label="Collection workspace" hx-sync="#main-content:replace">␍
-         <a data-i18n class="sidebar-link sidebar-scan" href="/?view=scan" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan" @click="activeTab = 'scan'"><span class="material-symbols-outlined" aria-hidden="true">center_focus_strong</span>Scan a card</a>␍
-         <nav data-i18n-attrs="aria-label" aria-label="Desktop navigation">␍
-             <a data-i18n class="sidebar-link" href="/?view=home" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home" @click="activeTab = 'home'" :aria-current="activeTab === 'home' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">style</span>My collection</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=wantlist" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist" @click="activeTab = 'wantlist'" :aria-current="activeTab === 'wantlist' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">favorite</span>Grails</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=binders" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders" @click="activeTab = 'binders'" :aria-current="activeTab === 'binders' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">folder</span>Binders</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=trade" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade" @click="activeTab = 'trade'" :aria-current="activeTab === 'trade' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">swap_horiz</span>Trade analyzer</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=errors" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors" @click="activeTab = 'errors'" :aria-current="activeTab === 'errors' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">warning</span>Misprints</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=settings" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings" @click="activeTab = 'settings'" :aria-current="activeTab === 'settings' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">settings</span>Settings</a>␍
-         </nav>␍
-         <p data-i18n class="mt-auto px-3 pt-6 text-xs leading-5 text-zinc-500 dark:text-zinc-400">Your cards.<br>Your collection.</p>␍
-     </aside>␍
- ␍
-     <div data-i18n x-show="navigationError" x-cloak role="alert" data-testid="navigation-error"␍
-         class="fixed inset-x-4 top-[max(1rem,env(safe-area-inset-top))] z-[90] mx-auto max-w-md rounded-xl border border-red-500/40 bg-[#0c0d12]/95 p-4 text-sm text-red-200 shadow-[0_0_20px_rgba(239,68,68,0.25)]">␍
-         <p data-i18n x-text="navigationError"></p>␍
-         <div class="mt-3 flex flex-wrap gap-2">␍
-             <button data-i18n type="button" class="btn-primary" onclick="retryNavigation()" data-testid="navigation-retry">Try again</button>␍
-             <button data-i18n type="button" class="btn-secondary" @click="navigationError = ''">Dismiss</button>␍
-         </div>␍
-     </div>␍
- ␍
-     <main id="main-content" tabindex="-1" class="app-main"␍
-         hx-get="/binders/[..]" hx-trigger="load" hx-sync="this:replace">␍
-         ␍
-         ␍
-         <div class="space-y-6 htmx-indicator" id="dashboard-skeleton">␍
-             <div class="card p-6 h-44 skeleton"></div>␍
-             <div class="flex gap-4 overflow-hidden">␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[200px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-             </div>␍
-             <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-             </div>␍
-         </div>␍
-     </main>␍
- ␍
-     ␍
-     <nav data-i18n-attrs="aria-label" hx-sync="#main-content:replace" class="app-bottom-nav" aria-label="Primary">␍
-         <div class="relative mx-auto flex w-full max-w-lg items-stretch gap-0.5 px-2">␍
-             <button data-nav-item @click="activeTab = 'home'; moreOpen = false" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'home' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'home' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'home' && 'fill-icon'">home</span>␍
-                 <span data-i18n class="nav-label">Vault</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'wantlist'; moreOpen = false" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'wantlist' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'wantlist' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'wantlist' && 'fill-icon'">favorite</span>␍
-                 <span data-i18n class="nav-label">Grails</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'scan'; moreOpen = false" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'scan' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'scan' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon rounded-xl bg-red-600 px-2 py-1 text-white shadow-md shadow-red-950/40" aria-hidden="true">center_focus_strong</span>␍
-                 <span data-i18n class="nav-label">Scan</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'binders'; moreOpen = false" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'binders' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'binders' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'binders' && 'fill-icon'">style</span>␍
-                 <span data-i18n class="nav-label">Binders</span>␍
-             </button>␍
-             <button data-nav-item type="button" @click="moreOpen = !moreOpen"␍
-                 class="nav-item min-h-11 min-w-11" :class="(activeTab === 'errors' || activeTab === 'trade' || moreOpen) && 'nav-item-active'"␍
-                 :aria-expanded="moreOpen.toString()" aria-controls="more-navigation">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true">more_horiz</span>␍
-                 <span data-i18n class="nav-label">More</span>␍
-             </button>␍
- ␍
-             <div data-i18n-attrs="aria-label" id="more-navigation" data-testid="more-navigation" x-show="moreOpen" x-cloak␍
-                 @click.outside="moreOpen = false" @keydown.escape.window="moreOpen = false"␍
-                 x-transition.origin.bottom.right␍
-                 class="card absolute bottom-[calc(4.5rem+env(safe-area-inset-bottom))] right-3 z-[70] w-56 overflow-hidden p-2 shadow-xl"␍
-                 role="menu" aria-label="More destinations">␍
-                 <button role="menuitem" @click="activeTab = 'errors'; moreOpen = false" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">warning</span><span data-i18n>Misprints</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'trade'; moreOpen = false" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">swap_horiz</span><span data-i18n>Trade analyzer</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'settings'; moreOpen = false" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">settings</span><span data-i18n>Settings</span>␍
-                 </button>␍
-                 <button role="menuitem" x-show="deferredPrompt || (isIOS && !isPwaInstalled)" @click="moreOpen = false; showPwaPrompt = true"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">install_mobile</span><span data-i18n>Install app</span>␍
-                 </button>␍
-             </div>␍
-         </div>␍
-     </nav>␍
- ␍
-     ␍
-     <div x-data="{ toasts: [] }" x-cloak role="status" aria-live="polite" aria-atomic="true"␍
-         @notify.window="toasts.push({ id: Date.now(), msg: $event.detail.msg, type: $event.detail.type }); setTimeout(() => toasts.shift(), 3000)"␍
-         class="fixed top-4 inset-x-4 z-[100] flex flex-col items-center gap-2 pointer-events-none">␍
-         <template x-for="toast in toasts" :key="toast.id">␍
-             <div x-transition.duration.300ms class="card px-4 py-3 shadow-lg flex items-center gap-3 w-full max-w-sm"␍
-                 :class="toast.type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-                 <span class="material-symbols-outlined text-lg"␍
-                     :class="toast.type === 'error' ? 'text-red-600 dark:text-red-300' : 'text-red-400 font-mono'"␍
-                     x-text="toast.type === 'error' ? 'error' : 'check_circle'"></span>␍
-                 <p data-i18n class="text-sm font-semibold" x-text="toast.msg"></p>␍
-             </div>␍
-         </template>␍
-     </div>␍
- ␍
-     ␍
-     <div id="edit-modal" x-show="showEditModal" x-cloak role="dialog" aria-modal="true"␍
-         aria-labelledby="edit-modal-title" @keydown.escape.window="if (showEditModal) { showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) }"␍
-         class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm"␍
-         @click.self="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">␍
-         <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 space-y-4 max-h-[90dvh] overflow-y-auto"␍
-             style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))">␍
-             <h3 data-i18n id="edit-modal-title" class="text-xl font-bold text-zinc-100">Edit Card Details</h3>␍
-             <p data-i18n x-show="editLoading" role="status" class="text-sm text-zinc-600 dark:text-zinc-300">Loading current binders and currency…</p>␍
-             <p data-i18n x-show="editError" x-text="editError" role="alert" aria-live="assertive"␍
-                 class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-             <button data-i18n type="button" x-show="!editReady &amp;&amp; !editLoading" @click="refreshEditorMetadata()"␍
-                 data-testid="edit-metadata-retry" class="btn-secondary">Try again</button>␍
-             <form id="edit-form" hx-post="/portfolio/edit" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to save card details' }"␍
-                 class="space-y-4">␍
-                 <input id="edit-item-id" type="hidden" name="item_id" :value="editItemId">␍
-                 <div>␍
-                     <label data-i18n for="edit-custom-price" class="label">Custom price override <span x-show="editCurrencySymbol">(<span x-text="editCurrencySymbol"></span>)</span></label>␍
-                     <input id="edit-custom-price" x-ref="editPrice" :disabled="!editReady" type="number" step="0.01" name="custom_price" :value="editCustomPrice"␍
-                         @input="editCustomPrice = $event.target.value"␍
-                         class="input">␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-notes" class="label">Private notes (e.g. miscut, error)</label>␍
-                     <textarea id="edit-notes" :disabled="!editReady" name="notes" :value="editNotes" @input="editNotes = $event.target.value"␍
-                         class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-grade" class="label">Grade</label>␍
-                     <input data-i18n-attrs="placeholder" id="edit-grade" :disabled="!editReady" type="text" name="grade" x-model="editGrade" placeholder="e.g. 9.5"␍
-                         class="input">␍
-                 </div>␍
-                 <label data-i18n class="flex items-center gap-2.5 min-h-11 text-sm text-zinc-700 dark:text-zinc-200 cursor-pointer">␍
-                     <input type="checkbox" :disabled="!editReady" name="is_public" value="true" x-model="editIsPublic"␍
-                         class="w-5 h-5 accent-red-600">␍
-                     Show this card in my public vault␍
-                 </label>␍
-                 <div class="flex gap-3">␍
-                     <button data-i18n type="button" x-ref="editCancel" class="btn-secondary flex-1"␍
-                         @click="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">Cancel</button>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary flex-1">Save changes</button>␍
-                 </div>␍
-             </form>␍
-             <form hx-post="/portfolio/binder" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to move card' }"␍
-                 class="space-y-3 border-t border-red-500/25 pt-4">␍
-                 <input type="hidden" name="item_id" :value="editItemId">␍
-                 <label data-i18n for="edit-binder" class="label">Binder</label>␍
-                 <div class="flex gap-3">␍
-                     <select id="edit-binder" x-ref="editBinder" :disabled="!editReady" name="binder_id" x-model="editBinderId"␍
-                         class="input flex-1">␍
-                         <option data-i18n value="">Main vault (unfiled)</option>␍
-                         <template x-for="binder in editBinders" :key="binder.id">␍
-                             <option :value="binder.id" x-text="binder.name"></option>␍
-                         </template>␍
-                     </select>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary">Move</button>␍
-                 </div>␍
-             </form>␍
-             <button data-i18n type="button" :disabled="!editReady" hx-post="/portfolio/delete" hx-include="#edit-item-id" hx-swap="none"␍
-                 data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your vault?"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to remove card' }"␍
-                 class="btn-danger w-full">␍
-                 Remove from vault␍
-             </button>␍
-         </div>␍
-     </div>␍
- ␍
-     ␍
-     <div x-show="showPwaPrompt" x-transition:enter="transition ease-out duration-500"␍
-         x-transition:enter-start="translate-y-full opacity-0" x-transition:enter-end="translate-y-0 opacity-100"␍
-         class="fixed bottom-24 inset-x-4 z-[110] sm:max-w-md sm:left-auto sm:right-4" x-cloak>␍
-         <div class="card p-5 shadow-xl border-red-500/30">␍
-             <div class="flex items-start gap-4">␍
-                 <div␍
-                     class="w-12 h-12 rounded-2xl bg-red-950/40 border border-red-500/30 text-red-400 flex items-center justify-center flex-shrink-0">␍
-                     <img data-i18n-attrs="alt" src="/static/img/logo-128.webp?[..]" alt="Rcard" class="w-8 h-8">␍
-                 </div>␍
-                 <div class="flex-1">␍
-                     <h4 data-i18n class="text-base font-bold text-zinc-100 tracking-tight">Add to home screen</h4>␍
-                     <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mt-1 leading-relaxed">Install Rcard as an app␍
-                         for the fastest collection experience.</p>␍
-                 </div>␍
-                 <button data-i18n-attrs="aria-label" @click="showPwaPrompt = false" class="btn-ghost min-h-11 px-2 -mr-2 -mt-1"␍
-                     aria-label="Dismiss install prompt">␍
-                     <span class="material-symbols-outlined text-lg">close</span>␍
-                 </button>␍
-             </div>␍
- ␍
-             <div class="mt-4 flex gap-3">␍
-                 <template x-if="!isIOS">␍
-                     <button data-i18n @click="␍
-                         if (deferredPrompt) {␍
-                             deferredPrompt.prompt();␍
-                             deferredPrompt.userChoice.then((choiceResult) => {␍
-                                 if (choiceResult.outcome === 'accepted') {␍
-                                     showPwaPrompt = false;␍
-                                 }␍
-                                 deferredPrompt = null;␍
-                             });␍
-                         }"␍
-                         class="btn-primary flex-1">␍
-                         Install now␍
-                     </button>␍
-                 </template>␍
- ␍
-                 <template x-if="isIOS">␍
-                     <div class="flex-1 flex flex-col gap-3">␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">ios_share</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Tap Share</span>␍
-                         </div>␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">add_box</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Add to Home Screen</span>␍
-                         </div>␍
-                         <button data-i18n @click="showPwaPrompt = false"␍
-                             class="btn-ghost self-center text-sm">I'll do it later</button>␍
-                     </div>␍
-                 </template>␍
-             </div>␍
-         </div>␍
-     </div>␍
- ␍
-     <script>␍
-         function openEditModalFromButton(button) {␍
-             window.dispatchEvent(new CustomEvent('open-edit-modal', {␍
-                 detail: {␍
-                     id: button.dataset.id,␍
-                     notes: button.dataset.notes,␍
-                     price: button.dataset.price,␍
-                     grade: button.dataset.grade,␍
-                     isPublic: button.dataset.public === 'true',␍
-                     binderId: button.dataset.binderId,␍
-                     trigger: button␍
-                 }␍
-             }));␍
-         }␍
-     </script>␍
- </body>␍
- ␍
- </html>␍
+ 404 page not found
```

### 022-auth

Arguments: `GET /`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="utf-8" />␍
-     <meta content="width=device-width, initial-scale=1, viewport-fit=cover" name="viewport" />␍
-     <title data-i18n>Rcard — Your TCG Collection</title>␍
-     <link rel="stylesheet" href="/static/css/pack-navigation.css?[..]">␍
-     <script src="/static/js/pack-navigation.js?[..]"></script>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/scanner.js?[..]" defer></script>␍
-     <script src="/static/js/measure.js?[..]" defer></script>␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <script src="/static/js/vault.js?[..]" defer></script>␍
-     <script src="/static/js/dialogs.js?[..]" defer></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <link rel="stylesheet" href="/static/css/measure.css?[..]">␍
-     <link rel="manifest" href="/static/manifest.json?[..]">␍
-     <meta name="mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">␍
-     <meta name="apple-mobile-web-app-title" content="Rcard">␍
-     <meta name="theme-color" content="#050505">␍
-     <meta name="csrf-token" content="[..][..]">␍
-     <script>␍
-         if ('serviceWorker' in navigator) {␍
-             window.addEventListener('load', () => {␍
-                 navigator.serviceWorker.register('/sw.js?[..]', { scope: '/' })␍
-                     .catch((error) => console.warn('Service worker registration failed', error));␍
-             });␍
-         }␍
-     </script>␍
- </head>␍
- ␍
- <body class="min-h-dvh overflow-x-hidden" :class="{ 'scanner-active': scannerLoaded }" x-data="{␍
-           activeTab: 'home',␍
-           scannerLoaded: false,␍
-           navigationError: '',␍
-           moreOpen: false,␍
-           showEditModal: false,␍
-           editItemId: '',␍
-           editNotes: '',␍
-           editCustomPrice: '',␍
-           editGrade: '',␍
-           editIsPublic: false,␍
-           editBinderId: '',␍
-           editError: '',␍
-           editLoading: false,␍
-           editReady: false,␍
-           editCurrencySymbol: '',␍
-           editBinders: [],␍
-           editMetadataEpoch: 0,␍
-           async refreshEditorMetadata() {␍
-               const epoch = ++this.editMetadataEpoch;␍
-               this.editReady = false;␍
-               this.editLoading = true;␍
-               this.editError = '';␍
-               try {␍
-                   const response = await fetch('/portfolio/editor-metadata', { cache: 'no-store', headers: { Accept: 'application/json' } });␍
-                   if (!response.ok) throw new Error('Metadata unavailable');␍
-                   const data = await response.json();␍
-                   const symbol = { EUR: '€', USD: '$' }[data.currency];␍
-                   if (!symbol || data.currency_symbol !== symbol || !Array.isArray(data.binders) || data.binders.some(binder => typeof binder.id !== 'string' || typeof binder.name !== 'string')) throw new Error('Invalid metadata');␍
-                   if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                   this.editBinders = data.binders;␍
-                   this.editCurrencySymbol = symbol;␍
-                   this.editReady = true;␍
-                   this.$nextTick(() => {␍
-                       if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                       this.$refs.editBinder.value = this.editBinderId;␍
-                       requestAnimationFrame(() => {␍
-                           if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.$refs.editPrice.focus();␍
-                       });␍
-                   });␍
-               } catch {␍
-                   if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.editError = 'Could not load current binders and currency. Try again.';␍
-               } finally {␍
-                   if (epoch === this.editMetadataEpoch) this.editLoading = false;␍
-               }␍
-           },␍
-           editTrigger: null,␍
-           deferredPrompt: null,␍
-           showPwaPrompt: false,␍
-           isIOS: /iPad|iPhone|iPod/.test(navigator.userAgent) && !window.MSStream,␍
-           isPwaInstalled: window.matchMedia('(display-mode: standalone)').matches␍
-       }" @beforeinstallprompt.window="$event.preventDefault(); deferredPrompt = $event"␍
-     hx-history="false"␍
-     hx-headers='{"X-CSRF-Token": "[..][..]"}'␍
-     @open-edit-modal.window="showEditModal = true; editItemId = $event.detail.id; editNotes = $event.detail.notes; editCustomPrice = $event.detail.price; editGrade = $event.detail.grade; editIsPublic = $event.detail.isPublic; editBinderId = $event.detail.binderId; editCurrencySymbol = ''; editBinders = []; editTrigger = $event.detail.trigger; $nextTick(() => requestAnimationFrame(() => { if (showEditModal &amp;&amp; !editReady) $refs.editCancel.focus(); })); refreshEditorMetadata()"␍
-     @rcard-view-change.window="activeTab = $event.detail.view; moreOpen = false"␍
-     @rcard-scanner-state.window="scannerLoaded = $event.detail.loaded"␍
-     @rcard-navigation-error.window="navigationError = $event.detail.message"␍
-     @rcard-navigation-clear.window="navigationError = ''">␍
- ␍
-     <a data-i18n href="#main-content" class="skip-link">Skip to content</a>␍
- ␍
-     ␍
-     <header class="app-header"␍
-         style="padding-top: env(safe-area-inset-top)">␍
-         <div class="flex h-16 w-full max-w-6xl items-center justify-between px-4 mx-auto sm:px-6">␍
-             <div class="flex min-w-0 items-center gap-2.5">␍
-                 <img src="/static/img/logo-128.webp?[..]" alt="" class="size-8 object-contain" width="32" height="32">␍
-                 <h1 data-i18n class="font-display text-xl font-extrabold tracking-[-0.035em] text-zinc-100">Rcard</h1>␍
-             </div>␍
-             <div class="flex items-center gap-3">␍
-                 ␍
-                 <div class="hidden sm:flex flex-col items-end gap-1.5">␍
-                     <span class="text-xs font-semibold uppercase tracking-wider text-red-400 font-mono">Novice Collector</span>␍
-                     <div class="w-24 h-1.5 bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                         <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full"␍
-                             x-init="$el.style.width = '24%'"></div>␍
-                     </div>␍
-                 </div>␍
-                 ␍
-                 <div class="relative" x-data="{ open: false }">␍
-                     <button data-i18n-attrs="aria-label" type="button" @click="open = !open" @keydown.escape="open = false"␍
-                         :aria-expanded="open.toString()" aria-haspopup="menu" aria-label="Open account menu"␍
-                     class="flex size-11 min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-2xl border border-red-500/30 bg-red-950/40 text-red-400 transition-colors hover:bg-red-900/60 hover:text-red-300 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-500">␍
-                         <span class="material-symbols-outlined">account_circle</span>␍
-                     </button>␍
- ␍
-                     ␍
-                     <div data-i18n-attrs="aria-label" x-show="open" @click.away="open = false" x-transition:enter="transition ease-out duration-100"␍
-                         role="menu" aria-label="Account actions"␍
-                         x-transition:enter-start="transform opacity-0 scale-95"␍
-                         x-transition:enter-end="transform opacity-100 scale-100"␍
-                         x-transition:leave="transition ease-in duration-75"␍
-                         x-transition:leave-start="transform opacity-100 scale-100"␍
-                         x-transition:leave-end="transform opacity-0 scale-95"␍
-                         class="absolute right-0 mt-2 w-52 card shadow-lg z-[60] overflow-hidden"␍
-                         x-cloak>␍
-                         <div class="px-4 py-3 border-b border-red-500/20">␍
-                             <p class="text-xs font-semibold text-red-400 font-mono uppercase tracking-wider">Novice Collector␍
-                             </p>␍
-                             <p data-i18n class="text-sm font-semibold text-zinc-100 truncate">My account</p>␍
-                         </div>␍
-                         <div class="p-1.5">␍
-                             <a href="/?view=settings" hx-get="/settings" hx-target="#main-content"␍
-                                 role="menuitem"␍
-                                 hx-push-url="/?view=settings" @click="activeTab = 'settings'; open = false"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:bg-red-500/15 hover:text-red-400 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">person</span>␍
-                                 <span data-i18n>Settings</span>␍
-                             </a>␍
-                             <button type="button" role="menuitem" hx-post="/auth/logout"␍
-                                 @click="try { localStorage.removeItem('htmx-history-cache'); } catch (_) {}"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:text-red-400 hover:bg-red-950/60 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">logout</span>␍
-                                 <span data-i18n>Log out</span>␍
-                             </button>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-         </div>␍
-     </header>␍
- ␍
-     <aside data-i18n-attrs="aria-label" class="app-sidebar" aria-label="Collection workspace" hx-sync="#main-content:replace">␍
-         <a data-i18n class="sidebar-link sidebar-scan" href="/?view=scan" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan" @click="activeTab = 'scan'"><span class="material-symbols-outlined" aria-hidden="true">center_focus_strong</span>Scan a card</a>␍
-         <nav data-i18n-attrs="aria-label" aria-label="Desktop navigation">␍
-             <a data-i18n class="sidebar-link" href="/?view=home" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home" @click="activeTab = 'home'" :aria-current="activeTab === 'home' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">style</span>My collection</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=wantlist" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist" @click="activeTab = 'wantlist'" :aria-current="activeTab === 'wantlist' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">favorite</span>Grails</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=binders" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders" @click="activeTab = 'binders'" :aria-current="activeTab === 'binders' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">folder</span>Binders</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=trade" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade" @click="activeTab = 'trade'" :aria-current="activeTab === 'trade' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">swap_horiz</span>Trade analyzer</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=errors" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors" @click="activeTab = 'errors'" :aria-current="activeTab === 'errors' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">warning</span>Misprints</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=settings" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings" @click="activeTab = 'settings'" :aria-current="activeTab === 'settings' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">settings</span>Settings</a>␍
-         </nav>␍
-         <p data-i18n class="mt-auto px-3 pt-6 text-xs leading-5 text-zinc-500 dark:text-zinc-400">Your cards.<br>Your collection.</p>␍
-     </aside>␍
- ␍
-     <div data-i18n x-show="navigationError" x-cloak role="alert" data-testid="navigation-error"␍
-         class="fixed inset-x-4 top-[max(1rem,env(safe-area-inset-top))] z-[90] mx-auto max-w-md rounded-xl border border-red-500/40 bg-[#0c0d12]/95 p-4 text-sm text-red-200 shadow-[0_0_20px_rgba(239,68,68,0.25)]">␍
-         <p data-i18n x-text="navigationError"></p>␍
-         <div class="mt-3 flex flex-wrap gap-2">␍
-             <button data-i18n type="button" class="btn-primary" onclick="retryNavigation()" data-testid="navigation-retry">Try again</button>␍
-             <button data-i18n type="button" class="btn-secondary" @click="navigationError = ''">Dismiss</button>␍
-         </div>␍
-     </div>␍
- ␍
-     <main id="main-content" tabindex="-1" class="app-main"␍
-         hx-get="/dashboard" hx-trigger="load" hx-sync="this:replace">␍
-         ␍
-         ␍
-         <div class="space-y-6 htmx-indicator" id="dashboard-skeleton">␍
-             <div class="card p-6 h-44 skeleton"></div>␍
-             <div class="flex gap-4 overflow-hidden">␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[200px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-             </div>␍
-             <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-             </div>␍
-         </div>␍
-     </main>␍
- ␍
-     ␍
-     <nav data-i18n-attrs="aria-label" hx-sync="#main-content:replace" class="app-bottom-nav" aria-label="Primary">␍
-         <div class="relative mx-auto flex w-full max-w-lg items-stretch gap-0.5 px-2">␍
-             <button data-nav-item @click="activeTab = 'home'; moreOpen = false" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'home' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'home' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'home' && 'fill-icon'">home</span>␍
-                 <span data-i18n class="nav-label">Vault</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'wantlist'; moreOpen = false" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'wantlist' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'wantlist' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'wantlist' && 'fill-icon'">favorite</span>␍
-                 <span data-i18n class="nav-label">Grails</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'scan'; moreOpen = false" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'scan' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'scan' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon rounded-xl bg-red-600 px-2 py-1 text-white shadow-md shadow-red-950/40" aria-hidden="true">center_focus_strong</span>␍
-                 <span data-i18n class="nav-label">Scan</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'binders'; moreOpen = false" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'binders' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'binders' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'binders' && 'fill-icon'">style</span>␍
-                 <span data-i18n class="nav-label">Binders</span>␍
-             </button>␍
-             <button data-nav-item type="button" @click="moreOpen = !moreOpen"␍
-                 class="nav-item min-h-11 min-w-11" :class="(activeTab === 'errors' || activeTab === 'trade' || moreOpen) && 'nav-item-active'"␍
-                 :aria-expanded="moreOpen.toString()" aria-controls="more-navigation">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true">more_horiz</span>␍
-                 <span data-i18n class="nav-label">More</span>␍
-             </button>␍
- ␍
-             <div data-i18n-attrs="aria-label" id="more-navigation" data-testid="more-navigation" x-show="moreOpen" x-cloak␍
-                 @click.outside="moreOpen = false" @keydown.escape.window="moreOpen = false"␍
-                 x-transition.origin.bottom.right␍
-                 class="card absolute bottom-[calc(4.5rem+env(safe-area-inset-bottom))] right-3 z-[70] w-56 overflow-hidden p-2 shadow-xl"␍
-                 role="menu" aria-label="More destinations">␍
-                 <button role="menuitem" @click="activeTab = 'errors'; moreOpen = false" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">warning</span><span data-i18n>Misprints</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'trade'; moreOpen = false" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">swap_horiz</span><span data-i18n>Trade analyzer</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'settings'; moreOpen = false" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">settings</span><span data-i18n>Settings</span>␍
-                 </button>␍
-                 <button role="menuitem" x-show="deferredPrompt || (isIOS && !isPwaInstalled)" @click="moreOpen = false; showPwaPrompt = true"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">install_mobile</span><span data-i18n>Install app</span>␍
-                 </button>␍
-             </div>␍
-         </div>␍
-     </nav>␍
- ␍
-     ␍
-     <div x-data="{ toasts: [] }" x-cloak role="status" aria-live="polite" aria-atomic="true"␍
-         @notify.window="toasts.push({ id: Date.now(), msg: $event.detail.msg, type: $event.detail.type }); setTimeout(() => toasts.shift(), 3000)"␍
-         class="fixed top-4 inset-x-4 z-[100] flex flex-col items-center gap-2 pointer-events-none">␍
-         <template x-for="toast in toasts" :key="toast.id">␍
-             <div x-transition.duration.300ms class="card px-4 py-3 shadow-lg flex items-center gap-3 w-full max-w-sm"␍
-                 :class="toast.type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-                 <span class="material-symbols-outlined text-lg"␍
-                     :class="toast.type === 'error' ? 'text-red-600 dark:text-red-300' : 'text-red-400 font-mono'"␍
-                     x-text="toast.type === 'error' ? 'error' : 'check_circle'"></span>␍
-                 <p data-i18n class="text-sm font-semibold" x-text="toast.msg"></p>␍
-             </div>␍
-         </template>␍
-     </div>␍
- ␍
-     ␍
-     <div id="edit-modal" x-show="showEditModal" x-cloak role="dialog" aria-modal="true"␍
-         aria-labelledby="edit-modal-title" @keydown.escape.window="if (showEditModal) { showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) }"␍
-         class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm"␍
-         @click.self="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">␍
-         <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 space-y-4 max-h-[90dvh] overflow-y-auto"␍
-             style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))">␍
-             <h3 data-i18n id="edit-modal-title" class="text-xl font-bold text-zinc-100">Edit Card Details</h3>␍
-             <p data-i18n x-show="editLoading" role="status" class="text-sm text-zinc-600 dark:text-zinc-300">Loading current binders and currency…</p>␍
-             <p data-i18n x-show="editError" x-text="editError" role="alert" aria-live="assertive"␍
-                 class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-             <button data-i18n type="button" x-show="!editReady &amp;&amp; !editLoading" @click="refreshEditorMetadata()"␍
-                 data-testid="edit-metadata-retry" class="btn-secondary">Try again</button>␍
-             <form id="edit-form" hx-post="/portfolio/edit" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to save card details' }"␍
-                 class="space-y-4">␍
-                 <input id="edit-item-id" type="hidden" name="item_id" :value="editItemId">␍
-                 <div>␍
-                     <label data-i18n for="edit-custom-price" class="label">Custom price override <span x-show="editCurrencySymbol">(<span x-text="editCurrencySymbol"></span>)</span></label>␍
-                     <input id="edit-custom-price" x-ref="editPrice" :disabled="!editReady" type="number" step="0.01" name="custom_price" :value="editCustomPrice"␍
-                         @input="editCustomPrice = $event.target.value"␍
-                         class="input">␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-notes" class="label">Private notes (e.g. miscut, error)</label>␍
-                     <textarea id="edit-notes" :disabled="!editReady" name="notes" :value="editNotes" @input="editNotes = $event.target.value"␍
-                         class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-grade" class="label">Grade</label>␍
-                     <input data-i18n-attrs="placeholder" id="edit-grade" :disabled="!editReady" type="text" name="grade" x-model="editGrade" placeholder="e.g. 9.5"␍
-                         class="input">␍
-                 </div>␍
-                 <label data-i18n class="flex items-center gap-2.5 min-h-11 text-sm text-zinc-700 dark:text-zinc-200 cursor-pointer">␍
-                     <input type="checkbox" :disabled="!editReady" name="is_public" value="true" x-model="editIsPublic"␍
-                         class="w-5 h-5 accent-red-600">␍
-                     Show this card in my public vault␍
-                 </label>␍
-                 <div class="flex gap-3">␍
-                     <button data-i18n type="button" x-ref="editCancel" class="btn-secondary flex-1"␍
-                         @click="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">Cancel</button>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary flex-1">Save changes</button>␍
-                 </div>␍
-             </form>␍
-             <form hx-post="/portfolio/binder" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to move card' }"␍
-                 class="space-y-3 border-t border-red-500/25 pt-4">␍
-                 <input type="hidden" name="item_id" :value="editItemId">␍
-                 <label data-i18n for="edit-binder" class="label">Binder</label>␍
-                 <div class="flex gap-3">␍
-                     <select id="edit-binder" x-ref="editBinder" :disabled="!editReady" name="binder_id" x-model="editBinderId"␍
-                         class="input flex-1">␍
-                         <option data-i18n value="">Main vault (unfiled)</option>␍
-                         <template x-for="binder in editBinders" :key="binder.id">␍
-                             <option :value="binder.id" x-text="binder.name"></option>␍
-                         </template>␍
-                     </select>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary">Move</button>␍
-                 </div>␍
-             </form>␍
-             <button data-i18n type="button" :disabled="!editReady" hx-post="/portfolio/delete" hx-include="#edit-item-id" hx-swap="none"␍
-                 data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your vault?"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to remove card' }"␍
-                 class="btn-danger w-full">␍
-                 Remove from vault␍
-             </button>␍
-         </div>␍
-     </div>␍
- ␍
-     ␍
-     <div x-show="showPwaPrompt" x-transition:enter="transition ease-out duration-500"␍
-         x-transition:enter-start="translate-y-full opacity-0" x-transition:enter-end="translate-y-0 opacity-100"␍
-         class="fixed bottom-24 inset-x-4 z-[110] sm:max-w-md sm:left-auto sm:right-4" x-cloak>␍
-         <div class="card p-5 shadow-xl border-red-500/30">␍
-             <div class="flex items-start gap-4">␍
-                 <div␍
-                     class="w-12 h-12 rounded-2xl bg-red-950/40 border border-red-500/30 text-red-400 flex items-center justify-center flex-shrink-0">␍
-                     <img data-i18n-attrs="alt" src="/static/img/logo-128.webp?[..]" alt="Rcard" class="w-8 h-8">␍
-                 </div>␍
-                 <div class="flex-1">␍
-                     <h4 data-i18n class="text-base font-bold text-zinc-100 tracking-tight">Add to home screen</h4>␍
-                     <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mt-1 leading-relaxed">Install Rcard as an app␍
-                         for the fastest collection experience.</p>␍
-                 </div>␍
-                 <button data-i18n-attrs="aria-label" @click="showPwaPrompt = false" class="btn-ghost min-h-11 px-2 -mr-2 -mt-1"␍
-                     aria-label="Dismiss install prompt">␍
-                     <span class="material-symbols-outlined text-lg">close</span>␍
-                 </button>␍
-             </div>␍
- ␍
-             <div class="mt-4 flex gap-3">␍
-                 <template x-if="!isIOS">␍
-                     <button data-i18n @click="␍
-                         if (deferredPrompt) {␍
-                             deferredPrompt.prompt();␍
-                             deferredPrompt.userChoice.then((choiceResult) => {␍
-                                 if (choiceResult.outcome === 'accepted') {␍
-                                     showPwaPrompt = false;␍
-                                 }␍
-                                 deferredPrompt = null;␍
-                             });␍
-                         }"␍
-                         class="btn-primary flex-1">␍
-                         Install now␍
-                     </button>␍
-                 </template>␍
- ␍
-                 <template x-if="isIOS">␍
-                     <div class="flex-1 flex flex-col gap-3">␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">ios_share</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Tap Share</span>␍
-                         </div>␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">add_box</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Add to Home Screen</span>␍
-                         </div>␍
-                         <button data-i18n @click="showPwaPrompt = false"␍
-                             class="btn-ghost self-center text-sm">I'll do it later</button>␍
-                     </div>␍
-                 </template>␍
-             </div>␍
-         </div>␍
-     </div>␍
- ␍
-     <script>␍
-         function openEditModalFromButton(button) {␍
-             window.dispatchEvent(new CustomEvent('open-edit-modal', {␍
-                 detail: {␍
-                     id: button.dataset.id,␍
-                     notes: button.dataset.notes,␍
-                     price: button.dataset.price,␍
-                     grade: button.dataset.grade,␍
-                     isPublic: button.dataset.public === 'true',␍
-                     binderId: button.dataset.binderId,␍
-                     trigger: button␍
-                 }␍
-             }));␍
-         }␍
-     </script>␍
- </body>␍
- ␍
- </html>␍
+ 404 page not found
```

### 023-auth-dashboard

Arguments: `GET /dashboard`

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /?view=home
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/?view=h…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/?view=home">See Other</a>.
- 
+ 404 page not found
```

### 024-auth-centering

Arguments: `GET /centering`

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /?view=scan
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/?view=s…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/?view=scan">See Other</a>.
- 
+ 404 page not found
```

### 025-auth-binders

Arguments: `GET /binders`

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /?view=binders
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/?view=b…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/?view=binders">See Other</a>.
- 
+ 404 page not found
```

### 026-auth-binders-00000000-0000-4000-8000-0000000000b1

Arguments: `GET /binders/00000000-0000-4000-8000-0000000000b1`

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /?binder=[..]&view=binders
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/?binder…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/?binder=[..]&amp;view=binders">See Other</a>.
- 
+ 404 page not found
```

### 027-auth-binders-00000000-0000-4000-8000-0000000000ff

Arguments: `GET /binders/00000000-0000-4000-8000-0000000000ff`

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /?binder=[..]&view=binders
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/?binder…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/?binder=[..]&amp;view=binders">See Other</a>.
- 
+ 404 page not found
```

### 028-auth-trade

Arguments: `GET /trade`

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /?view=trade
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/?view=t…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/?view=trade">See Other</a>.
- 
+ 404 page not found
```

### 029-auth-settings

Arguments: `GET /settings`

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /?view=settings
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/?view=s…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/?view=settings">See Other</a>.
- 
+ 404 page not found
```

### 030-auth-wantlist

Arguments: `GET /wantlist`

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /?view=wantlist
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/?view=w…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/?view=wantlist">See Other</a>.
- 
+ 404 page not found
```

### 031-auth-portfolio-00000000-0000-4000-8000-0000000000c1

Arguments: `GET /portfolio/00000000-0000-4000-8000-0000000000c1`

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /?card=[..]&view=card
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/?card=[…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/?card=[..]&amp;view=card">See Other</a>.
- 
+ 404 page not found
```

### 032-auth-portfolio-00000000-0000-4000-8000-0000000000c1-photo

Arguments: `GET /portfolio/00000000-0000-4000-8000-0000000000c1/photo`

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨C⟩ard not found", got "⟨4⟩04 page not foun…"

body:

```diff
- Card not found
+ 404 page not found
```

### 033-auth-portfolio-export

Arguments: `GET /portfolio/export`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨C⟩ard Name,Game,Se…", got "⟨4⟩04 page not foun…"

body:

```diff
- Card Name,Game,Set,Set Code,Collector Number,Condition,Grade,Grading Company,Custom Price,Market Price,Currency,Notes,Binder,Public,Added At
- Shanks,one_piece,Romance Dawn,,,LP,,,,230.00,EUR,,,No,[..]
- Umbreon VMAX,pokemon,Evolving Skies,,,NM,,,,600.00,EUR,<b>escape me</b>,Holo binder,Yes,[..]
+ 404 page not found
```

### 034-auth-portfolio-editor-metadata

Arguments: `GET /portfolio/editor-metadata`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨{⟩\"currency\":\"EUR\"…", got "⟨4⟩04 page not foun…"

body:

```diff
- {"currency":"EUR","currency_symbol":"€","binders":[{"id":"[..]","name":"Holo binder"}]}
+ 404 page not found
```

### 035-auth-api-price-card-id-swsh7-215

Arguments: `GET '/api/cards/price?id=swsh7-215'`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨{⟩\"cached\":false,\"…", got "⟨4⟩04 page not foun…"

body:

```diff
- {"cached":false,"currency":"EUR","eur":600,"id":"swsh7-215","price":600,"unavailable":false,"usd":650}
+ 404 page not found
```

### 036-auth-api-price-card-id-missing

Arguments: `GET '/api/cards/price?id=missing'`

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨C⟩ard not found", got "⟨4⟩04 page not foun…"

body:

```diff
- Card not found
+ 404 page not found
```

### 037-auth-errors

Arguments: `GET /errors`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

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
-     <meta name="csrf-token" content="[..]==">␍
- </head>␍
- ␍
- <body class="min-h-dvh overflow-x-hidden"␍
-     hx-headers='{"X-CSRF-Token": "[..]=="}'>␍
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
-                 <input type="hidden" name="gorilla.csrf.Token" value="[..]==">␍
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
+ 404 page not found
```

### 038-post-no-csrf

Arguments: `POST /binders/create`

at status (403→404)

status:

```diff
expected 403, got 404
```

at body, line 1, column 1, char 0: expected "⟨F⟩orbidden - CSRF …", got "⟨4⟩04 page not foun…"

body:

```diff
- Forbidden - CSRF token not found in request
+ 404 page not found
```

### 039-post-cross-origin

Arguments: `POST /binders/create`

at status (403→404)

status:

```diff
expected 403, got 404
```

at body, line 1, column 1, char 0: expected "⟨c⟩ross-origin requ…", got "⟨4⟩04 page not foun…"

body:

```diff
- cross-origin request detected from Sec-Fetch-Site header
+ 404 page not found
```

### 040-login-bad

Arguments: `POST /auth/login`

at status (401→404)

status:

```diff
expected 401, got 404
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨I⟩nvalid email or …", got "⟨4⟩04 page not foun…"

body:

```diff
- Invalid email or password, or the email is not verified yet
+ 404 page not found
```

### 041-login-ok

Arguments: `POST /auth/login`

at status (303→404)

status:

```diff
expected 303, got 404
```

at header location (missing key)

header location:

```diff
- /
(missing)
```

at header set-cookie (missing key)

header set-cookie:

```diff
- session=[..]; Path=/; HttpOnly; SameSite=Lax
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at header content-type (extra key)

header content-type:

```diff
the original did not send it, the build sent `text/plain; charset=utf-8`
```

at body (lines added), line 1, length 0 expected, 19 got

body:

```diff
+ 404 page not found
```

### 042-binder-create

Arguments: `POST /binders/create`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩div class=\"app-p…", got "⟨4⟩04 page not foun…"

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
+ 404 page not found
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

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /?view=binders
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/?view=b…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/?view=binders">See Other</a>.
- 
+ 404 page not found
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

### 043b-binders-view-after

Arguments: `GET '/?view=binders'`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="utf-8" />␍
-     <meta content="width=device-width, initial-scale=1, viewport-fit=cover" name="viewport" />␍
-     <title data-i18n>Rcard — Your TCG Collection</title>␍
-     <link rel="stylesheet" href="/static/css/pack-navigation.css?[..]">␍
-     <script src="/static/js/pack-navigation.js?[..]"></script>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/scanner.js?[..]" defer></script>␍
-     <script src="/static/js/measure.js?[..]" defer></script>␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <script src="/static/js/vault.js?[..]" defer></script>␍
-     <script src="/static/js/dialogs.js?[..]" defer></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <link rel="stylesheet" href="/static/css/measure.css?[..]">␍
-     <link rel="manifest" href="/static/manifest.json?[..]">␍
-     <meta name="mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">␍
-     <meta name="apple-mobile-web-app-title" content="Rcard">␍
-     <meta name="theme-color" content="#050505">␍
-     <meta name="csrf-token" content="[..]">␍
-     <script>␍
-         if ('serviceWorker' in navigator) {␍
-             window.addEventListener('load', () => {␍
-                 navigator.serviceWorker.register('/sw.js?[..]', { scope: '/' })␍
-                     .catch((error) => console.warn('Service worker registration failed', error));␍
-             });␍
-         }␍
-     </script>␍
- </head>␍
- ␍
- <body class="min-h-dvh overflow-x-hidden" :class="{ 'scanner-active': scannerLoaded }" x-data="{␍
-           activeTab: 'binders',␍
-           scannerLoaded: false,␍
-           navigationError: '',␍
-           moreOpen: false,␍
-           showEditModal: false,␍
-           editItemId: '',␍
-           editNotes: '',␍
-           editCustomPrice: '',␍
-           editGrade: '',␍
-           editIsPublic: false,␍
-           editBinderId: '',␍
-           editError: '',␍
-           editLoading: false,␍
-           editReady: false,␍
-           editCurrencySymbol: '',␍
-           editBinders: [],␍
-           editMetadataEpoch: 0,␍
-           async refreshEditorMetadata() {␍
-               const epoch = ++this.editMetadataEpoch;␍
-               this.editReady = false;␍
-               this.editLoading = true;␍
-               this.editError = '';␍
-               try {␍
-                   const response = await fetch('/portfolio/editor-metadata', { cache: 'no-store', headers: { Accept: 'application/json' } });␍
-                   if (!response.ok) throw new Error('Metadata unavailable');␍
-                   const data = await response.json();␍
-                   const symbol = { EUR: '€', USD: '$' }[data.currency];␍
-                   if (!symbol || data.currency_symbol !== symbol || !Array.isArray(data.binders) || data.binders.some(binder => typeof binder.id !== 'string' || typeof binder.name !== 'string')) throw new Error('Invalid metadata');␍
-                   if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                   this.editBinders = data.binders;␍
-                   this.editCurrencySymbol = symbol;␍
-                   this.editReady = true;␍
-                   this.$nextTick(() => {␍
-                       if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                       this.$refs.editBinder.value = this.editBinderId;␍
-                       requestAnimationFrame(() => {␍
-                           if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.$refs.editPrice.focus();␍
-                       });␍
-                   });␍
-               } catch {␍
-                   if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.editError = 'Could not load current binders and currency. Try again.';␍
-               } finally {␍
-                   if (epoch === this.editMetadataEpoch) this.editLoading = false;␍
-               }␍
-           },␍
-           editTrigger: null,␍
-           deferredPrompt: null,␍
-           showPwaPrompt: false,␍
-           isIOS: /iPad|iPhone|iPod/.test(navigator.userAgent) && !window.MSStream,␍
-           isPwaInstalled: window.matchMedia('(display-mode: standalone)').matches␍
-       }" @beforeinstallprompt.window="$event.preventDefault(); deferredPrompt = $event"␍
-     hx-history="false"␍
-     hx-headers='{"X-CSRF-Token": "[..]"}'␍
-     @open-edit-modal.window="showEditModal = true; editItemId = $event.detail.id; editNotes = $event.detail.notes; editCustomPrice = $event.detail.price; editGrade = $event.detail.grade; editIsPublic = $event.detail.isPublic; editBinderId = $event.detail.binderId; editCurrencySymbol = ''; editBinders = []; editTrigger = $event.detail.trigger; $nextTick(() => requestAnimationFrame(() => { if (showEditModal &amp;&amp; !editReady) $refs.editCancel.focus(); })); refreshEditorMetadata()"␍
-     @rcard-view-change.window="activeTab = $event.detail.view; moreOpen = false"␍
-     @rcard-scanner-state.window="scannerLoaded = $event.detail.loaded"␍
-     @rcard-navigation-error.window="navigationError = $event.detail.message"␍
-     @rcard-navigation-clear.window="navigationError = ''">␍
- ␍
-     <a data-i18n href="#main-content" class="skip-link">Skip to content</a>␍
- ␍
-     ␍
-     <header class="app-header"␍
-         style="padding-top: env(safe-area-inset-top)">␍
-         <div class="flex h-16 w-full max-w-6xl items-center justify-between px-4 mx-auto sm:px-6">␍
-             <div class="flex min-w-0 items-center gap-2.5">␍
-                 <img src="/static/img/logo-128.webp?[..]" alt="" class="size-8 object-contain" width="32" height="32">␍
-                 <h1 data-i18n class="font-display text-xl font-extrabold tracking-[-0.035em] text-zinc-100">Rcard</h1>␍
-             </div>␍
-             <div class="flex items-center gap-3">␍
-                 ␍
-                 <div class="hidden sm:flex flex-col items-end gap-1.5">␍
-                     <span class="text-xs font-semibold uppercase tracking-wider text-red-400 font-mono">Novice Collector</span>␍
-                     <div class="w-24 h-1.5 bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                         <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full"␍
-                             x-init="$el.style.width = '24%'"></div>␍
-                     </div>␍
-                 </div>␍
-                 ␍
-                 <div class="relative" x-data="{ open: false }">␍
-                     <button data-i18n-attrs="aria-label" type="button" @click="open = !open" @keydown.escape="open = false"␍
-                         :aria-expanded="open.toString()" aria-haspopup="menu" aria-label="Open account menu"␍
-                     class="flex size-11 min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-2xl border border-red-500/30 bg-red-950/40 text-red-400 transition-colors hover:bg-red-900/60 hover:text-red-300 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-500">␍
-                         <span class="material-symbols-outlined">account_circle</span>␍
-                     </button>␍
- ␍
-                     ␍
-                     <div data-i18n-attrs="aria-label" x-show="open" @click.away="open = false" x-transition:enter="transition ease-out duration-100"␍
-                         role="menu" aria-label="Account actions"␍
-                         x-transition:enter-start="transform opacity-0 scale-95"␍
-                         x-transition:enter-end="transform opacity-100 scale-100"␍
-                         x-transition:leave="transition ease-in duration-75"␍
-                         x-transition:leave-start="transform opacity-100 scale-100"␍
-                         x-transition:leave-end="transform opacity-0 scale-95"␍
-                         class="absolute right-0 mt-2 w-52 card shadow-lg z-[60] overflow-hidden"␍
-                         x-cloak>␍
-                         <div class="px-4 py-3 border-b border-red-500/20">␍
-                             <p class="text-xs font-semibold text-red-400 font-mono uppercase tracking-wider">Novice Collector␍
-                             </p>␍
-                             <p data-i18n class="text-sm font-semibold text-zinc-100 truncate">My account</p>␍
-                         </div>␍
-                         <div class="p-1.5">␍
-                             <a href="/?view=settings" hx-get="/settings" hx-target="#main-content"␍
-                                 role="menuitem"␍
-                                 hx-push-url="/?view=settings" @click="activeTab = 'settings'; open = false"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:bg-red-500/15 hover:text-red-400 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">person</span>␍
-                                 <span data-i18n>Settings</span>␍
-                             </a>␍
-                             <button type="button" role="menuitem" hx-post="/auth/logout"␍
-                                 @click="try { localStorage.removeItem('htmx-history-cache'); } catch (_) {}"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:text-red-400 hover:bg-red-950/60 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">logout</span>␍
-                                 <span data-i18n>Log out</span>␍
-                             </button>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-         </div>␍
-     </header>␍
- ␍
-     <aside data-i18n-attrs="aria-label" class="app-sidebar" aria-label="Collection workspace" hx-sync="#main-content:replace">␍
-         <a data-i18n class="sidebar-link sidebar-scan" href="/?view=scan" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan" @click="activeTab = 'scan'"><span class="material-symbols-outlined" aria-hidden="true">center_focus_strong</span>Scan a card</a>␍
-         <nav data-i18n-attrs="aria-label" aria-label="Desktop navigation">␍
-             <a data-i18n class="sidebar-link" href="/?view=home" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home" @click="activeTab = 'home'" :aria-current="activeTab === 'home' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">style</span>My collection</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=wantlist" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist" @click="activeTab = 'wantlist'" :aria-current="activeTab === 'wantlist' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">favorite</span>Grails</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=binders" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders" @click="activeTab = 'binders'" :aria-current="activeTab === 'binders' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">folder</span>Binders</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=trade" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade" @click="activeTab = 'trade'" :aria-current="activeTab === 'trade' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">swap_horiz</span>Trade analyzer</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=errors" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors" @click="activeTab = 'errors'" :aria-current="activeTab === 'errors' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">warning</span>Misprints</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=settings" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings" @click="activeTab = 'settings'" :aria-current="activeTab === 'settings' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">settings</span>Settings</a>␍
-         </nav>␍
-         <p data-i18n class="mt-auto px-3 pt-6 text-xs leading-5 text-zinc-500 dark:text-zinc-400">Your cards.<br>Your collection.</p>␍
-     </aside>␍
- ␍
-     <div data-i18n x-show="navigationError" x-cloak role="alert" data-testid="navigation-error"␍
-         class="fixed inset-x-4 top-[max(1rem,env(safe-area-inset-top))] z-[90] mx-auto max-w-md rounded-xl border border-red-500/40 bg-[#0c0d12]/95 p-4 text-sm text-red-200 shadow-[0_0_20px_rgba(239,68,68,0.25)]">␍
-         <p data-i18n x-text="navigationError"></p>␍
-         <div class="mt-3 flex flex-wrap gap-2">␍
-             <button data-i18n type="button" class="btn-primary" onclick="retryNavigation()" data-testid="navigation-retry">Try again</button>␍
-             <button data-i18n type="button" class="btn-secondary" @click="navigationError = ''">Dismiss</button>␍
-         </div>␍
-     </div>␍
- ␍
-     <main id="main-content" tabindex="-1" class="app-main"␍
-         hx-get="/binders" hx-trigger="load" hx-sync="this:replace">␍
-         ␍
-         ␍
-         <div class="space-y-6 htmx-indicator" id="dashboard-skeleton">␍
-             <div class="card p-6 h-44 skeleton"></div>␍
-             <div class="flex gap-4 overflow-hidden">␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[200px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-             </div>␍
-             <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-             </div>␍
-         </div>␍
-     </main>␍
- ␍
-     ␍
-     <nav data-i18n-attrs="aria-label" hx-sync="#main-content:replace" class="app-bottom-nav" aria-label="Primary">␍
-         <div class="relative mx-auto flex w-full max-w-lg items-stretch gap-0.5 px-2">␍
-             <button data-nav-item @click="activeTab = 'home'; moreOpen = false" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'home' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'home' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'home' && 'fill-icon'">home</span>␍
-                 <span data-i18n class="nav-label">Vault</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'wantlist'; moreOpen = false" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'wantlist' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'wantlist' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'wantlist' && 'fill-icon'">favorite</span>␍
-                 <span data-i18n class="nav-label">Grails</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'scan'; moreOpen = false" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'scan' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'scan' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon rounded-xl bg-red-600 px-2 py-1 text-white shadow-md shadow-red-950/40" aria-hidden="true">center_focus_strong</span>␍
-                 <span data-i18n class="nav-label">Scan</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'binders'; moreOpen = false" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'binders' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'binders' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'binders' && 'fill-icon'">style</span>␍
-                 <span data-i18n class="nav-label">Binders</span>␍
-             </button>␍
-             <button data-nav-item type="button" @click="moreOpen = !moreOpen"␍
-                 class="nav-item min-h-11 min-w-11" :class="(activeTab === 'errors' || activeTab === 'trade' || moreOpen) && 'nav-item-active'"␍
-                 :aria-expanded="moreOpen.toString()" aria-controls="more-navigation">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true">more_horiz</span>␍
-                 <span data-i18n class="nav-label">More</span>␍
-             </button>␍
- ␍
-             <div data-i18n-attrs="aria-label" id="more-navigation" data-testid="more-navigation" x-show="moreOpen" x-cloak␍
-                 @click.outside="moreOpen = false" @keydown.escape.window="moreOpen = false"␍
-                 x-transition.origin.bottom.right␍
-                 class="card absolute bottom-[calc(4.5rem+env(safe-area-inset-bottom))] right-3 z-[70] w-56 overflow-hidden p-2 shadow-xl"␍
-                 role="menu" aria-label="More destinations">␍
-                 <button role="menuitem" @click="activeTab = 'errors'; moreOpen = false" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">warning</span><span data-i18n>Misprints</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'trade'; moreOpen = false" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">swap_horiz</span><span data-i18n>Trade analyzer</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'settings'; moreOpen = false" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">settings</span><span data-i18n>Settings</span>␍
-                 </button>␍
-                 <button role="menuitem" x-show="deferredPrompt || (isIOS && !isPwaInstalled)" @click="moreOpen = false; showPwaPrompt = true"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">install_mobile</span><span data-i18n>Install app</span>␍
-                 </button>␍
-             </div>␍
-         </div>␍
-     </nav>␍
- ␍
-     ␍
-     <div x-data="{ toasts: [] }" x-cloak role="status" aria-live="polite" aria-atomic="true"␍
-         @notify.window="toasts.push({ id: Date.now(), msg: $event.detail.msg, type: $event.detail.type }); setTimeout(() => toasts.shift(), 3000)"␍
-         class="fixed top-4 inset-x-4 z-[100] flex flex-col items-center gap-2 pointer-events-none">␍
-         <template x-for="toast in toasts" :key="toast.id">␍
-             <div x-transition.duration.300ms class="card px-4 py-3 shadow-lg flex items-center gap-3 w-full max-w-sm"␍
-                 :class="toast.type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-                 <span class="material-symbols-outlined text-lg"␍
-                     :class="toast.type === 'error' ? 'text-red-600 dark:text-red-300' : 'text-red-400 font-mono'"␍
-                     x-text="toast.type === 'error' ? 'error' : 'check_circle'"></span>␍
-                 <p data-i18n class="text-sm font-semibold" x-text="toast.msg"></p>␍
-             </div>␍
-         </template>␍
-     </div>␍
- ␍
-     ␍
-     <div id="edit-modal" x-show="showEditModal" x-cloak role="dialog" aria-modal="true"␍
-         aria-labelledby="edit-modal-title" @keydown.escape.window="if (showEditModal) { showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) }"␍
-         class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm"␍
-         @click.self="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">␍
-         <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 space-y-4 max-h-[90dvh] overflow-y-auto"␍
-             style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))">␍
-             <h3 data-i18n id="edit-modal-title" class="text-xl font-bold text-zinc-100">Edit Card Details</h3>␍
-             <p data-i18n x-show="editLoading" role="status" class="text-sm text-zinc-600 dark:text-zinc-300">Loading current binders and currency…</p>␍
-             <p data-i18n x-show="editError" x-text="editError" role="alert" aria-live="assertive"␍
-                 class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-             <button data-i18n type="button" x-show="!editReady &amp;&amp; !editLoading" @click="refreshEditorMetadata()"␍
-                 data-testid="edit-metadata-retry" class="btn-secondary">Try again</button>␍
-             <form id="edit-form" hx-post="/portfolio/edit" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to save card details' }"␍
-                 class="space-y-4">␍
-                 <input id="edit-item-id" type="hidden" name="item_id" :value="editItemId">␍
-                 <div>␍
-                     <label data-i18n for="edit-custom-price" class="label">Custom price override <span x-show="editCurrencySymbol">(<span x-text="editCurrencySymbol"></span>)</span></label>␍
-                     <input id="edit-custom-price" x-ref="editPrice" :disabled="!editReady" type="number" step="0.01" name="custom_price" :value="editCustomPrice"␍
-                         @input="editCustomPrice = $event.target.value"␍
-                         class="input">␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-notes" class="label">Private notes (e.g. miscut, error)</label>␍
-                     <textarea id="edit-notes" :disabled="!editReady" name="notes" :value="editNotes" @input="editNotes = $event.target.value"␍
-                         class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-grade" class="label">Grade</label>␍
-                     <input data-i18n-attrs="placeholder" id="edit-grade" :disabled="!editReady" type="text" name="grade" x-model="editGrade" placeholder="e.g. 9.5"␍
-                         class="input">␍
-                 </div>␍
-                 <label data-i18n class="flex items-center gap-2.5 min-h-11 text-sm text-zinc-700 dark:text-zinc-200 cursor-pointer">␍
-                     <input type="checkbox" :disabled="!editReady" name="is_public" value="true" x-model="editIsPublic"␍
-                         class="w-5 h-5 accent-red-600">␍
-                     Show this card in my public vault␍
-                 </label>␍
-                 <div class="flex gap-3">␍
-                     <button data-i18n type="button" x-ref="editCancel" class="btn-secondary flex-1"␍
-                         @click="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">Cancel</button>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary flex-1">Save changes</button>␍
-                 </div>␍
-             </form>␍
-             <form hx-post="/portfolio/binder" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to move card' }"␍
-                 class="space-y-3 border-t border-red-500/25 pt-4">␍
-                 <input type="hidden" name="item_id" :value="editItemId">␍
-                 <label data-i18n for="edit-binder" class="label">Binder</label>␍
-                 <div class="flex gap-3">␍
-                     <select id="edit-binder" x-ref="editBinder" :disabled="!editReady" name="binder_id" x-model="editBinderId"␍
-                         class="input flex-1">␍
-                         <option data-i18n value="">Main vault (unfiled)</option>␍
-                         <template x-for="binder in editBinders" :key="binder.id">␍
-                             <option :value="binder.id" x-text="binder.name"></option>␍
-                         </template>␍
-                     </select>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary">Move</button>␍
-                 </div>␍
-             </form>␍
-             <button data-i18n type="button" :disabled="!editReady" hx-post="/portfolio/delete" hx-include="#edit-item-id" hx-swap="none"␍
-                 data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your vault?"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to remove card' }"␍
-                 class="btn-danger w-full">␍
-                 Remove from vault␍
-             </button>␍
-         </div>␍
-     </div>␍
- ␍
-     ␍
-     <div x-show="showPwaPrompt" x-transition:enter="transition ease-out duration-500"␍
-         x-transition:enter-start="translate-y-full opacity-0" x-transition:enter-end="translate-y-0 opacity-100"␍
-         class="fixed bottom-24 inset-x-4 z-[110] sm:max-w-md sm:left-auto sm:right-4" x-cloak>␍
-         <div class="card p-5 shadow-xl border-red-500/30">␍
-             <div class="flex items-start gap-4">␍
-                 <div␍
-                     class="w-12 h-12 rounded-2xl bg-red-950/40 border border-red-500/30 text-red-400 flex items-center justify-center flex-shrink-0">␍
-                     <img data-i18n-attrs="alt" src="/static/img/logo-128.webp?[..]" alt="Rcard" class="w-8 h-8">␍
-                 </div>␍
-                 <div class="flex-1">␍
-                     <h4 data-i18n class="text-base font-bold text-zinc-100 tracking-tight">Add to home screen</h4>␍
-                     <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mt-1 leading-relaxed">Install Rcard as an app␍
-                         for the fastest collection experience.</p>␍
-                 </div>␍
-                 <button data-i18n-attrs="aria-label" @click="showPwaPrompt = false" class="btn-ghost min-h-11 px-2 -mr-2 -mt-1"␍
-                     aria-label="Dismiss install prompt">␍
-                     <span class="material-symbols-outlined text-lg">close</span>␍
-                 </button>␍
-             </div>␍
- ␍
-             <div class="mt-4 flex gap-3">␍
-                 <template x-if="!isIOS">␍
-                     <button data-i18n @click="␍
-                         if (deferredPrompt) {␍
-                             deferredPrompt.prompt();␍
-                             deferredPrompt.userChoice.then((choiceResult) => {␍
-                                 if (choiceResult.outcome === 'accepted') {␍
-                                     showPwaPrompt = false;␍
-                                 }␍
-                                 deferredPrompt = null;␍
-                             });␍
-                         }"␍
-                         class="btn-primary flex-1">␍
-                         Install now␍
-                     </button>␍
-                 </template>␍
- ␍
-                 <template x-if="isIOS">␍
-                     <div class="flex-1 flex flex-col gap-3">␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">ios_share</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Tap Share</span>␍
-                         </div>␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">add_box</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Add to Home Screen</span>␍
-                         </div>␍
-                         <button data-i18n @click="showPwaPrompt = false"␍
-                             class="btn-ghost self-center text-sm">I'll do it later</button>␍
-                     </div>␍
-                 </template>␍
-             </div>␍
-         </div>␍
-     </div>␍
- ␍
-     <script>␍
-         function openEditModalFromButton(button) {␍
-             window.dispatchEvent(new CustomEvent('open-edit-modal', {␍
-                 detail: {␍
-                     id: button.dataset.id,␍
-                     notes: button.dataset.notes,␍
-                     price: button.dataset.price,␍
-                     grade: button.dataset.grade,␍
-                     isPublic: button.dataset.public === 'true',␍
-                     binderId: button.dataset.binderId,␍
-                     trigger: button␍
-                 }␍
-             }));␍
-         }␍
-     </script>␍
- </body>␍
- ␍
- </html>␍
+ 404 page not found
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

### 044-wantlist-add

Arguments: `POST /wantlist/add`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩div class=\"app-p…", got "⟨4⟩04 page not foun…"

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
+ 404 page not found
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

at status (400→404)

status:

```diff
expected 400, got 404
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨i⟩tem_id is requir…", got "⟨4⟩04 page not foun…"

body:

```diff
- item_id is required
+ 404 page not found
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

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩div class=\"app-p…", got "⟨4⟩04 page not foun…"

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
+ 404 page not found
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

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /?view=wantlist
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/?view=w…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/?view=wantlist">See Other</a>.
- 
+ 404 page not found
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

### 046b-wantlist-view-after

Arguments: `GET '/?view=wantlist'`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="utf-8" />␍
-     <meta content="width=device-width, initial-scale=1, viewport-fit=cover" name="viewport" />␍
-     <title data-i18n>Rcard — Your TCG Collection</title>␍
-     <link rel="stylesheet" href="/static/css/pack-navigation.css?[..]">␍
-     <script src="/static/js/pack-navigation.js?[..]"></script>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/scanner.js?[..]" defer></script>␍
-     <script src="/static/js/measure.js?[..]" defer></script>␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <script src="/static/js/vault.js?[..]" defer></script>␍
-     <script src="/static/js/dialogs.js?[..]" defer></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <link rel="stylesheet" href="/static/css/measure.css?[..]">␍
-     <link rel="manifest" href="/static/manifest.json?[..]">␍
-     <meta name="mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">␍
-     <meta name="apple-mobile-web-app-title" content="Rcard">␍
-     <meta name="theme-color" content="#050505">␍
-     <meta name="csrf-token" content="[..]==">␍
-     <script>␍
-         if ('serviceWorker' in navigator) {␍
-             window.addEventListener('load', () => {␍
-                 navigator.serviceWorker.register('/sw.js?[..]', { scope: '/' })␍
-                     .catch((error) => console.warn('Service worker registration failed', error));␍
-             });␍
-         }␍
-     </script>␍
- </head>␍
- ␍
- <body class="min-h-dvh overflow-x-hidden" :class="{ 'scanner-active': scannerLoaded }" x-data="{␍
-           activeTab: 'wantlist',␍
-           scannerLoaded: false,␍
-           navigationError: '',␍
-           moreOpen: false,␍
-           showEditModal: false,␍
-           editItemId: '',␍
-           editNotes: '',␍
-           editCustomPrice: '',␍
-           editGrade: '',␍
-           editIsPublic: false,␍
-           editBinderId: '',␍
-           editError: '',␍
-           editLoading: false,␍
-           editReady: false,␍
-           editCurrencySymbol: '',␍
-           editBinders: [],␍
-           editMetadataEpoch: 0,␍
-           async refreshEditorMetadata() {␍
-               const epoch = ++this.editMetadataEpoch;␍
-               this.editReady = false;␍
-               this.editLoading = true;␍
-               this.editError = '';␍
-               try {␍
-                   const response = await fetch('/portfolio/editor-metadata', { cache: 'no-store', headers: { Accept: 'application/json' } });␍
-                   if (!response.ok) throw new Error('Metadata unavailable');␍
-                   const data = await response.json();␍
-                   const symbol = { EUR: '€', USD: '$' }[data.currency];␍
-                   if (!symbol || data.currency_symbol !== symbol || !Array.isArray(data.binders) || data.binders.some(binder => typeof binder.id !== 'string' || typeof binder.name !== 'string')) throw new Error('Invalid metadata');␍
-                   if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                   this.editBinders = data.binders;␍
-                   this.editCurrencySymbol = symbol;␍
-                   this.editReady = true;␍
-                   this.$nextTick(() => {␍
-                       if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                       this.$refs.editBinder.value = this.editBinderId;␍
-                       requestAnimationFrame(() => {␍
-                           if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.$refs.editPrice.focus();␍
-                       });␍
-                   });␍
-               } catch {␍
-                   if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.editError = 'Could not load current binders and currency. Try again.';␍
-               } finally {␍
-                   if (epoch === this.editMetadataEpoch) this.editLoading = false;␍
-               }␍
-           },␍
-           editTrigger: null,␍
-           deferredPrompt: null,␍
-           showPwaPrompt: false,␍
-           isIOS: /iPad|iPhone|iPod/.test(navigator.userAgent) && !window.MSStream,␍
-           isPwaInstalled: window.matchMedia('(display-mode: standalone)').matches␍
-       }" @beforeinstallprompt.window="$event.preventDefault(); deferredPrompt = $event"␍
-     hx-history="false"␍
-     hx-headers='{"X-CSRF-Token": "[..]=="}'␍
-     @open-edit-modal.window="showEditModal = true; editItemId = $event.detail.id; editNotes = $event.detail.notes; editCustomPrice = $event.detail.price; editGrade = $event.detail.grade; editIsPublic = $event.detail.isPublic; editBinderId = $event.detail.binderId; editCurrencySymbol = ''; editBinders = []; editTrigger = $event.detail.trigger; $nextTick(() => requestAnimationFrame(() => { if (showEditModal &amp;&amp; !editReady) $refs.editCancel.focus(); })); refreshEditorMetadata()"␍
-     @rcard-view-change.window="activeTab = $event.detail.view; moreOpen = false"␍
-     @rcard-scanner-state.window="scannerLoaded = $event.detail.loaded"␍
-     @rcard-navigation-error.window="navigationError = $event.detail.message"␍
-     @rcard-navigation-clear.window="navigationError = ''">␍
- ␍
-     <a data-i18n href="#main-content" class="skip-link">Skip to content</a>␍
- ␍
-     ␍
-     <header class="app-header"␍
-         style="padding-top: env(safe-area-inset-top)">␍
-         <div class="flex h-16 w-full max-w-6xl items-center justify-between px-4 mx-auto sm:px-6">␍
-             <div class="flex min-w-0 items-center gap-2.5">␍
-                 <img src="/static/img/logo-128.webp?[..]" alt="" class="size-8 object-contain" width="32" height="32">␍
-                 <h1 data-i18n class="font-display text-xl font-extrabold tracking-[-0.035em] text-zinc-100">Rcard</h1>␍
-             </div>␍
-             <div class="flex items-center gap-3">␍
-                 ␍
-                 <div class="hidden sm:flex flex-col items-end gap-1.5">␍
-                     <span class="text-xs font-semibold uppercase tracking-wider text-red-400 font-mono">Novice Collector</span>␍
-                     <div class="w-24 h-1.5 bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                         <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full"␍
-                             x-init="$el.style.width = '24%'"></div>␍
-                     </div>␍
-                 </div>␍
-                 ␍
-                 <div class="relative" x-data="{ open: false }">␍
-                     <button data-i18n-attrs="aria-label" type="button" @click="open = !open" @keydown.escape="open = false"␍
-                         :aria-expanded="open.toString()" aria-haspopup="menu" aria-label="Open account menu"␍
-                     class="flex size-11 min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-2xl border border-red-500/30 bg-red-950/40 text-red-400 transition-colors hover:bg-red-900/60 hover:text-red-300 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-500">␍
-                         <span class="material-symbols-outlined">account_circle</span>␍
-                     </button>␍
- ␍
-                     ␍
-                     <div data-i18n-attrs="aria-label" x-show="open" @click.away="open = false" x-transition:enter="transition ease-out duration-100"␍
-                         role="menu" aria-label="Account actions"␍
-                         x-transition:enter-start="transform opacity-0 scale-95"␍
-                         x-transition:enter-end="transform opacity-100 scale-100"␍
-                         x-transition:leave="transition ease-in duration-75"␍
-                         x-transition:leave-start="transform opacity-100 scale-100"␍
-                         x-transition:leave-end="transform opacity-0 scale-95"␍
-                         class="absolute right-0 mt-2 w-52 card shadow-lg z-[60] overflow-hidden"␍
-                         x-cloak>␍
-                         <div class="px-4 py-3 border-b border-red-500/20">␍
-                             <p class="text-xs font-semibold text-red-400 font-mono uppercase tracking-wider">Novice Collector␍
-                             </p>␍
-                             <p data-i18n class="text-sm font-semibold text-zinc-100 truncate">My account</p>␍
-                         </div>␍
-                         <div class="p-1.5">␍
-                             <a href="/?view=settings" hx-get="/settings" hx-target="#main-content"␍
-                                 role="menuitem"␍
-                                 hx-push-url="/?view=settings" @click="activeTab = 'settings'; open = false"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:bg-red-500/15 hover:text-red-400 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">person</span>␍
-                                 <span data-i18n>Settings</span>␍
-                             </a>␍
-                             <button type="button" role="menuitem" hx-post="/auth/logout"␍
-                                 @click="try { localStorage.removeItem('htmx-history-cache'); } catch (_) {}"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:text-red-400 hover:bg-red-950/60 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">logout</span>␍
-                                 <span data-i18n>Log out</span>␍
-                             </button>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-         </div>␍
-     </header>␍
- ␍
-     <aside data-i18n-attrs="aria-label" class="app-sidebar" aria-label="Collection workspace" hx-sync="#main-content:replace">␍
-         <a data-i18n class="sidebar-link sidebar-scan" href="/?view=scan" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan" @click="activeTab = 'scan'"><span class="material-symbols-outlined" aria-hidden="true">center_focus_strong</span>Scan a card</a>␍
-         <nav data-i18n-attrs="aria-label" aria-label="Desktop navigation">␍
-             <a data-i18n class="sidebar-link" href="/?view=home" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home" @click="activeTab = 'home'" :aria-current="activeTab === 'home' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">style</span>My collection</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=wantlist" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist" @click="activeTab = 'wantlist'" :aria-current="activeTab === 'wantlist' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">favorite</span>Grails</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=binders" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders" @click="activeTab = 'binders'" :aria-current="activeTab === 'binders' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">folder</span>Binders</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=trade" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade" @click="activeTab = 'trade'" :aria-current="activeTab === 'trade' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">swap_horiz</span>Trade analyzer</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=errors" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors" @click="activeTab = 'errors'" :aria-current="activeTab === 'errors' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">warning</span>Misprints</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=settings" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings" @click="activeTab = 'settings'" :aria-current="activeTab === 'settings' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">settings</span>Settings</a>␍
-         </nav>␍
-         <p data-i18n class="mt-auto px-3 pt-6 text-xs leading-5 text-zinc-500 dark:text-zinc-400">Your cards.<br>Your collection.</p>␍
-     </aside>␍
- ␍
-     <div data-i18n x-show="navigationError" x-cloak role="alert" data-testid="navigation-error"␍
-         class="fixed inset-x-4 top-[max(1rem,env(safe-area-inset-top))] z-[90] mx-auto max-w-md rounded-xl border border-red-500/40 bg-[#0c0d12]/95 p-4 text-sm text-red-200 shadow-[0_0_20px_rgba(239,68,68,0.25)]">␍
-         <p data-i18n x-text="navigationError"></p>␍
-         <div class="mt-3 flex flex-wrap gap-2">␍
-             <button data-i18n type="button" class="btn-primary" onclick="retryNavigation()" data-testid="navigation-retry">Try again</button>␍
-             <button data-i18n type="button" class="btn-secondary" @click="navigationError = ''">Dismiss</button>␍
-         </div>␍
-     </div>␍
- ␍
-     <main id="main-content" tabindex="-1" class="app-main"␍
-         hx-get="/wantlist" hx-trigger="load" hx-sync="this:replace">␍
-         ␍
-         ␍
-         <div class="space-y-6 htmx-indicator" id="dashboard-skeleton">␍
-             <div class="card p-6 h-44 skeleton"></div>␍
-             <div class="flex gap-4 overflow-hidden">␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[200px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-             </div>␍
-             <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-             </div>␍
-         </div>␍
-     </main>␍
- ␍
-     ␍
-     <nav data-i18n-attrs="aria-label" hx-sync="#main-content:replace" class="app-bottom-nav" aria-label="Primary">␍
-         <div class="relative mx-auto flex w-full max-w-lg items-stretch gap-0.5 px-2">␍
-             <button data-nav-item @click="activeTab = 'home'; moreOpen = false" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'home' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'home' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'home' && 'fill-icon'">home</span>␍
-                 <span data-i18n class="nav-label">Vault</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'wantlist'; moreOpen = false" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'wantlist' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'wantlist' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'wantlist' && 'fill-icon'">favorite</span>␍
-                 <span data-i18n class="nav-label">Grails</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'scan'; moreOpen = false" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'scan' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'scan' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon rounded-xl bg-red-600 px-2 py-1 text-white shadow-md shadow-red-950/40" aria-hidden="true">center_focus_strong</span>␍
-                 <span data-i18n class="nav-label">Scan</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'binders'; moreOpen = false" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'binders' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'binders' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'binders' && 'fill-icon'">style</span>␍
-                 <span data-i18n class="nav-label">Binders</span>␍
-             </button>␍
-             <button data-nav-item type="button" @click="moreOpen = !moreOpen"␍
-                 class="nav-item min-h-11 min-w-11" :class="(activeTab === 'errors' || activeTab === 'trade' || moreOpen) && 'nav-item-active'"␍
-                 :aria-expanded="moreOpen.toString()" aria-controls="more-navigation">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true">more_horiz</span>␍
-                 <span data-i18n class="nav-label">More</span>␍
-             </button>␍
- ␍
-             <div data-i18n-attrs="aria-label" id="more-navigation" data-testid="more-navigation" x-show="moreOpen" x-cloak␍
-                 @click.outside="moreOpen = false" @keydown.escape.window="moreOpen = false"␍
-                 x-transition.origin.bottom.right␍
-                 class="card absolute bottom-[calc(4.5rem+env(safe-area-inset-bottom))] right-3 z-[70] w-56 overflow-hidden p-2 shadow-xl"␍
-                 role="menu" aria-label="More destinations">␍
-                 <button role="menuitem" @click="activeTab = 'errors'; moreOpen = false" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">warning</span><span data-i18n>Misprints</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'trade'; moreOpen = false" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">swap_horiz</span><span data-i18n>Trade analyzer</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'settings'; moreOpen = false" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">settings</span><span data-i18n>Settings</span>␍
-                 </button>␍
-                 <button role="menuitem" x-show="deferredPrompt || (isIOS && !isPwaInstalled)" @click="moreOpen = false; showPwaPrompt = true"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">install_mobile</span><span data-i18n>Install app</span>␍
-                 </button>␍
-             </div>␍
-         </div>␍
-     </nav>␍
- ␍
-     ␍
-     <div x-data="{ toasts: [] }" x-cloak role="status" aria-live="polite" aria-atomic="true"␍
-         @notify.window="toasts.push({ id: Date.now(), msg: $event.detail.msg, type: $event.detail.type }); setTimeout(() => toasts.shift(), 3000)"␍
-         class="fixed top-4 inset-x-4 z-[100] flex flex-col items-center gap-2 pointer-events-none">␍
-         <template x-for="toast in toasts" :key="toast.id">␍
-             <div x-transition.duration.300ms class="card px-4 py-3 shadow-lg flex items-center gap-3 w-full max-w-sm"␍
-                 :class="toast.type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-                 <span class="material-symbols-outlined text-lg"␍
-                     :class="toast.type === 'error' ? 'text-red-600 dark:text-red-300' : 'text-red-400 font-mono'"␍
-                     x-text="toast.type === 'error' ? 'error' : 'check_circle'"></span>␍
-                 <p data-i18n class="text-sm font-semibold" x-text="toast.msg"></p>␍
-             </div>␍
-         </template>␍
-     </div>␍
- ␍
-     ␍
-     <div id="edit-modal" x-show="showEditModal" x-cloak role="dialog" aria-modal="true"␍
-         aria-labelledby="edit-modal-title" @keydown.escape.window="if (showEditModal) { showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) }"␍
-         class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm"␍
-         @click.self="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">␍
-         <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 space-y-4 max-h-[90dvh] overflow-y-auto"␍
-             style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))">␍
-             <h3 data-i18n id="edit-modal-title" class="text-xl font-bold text-zinc-100">Edit Card Details</h3>␍
-             <p data-i18n x-show="editLoading" role="status" class="text-sm text-zinc-600 dark:text-zinc-300">Loading current binders and currency…</p>␍
-             <p data-i18n x-show="editError" x-text="editError" role="alert" aria-live="assertive"␍
-                 class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-             <button data-i18n type="button" x-show="!editReady &amp;&amp; !editLoading" @click="refreshEditorMetadata()"␍
-                 data-testid="edit-metadata-retry" class="btn-secondary">Try again</button>␍
-             <form id="edit-form" hx-post="/portfolio/edit" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to save card details' }"␍
-                 class="space-y-4">␍
-                 <input id="edit-item-id" type="hidden" name="item_id" :value="editItemId">␍
-                 <div>␍
-                     <label data-i18n for="edit-custom-price" class="label">Custom price override <span x-show="editCurrencySymbol">(<span x-text="editCurrencySymbol"></span>)</span></label>␍
-                     <input id="edit-custom-price" x-ref="editPrice" :disabled="!editReady" type="number" step="0.01" name="custom_price" :value="editCustomPrice"␍
-                         @input="editCustomPrice = $event.target.value"␍
-                         class="input">␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-notes" class="label">Private notes (e.g. miscut, error)</label>␍
-                     <textarea id="edit-notes" :disabled="!editReady" name="notes" :value="editNotes" @input="editNotes = $event.target.value"␍
-                         class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-grade" class="label">Grade</label>␍
-                     <input data-i18n-attrs="placeholder" id="edit-grade" :disabled="!editReady" type="text" name="grade" x-model="editGrade" placeholder="e.g. 9.5"␍
-                         class="input">␍
-                 </div>␍
-                 <label data-i18n class="flex items-center gap-2.5 min-h-11 text-sm text-zinc-700 dark:text-zinc-200 cursor-pointer">␍
-                     <input type="checkbox" :disabled="!editReady" name="is_public" value="true" x-model="editIsPublic"␍
-                         class="w-5 h-5 accent-red-600">␍
-                     Show this card in my public vault␍
-                 </label>␍
-                 <div class="flex gap-3">␍
-                     <button data-i18n type="button" x-ref="editCancel" class="btn-secondary flex-1"␍
-                         @click="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">Cancel</button>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary flex-1">Save changes</button>␍
-                 </div>␍
-             </form>␍
-             <form hx-post="/portfolio/binder" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to move card' }"␍
-                 class="space-y-3 border-t border-red-500/25 pt-4">␍
-                 <input type="hidden" name="item_id" :value="editItemId">␍
-                 <label data-i18n for="edit-binder" class="label">Binder</label>␍
-                 <div class="flex gap-3">␍
-                     <select id="edit-binder" x-ref="editBinder" :disabled="!editReady" name="binder_id" x-model="editBinderId"␍
-                         class="input flex-1">␍
-                         <option data-i18n value="">Main vault (unfiled)</option>␍
-                         <template x-for="binder in editBinders" :key="binder.id">␍
-                             <option :value="binder.id" x-text="binder.name"></option>␍
-                         </template>␍
-                     </select>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary">Move</button>␍
-                 </div>␍
-             </form>␍
-             <button data-i18n type="button" :disabled="!editReady" hx-post="/portfolio/delete" hx-include="#edit-item-id" hx-swap="none"␍
-                 data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your vault?"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to remove card' }"␍
-                 class="btn-danger w-full">␍
-                 Remove from vault␍
-             </button>␍
-         </div>␍
-     </div>␍
- ␍
-     ␍
-     <div x-show="showPwaPrompt" x-transition:enter="transition ease-out duration-500"␍
-         x-transition:enter-start="translate-y-full opacity-0" x-transition:enter-end="translate-y-0 opacity-100"␍
-         class="fixed bottom-24 inset-x-4 z-[110] sm:max-w-md sm:left-auto sm:right-4" x-cloak>␍
-         <div class="card p-5 shadow-xl border-red-500/30">␍
-             <div class="flex items-start gap-4">␍
-                 <div␍
-                     class="w-12 h-12 rounded-2xl bg-red-950/40 border border-red-500/30 text-red-400 flex items-center justify-center flex-shrink-0">␍
-                     <img data-i18n-attrs="alt" src="/static/img/logo-128.webp?[..]" alt="Rcard" class="w-8 h-8">␍
-                 </div>␍
-                 <div class="flex-1">␍
-                     <h4 data-i18n class="text-base font-bold text-zinc-100 tracking-tight">Add to home screen</h4>␍
-                     <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mt-1 leading-relaxed">Install Rcard as an app␍
-                         for the fastest collection experience.</p>␍
-                 </div>␍
-                 <button data-i18n-attrs="aria-label" @click="showPwaPrompt = false" class="btn-ghost min-h-11 px-2 -mr-2 -mt-1"␍
-                     aria-label="Dismiss install prompt">␍
-                     <span class="material-symbols-outlined text-lg">close</span>␍
-                 </button>␍
-             </div>␍
- ␍
-             <div class="mt-4 flex gap-3">␍
-                 <template x-if="!isIOS">␍
-                     <button data-i18n @click="␍
-                         if (deferredPrompt) {␍
-                             deferredPrompt.prompt();␍
-                             deferredPrompt.userChoice.then((choiceResult) => {␍
-                                 if (choiceResult.outcome === 'accepted') {␍
-                                     showPwaPrompt = false;␍
-                                 }␍
-                                 deferredPrompt = null;␍
-                             });␍
-                         }"␍
-                         class="btn-primary flex-1">␍
-                         Install now␍
-                     </button>␍
-                 </template>␍
- ␍
-                 <template x-if="isIOS">␍
-                     <div class="flex-1 flex flex-col gap-3">␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">ios_share</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Tap Share</span>␍
-                         </div>␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">add_box</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Add to Home Screen</span>␍
-                         </div>␍
-                         <button data-i18n @click="showPwaPrompt = false"␍
-                             class="btn-ghost self-center text-sm">I'll do it later</button>␍
-                     </div>␍
-                 </template>␍
-             </div>␍
-         </div>␍
-     </div>␍
- ␍
-     <script>␍
-         function openEditModalFromButton(button) {␍
-             window.dispatchEvent(new CustomEvent('open-edit-modal', {␍
-                 detail: {␍
-                     id: button.dataset.id,␍
-                     notes: button.dataset.notes,␍
-                     price: button.dataset.price,␍
-                     grade: button.dataset.grade,␍
-                     isPublic: button.dataset.public === 'true',␍
-                     binderId: button.dataset.binderId,␍
-                     trigger: button␍
-                 }␍
-             }));␍
-         }␍
-     </script>␍
- </body>␍
- ␍
- </html>␍
+ 404 page not found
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

### 047-portfolio-add

Arguments: `POST /portfolio/add`

at status (200→404)

status:

```diff
expected 200, got 404
```

at header hx-trigger (missing key)

header hx-trigger:

```diff
- {"notify": {"msg": "Asset Secured: Card added to Vault (+100 XP)", "type": "success"}}
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at header content-type (extra key)

header content-type:

```diff
the original did not send it, the build sent `text/plain; charset=utf-8`
```

at body (lines added), line 1, length 0 expected, 19 got

body:

```diff
+ 404 page not found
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

at status (400→404)

status:

```diff
expected 400, got 404
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨i⟩tem_id is requir…", got "⟨4⟩04 page not foun…"

body:

```diff
- item_id is required
+ 404 page not found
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

at status (200→404)

status:

```diff
expected 200, got 404
```

at header hx-trigger (missing key)

header hx-trigger:

```diff
- {"notify":{"msg":"Card details saved","type":"success"}}
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨I⟩tem updated succ…", got "⟨4⟩04 page not foun…"

body:

```diff
- Item updated successfully!
+ 404 page not found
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

at status (400→404)

status:

```diff
expected 400, got 404
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨i⟩tem_id is requir…", got "⟨4⟩04 page not foun…"

body:

```diff
- item_id is required
+ 404 page not found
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

at status (204→404)

status:

```diff
expected 204, got 404
```

at header hx-trigger (missing key)

header hx-trigger:

```diff
- {"notify":{"msg":"Card moved to selected archive","type":"success"}}
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at header content-type (extra key)

header content-type:

```diff
the original did not send it, the build sent `text/plain; charset=utf-8`
```

at body (lines added), line 1, length 0 expected, 19 got

body:

```diff
+ 404 page not found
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

at status (400→404)

status:

```diff
expected 400, got 404
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨i⟩tem_id is requir…", got "⟨4⟩04 page not foun…"

body:

```diff
- item_id is required
+ 404 page not found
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

at status (200→404)

status:

```diff
expected 200, got 404
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body (lines added), line 1, length 0 expected, 19 got

body:

```diff
+ 404 page not found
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

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /?view=home
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/?view=h…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/?view=home">See Other</a>.
- 
+ 404 page not found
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

### 051b-home-after

Arguments: `GET '/?view=home'`

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩!DOCTYPE html>\r", got "⟨4⟩04 page not foun…"

body:

```diff
- <!DOCTYPE html>␍
- <html lang="en">␍
- ␍
- <head>␍
-     <script src="/static/js/i18n.js?[..]" defer></script>␍
-     <script src="/static/js/theme.js?[..]"></script>␍
-     <meta charset="utf-8" />␍
-     <meta content="width=device-width, initial-scale=1, viewport-fit=cover" name="viewport" />␍
-     <title data-i18n>Rcard — Your TCG Collection</title>␍
-     <link rel="stylesheet" href="/static/css/pack-navigation.css?[..]">␍
-     <script src="/static/js/pack-navigation.js?[..]"></script>␍
-     <link rel="stylesheet" href="/static/css/tailwind.css?[..]">␍
-     <script src="/static/js/scanner.js?[..]" defer></script>␍
-     <script src="/static/js/measure.js?[..]" defer></script>␍
-     <script src="/static/js/alpine.min.js?[..]" defer></script>␍
-     <script src="/static/js/htmx.min.js?[..]"></script>␍
-     <script src="/static/js/vault.js?[..]" defer></script>␍
-     <script src="/static/js/dialogs.js?[..]" defer></script>␍
-     <link rel="icon" type="image/png" href="/static/img/favicon-32.png?[..]">␍
-     <link rel="stylesheet" href="/static/css/styles.css?[..]">␍
-     <link rel="stylesheet" href="/static/css/measure.css?[..]">␍
-     <link rel="manifest" href="/static/manifest.json?[..]">␍
-     <meta name="mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-capable" content="yes">␍
-     <meta name="apple-mobile-web-app-status-bar-style" content="black-translucent">␍
-     <meta name="apple-mobile-web-app-title" content="Rcard">␍
-     <meta name="theme-color" content="#050505">␍
-     <meta name="csrf-token" content="[..]&#43;[..]&#43;[..]==">␍
-     <script>␍
-         if ('serviceWorker' in navigator) {␍
-             window.addEventListener('load', () => {␍
-                 navigator.serviceWorker.register('/sw.js?[..]', { scope: '/' })␍
-                     .catch((error) => console.warn('Service worker registration failed', error));␍
-             });␍
-         }␍
-     </script>␍
- </head>␍
- ␍
- <body class="min-h-dvh overflow-x-hidden" :class="{ 'scanner-active': scannerLoaded }" x-data="{␍
-           activeTab: 'home',␍
-           scannerLoaded: false,␍
-           navigationError: '',␍
-           moreOpen: false,␍
-           showEditModal: false,␍
-           editItemId: '',␍
-           editNotes: '',␍
-           editCustomPrice: '',␍
-           editGrade: '',␍
-           editIsPublic: false,␍
-           editBinderId: '',␍
-           editError: '',␍
-           editLoading: false,␍
-           editReady: false,␍
-           editCurrencySymbol: '',␍
-           editBinders: [],␍
-           editMetadataEpoch: 0,␍
-           async refreshEditorMetadata() {␍
-               const epoch = ++this.editMetadataEpoch;␍
-               this.editReady = false;␍
-               this.editLoading = true;␍
-               this.editError = '';␍
-               try {␍
-                   const response = await fetch('/portfolio/editor-metadata', { cache: 'no-store', headers: { Accept: 'application/json' } });␍
-                   if (!response.ok) throw new Error('Metadata unavailable');␍
-                   const data = await response.json();␍
-                   const symbol = { EUR: '€', USD: '$' }[data.currency];␍
-                   if (!symbol || data.currency_symbol !== symbol || !Array.isArray(data.binders) || data.binders.some(binder => typeof binder.id !== 'string' || typeof binder.name !== 'string')) throw new Error('Invalid metadata');␍
-                   if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                   this.editBinders = data.binders;␍
-                   this.editCurrencySymbol = symbol;␍
-                   this.editReady = true;␍
-                   this.$nextTick(() => {␍
-                       if (epoch !== this.editMetadataEpoch || !this.showEditModal) return;␍
-                       this.$refs.editBinder.value = this.editBinderId;␍
-                       requestAnimationFrame(() => {␍
-                           if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.$refs.editPrice.focus();␍
-                       });␍
-                   });␍
-               } catch {␍
-                   if (epoch === this.editMetadataEpoch &amp;&amp; this.showEditModal) this.editError = 'Could not load current binders and currency. Try again.';␍
-               } finally {␍
-                   if (epoch === this.editMetadataEpoch) this.editLoading = false;␍
-               }␍
-           },␍
-           editTrigger: null,␍
-           deferredPrompt: null,␍
-           showPwaPrompt: false,␍
-           isIOS: /iPad|iPhone|iPod/.test(navigator.userAgent) && !window.MSStream,␍
-           isPwaInstalled: window.matchMedia('(display-mode: standalone)').matches␍
-       }" @beforeinstallprompt.window="$event.preventDefault(); deferredPrompt = $event"␍
-     hx-history="false"␍
-     hx-headers='{"X-CSRF-Token": "[..]&#43;[..]&#43;[..]=="}'␍
-     @open-edit-modal.window="showEditModal = true; editItemId = $event.detail.id; editNotes = $event.detail.notes; editCustomPrice = $event.detail.price; editGrade = $event.detail.grade; editIsPublic = $event.detail.isPublic; editBinderId = $event.detail.binderId; editCurrencySymbol = ''; editBinders = []; editTrigger = $event.detail.trigger; $nextTick(() => requestAnimationFrame(() => { if (showEditModal &amp;&amp; !editReady) $refs.editCancel.focus(); })); refreshEditorMetadata()"␍
-     @rcard-view-change.window="activeTab = $event.detail.view; moreOpen = false"␍
-     @rcard-scanner-state.window="scannerLoaded = $event.detail.loaded"␍
-     @rcard-navigation-error.window="navigationError = $event.detail.message"␍
-     @rcard-navigation-clear.window="navigationError = ''">␍
- ␍
-     <a data-i18n href="#main-content" class="skip-link">Skip to content</a>␍
- ␍
-     ␍
-     <header class="app-header"␍
-         style="padding-top: env(safe-area-inset-top)">␍
-         <div class="flex h-16 w-full max-w-6xl items-center justify-between px-4 mx-auto sm:px-6">␍
-             <div class="flex min-w-0 items-center gap-2.5">␍
-                 <img src="/static/img/logo-128.webp?[..]" alt="" class="size-8 object-contain" width="32" height="32">␍
-                 <h1 data-i18n class="font-display text-xl font-extrabold tracking-[-0.035em] text-zinc-100">Rcard</h1>␍
-             </div>␍
-             <div class="flex items-center gap-3">␍
-                 ␍
-                 <div class="hidden sm:flex flex-col items-end gap-1.5">␍
-                     <span class="text-xs font-semibold uppercase tracking-wider text-red-400 font-mono">Novice Collector</span>␍
-                     <div class="w-24 h-1.5 bg-[#121216] border border-red-500/20 rounded-full overflow-hidden">␍
-                         <div class="h-full bg-red-600 shadow-[0_0_8px_rgba(239,68,68,0.5)] rounded-full"␍
-                             x-init="$el.style.width = '54%'"></div>␍
-                     </div>␍
-                 </div>␍
-                 ␍
-                 <div class="relative" x-data="{ open: false }">␍
-                     <button data-i18n-attrs="aria-label" type="button" @click="open = !open" @keydown.escape="open = false"␍
-                         :aria-expanded="open.toString()" aria-haspopup="menu" aria-label="Open account menu"␍
-                     class="flex size-11 min-h-11 min-w-11 cursor-pointer items-center justify-center rounded-2xl border border-red-500/30 bg-red-950/40 text-red-400 transition-colors hover:bg-red-900/60 hover:text-red-300 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-500">␍
-                         <span class="material-symbols-outlined">account_circle</span>␍
-                     </button>␍
- ␍
-                     ␍
-                     <div data-i18n-attrs="aria-label" x-show="open" @click.away="open = false" x-transition:enter="transition ease-out duration-100"␍
-                         role="menu" aria-label="Account actions"␍
-                         x-transition:enter-start="transform opacity-0 scale-95"␍
-                         x-transition:enter-end="transform opacity-100 scale-100"␍
-                         x-transition:leave="transition ease-in duration-75"␍
-                         x-transition:leave-start="transform opacity-100 scale-100"␍
-                         x-transition:leave-end="transform opacity-0 scale-95"␍
-                         class="absolute right-0 mt-2 w-52 card shadow-lg z-[60] overflow-hidden"␍
-                         x-cloak>␍
-                         <div class="px-4 py-3 border-b border-red-500/20">␍
-                             <p class="text-xs font-semibold text-red-400 font-mono uppercase tracking-wider">Novice Collector␍
-                             </p>␍
-                             <p data-i18n class="text-sm font-semibold text-zinc-100 truncate">My account</p>␍
-                         </div>␍
-                         <div class="p-1.5">␍
-                             <a href="/?view=settings" hx-get="/settings" hx-target="#main-content"␍
-                                 role="menuitem"␍
-                                 hx-push-url="/?view=settings" @click="activeTab = 'settings'; open = false"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:bg-red-500/15 hover:text-red-400 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">person</span>␍
-                                 <span data-i18n>Settings</span>␍
-                             </a>␍
-                             <button type="button" role="menuitem" hx-post="/auth/logout"␍
-                                 @click="try { localStorage.removeItem('htmx-history-cache'); } catch (_) {}"␍
-                                 class="w-full flex items-center gap-2.5 px-3 min-h-11 text-sm font-medium text-zinc-200 hover:text-red-400 hover:bg-red-950/60 rounded-lg transition-colors">␍
-                                 <span class="material-symbols-outlined text-[20px]">logout</span>␍
-                                 <span data-i18n>Log out</span>␍
-                             </button>␍
-                         </div>␍
-                     </div>␍
-                 </div>␍
-             </div>␍
-         </div>␍
-     </header>␍
- ␍
-     <aside data-i18n-attrs="aria-label" class="app-sidebar" aria-label="Collection workspace" hx-sync="#main-content:replace">␍
-         <a data-i18n class="sidebar-link sidebar-scan" href="/?view=scan" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan" @click="activeTab = 'scan'"><span class="material-symbols-outlined" aria-hidden="true">center_focus_strong</span>Scan a card</a>␍
-         <nav data-i18n-attrs="aria-label" aria-label="Desktop navigation">␍
-             <a data-i18n class="sidebar-link" href="/?view=home" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home" @click="activeTab = 'home'" :aria-current="activeTab === 'home' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">style</span>My collection</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=wantlist" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist" @click="activeTab = 'wantlist'" :aria-current="activeTab === 'wantlist' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">favorite</span>Grails</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=binders" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders" @click="activeTab = 'binders'" :aria-current="activeTab === 'binders' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">folder</span>Binders</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=trade" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade" @click="activeTab = 'trade'" :aria-current="activeTab === 'trade' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">swap_horiz</span>Trade analyzer</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=errors" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors" @click="activeTab = 'errors'" :aria-current="activeTab === 'errors' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">warning</span>Misprints</a>␍
-             <a data-i18n class="sidebar-link" href="/?view=settings" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings" @click="activeTab = 'settings'" :aria-current="activeTab === 'settings' ? 'page' : null"><span class="material-symbols-outlined" aria-hidden="true">settings</span>Settings</a>␍
-         </nav>␍
-         <p data-i18n class="mt-auto px-3 pt-6 text-xs leading-5 text-zinc-500 dark:text-zinc-400">Your cards.<br>Your collection.</p>␍
-     </aside>␍
- ␍
-     <div data-i18n x-show="navigationError" x-cloak role="alert" data-testid="navigation-error"␍
-         class="fixed inset-x-4 top-[max(1rem,env(safe-area-inset-top))] z-[90] mx-auto max-w-md rounded-xl border border-red-500/40 bg-[#0c0d12]/95 p-4 text-sm text-red-200 shadow-[0_0_20px_rgba(239,68,68,0.25)]">␍
-         <p data-i18n x-text="navigationError"></p>␍
-         <div class="mt-3 flex flex-wrap gap-2">␍
-             <button data-i18n type="button" class="btn-primary" onclick="retryNavigation()" data-testid="navigation-retry">Try again</button>␍
-             <button data-i18n type="button" class="btn-secondary" @click="navigationError = ''">Dismiss</button>␍
-         </div>␍
-     </div>␍
- ␍
-     <main id="main-content" tabindex="-1" class="app-main"␍
-         hx-get="/dashboard" hx-trigger="load" hx-sync="this:replace">␍
-         ␍
-         ␍
-         <div class="space-y-6 htmx-indicator" id="dashboard-skeleton">␍
-             <div class="card p-6 h-44 skeleton"></div>␍
-             <div class="flex gap-4 overflow-hidden">␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[200px] h-24 skeleton"></div>␍
-                 <div class="card min-w-[160px] h-24 skeleton"></div>␍
-             </div>␍
-             <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-                 <div class="aspect-[3/4] card skeleton"></div>␍
-             </div>␍
-         </div>␍
-     </main>␍
- ␍
-     ␍
-     <nav data-i18n-attrs="aria-label" hx-sync="#main-content:replace" class="app-bottom-nav" aria-label="Primary">␍
-         <div class="relative mx-auto flex w-full max-w-lg items-stretch gap-0.5 px-2">␍
-             <button data-nav-item @click="activeTab = 'home'; moreOpen = false" hx-get="/dashboard" hx-target="#main-content" hx-push-url="/?view=home"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'home' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'home' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'home' && 'fill-icon'">home</span>␍
-                 <span data-i18n class="nav-label">Vault</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'wantlist'; moreOpen = false" hx-get="/wantlist" hx-target="#main-content" hx-push-url="/?view=wantlist"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'wantlist' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'wantlist' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'wantlist' && 'fill-icon'">favorite</span>␍
-                 <span data-i18n class="nav-label">Grails</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'scan'; moreOpen = false" hx-get="/centering" hx-target="#main-content" hx-push-url="/?view=scan"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'scan' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'scan' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon rounded-xl bg-red-600 px-2 py-1 text-white shadow-md shadow-red-950/40" aria-hidden="true">center_focus_strong</span>␍
-                 <span data-i18n class="nav-label">Scan</span>␍
-             </button>␍
-             <button data-nav-item @click="activeTab = 'binders'; moreOpen = false" hx-get="/binders" hx-target="#main-content" hx-push-url="/?view=binders"␍
-                 class="nav-item min-h-11 min-w-11" :class="activeTab === 'binders' && 'nav-item-active'"␍
-                 :aria-current="activeTab === 'binders' ? 'page' : null">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true" :class="activeTab === 'binders' && 'fill-icon'">style</span>␍
-                 <span data-i18n class="nav-label">Binders</span>␍
-             </button>␍
-             <button data-nav-item type="button" @click="moreOpen = !moreOpen"␍
-                 class="nav-item min-h-11 min-w-11" :class="(activeTab === 'errors' || activeTab === 'trade' || moreOpen) && 'nav-item-active'"␍
-                 :aria-expanded="moreOpen.toString()" aria-controls="more-navigation">␍
-                 <span class="material-symbols-outlined nav-icon" aria-hidden="true">more_horiz</span>␍
-                 <span data-i18n class="nav-label">More</span>␍
-             </button>␍
- ␍
-             <div data-i18n-attrs="aria-label" id="more-navigation" data-testid="more-navigation" x-show="moreOpen" x-cloak␍
-                 @click.outside="moreOpen = false" @keydown.escape.window="moreOpen = false"␍
-                 x-transition.origin.bottom.right␍
-                 class="card absolute bottom-[calc(4.5rem+env(safe-area-inset-bottom))] right-3 z-[70] w-56 overflow-hidden p-2 shadow-xl"␍
-                 role="menu" aria-label="More destinations">␍
-                 <button role="menuitem" @click="activeTab = 'errors'; moreOpen = false" hx-get="/errors" hx-target="#main-content" hx-push-url="/?view=errors"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">warning</span><span data-i18n>Misprints</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'trade'; moreOpen = false" hx-get="/trade" hx-target="#main-content" hx-push-url="/?view=trade"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">swap_horiz</span><span data-i18n>Trade analyzer</span>␍
-                 </button>␍
-                 <button role="menuitem" @click="activeTab = 'settings'; moreOpen = false" hx-get="/settings" hx-target="#main-content" hx-push-url="/?view=settings"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">settings</span><span data-i18n>Settings</span>␍
-                 </button>␍
-                 <button role="menuitem" x-show="deferredPrompt || (isIOS && !isPwaInstalled)" @click="moreOpen = false; showPwaPrompt = true"␍
-                     class="btn-ghost w-full justify-start">␍
-                     <span class="material-symbols-outlined">install_mobile</span><span data-i18n>Install app</span>␍
-                 </button>␍
-             </div>␍
-         </div>␍
-     </nav>␍
- ␍
-     ␍
-     <div x-data="{ toasts: [] }" x-cloak role="status" aria-live="polite" aria-atomic="true"␍
-         @notify.window="toasts.push({ id: Date.now(), msg: $event.detail.msg, type: $event.detail.type }); setTimeout(() => toasts.shift(), 3000)"␍
-         class="fixed top-4 inset-x-4 z-[100] flex flex-col items-center gap-2 pointer-events-none">␍
-         <template x-for="toast in toasts" :key="toast.id">␍
-             <div x-transition.duration.300ms class="card px-4 py-3 shadow-lg flex items-center gap-3 w-full max-w-sm"␍
-                 :class="toast.type === 'error' ? 'border-red-500' : 'border-red-500/40'">␍
-                 <span class="material-symbols-outlined text-lg"␍
-                     :class="toast.type === 'error' ? 'text-red-600 dark:text-red-300' : 'text-red-400 font-mono'"␍
-                     x-text="toast.type === 'error' ? 'error' : 'check_circle'"></span>␍
-                 <p data-i18n class="text-sm font-semibold" x-text="toast.msg"></p>␍
-             </div>␍
-         </template>␍
-     </div>␍
- ␍
-     ␍
-     <div id="edit-modal" x-show="showEditModal" x-cloak role="dialog" aria-modal="true"␍
-         aria-labelledby="edit-modal-title" @keydown.escape.window="if (showEditModal) { showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) }"␍
-         class="fixed inset-0 z-[100] flex items-end sm:items-center justify-center sm:p-4 bg-black/75 backdrop-blur-sm"␍
-         @click.self="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">␍
-         <div class="card w-full sm:max-w-md rounded-b-none sm:rounded-b-2xl p-5 sm:p-6 space-y-4 max-h-[90dvh] overflow-y-auto"␍
-             style="padding-bottom: max(1.25rem, env(safe-area-inset-bottom))">␍
-             <h3 data-i18n id="edit-modal-title" class="text-xl font-bold text-zinc-100">Edit Card Details</h3>␍
-             <p data-i18n x-show="editLoading" role="status" class="text-sm text-zinc-600 dark:text-zinc-300">Loading current binders and currency…</p>␍
-             <p data-i18n x-show="editError" x-text="editError" role="alert" aria-live="assertive"␍
-                 class="rounded-xl bg-red-950/70 border border-red-500/40 px-3.5 py-3 text-sm font-medium text-red-200 shadow-[0_0_12px_rgba(239,68,68,0.2)]"></p>␍
-             <button data-i18n type="button" x-show="!editReady &amp;&amp; !editLoading" @click="refreshEditorMetadata()"␍
-                 data-testid="edit-metadata-retry" class="btn-secondary">Try again</button>␍
-             <form id="edit-form" hx-post="/portfolio/edit" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to save card details' }"␍
-                 class="space-y-4">␍
-                 <input id="edit-item-id" type="hidden" name="item_id" :value="editItemId">␍
-                 <div>␍
-                     <label data-i18n for="edit-custom-price" class="label">Custom price override <span x-show="editCurrencySymbol">(<span x-text="editCurrencySymbol"></span>)</span></label>␍
-                     <input id="edit-custom-price" x-ref="editPrice" :disabled="!editReady" type="number" step="0.01" name="custom_price" :value="editCustomPrice"␍
-                         @input="editCustomPrice = $event.target.value"␍
-                         class="input">␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-notes" class="label">Private notes (e.g. miscut, error)</label>␍
-                     <textarea id="edit-notes" :disabled="!editReady" name="notes" :value="editNotes" @input="editNotes = $event.target.value"␍
-                         class="input min-h-24 py-2.5"></textarea>␍
-                 </div>␍
-                 <div>␍
-                     <label data-i18n for="edit-grade" class="label">Grade</label>␍
-                     <input data-i18n-attrs="placeholder" id="edit-grade" :disabled="!editReady" type="text" name="grade" x-model="editGrade" placeholder="e.g. 9.5"␍
-                         class="input">␍
-                 </div>␍
-                 <label data-i18n class="flex items-center gap-2.5 min-h-11 text-sm text-zinc-700 dark:text-zinc-200 cursor-pointer">␍
-                     <input type="checkbox" :disabled="!editReady" name="is_public" value="true" x-model="editIsPublic"␍
-                         class="w-5 h-5 accent-red-600">␍
-                     Show this card in my public vault␍
-                 </label>␍
-                 <div class="flex gap-3">␍
-                     <button data-i18n type="button" x-ref="editCancel" class="btn-secondary flex-1"␍
-                         @click="showEditModal = false; $nextTick(() => { if (!showEditModal) editTrigger?.focus() })">Cancel</button>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary flex-1">Save changes</button>␍
-                 </div>␍
-             </form>␍
-             <form hx-post="/portfolio/binder" hx-swap="none" @submit="if (!editReady) $event.preventDefault()"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to move card' }"␍
-                 class="space-y-3 border-t border-red-500/25 pt-4">␍
-                 <input type="hidden" name="item_id" :value="editItemId">␍
-                 <label data-i18n for="edit-binder" class="label">Binder</label>␍
-                 <div class="flex gap-3">␍
-                     <select id="edit-binder" x-ref="editBinder" :disabled="!editReady" name="binder_id" x-model="editBinderId"␍
-                         class="input flex-1">␍
-                         <option data-i18n value="">Main vault (unfiled)</option>␍
-                         <template x-for="binder in editBinders" :key="binder.id">␍
-                             <option :value="binder.id" x-text="binder.name"></option>␍
-                         </template>␍
-                     </select>␍
-                     <button data-i18n type="submit" :disabled="!editReady" class="btn-primary">Move</button>␍
-                 </div>␍
-             </form>␍
-             <button data-i18n type="button" :disabled="!editReady" hx-post="/portfolio/delete" hx-include="#edit-item-id" hx-swap="none"␍
-                 data-i18n-attrs="hx-confirm" hx-confirm="Remove this card from your vault?"␍
-                 @htmx:after-request="if ($event.detail.successful) { showEditModal = false; htmx.ajax('GET', currentFragmentPath(), { target: '#main-content', source: document.getElementById('main-content') }).catch(() => {}); $nextTick(() => { if (!showEditModal) editTrigger?.focus() }) } else { editError = $event.detail.xhr.responseText.trim() || 'Unable to remove card' }"␍
-                 class="btn-danger w-full">␍
-                 Remove from vault␍
-             </button>␍
-         </div>␍
-     </div>␍
- ␍
-     ␍
-     <div x-show="showPwaPrompt" x-transition:enter="transition ease-out duration-500"␍
-         x-transition:enter-start="translate-y-full opacity-0" x-transition:enter-end="translate-y-0 opacity-100"␍
-         class="fixed bottom-24 inset-x-4 z-[110] sm:max-w-md sm:left-auto sm:right-4" x-cloak>␍
-         <div class="card p-5 shadow-xl border-red-500/30">␍
-             <div class="flex items-start gap-4">␍
-                 <div␍
-                     class="w-12 h-12 rounded-2xl bg-red-950/40 border border-red-500/30 text-red-400 flex items-center justify-center flex-shrink-0">␍
-                     <img data-i18n-attrs="alt" src="/static/img/logo-128.webp?[..]" alt="Rcard" class="w-8 h-8">␍
-                 </div>␍
-                 <div class="flex-1">␍
-                     <h4 data-i18n class="text-base font-bold text-zinc-100 tracking-tight">Add to home screen</h4>␍
-                     <p data-i18n class="text-sm text-zinc-500 dark:text-zinc-400 mt-1 leading-relaxed">Install Rcard as an app␍
-                         for the fastest collection experience.</p>␍
-                 </div>␍
-                 <button data-i18n-attrs="aria-label" @click="showPwaPrompt = false" class="btn-ghost min-h-11 px-2 -mr-2 -mt-1"␍
-                     aria-label="Dismiss install prompt">␍
-                     <span class="material-symbols-outlined text-lg">close</span>␍
-                 </button>␍
-             </div>␍
- ␍
-             <div class="mt-4 flex gap-3">␍
-                 <template x-if="!isIOS">␍
-                     <button data-i18n @click="␍
-                         if (deferredPrompt) {␍
-                             deferredPrompt.prompt();␍
-                             deferredPrompt.userChoice.then((choiceResult) => {␍
-                                 if (choiceResult.outcome === 'accepted') {␍
-                                     showPwaPrompt = false;␍
-                                 }␍
-                                 deferredPrompt = null;␍
-                             });␍
-                         }"␍
-                         class="btn-primary flex-1">␍
-                         Install now␍
-                     </button>␍
-                 </template>␍
- ␍
-                 <template x-if="isIOS">␍
-                     <div class="flex-1 flex flex-col gap-3">␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">ios_share</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Tap Share</span>␍
-                         </div>␍
-                         <div class="bg-[#0a0a0c] border border-red-500/20 rounded-xl p-3 flex items-center gap-3">␍
-                             <span class="material-symbols-outlined text-red-400 font-mono text-lg">add_box</span>␍
-                             <span data-i18n class="text-xs font-semibold text-zinc-700 dark:text-zinc-200">Add to Home Screen</span>␍
-                         </div>␍
-                         <button data-i18n @click="showPwaPrompt = false"␍
-                             class="btn-ghost self-center text-sm">I'll do it later</button>␍
-                     </div>␍
-                 </template>␍
-             </div>␍
-         </div>␍
-     </div>␍
- ␍
-     <script>␍
-         function openEditModalFromButton(button) {␍
-             window.dispatchEvent(new CustomEvent('open-edit-modal', {␍
-                 detail: {␍
-                     id: button.dataset.id,␍
-                     notes: button.dataset.notes,␍
-                     price: button.dataset.price,␍
-                     grade: button.dataset.grade,␍
-                     isPublic: button.dataset.public === 'true',␍
-                     binderId: button.dataset.binderId,␍
-                     trigger: button␍
-                 }␍
-             }));␍
-         }␍
-     </script>␍
- </body>␍
- ␍
- </html>␍
+ 404 page not found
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

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨\r⟩", got "⟨4⟩04 page not foun…"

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
+ 404 page not found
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

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨\r⟩", got "⟨4⟩04 page not foun…"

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
-             <input type="hidden" name="gorilla.csrf.Token" value="[..]==">␍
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
-             <input type="hidden" name="gorilla.csrf.Token" value="[..]==">␍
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
-             <input type="hidden" name="gorilla.csrf.Token" value="[..]==">␍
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
-             <input type="hidden" name="gorilla.csrf.Token" value="[..]==">␍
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
+ 404 page not found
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

at status (200→404)

status:

```diff
expected 200, got 404
```

at header content-type, line 1, column 1, char 0: expected "⟨a⟩pplication/json", got "⟨t⟩ext/plain; chars…"

header content-type:

```diff
- application/json
+ text/plain; charset=utf-8
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨{⟩\"rank\":\"Novice C…", got "⟨4⟩04 page not foun…"

body:

```diff
- {"rank":"Novice Collector","xp":271}
+ 404 page not found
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

at status (400→404)

status:

```diff
expected 400, got 404
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨c⟩ard_id, error_ty…", got "⟨4⟩04 page not foun…"

body:

```diff
- card_id, error_type and description are required
+ 404 page not found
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

at status (200→404)

status:

```diff
expected 200, got 404
```

at header hx-trigger (missing key)

header hx-trigger:

```diff
- {"notify":{"msg":"Misprint published","type":"success"}}
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at header content-type (extra key)

header content-type:

```diff
the original did not send it, the build sent `text/plain; charset=utf-8`
```

at body (lines added), line 1, length 0 expected, 19 got

body:

```diff
+ 404 page not found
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

at status (400→404)

status:

```diff
expected 400, got 404
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨i⟩tem_id is requir…", got "⟨4⟩04 page not foun…"

body:

```diff
- item_id is required
+ 404 page not found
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

at status (200→404)

status:

```diff
expected 200, got 404
```

at header hx-trigger (missing key)

header hx-trigger:

```diff
- {"notify":{"msg":"Card removed from vault","type":"success"}}
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨I⟩tem deleted succ…", got "⟨4⟩04 page not foun…"

body:

```diff
- Item deleted successfully!
+ 404 page not found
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨P⟩ortfolio item no…", got "⟨4⟩04 page not foun…"

body:

```diff
- Portfolio item not found
+ 404 page not found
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

at status (400→404)

status:

```diff
expected 400, got 404
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨i⟩tem_id is requir…", got "⟨4⟩04 page not foun…"

body:

```diff
- item_id is required
+ 404 page not found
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

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩div class=\"app-p…", got "⟨4⟩04 page not foun…"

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
+ 404 page not found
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

at status (200→404)

status:

```diff
expected 200, got 404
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

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨C⟩ard Name,Game,Se…", got "⟨4⟩04 page not foun…"

body:

```diff
- Card Name,Game,Set,Set Code,Collector Number,Condition,Grade,Grading Company,Custom Price,Market Price,Currency,Notes,Binder,Public,Added At
- Charizard VMAX,pokemon,Shining Fates,,,Near Mint,,,,120.50,USD,,,No,[..]
- Shanks,one_piece,Romance Dawn,,,LP,9.5,,222.50,250.00,USD,edited,Holo binder,No,[..]
+ 404 page not found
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

at status (415→404)

status:

```diff
expected 415, got 404
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at header x-scan-id (missing key)

header x-scan-id:

```diff
- [..]
(missing)
```

at body, line 1, column 1, char 0: expected "⟨C⟩ard scan require…", got "⟨4⟩04 page not foun…"

body:

```diff
- Card scan requires multipart form data
+ 404 page not found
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

at status (403→404)

status:

```diff
expected 403, got 404
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨F⟩orbidden", got "⟨4⟩04 page not foun…"

body:

```diff
- Forbidden
+ 404 page not found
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

### 061-change-password-short

Arguments: `POST /settings/change-password`

at status (400→404)

status:

```diff
expected 400, got 404
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨P⟩assword must be …", got "⟨4⟩04 page not foun…"

body:

```diff
- Password must be at least 12 characters
+ 404 page not found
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

at status (303→404)

status:

```diff
expected 303, got 404
```

at header location (missing key)

header location:

```diff
- /auth
(missing)
```

at header set-cookie (missing key)

header set-cookie:

```diff
- session=[..]; Path=/; Expires=Thu, 01 Jan 1970 [..] GMT; Max-Age=0; Secure; SameSite=None
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at header content-type (extra key)

header content-type:

```diff
the original did not send it, the build sent `text/plain; charset=utf-8`
```

at body (lines added), line 1, length 0 expected, 19 got

body:

```diff
+ 404 page not found
```

at effects, line 3, column 31, char 88: expected "…example.test|t|1⟨7⟩1|Novice Collect…", got "…example.test|t|1⟨2⟩0|Novice Collect…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|171|Novice Collector||f|USD|1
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

### 063-after-logout

Arguments: `GET /dashboard`

at status (303→404)

status:

```diff
expected 303, got 404
```

at header content-type, line 1, column 6, char 5: expected "text/⟨h⟩tml; charset=utf…", got "text/⟨p⟩lain; charset=ut…"

header content-type:

```diff
- text/html; charset=utf-8
+ text/plain; charset=utf-8
```

at header location (missing key)

header location:

```diff
- /auth
(missing)
```

at header set-cookie (missing key)

header set-cookie:

```diff
- session=[..]; Path=/; Expires=Thu, 01 Jan 1970 [..] GMT; Max-Age=0; Secure; SameSite=None
(missing)
```

at header vary (missing key)

header vary:

```diff
- Cookie
(missing)
```

at body, line 1, column 1, char 0: expected "⟨<⟩a href=\"/auth\">S…", got "⟨4⟩04 page not foun…"

body:

```diff
- <a href="/auth">See Other</a>.
- 
+ 404 page not found
```

at effects, line 3, column 31, char 88: expected "…example.test|t|1⟨7⟩1|Novice Collect…", got "…example.test|t|1⟨2⟩0|Novice Collect…"

effects:

```diff
  db
  users|admin@example.test|t|0|Novice Collector||f|USD|0
- users|harness@example.test|t|171|Novice Collector||f|USD|1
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
