# Daily Reader — plan

Self-hosted news and weather for a reMarkable 1, in the same spirit as `yomi-reader` / `yomi-rm`.

Two products share one server:

1. **Suspend dashboard** — a 1404×1872 weather / calendar / quote screen, refreshed at 06:00, 12:00 and 17:00. Visual target: [`docs/suspend-dashboard-reference.jpg`](docs/suspend-dashboard-reference.jpg).
2. **Daily Reader app** — a native e-ink homepage and reader: photo cards with title and synopsis, weather and sports strips, a 4×2 category bar, paginated front pages, then full articles. Visual target: [`docs/daily-reader-homepage-reference.jpg`](docs/daily-reader-homepage-reference.jpg).

The web app is the place to manage feeds, register tablets, watch update logs, and preview exactly what the tablet will show.

This document is the implementation plan. Device facts below were measured on the tablet currently reachable at USB `10.11.99.1` (Wi-Fi `10.0.0.96`).

---

## 1. What already exists

| Piece | Status |
|---|---|
| This repo (`news-reader`) | Empty except this plan, splash backups, and a local `.env` copied from yomi |
| `../yomi-reader` | Working Go server, web UI, Docker, `/eink` screen API |
| `yomi-rm` | Native rM1 client: framebuffer, touch, buttons, cache, Home-button launcher, Settings + GitHub self-update |
| Tablet | reMarkable 1.0, firmware **3.30.0.119**, kernel `5.4.70-v1.6.4-rm10x` |
| yomi on device | `yomi-rm` + launcher already installed under `/home/root/apps` |

Reuse the yomi patterns: Go + SQLite, no CGO, server-side e-ink rendering, static ARMv7 tablet binary, install on `/home` (rootfs is 95% full).

Suggested names:

- Repo / server: `news-reader`
- Tablet UI title: **Daily Reader** (matches the mockup)
- Tablet binary: `daily-rm` (parallel to `yomi-rm`)

---

## 2. Device investigation (validated)

### 2.1 Hardware and access

| Item | Result |
|---|---|
| Model | `reMarkable 1.0`, i.MX6 SoloLite, ARMv7 |
| RAM | ~477 MB, no swap |
| Display | 1404×1872, 16 bpp RGB565, stride 2816, virtual size 1408×3840 |
| Storage | `/` 228 MB (10 MB free); `/home` 6.5 GB (5.7 GB free) |
| SSH | USB `10.11.99.1` works with the password in `.env`. Key login is not set up yet. |
| Wi-Fi | Connected, internet works (`wget` of BBC RSS succeeded on the tablet) |
| Clock | Tablet timezone is **UTC**. User locale on device is `en_CA`. Dashboard times must use a configured local zone (`America/Toronto`). |
| Tools on device | BusyBox, `wget`, `systemd-inhibit`. No `curl`, no `rtcwake`. |

Install path stays `/home/root/apps`, same as yomi. Do not put binaries or caches on `/`.

### 2.2 Stock splash images

All stock screens are 1404×1872 PNG:

- `suspended.png` — “Paper tablet is sleeping”
- `poweroff.png`, `starting.png`, `rebooting.png`, `batteryempty.png`, `overheating.png`, `factory.png`, `remotewipe.png`

Backups already taken:

- PC: `backup/remarkable-splash/`
- Tablet: `/home/root/splash-backup/` (survives OS updates; `/usr` does not)

`/usr/share/remarkable/` is writable on this firmware. Prefer **not** to overwrite stock files.

### 2.3 Custom sleep screen

`xochitl` on 3.30.0.119 contains:

- `SleepScreenPath`
- `getSleepScreenPath` / `isCustomSleepScreenPath`
- default path `/usr/share/remarkable/suspended.png`
- a sleep-screen **carousel** (`showSleepScreenCarousel`)

Plan: store the dashboard at `/home/root/.local/share/daily-reader/suspended.png` and set

```ini
[General]
SleepScreenPath=/home/root/.local/share/daily-reader/suspended.png
```

in `/home/root/.config/remarkable/xochitl.conf`, then restart `xochitl` once. This keeps stock art intact and survives a rootfs rewrite.

**Still to confirm visually:** that `SleepScreenPath` actually replaces the sleep image on this rM1, and that the carousel does not cover it. Fallback: copy the PNG over `/usr/share/remarkable/suspended.png`. Restore is then a copy back from `splash-backup`.

xochitl re-reads the sleep image on each suspend, so later updates only need to replace the PNG and force a sleep-screen redraw (power-key tap pair, as in the rM2 wall-dashboard project).

### 2.4 Sleep behaviour (from today’s logs)

Observed cycle on this tablet:

