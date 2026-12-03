<p align="center"><a href="docs/README.zh-CN.md"><strong>简体中文 (Chinese documentation)</strong></a></p>

<p align="center">
  <img src="imgs/logo.png" alt="Astrolabe Panel logo" width="140" />
</p>

<h1 align="center">Astrolabe Panel</h1>

<p align="center">
  A modern Liquid Glass <strong>NAS homepage</strong>, <strong>homelab dashboard</strong>, <strong>AI-ready MCP app launcher</strong>, and <strong>monitoring canvas</strong>—all in one single binary.
</p>

<p align="center">
  Liquid Glass · Adaptive Bento &amp; Snap Canvas · Built-in MCP Server · Full Admin Console · Host / Docker / Netdata Metrics
</p>

<p align="center">
  <a href="https://github.com/ThingOfNull/astrolabe_panel/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/ThingOfNull/astrolabe_panel/ci.yml?label=ci&logo=github"></a>
  <a href="https://github.com/ThingOfNull/astrolabe_panel/releases"><img alt="Release" src="https://img.shields.io/github/v/release/ThingOfNull/astrolabe_panel?label=release&logo=github"></a>
  <a href="https://github.com/ThingOfNull/astrolabe_panel/stargazers"><img alt="Stars" src="https://img.shields.io/github/stars/ThingOfNull/astrolabe_panel?style=flat&logo=github"></a>
</p>

<p align="center">
  <img src="imgs/demo.gif" alt="Astrolabe Panel live preview" width="94%" />
</p>
<p align="center"><sub><strong>Live Overview</strong> — Wallpaper Smoked Liquid Glass · Crystal Daylight · Command Palette (<code>Ctrl+K</code>) · Glacier Dark · Canvas Studio · Built-in MCP Server</sub></p>

## 📸 Screenshots

<table>
  <tr>
    <td align="center" width="50%">
      <img src="imgs/index.png" alt="Wallpaper Smoked Liquid Glass" width="100%" /><br/>
      <sub><strong>Wallpaper Smoked Liquid Glass</strong> — Bento Hero + Elastic Smart App Launcher</sub>
    </td>
    <td align="center" width="50%">
      <img src="imgs/light.png" alt="Crystal Daylight Light Mode" width="100%" /><br/>
      <sub><strong>Crystal Daylight</strong> — Luminous Light Mode Liquid Glass</sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <img src="imgs/dark.png" alt="Glacier Teal Dark Studio" width="100%" /><br/>
      <sub><strong>Glacier Teal Dark</strong> — Restrained obsidian smoked glass without wallpaper</sub>
    </td>
    <td align="center" width="50%">
      <img src="imgs/command.png" alt="Command Palette" width="100%" /><br/>
      <sub><strong>Command Palette (<code>Ctrl+K</code>)</strong> — Instant search across apps, routes &amp; web</sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <img src="imgs/setting.png" alt="Admin Canvas Studio" width="100%" /><br/>
      <sub><strong>Canvas Studio (<code>/admin/canvas</code>)</strong> — WYSIWYG drag-and-drop snap grid editor</sub>
    </td>
    <td align="center" width="50%">
      <img src="imgs/mcp.png" alt="Built-in MCP Integration Center" width="100%" /><br/>
      <sub><strong>MCP Integration Center (<code>/admin/mcp</code>)</strong> — Let AI agents inspect IPs &amp; register apps live</sub>
    </td>
  </tr>
</table>

Astrolabe Panel is a **highly customizable**, lightweight homelab dashboard and AI-ready app launcher: enjoy a refined **Liquid Glass** Adaptive Bento homepage or switch to a **WYSIWYG snap-to-grid canvas**, monitor live **Host / Docker / Netdata** telemetry alongside minimal service status dots, manage everything from a dedicated **`/admin` console**, and connect coding agents via the **built-in MCP Server** so newly built apps land on your dashboard automatically via SSE.

## Core Features

