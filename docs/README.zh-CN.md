<p align="center"><a href="../README.md"><strong>English documentation</strong></a></p>

<p align="center">
  <img src="../imgs/logo.png" alt="Astrolabe 星盘面板 Logo" width="140" />
</p>

<h1 align="center">Astrolabe 星盘面板</h1>

<p align="center">
  现代液态玻璃风格的 <strong>NAS 主页</strong>、<strong>Homelab 监控看板</strong>、<strong>AI MCP 应用启动台</strong> 与 <strong>自由画布</strong>——单二进制轻量交付
</p>

<p align="center">
  液态玻璃 · 自适应 Bento 与磁吸画布 · 内置 MCP Server · 完整后台管理 · 宿主机 / Docker / Netdata 指标
</p>

<p align="center">
  <a href="https://github.com/ThingOfNull/astrolabe_panel/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/ThingOfNull/astrolabe_panel/ci.yml?label=ci&logo=github"></a>
  <a href="https://github.com/ThingOfNull/astrolabe_panel/releases"><img alt="Release" src="https://img.shields.io/github/v/release/ThingOfNull/astrolabe_panel?label=release&logo=github"></a>
  <a href="https://github.com/ThingOfNull/astrolabe_panel/stargazers"><img alt="Stars" src="https://img.shields.io/github/stars/ThingOfNull/astrolabe_panel?style=flat&logo=github"></a>
</p>

<p align="center">
  <img src="../imgs/demo.gif" alt="Astrolabe 星盘面板动态预览" width="94%" />
</p>
<p align="center"><sub><strong>动态预览</strong> — 壁纸烟熏液态玻璃 · 霜白晨光浅色 · 全局快捷启动（<code>Ctrl+K</code>）· 冰川青岚深色 · 画布编排后台 · 内置 MCP 接入中心</sub></p>

## 📸 界面截图

<table>
  <tr>
    <td align="center" width="50%">
      <img src="../imgs/index.png" alt="壁纸烟熏液态玻璃首页" width="100%" /><br/>
      <sub><strong>壁纸烟熏液态玻璃</strong> — Bento 顶部组件 + 弹性智能应用启动台</sub>
    </td>
    <td align="center" width="50%">
      <img src="../imgs/light.png" alt="霜白晨光浅色主题" width="100%" /><br/>
      <sub><strong>霜白晨光（浅色主题）</strong> — 清透冰晶液态玻璃，日间阅读舒适</sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <img src="../imgs/dark.png" alt="冰川青岚深色主题" width="100%" /><br/>
      <sub><strong>冰川青岚（无壁纸深色）</strong> — 克制细腻的 1px 高光烟熏玻璃质感</sub>
    </td>
    <td align="center" width="50%">
      <img src="../imgs/command.png" alt="全局快捷启动 Command Palette" width="100%" /><br/>
      <sub><strong>全局快捷启动（<code>Ctrl+K</code>）</strong> — 秒搜应用、IP 端口、后台入口与网页</sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <img src="../imgs/setting.png" alt="画布编排后台" width="100%" /><br/>
      <sub><strong>画布编排（<code>/admin/canvas</code>）</strong> — 所见即所得拖拽与磁吸网格工作台</sub>
    </td>
    <td align="center" width="50%">
      <img src="../imgs/mcp.png" alt="MCP 接入中心" width="100%" /><br/>
      <sub><strong>MCP 接入中心（<code>/admin/mcp</code>）</strong> — 让 AI 助手直接查内网 IP 并自动上架新应用</sub>
    </td>
  </tr>
</table>

**Astrolabe 星盘面板**是一款面向 NAS 与 Homelab 的高颜值现代导航与轻量监控面板：默认提供**液态玻璃（Liquid Glass）**自适应 Bento 首页与弹性智能应用启动台，同时保留所见即所得的**自由画布模式**；内置 **Host / Docker / Netdata** 实时遥测与极简在线状态指示、完整的 **`/admin` 后台管理控制台**，以及原生 **MCP Server**，让 AI 写完新服务后可直接推送上架到导航栏。

## 核心特性