1. Light-sleep timer fires (`LightSleepEnabled=false`, so it goes toward deep sleep).
2. Display state becomes DeepSleep; `suspended.png` is shown.
3. ~12 s later `sleepDelayTimer` fires: `Entering DeepSleep for ~33467813 ms` (~9.3 h, auto power-off window).
4. Kernel: `PM: suspend entry (deep)` — real suspend-to-RAM.
5. Wi-Fi drops (`wlan0` disconnect, reason `sleeping`).
6. On wake: `PM: suspend exit`, Wi-Fi scan, association, DHCP. On the test wake, Wi-Fi was fully up ~16 s after resume (`19:32:37` → `19:32:53`).
7. If the wake was not a user action, xochitl logs `Re-entering DeepSleep in 12000ms` (`handleUpkeepWakeup`).

Implications:

- The dashboard **cannot** run while the tablet is asleep. CPU and Wi-Fi are off. The e-ink image stays visible with no power.
- Any refresh must happen in a short awake window.
- After a timer wake, the refresh agent must take a `systemd-inhibit` sleep lock immediately, or xochitl will suspend again in ~12 s, before Wi-Fi is back.
- USB charging did **not** prevent `systemctl suspend` on this rM1 during the test.

### 2.5 RTC wake-up — **supported**

This was the open question. Result: **yes, on this tablet, from deep suspend.**

| Check | Result |
|---|---|
| RTC | `snvs_rtc` at `/sys/class/rtc/rtc0`, wakeup enabled |
| `wakealarm` | Present and writable. Empty while awake. |
| Write test | Wrote a future epoch, read it back, cleared it. |
| Suspend test | Armed `+40 s`, `systemctl suspend`. USB SSH dropped. Device resumed at the alarm second. |
| Timeline | Armed `19:31:57`, suspend `19:31:59`, resume `19:32:37` (alarm epoch `1797967957`). |
| After test | Alarm cleared, `xochitl` active, Wi-Fi back, ping to `1.1.1.1` OK. |

A 2024 r/RemarkableTablet report said rM1 RTC alarms wake from **shutdown** but not from **sleep**. That is **not** true for this firmware. Scheduled 06:00 / 12:00 / 17:00 wakes are realistic.

Caveats for the implementation:

- There is only one `wakealarm`. xochitl also uses RTC timers for sleep and auto power-off (`Entering DeepSleep for …`). The sleep hook must arm **the earlier** of “next dashboard slot” and “alarm already requested by the system”.
- Do not leave a stale alarm after a test or crash.
- Tablet clock is UTC; convert 06:00 local to epoch carefully across DST.
- After resume, wait for Wi-Fi (allow ~20–30 s, retry).
- If the server is down, keep the previous image and go back to sleep.

Battery: three wakes a day is cheap compared with a 30-minute wall dashboard. Expect a small extra drain from Wi-Fi reconnect + one full e-ink refresh. Measure after the first week.

### 2.6 Feeds and weather (host + tablet)

From the PC:

- BBC World RSS, Guardian World RSS, NYT World RSS: HTTP 200
- Open-Meteo forecast for Montréal: HTTP 200, no API key

BBC World RSS items have a short `<description>` and **no** `content:encoded`. The article page is ~400 KB of HTML. Full-article extraction is required for a clean reader.

From the tablet: `wget` fetched BBC RSS successfully.

---

## 3. Product

### 3.1 Suspend dashboard (glanceable)

Shown whenever the tablet sleeps. The layout follows the reference image: date header, current weather, morning/afternoon/evening, 5-day forecast, today/tomorrow agenda, a quote, and a status footer.

```
┌──────────────────────────────────────────┐
│ Tuesday                    [line art]    │
│ March 25, 2025                           │
│──────────────────────────────────────────│
│  ☀  4°C     │ Morning │ Afternoon │ Eve  │
│  Feels 2°C  │   2°C   │    6°C    │  3°C │
│  15 km/h NW │   20%   │    60%    │  30% │
│  40%  06:47 19:12                        │
│──────────────────────────────────────────│
│ Wed    Thu    Fri    Sat    Sun          │
│ 7/1    9/2    11/3   10/4   8/2          │
│──────────────────────────────────────────│
│ Today              │ Tomorrow            │
│ 10:00  Team sync   │ 09:00  Stand-up     │
│ 13:30  Review      │ 11:00  1:1          │
│──────────────────────────────────────────│
│     “Small, consistent steps…”           │
│──────────────────────────────────────────│
│ 🔋 82%   Last updated: 08:24    Wi-Fi    │
└──────────────────────────────────────────┘
```

Sections, top to bottom:

| Band | Content | Source |
|---|---|---|
| Header | Weekday, full date, decorative line art (mountains / trees) | Local clock + bundled illustration |
| Now | Icon, temperature, feels-like, wind speed + direction, humidity or precip chance, sunrise / sunset | Open-Meteo current + daily |
| Day parts | Morning / Afternoon / Evening: icon, temperature, precip chance | Open-Meteo hourly, bucketed in local time |
| 5-day | Next five days: weekday, icon, high / low, precip chance | Open-Meteo daily |
| Agenda | Today and Tomorrow, up to 3 events each: time + title | iCal URL(s) in settings; hide the band if no calendar is configured |
| Quote | One short line, rotated daily | Local quote list in settings |
| Footer | Battery %, last successful update time, Wi-Fi glyph from the last tablet report | Device status posted by the tablet |