- **Liquid Glass Dual-Mode Homepage:** Adaptive Bento Hero + Elastic Smart App Launcher (unlimited apps, category pills, smart/category/IP/status sorting, standard/compact density, hover specular highlights), with one-click toggle to the pixel-exact freeform **Canvas** mode.
- **Built-in MCP Server (`/mcp` & `/mcp/sse`):** Dual-transport Streamable HTTP + Legacy SSE server exposing 9 tools (`list_apps`, `add_app`, `update_app`, `remove_app`, `get_network_inventory`, `get_dashboard_layout`, `organize_apps`, `probe_apps`, `search_icons`), 3 resources, optional API key auth, and real-time SSE push to open browsers.
- **Dedicated Admin Console (`/admin`):** Powered by **Naive UI** with Overview dashboard, WYSIWYG Canvas Studio (undo/redo, alignment, layers, inspector), Services & Widgets Manager, Data Source & Metric Explorer, Appearance Studio with live preview, Assets Manager, MCP Integration Center, and System/Backup settings.
- **Live Telemetry & Probes:** Native **Host** (CPU, memory, disk, network), **Docker**, and **Netdata REST** adapters powering modern gauges, charts, status grids, plus non-intrusive online/offline status dots via SSE.
- **Beyond Bookmarks:** Aggregated spotlight search, global **Command Palette (`Ctrl+K`)**, flip/digital clock, weather (**mainland China API**), Iconify proxy/cache, and portable JSON config export/import.
- **Lightweight Single Binary:** Frontend is embedded into **one `astrolabe` Go binary** (~30 MB idle RAM) with SQLite persistence—ideal for NAS and low-power homelab nodes.

## 🤖 MCP Server Integration

Connect Antigravity, Cursor, Windsurf, or Claude Code directly to your Astrolabe Panel so LLMs can inspect your existing LAN IPs/ports and register newly deployed apps with icons, descriptions, categories, and tags in real time:

```json
{
  "mcpServers": {
    "astrolabe": {
      "url": "http://localhost:8080/mcp"
    }
  }
}
```

Open **`/admin/mcp`** to configure an optional Bearer / `X-API-Key` token, copy client snippets, or test MCP tools live.

## Quick Start

### Docker

```bash
docker compose up -d --build
# Open http://localhost:8080
```

Data is persisted in a compose-mounted volume under `/data/.astrolabe_panel/` inside the container.

### Build from Source

Requirements: **Go 1.25+**, **Node 22**, **pnpm 10+**, **GNU make**.

```bash
make build    # vite build + go build → ./astrolabe
./astrolabe   # listens on :8080 by default
```

### Split Dev Servers

```bash
make dev-back   # HTTP JSON-RPC + SSE + MCP on :8080
make dev-web    # Vite on :5173 (proxies API/SSE/MCP to backend)
```

## Configuration

Resolution order:

1. `--config /path/to/config.json`
2. Environment variable `ASTROLABE_CONFIG`
3. Default: `~/.astrolabe_panel/config.json` (Windows: `%USERPROFILE%\.astrolabe_panel\config.json`)

If the file is missing, defaults are written on first launch.

## Common Commands

```bash
make test            # go test ./...
make lint            # go vet + frontend ESLint
cd web && pnpm test  # Vitest unit tests
cd web && pnpm e2e   # Playwright E2E tests
```

## Tech Stack

**Backend:** Go, Gin, GORM (SQLite), Docker client, gopsutil, HTTP JSON-RPC + SSE, native MCP Server.  
**Frontend:** Vue 3, TypeScript, Naive UI, Pinia, vue-i18n, ECharts, Tailwind CSS, Iconify.

## 🙏 Acknowledgments

Astrolabe Panel stands on these open-source projects—thank you to their authors and maintainers:

- [Vue.js](https://github.com/vuejs/core) — Progressive JavaScript framework for the UI.
- [Naive UI](https://github.com/tusen-ai/naive-ui) — Vue 3 component library powering the admin console.
- [Vite](https://github.com/vitejs/vite) — Tooling and dev server for the frontend.
- [Gin](https://github.com/gin-gonic/gin) — HTTP web framework for Go.
- [GORM](https://github.com/go-gorm/gorm) — ORM for SQLite persistence.
- [ECharts](https://github.com/apache/echarts) — Charting for metric widgets.
- [Tailwind CSS](https://github.com/tailwindlabs/tailwindcss) — Utility-first styling.

## License

MIT