- **液态玻璃双视图首页：** 默认采用 Bento 顶部仪表栏 + 弹性应用启动台（无上限容纳应用、分类药丸筛选、智能/分类/IP/状态多维排序、标准/紧凑密度切换、悬停指针跟随微光），并支持一键切换回像素级**自由画布**。
- **内置 MCP Server（`/mcp` 与 `/mcp/sse`）：** 原生双传输（Streamable HTTP + Legacy SSE）协议，内置 9 个工具（`list_apps`、`add_app`、`update_app`、`remove_app`、`get_network_inventory`、`get_dashboard_layout`、`organize_apps`、`probe_apps`、`search_icons`）与 3 个资源，支持可选 API Key 鉴权与浏览器 SSE 实时推送。
- **完整后台管理系统（`/admin`）：** 基于 **Naive UI** 打造，涵盖总览仪表台、画布编排工作室（撤销/重做、对齐、图层、属性）、服务与组件批量管理、数据源与指标树浏览、外观与主题实时预览、素材库管理、MCP 接入中心及系统备份迁移。
- **实时监控与极简在线状态：** 内置**宿主机**（CPU、内存、磁盘、网络）、**Docker** 与 **Netdata REST** 适配器；所有服务卡片以极简发光绿/红圆点实时呈现可达状态，告别冗余延迟数字干扰。
- **不止书签导航：** 聚合搜索胶囊、全局快捷启动（**`Ctrl+K`**）、翻页/数字时钟、天气组件（因 API 限制目前仅支持中国大陆城市）、Iconify 图标代理缓存与 JSON 一键导入导出。
- **极简轻量交付：** 前端静态资源打包进单个 **`astrolabe`** Go 二进制文件，SQLite 持久化，常态内存约 **30 MB 量级**，完美适配 NAS 与低功耗小主机。

## 🤖 MCP 接入示例

将 Antigravity、Cursor、Windsurf 或 Claude Code 接入星盘面板后，LLM 可随时查询当前 NAS 布局、所有应用与局域网 IP/端口占用，并在开发完新应用后自动携带图标、简介、分类与标签一键添加到导航栏：

```json
{
  "mcpServers": {
    "astrolabe": {
      "url": "http://localhost:8080/mcp"
    }
  }
}
```

前往后台 **`/admin/mcp`** 可配置可选的 Bearer / `X-API-Key` 密钥、一键复制各客户端配置或在线测试全部 MCP 工具。

## 快速开始

### Docker

```bash
docker compose up -d --build
# 浏览器访问 http://localhost:8080
```

容器内数据持久化目录一般为 `/data/.astrolabe_panel/`（由 compose 卷挂载）。

### 本地构建

环境要求：**Go 1.25+**、**Node 22**、**pnpm 10+**、**GNU make**。

```bash
make build     # vite 构建 + go 构建，生成 ./astrolabe
./astrolabe    # 默认监听 8080
```

### 前后端分离开发

```bash
make dev-back  # 后端 HTTP JSON-RPC + SSE + MCP，:8080
make dev-web   # Vite :5173，自动代理接口与 SSE 到后端
```

## 配置说明

配置文件查找顺序：

1. `--config /path/to/config.json`
2. 环境变量 `ASTROLABE_CONFIG`
3. 默认 `~/.astrolabe_panel/config.json`（Windows：`%USERPROFILE%\.astrolabe_panel\config.json`）

若文件不存在，首次启动会写入默认配置。

## 常用命令

```bash
make test            # go test ./...
make lint            # go vet + 前端 ESLint
cd web && pnpm test  # Vitest 前端单元测试
cd web && pnpm e2e   # Playwright 端到端测试
```

## 技术栈

**后端：** Go、Gin、GORM（SQLite）、Docker 客户端、gopsutil、HTTP JSON-RPC + SSE、原生 MCP Server。  
**前端：** Vue 3、TypeScript、Naive UI、Pinia、vue-i18n、ECharts、Tailwind CSS、Iconify。

## 🙏 致谢

感谢以下开源项目（及全体贡献者）：

- [Vue.js](https://github.com/vuejs/core) — 渐进式前端框架
- [Naive UI](https://github.com/tusen-ai/naive-ui) — 驱动后台管理系统的 Vue 3 组件库
- [Vite](https://github.com/vitejs/vite) — 构建与开发服务
- [Gin](https://github.com/gin-gonic/gin) — Go Web 框架
- [GORM](https://github.com/go-gorm/gorm) — SQLite 持久化 ORM
- [ECharts](https://github.com/apache/echarts) — 监控图表可视化
- [Tailwind CSS](https://github.com/tailwindlabs/tailwindcss) — 原子化样式工具集

## 许可证

MIT