The suspend screen stays a glanceable day board. News, the weather page, and sports live in the **Daily Reader** homepage. Headlines can still be added to suspend later as an optional band.

Rules for e-ink:

- Black line art and type on white / very light gray, matching the reference.
- Large type: weekday and temperature dominate; smallest text ≥ 24 px.
- Simple weather icons that stay readable in 16 gray levels. No photographs.
- Decorative header art is a static grayscale illustration, not a photo.
- Full refresh when the image changes.
- Footer always shows last update time so a stale screen is obvious.
- If weather or calendar fetch fails, keep the last good values and mark the footer; never blank the screen.

Schedule (local time, configurable): **06:00, 12:00, 17:00**. Morning / afternoon / evening buckets follow those slots. Also refresh when the user sleeps the tablet if the image is stale, and when USB/Wi-Fi is up and a new render is waiting.

The web preview must render this same layout at 1404×1872 so spacing, type size, and icon weight can be checked before it goes to the tablet.

### 3.2 Daily Reader app (interactive)

The app opens on a newspaper-style homepage, not a plain list. Target layout: [`docs/daily-reader-homepage-reference.jpg`](docs/daily-reader-homepage-reference.jpg).

```
┌─────────────────────────────────────────────┐
│ Daily Reader          Tue, Mar 25    82%    │
│ YOUR PERSONAL NEWS HUB   Last updated 08:24 │
│─────────────────────────────────────────────│
│ 4°C  Morning Afternoon Evening │ MTL vs TOR │
│      2°C     6°C       3°C     │ Tonight    │
│                                │ 19:00      │
│─────────────────────────────────────────────│
│ [hero photo]  SCIENCE                       │
│               A new era for space…          │
│               Short synopsis…               │
│               5 min read                    │
│─────────────────────────────────────────────│
│ [photo]        [photo]        [photo]       │
│ title+synopsis title+synopsis title+synopsis│
│            <    ● ○ ○ ○ ○    >              │
│─────────────────────────────────────────────│
│ Top Stories  Technology  Science  Gaming    │
│ Sports       World       Business More      │
└─────────────────────────────────────────────┘
```

#### Homepage

Top to bottom:

| Band | Content |
|---|---|
| Header | App name, date, battery, last successful refresh |
| Weather | Current temp + feels-like, then Morning / Afternoon / Evening. Tap opens the **Weather** page |
| Sports | One featured favorite-team card: opponent, day/time if upcoming, live or final score if a game is on or just finished. Hidden if no teams are selected. Tap opens **Sports** |
| Hero | One lead story: large grayscale photo, category, title, short synopsis, read time |
| Card row | Three more stories, each with photo, category, title, synopsis, read time |
| Pager | Previous / next and page dots. Turns the front page without leaving Home |
| Categories | Fixed **4×2** button grid at the bottom |

Front-page paging: page 1 is the hero + 3 cards. Later pages are a 2×2 or 3-column card grid of the next stories. Physical left/right buttons do the same as Previous / Next. The category bar stays put.

Each card needs:

- Lead image, converted to grayscale and cropped to the slot. If the article has no image, use a category placeholder.
- Title
- Short synopsis: RSS summary, or the first sentences of the extracted article, trimmed to 2 lines on cards and 3 on the hero
- Read time from word count
- Unread mark, subtle, so the homepage still looks like a paper

Tap a card to open the article reader. Tap a category button to open that section’s homepage (same card layout, filtered). **Top Stories** returns to the mixed front page. **More** lists extra categories that do not fit in the 4×2 grid.

Default 4×2 (editable in the web UI):

1. Top Stories
2. Technology
3. Science
4. Gaming
5. Sports
6. World
7. Business
8. More

Weather is a header section, not one of the eight buttons, so the grid stays categories.

#### Weather page

Opened from the homepage weather strip. Reuse the suspend-dashboard weather bands: now, day parts, 5-day, sunrise/sunset. Same location setting. No need for a second weather design.

#### Sports

In the web UI, pick favorite teams (league + team), for example NHL Montréal Canadiens.

Homepage behavior:

- Upcoming game today or tomorrow: show `Tonight 19:00` / `Tomorrow 19:00` and the opponent
- Game in progress: show live score
- Game finished today: show final score
- Several favorites: rotate the featured card, or show the soonest / live game first
- No game soon: hide the sports chip, or show the next game date

The Sports category page lists favorite teams with next game and last score, then sports articles from the Sports feeds.

Scores source: ESPN `site.api.espn.com` (no key). Probed from this PC: NHL scoreboard returned 11 games, and `teams/mtl/schedule` returned the Canadiens season. Fetch on the **server**, cache a few minutes, never from the tablet. ESPN’s site API is unofficial; isolate it behind a small `sports` package so it can be swapped later.

