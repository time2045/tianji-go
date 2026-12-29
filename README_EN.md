<div align="center">

# ✦ Tianji-Go · Starlight Observatory (观星阁)

**Neo-Chinese Dark-Gold Aesthetics × Zero-CGO Pure Go Calendar Engine × OpenAI-Compatible Streaming LLM**

[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Zero CGO](https://img.shields.io/badge/Build-Zero%20CGO%20Single%20Binary-D4AF37?style=flat-square)](./Dockerfile)
[![Storage](https://img.shields.io/badge/DB-SQLite%20%2F%20PostgreSQL-4169E1?style=flat-square)](./internal/store)
[![License](https://img.shields.io/badge/License-MITNC--1.1-B83226?style=flat-square)](./LICENSE)

[简体中文](./README.md) | **English**

</div>

---

> A full-stack Eastern astrology, numerology, and traditional culture web application crafted in a **Neo-Chinese Dark-Gold aesthetic**. Ships as a single zero-CGO Go binary with embedded web assets, responsive PC & mobile UX, **instant pure-algorithm calculation & poster rendering**, and **on-demand streaming AI interpretation**.

---

## ✦ Screenshots

<div align="center">
  <img src="./docs/screenshots/home.png" alt="Tianji-Go Home · BaZi & Profile Vault" width="88%" />
  <p><sub>Home View · BaZi Four Pillars with True Solar Time calibration, Smart Paste Parser & Cross-Module Profile Vault</sub></p>
</div>

<table>
  <tr>
    <td width="50%" align="center">
      <img src="./docs/screenshots/star-xiu.png" alt="28 Lunar Mansions Compatibility" />
      <sub><b>❂ 28 Lunar Mansions (星宿)</b> · Instant solo mansion & dual-person karmic compatibility</sub>
    </td>
    <td width="50%" align="center">
      <img src="./docs/screenshots/tarot.png" alt="3D Gold Rider-Waite Tarot" />
      <sub><b>☽ Rider-Waite Tarot</b> · 3D gold-foil card picking with undo/re-pick & Daily Single-Card mode</sub>
    </td>
  </tr>
</table>

---

## ✦ Feature Matrix

14 interactive modules cleanly organized under 4 top-level tabs:

| Category | Modules | Highlights |
| :--- | :--- | :--- |
| **✦ Astrology & Destiny** | **BaZi (Four Pillars)** | 1900–2100 Solar/Lunar calendar conversion, astronomical solar-term boundaries, True Solar Time calibration for 35 cities, unknown-hour 3-pillar fallback, Ten Gods, Shensha & DaYun cycles |
| | **12 Zodiac Signs** | Personality & horoscopes across Daily / Weekly / Monthly / Yearly periods, plus optional **BaZi × Zodiac East-West Fusion** |
| | **Name Numerology** | Five-Grid (五格) & Three-Talent (三才) scoring with gender/style options; auto-generates character refinement suggestions when score < 75 |
| | **28 Lunar Mansions** | Traditional Four Guardians (Azure Dragon, Black Tortoise, White Tiger, Vermilion Bird) + **27-Mansion Dual Compatibility** (荣亲 / 安坏 / 危成 / 友衰 / 业胎 / 命之星) |
| **❖ Compatibility** | **BaZi Synastry** | Day-Master harmony, Spouse Palace interactions, Five-Element complementarity, plus shareable invite links |
| | **Zodiac Match** | Auto-detect signs from birthdates, elemental chemistry scoring, plus shareable invite links |
| | **Name Match** | Instant compatibility score with Sweetness, Quarrel Index & Pampering meters + Random Historical Figure matching |
| **☾ Divination** | **Rider-Waite Tarot** | Interactive 3D card selection (click again to deselect), 3-Card Time Flow or Single Daily Guidance Card, custom timeframe |
| | **I-Ching (Meihua Yishu)** | Animated three-coin casting + **Number-Based Divination**, computing Main / Mutual / Changed hexagrams & Ti-Yong interactions |
| | **Number Numerology** | Phone / QQ / License Plate / Lucky Numbers via 81 Numerology, Eight-Star magnetic fields & HeTu elements, plus **2–4 Number Side-by-Side PK Comparison** & Five-Element preference matching |
| | **Dream Interpretation** | Traditional Duke of Zhou dream imagery blended with modern subconscious psychology & 5 waking-emotion tags |
| **✧ Rituals & Fun** | **Fortune Lots** | Animated shaking lot tube & mobile shake-to-draw support |
| | **Book of Answers** | Gold-foil page-flip animation, quick topic pills & optional AI deep reading |
| | **Daily Luck Blind Box** | Zero-input daily luck card & BGM; **7-day check-in streak unlocks a limited double-gold poster frame** |

### UX & Engineering Highlights
- **Cross-Module Profile Vault**: Save 1–3 frequently used profiles locally and autofill any module with a single click.
- **HD Vintage Poster & Long-Image Export**: Export 750×1280 dark-gold posters (with QR code & social caption) or full-length reading scrolls; `share-card.js` is lazy-loaded on demand to keep initial load fast.
- **Production-Ready Go Backend**:
  - **Primary/Fallback LLM Failover** (`LLM_FALLBACK_*`) + 30-min deterministic cache + **in-flight `singleflight` deduplication** to prevent duplicate billing;
  - **Mobile SSE Disconnect Recovery** (`/api/record/reply`) automatically fetches completed persisted readings if mobile browsers suspend background connections;
  - **Stateless HMAC-SHA256 Admin Auth** (survives cloud restarts) + brute-force IP lockout;
  - **Async micro-batched access logging**, multi-source IP geolocation, IP rate limiting, graceful shutdown, panic recovery & immutable `?v=` static asset caching;
  - **Built-in Admin Console (`/admin`)**: 7-day trend chart, AI success & user satisfaction metrics, batch delete, and formula-injection-safe CSV export.

---

## ✦ Architecture

```text
tianji-go/
├── cmd/server/                 # Entrypoint & graceful shutdown
├── internal/
│   ├── bazi/                   # Zero-dependency Go engines (calendar, BaZi, synastry, zodiac, tarot, I-Ching, numerology, mansions)
│   ├── prompt/                 # Modular structured prompt builders
│   ├── llm/                    # OpenAI-compatible SSE streaming client with automatic fallback
│   ├── store/                  # Dual storage engine: Pure-Go SQLite & PostgreSQL
│   └── server/                 # Modular HTTP server (server / handler_mingli / handler_fun / handler_admin / sse / cache / ratelimit / middleware)
├── fortune-teller-skill/       # Structured Eastern astrology & numerology reference knowledge base
├── web/                        # Embedded static frontend (index.html / admin.html / ui-widgets.js / app.js / lazy share-card.js)
├── scripts/check.ps1           # Release gate (go vet + go test + DOM ID audit + JS syntax check)
└── Dockerfile                  # Multi-stage minimal container image
```

---

## ✦ Quick Start

### 1. Configure Environment Variables

Copy `.env.example` to `.env` (all pure-algorithm calculations, scoring, and posters work out-of-the-box even without an LLM API key):

```env
PORT=1901
LLM_BASE_URL=https://api.deepseek.com/v1
LLM_API_KEY=sk-your-api-key
LLM_MODEL=deepseek-chat

# Optional fallback LLM
# LLM_FALLBACK_BASE_URL=
# LLM_FALLBACK_API_KEY=
# LLM_FALLBACK_MODEL=

# Storage: set DATABASE_URL for PostgreSQL; leave empty to use local SQLite
DB_PATH=data/fortune.db
# DATABASE_URL=postgres://user:pass@host/dbname?sslmode=require

ADMIN_USERNAME=admin
ADMIN_PASSWORD=your-strong-password
```

### 2. Run & Test Locally

```bash
# Start server
go run ./cmd/server

# Run backend tests
go test -v ./...

# Windows full release gate (go vet + go test + DOM ID check + JS syntax check)
powershell -ExecutionPolicy Bypass -File scripts/check.ps1
```

- Web App: `http://localhost:1901`
- Admin Panel: `http://localhost:1901/admin`

---

## ✦ Free Cloud Deployment

### Option 1: Render + Neon (Free Tier, Auto HTTPS)

Deploy directly with the included multi-stage [Dockerfile](./Dockerfile) on [Render](https://render.com) paired with a free Serverless PostgreSQL database on [Neon](https://neon.tech):

1. Create a **New Web Service** on Render pointing to **`time2045/tianji-go`** with Runtime set to **Docker**.
2. Set `PORT=1901`, `DATABASE_URL`, `LLM_*`, `ADMIN_USERNAME`, and `ADMIN_PASSWORD`.
3. Deploy — all records persist safely in PostgreSQL, and stateless HMAC admin sessions survive cold restarts.

### Option 2: Cloudflare Tunnel (Zero-Sleep Self-Hosting)

Run locally and expose `localhost:1901` over HTTPS with one command:

```bash
cloudflared tunnel --url http://localhost:1901
```

---

## ✦ License

This project is licensed under the **[MIT + No Capture License (MITNC-1.1)](./LICENSE)** (`SPDX-License-Identifier: LicenseRef-MITNC-1.1`). Please review the full [LICENSE](./LICENSE) file before using, modifying, or redistributing this work.

> **Disclaimer**: All astrology, numerology, and divination outputs are rooted in traditional culture and algorithmic entertainment, intended solely for self-reflection and cultural exploration.