#### Article reader

- Category, title, synopsis, read time
- Lead image, grayscale
- Paginated body (no continuous scroll)
- Prev / next page, `n / N`
- Bookmark / settings
- Physical left/right turn pages; Home returns to the homepage or category page

Also:

- RSS and Atom, grouped by category
- Unread counters on category buttons if they fit; otherwise on the category page
- Full article extraction, ads/nav removed
- Offline cache of homepage JSON, card images, extracted articles, and rendered pages
- Adjustable font size, which changes article pagination
- Read/unread synced with the server
- Touch targets and physical buttons, same conventions as `yomi-rm`

E-ink notes:

- Photos are dithered grayscale; keep faces and high-contrast crops.
- Homepage is a composed screen, refreshed GC16 on page turns, with a full refresh every few pages.
- Server renders the homepage PNG (or the card images + a client composite). Prefer server-rendered full screens so the preview and the tablet match.

Power/sleep while the reader is open: follow yomi. Power button returns to `xochitl`; idle timeout exits the app so stock sleep still works.

#### Settings (same idea as yomi-rm)

A **Settings** button on the homepage header, and a first-run screen if the server URL or device token is missing. Same interaction model as `yomi-rm`: tap a row, type with the on-screen keyboard, left/right to move, Home to go back.

Rows:

| Row | Purpose |
|---|---|
| Server URL | LAN address of news-reader, e.g. `http://10.0.0.20:8099` |
| Pairing code | Enter the 6-digit code from the web UI; stores `device_id` + token |
| Font size | Small / medium / large; article pages reflow |
| Full refresh every | Ghost-clear interval, default 6 like yomi |
| Check for update | Ask GitHub for the latest stable release |
| Install & restart | Shown only when a newer build exists |
| Clear cache | Drop cached homepage/article screens |
| Exit | Return to the stock reMarkable interface |

**In-app updates**, copied from yomi-rm:

1. Tablet needs internet (GitHub).
2. **Check for update** compares the installed tag to the latest non-prerelease.
3. If newer, show the tag and **Install & restart**.
4. Download the release asset, verify GitHub’s SHA-256 digest, replace the binary, keep the previous file as `.previous`, restart with saved settings and reading position.
5. A `dev` build can still install the latest tagged release.

Release assets:

| Asset | Installed to |
|---|---|
| `daily-rm-linux-armv7` | `/home/root/apps/daily-rm` |
| `daily-suspend-linux-armv7` | `/home/root/apps/daily-suspend` |

One **Install & restart** updates both the reader and the suspend agent when both assets are in the release. The suspend agent has no UI, so Settings in `daily-rm` is the place to upgrade it. After replacing `/home/root/apps/daily-suspend`, the next sleep hook runs the new binary.

The sleep hook itself stays a tiny wrapper (`daily-suspend sleep-hook pre|post`). Logic lives in the binary, so a normal app update does not need to rewrite the hook. Changes to the hook file, launcher, or systemd units still need the manual SSH upgrade, same as yomi. First install of a build that contains the updater is also over SSH.

Config file: `/home/root/.config/daily-reader/config.json` (reader) plus the existing suspend config. Tokens stay on disk with mode `0600`.

### 3.3 Web app

Desktop UI, same family as yomi (simple SPA, no heavy frontend build required):

- Feeds: add/remove, category, enable, poll interval
- Articles: list, unread, hide, retry extraction
- Dashboard: weather location, calendar URLs, quote list, which bands to show
- Reader homepage: 4×2 category buttons, Top Stories mix, favorite sports teams
- Articles: lead image, synopsis, hide from homepage
- Schedule: 06:00 / 12:00 / 17:00
- **Preview**: HTML canvas/iframe at 1404×1872 for suspend screen, Daily Reader homepage (including pager and 4×2 bar), weather, sports, and article pages
- **Devices**: register a tablet, see last contact, last success, last failure, battery
- **Logs**: timeline of updates and failures, filterable by device and result
- Restore stock splash images

Auth: local username/password for the browser. Each tablet gets its own device token after registration. The token is sent as `Authorization: Bearer …` on `/suspend.png`, `/api/device/*`, and later `/eink`.

#### Device registration

A tablet is not trusted just because it can reach the LAN. Registration binds one physical device to one token.

Flow:

1. In the web UI, open **Devices → Register**. The server creates a pending device and shows a short-lived **pairing code** (6 digits, ~10 minutes) plus the server URL.
2. On first install, the tablet agent is given the server URL and that code (`daily-suspend pair 123456`, or a one-line installer prompt over SSH).
3. The agent `POST /api/device/pair` with `{code, name, model, firmware, agent_version}`.
4. The server returns `{device_id, token}`. The agent writes them to `/home/root/.config/daily-reader/suspend.json` with mode `0600`.
5. The web UI shows the device as **registered**, with first-seen time.

Also supported:

- Rename a device
- Revoke / unregister: token stops working immediately; logs stay
- Re-pair the same tablet after a wipe: new code, new token, same or new device row
- Several tablets later; v1 can ship with one registered rM1

Unauthenticated image downloads are rejected. Pairing codes are single-use.

#### Update and failure logs

Every refresh attempt is a logged event, including attempts that never reach the server (the tablet posts the failure as soon as it can; if it cannot reach the server, it keeps a local log and uploads it on the next successful contact).

The tablet reports at least:

| Field | Example |
|---|---|
| `device_id` | registered id |
| `at` | tablet UTC timestamp |
| `slot` | `06:00` / `12:00` / `17:00` / `manual` / `stale-on-sleep` |
| `result` | `success` / `unchanged` / `failed` |
| `stage` | `wake` / `wifi` / `download` / `write` / `redraw` / `sleep` |
| `error` | short reason, empty on success |
| `image_hash` | hash of the PNG applied |
| `battery` | 0–100 |
| `wifi` | `up` / `down` |
| `duration_ms` | wake-to-sleep window |
| `agent_version` | binary version |

Server-side events are logged too: render started, render failed, weather fetch failed, calendar fetch failed, pairing, revoke.

Web **Logs** page:

- Newest first
- Filter: device, success / failed, date
- One row per attempt: time, device, slot, result, stage, battery, error
- Device detail: last seen, last success, last failure, current image hash, battery
- Missed slot: if 06:00 / 12:00 / 17:00 passes and no success arrives within ~15 minutes, the server writes a `missed` event so a silent tablet is visible

Keep 90 days of device logs. Do not log tokens, pairing codes, Wi-Fi passwords, or calendar secret URLs.

---

## 4. Architecture

```
 RSS/Atom ──┐
 Open-Meteo ┼──► news-reader (Go, SQLite)
            │      ├─ poll + extract + cache
            │      ├─ weather + calendar + sports + quote
            │      ├─ render suspend PNG + article pages
            │      ├─ web UI + HTML preview
            │      ├─ device registry + update logs
            │      └─ /api  /eink  /suspend.png
            │
            │  LAN
            ▼
     reMarkable 1
       ├─ daily-rm          interactive reader (yomi-rm model)
       └─ daily-suspend     sleep hook + fetch agent
              wake → Wi-Fi → GET suspend.png → redraw → POST /api/device/report → sleep
```

Principle, copied from yomi: **the tablet displays; the server thinks.** The rM1 should not parse HTML or typeset articles.

### 4.1 Server (`news-reader`)

Go, SQLite (`modernc.org/sqlite`), static files for the SPA.

Suggested packages:

| Package | Role |
|---|---|
| `feeds` | RSS/Atom/JSON Feed via `gofeed`, ETag / Last-Modified |
| `extract` | Fetch article HTML, Readability (`go-readability` or `go-trafilatura`), image download |
| `weather` | Open-Meteo current, hourly, daily, sunrise/sunset |
| `calendar` | iCal fetch, today/tomorrow events |
| `sports` | Favorite teams, upcoming games, live/final scores |
| `render` | Suspend PNG, homepage screens, article pages at 1404×1872, grayscale |
| `store` | Feeds, items, read state, settings, devices, logs |
| `api` | JSON for web + tablet, pairing, device reports |
| `eink` | Pre-rendered screens, same idea as yomi `/eink` |

Poll on a timer (e.g. every 15–30 min) **on the server**. The tablet does not poll feeds.

Article pipeline:

1. Poll feed.
2. Insert new items by GUID/link.
3. If the feed body is short, fetch the URL and extract.
4. Keep sanitized HTML + plain text + lead image.
5. Paginate for the current font size when the tablet (or preview) asks.

Failed extractions stay readable as title + summary, with a retry in the web UI.

Weather: Open-Meteo, location from settings (lat/lon or city → geocoding API). Need current conditions, hourly for morning/afternoon/evening, daily for the 5-day row, plus sunrise and sunset. Cache 30–60 min. Attribution can sit in the web UI; the e-ink footer stays battery / last update / Wi-Fi as in the reference.

Calendar: one or more iCal URLs (Google Calendar secret address works). Parse events in the configured timezone. Show at most three events per day; extra events collapse to “+N more”. Recurring events must expand for today and tomorrow. Cache 15–30 min.

Quotes: a small editable list. Pick one per local date so the 06:00 / 12:00 / 17:00 screens share the same line.

Rendering options, in order:

1. **Go image/font** (yomi already draws UI with `golang.org/x/image`). Best fit for this repo, no Chromium.
2. Headless Chromium HTML→PNG if layout work in Go becomes too slow.

Start with (1). The HTML preview can still use CSS at 1404×1872 so layout can be tuned in the browser; the server renderer must match that preview closely.

### 4.2 Tablet reader (`daily-rm`)

Copy the proven yomi-rm split:

- `fb` — mmap `/dev/fb0`, MXCFB refresh
- `input` — gpio-keys + `cyttsp5_mt`
- `api` — HTTP to news-reader
- `cache` — lists, articles, page images
- `ui` — homepage → category page → weather / sports → article reader → settings
- launcher — long Home press, same coexistence rules as yomi
- `config` + on-screen keyboard Settings, including pairing
- `update` — GitHub release check, SHA-256 verify, replace `daily-rm` and `daily-suspend`, keep `.previous`

Screens from the server:

| Route | Purpose |
|---|---|
| `GET /eink/home?page=` | homepage model: weather, sports chip, hero, cards, page count |
| `GET /eink/home/screen?page=` | full 1404×1872 homepage PNG |
| `GET /eink/category/{id}?page=` | same card layout for one category |
| `GET /eink/weather/screen` | weather page PNG |
| `GET /eink/sports` | favorite teams, next games, scores |
| `GET /eink/articles/{id}/pages?font=` | page count |
| `GET /eink/articles/{id}/pages/{n}?font=` | PNG/JPEG page |
| `PUT /eink/articles/{id}/read` | read/unread + last page |

Homepage and article pages are **server bitmaps**, same idea as yomi. The tablet caches the PNG for each home/category page and shows it. JSON is still useful for hit-testing which card was tapped.

The HTML preview uses the same homepage model so card crop, synopsis length, and the 4×2 bar can be tuned before a device build.

Cross-compile like yomi:

```text
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0
```

### 4.3 Suspend agent (`daily-suspend`)

Small static binary + systemd units on the tablet. No feed parsing.

Files:

```text
/home/root/apps/daily-suspend
/home/root/.config/daily-reader/suspend.json
/home/root/.local/share/daily-reader/suspended.png
/lib/systemd/system-sleep/daily-suspend     # or /usr/lib/systemd/system-sleep/
```

Config: server URL, `device_id`, token, timezone, slots `06:00,12:00,17:00`. Created by pairing; never commit this file.

On every suspend (`system-sleep` hook, `pre`):

1. Read current `wakealarm` if xochitl already set one.
2. Compute next local slot.
3. Write the earlier alarm.

On resume (`post`):

1. If wake looks like a timer/upkeep wake (or next slot is due):
2. `systemd-inhibit --what=sleep` immediately.
3. Wait for Wi-Fi.
4. `GET /suspend.png` with the device token (If-None-Match / hash).
5. Write PNG atomically, ask xochitl to redraw the sleep screen.
6. `POST /api/device/report` with result, stage, battery, Wi-Fi, hash, duration. If the POST fails, append the same record to a local spool and upload it next time.
7. Drop the inhibitor; let xochitl sleep again.

If any stage fails, keep the previous PNG, report `failed` with the stage and a short error, then sleep.

Also run a refresh when the tablet is already awake and the image is stale (user-visible sleep, USB debug).

Redraw method, in order:

1. If `SleepScreenPath` works: replace the PNG, then simulate power wake+sleep so xochitl redraws.
2. Else overwrite `/usr/share/remarkable/suspended.png`.

Never force `systemctl suspend` while xochitl’s own RTC sleep is pending (rM2 dashboard notes a wake loop). Let xochitl sleep; only fall back to forced suspend if it stays awake > 2 min.

Install must:

- Backup splash images (already done).
- Keep an uninstall that restores `SleepScreenPath` / stock PNG, removes the hook, clears our alarm.

rM1 is frozen at 3.30, so a rootfs update is unlikely, but the hook still lives on `/` and must be reinstalled if the firmware is ever rewritten.

### 4.4 Preview app

`/preview` on the server, also usable as a static HTML page during layout work:

- Device frame 1404×1872, zoom 50% / 100%
- Tabs: Suspend / Home / Weather / Sports / Article
- Suspend tab matches [`docs/suspend-dashboard-reference.jpg`](docs/suspend-dashboard-reference.jpg)
- Home tab matches [`docs/daily-reader-homepage-reference.jpg`](docs/daily-reader-homepage-reference.jpg), including Previous / Next
- Live data from the same render pipeline, or HTML that matches it
- Font-size slider that changes article pagination
- Header battery and last-updated time use the selected device’s last report
- “Push to tablet” later (optional; suspend agent already pulls)

The homepage reference is the reader target: photo cards, synopsis, weather and sports strips, 4×2 category buttons. The suspend tab follows the weather-dashboard reference.

---

## 5. Data model (first cut)

```text
categories(id, name, sort)
feeds(id, category_id, title, url, enabled, etag, last_modified, last_poll, last_error)
articles(id, feed_id, guid, url, title, author, published_at,
         summary, synopsis, content_html, content_text, image_path,
         extract_status, word_count, homepage_hide)
teams(id, league, espn_id, name, abbrev, sort)
games(id, team_id, opponent, start_at, status, team_score, opp_score, fetched_at)
article_state(article_id, unread, starred, last_page, updated_at)
settings(weather_lat, weather_lon, weather_label, timezone, suspend_slots,
         calendar_urls, quotes, dashboard_bands, font_size,
         home_categories, favorite_team_ids)
renders(kind, key, path, hash, created_at)   # suspend + homepage + article pages
devices(id, name, model, firmware, agent_version, token_hash,
        paired_at, last_seen_at, last_success_at, last_failure_at,
        last_battery, last_wifi, last_image_hash, revoked_at)
pair_codes(code_hash, device_id, expires_at, used_at)
device_log(id, device_id, at, received_at, slot, result, stage,
           error, image_hash, battery, wifi, duration_ms, detail)
```

Retention: keep articles 14–30 days unless starred. Cap extracted HTML and images on disk.

---

## 6. Backup and restore

Already done:

- Downloaded stock PNGs to `backup/remarkable-splash/`
- Copied the same files to `/home/root/splash-backup/` on the tablet

Restore stock sleep screen:

```sh
# if using SleepScreenPath: remove that key, restart xochitl
# if suspended.png was replaced:
cp /home/root/splash-backup/suspended.png /usr/share/remarkable/suspended.png
systemctl restart xochitl
```

Keep the PC copies even if the tablet is wiped. Do not commit `.env`. SSH keys can replace the password later.

---

## 7. Implementation phases

### Phase 0 — repo skeleton

- Go module, `README`, `.gitignore` (`.env`, data, caches)
- Config from env, SQLite, healthz
- Copy yomi Docker/Synology habits if this will run next to yomi (`PORT` e.g. `8099`)

### Phase 1 — server content

- Add feeds by URL, detect RSS/Atom
- Poller, categories, unread
- Article fetch + extract + cache
- Open-Meteo weather, including hourly and 5-day fields needed by the suspend layout
- iCal today/tomorrow, quote list
- Lead image + synopsis extraction for homepage cards
- Sports fetch for favorite teams (ESPN, server-side)
- Web UI: feeds, articles, settings, dashboard options, favorite teams, 4×2 categories
- Device registry: pairing code, token, revoke
- Tests with recorded BBC/Guardian fixtures

### Phase 2 — preview + suspend image

- HTML preview at 1404×1872 matching the weather-dashboard reference
- Server render of `suspended.png` (Go): header, weather, 5-day, agenda, quote, footer
- Visual check of `SleepScreenPath` on the tablet
- Manual “push current dashboard to sleep screen” over SSH
- Confirm restore from backup

### Phase 3 — scheduled suspend updates

- `daily-suspend` binary, pairing, config, sleep hook
- RTC arming that preserves xochitl’s alarm
- Inhibit, Wi-Fi wait, download, redraw, report, sleep
- Device pages and logs in the web UI, including missed-slot detection
- Overnight test: leave tablet unplugged, confirm a short alarm first, then a real 06:00 cycle
- Battery note after several days

### Phase 4 — Daily Reader on the tablet

- `/eink` homepage, category, weather, sports, and article routes
- HTML + PNG preview of the homepage, including pager and 4×2 buttons
- `daily-rm` UI: home → category → weather/sports → reader → settings
- Settings screen like yomi-rm: server URL, pairing code, font size, **Check for update**, **Install & restart**
- GitHub release assets for `daily-rm` and `daily-suspend`, digest check, `.previous` rollback file
- Card images, synopses, offline cache, font size, read sync
- Favorite-team chip: upcoming time or score
- Launcher next to yomi (separate long-press? or a document shortcut). Decide before install so the two apps do not fight over Home.
- Host stub that writes PNG frames, same as `yomi-rm`

### Phase 5 — later

- Optional news headlines band on the suspend screen
- Extra dashboard modules (transit, comics)
- Multiple registered tablets
- Tailscale, as in yomi phase 2
- Starred / saved articles
- Per-feed extract rules
- Optional French UI (`en_CA` device, user writes in French)

Do **not** start with the native reader. The suspend dashboard is the unique daily habit, and RTC wake is now proven. The reader reuses yomi-rm once the server can paginate articles.

---

## 8. Coexistence with yomi-rm

Both apps stop `xochitl` and draw to `/dev/fb0`. Only one can run.

- Separate binaries, configs, caches, systemd units
- Shared launcher policy: e.g. long Home still toggles the last reader, or two notebook shortcuts in My Files
- Suspend dashboard is independent: it only changes the sleep image, and must not run while `daily-rm` or `yomi-rm` owns the framebuffer
- Sleep hook should no-op if a reader service is active

yomi currently exits on power and lets stock sleep happen. Keep that.

---

## 9. Risks

| Risk | Mitigation |
|---|---|
| `SleepScreenPath` ignored on this firmware | Binary has the key; still do a visual test. Fallback overwrite `suspended.png`. |
| Sleep carousel covers the dashboard | Disable carousel in settings if needed; document it. |
| xochitl re-sleeps in 12 s | Inhibit immediately on resume; wait for Wi-Fi with retries. |
| Alarm clash with auto power-off | Always arm `min(our slot, existing alarm)`. |
| Wi-Fi slow or down | Keep last image; tablet reports `failed` at `wifi` or spools the log until the next contact. |
| Server PC asleep at 06:00 | Server must be on (NAS/Synology is the right host). Tablet keeps yesterday’s image and the missed-slot detector flags the gap. |
| Stolen or copied token | Per-device token, revoke in the UI, pairing codes expire and are single-use. |
| Calendar URL leaks | Store it as a secret setting; never write it to device logs. |
| Extraction fails on paywalled sites | Keep summary; mark feed; allow “RSS only”. |
| Article has no lead image | Category placeholder so the card grid stays even. |
| ESPN site API changes | Sports package is isolated; homepage hides the chip if the fetch fails. |
| Photos look muddy on e-ink | Grayscale + contrast + dither; preview against a tablet screenshot. |
| Rootfs 10 MB free | Everything on `/home`. |
| Two home-button apps | Explicit launcher design before Phase 4. |
| Secrets in `xochitl.conf` / `.env` | Never commit; never log tokens. |

---

## 10. Test list

Done during planning:

- [x] SSH over USB
- [x] Model, firmware, framebuffer geometry, disk layout
- [x] Stock splash download + on-device backup
- [x] `wakealarm` writable
- [x] RTC wake from deep suspend (~40 s)
- [x] Wi-Fi returns after suspend
- [x] Tablet can `wget` a public RSS feed
- [x] Sample feeds + Open-Meteo reachable from the PC
- [x] BBC RSS needs full-page extraction

Still to do in implementation:

- [ ] Visual `SleepScreenPath` + carousel check
- [ ] Unplugged RTC wake (USB was connected during the 40 s test)
- [ ] Timer wake → inhibit → fetch → redraw → sleep, twice in a row
- [ ] Alarm coexistence with xochitl auto power-off
- [ ] Extraction quality on the user’s real feeds
- [ ] Preview vs on-device screenshot comparison
- [ ] Homepage cards show image, title, synopsis; Previous / Next changes the front page
- [ ] 4×2 category buttons open the matching section
- [ ] Favorite team shows upcoming time or score; chip hides when sports fetch fails
- [ ] ESPN NHL scoreboard still reachable from the server
- [ ] yomi-rm still launches after daily-reader install
- [ ] Pairing code registers the tablet; revoked token cannot download `suspend.png`
- [ ] Successful refresh appears in Logs with battery and hash
- [ ] Forced failure (server stopped) appears as `failed`, then `missed` if the slot is skipped
- [ ] Offline failure is uploaded on the next successful contact
- [ ] Settings opens from the homepage; pairing code stores a working token
- [ ] Check for update finds a newer GitHub release; Install & restart replaces both tablet binaries and keeps `.previous`

Unplugged RTC test: arm a 2–3 minute alarm, unplug USB, confirm the sleep image stays and the tablet wakes without a button press.

---

## 11. Default settings

```text
TZ=America/Toronto
PORT=8099
SUSPEND_SLOTS=06:00,12:00,17:00
WEATHER_LAT=45.50
WEATHER_LON=-73.57
WEATHER_LABEL=Montréal
FONT_SIZE=medium
ARTICLE_RETENTION_DAYS=21
DEVICE_LOG_RETENTION_DAYS=90
PAIR_CODE_TTL_MINUTES=10
```

Change location before the first real dashboard. Montréal is only a placeholder from the weather probe.

Seed feeds (examples, not installed yet): BBC World, a Canadian source the user actually reads, one tech feed.

---

## 12. Open choices

These do not block Phase 0–1:

1. Confirm city / weather location.
2. First feeds and the eight homepage categories.
3. Favorite sports teams (Canadiens as the default candidate).
4. Launcher: long Home vs notebook shortcut, and how that sits next to Yomi.
5. Calendar: which iCal URL to use, or leave the agenda band hidden at first.
6. Header art: keep the mountain/tree line drawing, or swap in a personal illustration.
7. Host: this Windows PC vs Synology Docker like yomi.

---

## 13. References

- Sibling project: `../yomi-reader`, especially `yomi-rm/DESIGN.md`
- Custom screens: https://remarkable.guide/guide/config/screens.html
- rM2 scheduled dashboard (RTC + sleep hook pattern): https://github.com/zandaulion/remarkable-wall-dashboard
- Suspend-screen news (Wi-Fi only, no RTC): https://github.com/Evidlo/remarkable_news
- Suspend visual target: [`docs/suspend-dashboard-reference.jpg`](docs/suspend-dashboard-reference.jpg)
- Daily Reader homepage target: [`docs/daily-reader-homepage-reference.jpg`](docs/daily-reader-homepage-reference.jpg)
- ESPN NHL scoreboard (unofficial): `https://site.api.espn.com/apis/site/v2/sports/hockey/nhl/scoreboard`
- Open-Meteo: https://open-meteo.com/
- gofeed: https://github.com/mmcdole/gofeed
