# IsLLMAlive

监测各LLM API提供商状态的轻量级托盘应用。
Lightweight system tray monitor for LLM API status.

Languages: [English](#english) | [中文](#中文)

## 中文

IsLLMAlive 是一个轻量级 Go 桌面托盘应用，在后台监控 LLM 服务商的 API 可用性。它常驻一个托盘图标，按已启用监控项中的最差状态变色，并在服务进入或恢复异常状态时发送系统通知。

适合低干扰地关注 OpenAI、Claude、Google AI、DeepSeek、Z.ai 及其他兼容状态端点，省去常开多个状态页的麻烦。

### 免责声明
1. 此工具（除 PRD 外）**完全通过 vibe coding 生成**，使用 GPT-5.5@Codex 架构和编程；使用 Gemini-3.1-pro、Gemini-4-Neon@Agy(VSCode) 规划和编程。
2. 开发者（人类一方）正在个人使用这款工具。
3. 这款工具的开发者（人类和 LLM）**不对任何使用这款工具造成的后果负责**。

**请根据以上声明和你的判断自己决定是否使用这款工具。**

[MIT 许可](LICENSE)。

用户指南使用 Gemini-3.1-pro 与 GPT-5.5 (xhigh) 编写。

### 功能

- Windows、macOS、Linux 原生系统托盘应用。
- 并发轮询已启用的 monitor。
- 使用 `config.json` 作为设置入口，保存后自动热重载。
- 托盘悬浮提示和右键菜单展示各 monitor 状态。
- 仅在有意义的状态跨级变化时发送系统原生通知。
- 支持从托盘菜单生成并打开 `diagnostics.txt`，方便排查异常。

### 安装

从 [GitHub Releases 下载预编译版本](../../releases)，或使用 Go 1.27.5 从源码构建。

Linux 构建需要 GTK 和 AppIndicator 头文件：

```bash
sudo apt-get update && sudo apt-get install -y pkg-config libgtk-3-dev libayatana-appindicator3-dev
```

Windows 构建（Git Bash，`GOFIPS140=v1.0.0` 可避免 Go 1.27 标准库额外的 32 MiB 静态段开销）：

```bash
GOFIPS140=v1.0.0 CGO_ENABLED=0 go build -trimpath -mod=readonly -ldflags "-s -w -H=windowsgui" -o isllmalive.exe ./cmd/isllmalive
```

Linux 或 macOS 构建：

```bash
GOFIPS140=v1.0.0 go build -trimpath -mod=readonly -ldflags "-s -w" -o isllmalive ./cmd/isllmalive
```

### 运行

直接启动构建好的可执行文件（例如 `.\isllmalive.exe`）。首次运行时会在可执行文件同级目录生成默认 `config.json`；后续启动直接读取现有文件（如需恢复或获取新增的默认 monitor，可手动编辑或删除 `config.json` 后重新生成）。

程序默认设置 `GOGC=25` 以降低常驻内存；如需调整，可在启动前设置 `GOGC` 环境变量覆盖。

### 托盘状态

托盘图标取所有已启用 monitor 中的最差状态。除图标颜色外，右键菜单和悬浮提示也会同步显示文字状态。

| 托盘信号 | Provider Status | 含义 |
| --- | --- | --- |
| 绿色 | `Normal` | 至少一个已启用 monitor 正常，且无 `Degraded` 或 `Outage`。 |
| 黄色 | `Degraded` | 至少一个已启用 monitor 出现性能下降或局部故障。 |
| 红色 | `Outage` | 至少一个已启用 monitor 出现重大故障或维护中断。 |
| 灰色 | `Unknown` | 所有已启用 monitor 都未能获取状态（例如断网）。 |

悬浮提示仅列出需要关注的项：`Degraded`、`Outage` 或 `Unknown`。

### 配置

`config.json` 包含全局配置和 `monitors` 数组。

| 字段 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `language` | String | `"en-US"` | 界面语言，支持 `"en-US"` 和 `"zh-CN"`。 |
| `refresh_interval_minutes` | Int | `10` | 轮询间隔（分钟）。 |
| `global_notify_on` | Bool | `true` | 全局桌面通知开关，也可在托盘菜单中切换。 |

每个 monitor 支持以下字段：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `type` | String | 是 | Provider 类型：`statuspage`、`openai`、`google`、`deepseek` 或 `apiget`。 |
| `name` | String | 是 | 托盘菜单和通知中显示的名称。 |
| `enabled` | Bool | 是 | 设为 `false` 可暂停此 monitor。 |
| `notify_on` | Bool | 是 | 单个 monitor 的通知开关。 |
| `endpoint` | String | 按 provider 而定 | 状态端点：`statuspage` 填状态页根地址；`deepseek` 填 RSS feed；`apiget` 填 API 探测地址或 host。 |
| `status_page` | String | 否 | 从托盘菜单点击打开的人类可读状态页地址。 |
| `components` | String 数组 | 否 | 要监控的组件名列表（聚合取最严重已知异常；若无已知异常但含 `Unknown` 则整体为 `Unknown`）。省略或设为 `["none"]` 表示监控页面整体状态。 |
| `component` | String | 否 | 旧版单组件兼容字段，仅在 `components` 为空时生效。 |

```json
"components": ["API Service", "Web Chat Service"]
```

在右键菜单中悬浮某个 monitor 时，会展开其状态为 `Degraded`、`Outage` 或 `Unknown` 的组件及详情。

默认 monitor 包括 OpenAI、Claude、Google AI、DeepSeek 和 Z.ai，统一使用 `components` 字段：DeepSeek 默认监控 `API Service` 和 `Web Chat Service`，其余支持组件筛选的默认项为 `["none"]`（页面级）。

### 支持的组件

组件过滤适用于 `statuspage`、`openai`、`google` 和 `deepseek`（`apiget` 直接探测目标端点 HTTP 状态）。

| Provider | 组件 |
| --- | --- |
| OpenAI (`openai`) | 见下方按官方状态页分组的推荐配置值。 |
| Anthropic (`statuspage`) | `claude.ai`, `Claude Console (platform.claude.com)`, `Claude API (api.anthropic.com)`, `Claude Code`, `Claude Cowork`, `Claude for Government`, `Claude Platform on AWS`, `Claude in Microsoft Foundry`, `Claude Models on Google Cloud (Anthropic managed)`, `Claude on Cloud Platforms` |
| Google (`google`) | `api`, `multimodal live api`, `google ai studio`；各组件及页面级均支持 `(Paid Tier)` / `(Free Tier)` 分层（如 `API (Paid Tier)`、`paid api`、`free api`、`paid`、`free`）。 |
| DeepSeek (`deepseek`) | `Pro API`, `Flash API`, `Web Chat Service`；`API Service` 聚合全部 API。 |
| Kimi (`statuspage`) | `Kimi`, `Website`, `Open API`, `API Service`, `Open Platform Portal`, `SaaS`, `Sign In / Sign Up`, `File uploads`, `Search`, `Model`, `Vision Model`, `Thinking Model`, `Text Model`, `Research Model`, `K2 Model`, `Agentic Model` |
| Minimax (`statuspage`) | `Large Language Models (LLM)`, `Text-to-Speech`, `Video Generation`, `Music Generation` |

#### OpenAI 组件

唯一组件直接填写组件名即可；重名的两个 `Login` 推荐写作 `APIs/Login` 或 `ChatGPT/Login`（未限定的 `Login` 会聚合两者的最差状态）。`Codex/Codex API` 等限定写法同样支持，推荐简写为 `Codex API`。

| 官方分组 | `components` 推荐配置值 |
| --- | --- |
| APIs | `Chat Completions`, `Responses`, `Agents`, `Decisions`, `Fine-tuning`, `Embeddings`, `Images`, `Batch`, `Audio`, `Moderations`, `Realtime`, `Files`, `APIs/Login`, `Live` |
| ChatGPT | `Conversations`, `ChatGPT/Login`, `ChatGPT Work`, `Codex in ChatGPT Desktop`, `Compliance API`, `Search`, `File uploads`, `Voice mode`, `Image Generation`, `Deep Research`, `Agent`, `Dots`, `Space`, `Sites`, `Plugins` |
| Codex | `Codex on Web`, `Codex API`, `CLI`, `VS Code extension` |
| FedRAMP | `FedRAMP` |
| Ads Platform | `Ads Manager`, `Ads API` |

以上列表核对自 [OpenAI 官方状态代理 JSON](https://status.openai.com/proxy/status.openai.com)（2026-12-31，共 5 个分组、36 个组件）。匹配时按组件名或 `分组/组件` 精确匹配（忽略大小写与两端空白），并将 `summary.components` 与 `summary.affected_components` 关联；未在列表中的名称返回 `Unknown`。

#### Google 组件及返回字段

`google` provider 读取 [Google AI Studio 状态页](https://aistudio.google.com/status) 使用的 `MakerSuiteService/ListIncidentsHistory` 接口，同时支持组件筛选和 Paid (`CRITICAL`) / Free (`SHEDDABLE`) 流量层级筛选。

| `components` 配置值 | 监控范围 |
| --- | --- |
| `none`（或省略） | 页面级全部组件、全部层级（`ALL`） |
| `api` / `multimodal live api` / `google ai studio` | 对应组件（ID `1/2/3`）的全部层级 |
| `paid` / `free` | 页面级全部组件的付费层（`CRITICAL`）/ 免费层（`SHEDDABLE`） |
| `<组件> (Paid Tier)` / `<组件> (Free Tier)` | 指定组件的付费层 / 免费层（如 `API (Paid Tier)`、`Google AI Studio (Free Tier)`） |
| `paid <组件>` / `free <组件>` | 简写别名（如 `paid api`、`free api`、`paid multimodal live api`） |

同时接受 `paid tier`、`billed`、`billed tier`、`billed / paid tier (critical)`、`free tier`、`free tier (sheddable)` 等完整别名（忽略大小写与多余空白）。

接口返回位置数组：`raw[0][0]` 为事件列表，每条事件的 `[1]` 为标题、`[2]` 为严重度（`1`=`Degraded`，`2`=`Outage`）、`[3]` 为状态更新数组（状态码 `1..5`，最后一条 `[0]==4` 表示已解决）、`[5]` 为受影响组件 ID 数组（`1`=API，`2`=Multimodal Live API，`3`=Google AI Studio）、`[6]` 为受影响层级数组（`0`=Unspecified，`1`=All Tiers，`2`=Paid/CRITICAL，`3`=Free/SHEDDABLE）。`[6]` 缺失、为空或包含 `0`/`1` 时同时适用于付费与免费层级；仅含 `[2]` 或 `[3]` 时仅影响对应层级，并在状态消息后附加 `[Paid Tier Only]` 或 `[Free Tier Only]`。无法识别的枚举值会保留已确认的活动故障，并报告 `Unknown` 与诊断信息。

### DeepSeek 说明

`deepseek` provider 优先读取 `https://status.deepseek.com/feed.rss`。标准 Go HTTP 客户端被断连时，会自动以 Chrome-like uTLS 指纹重试。RSS 不可用时，聚合 API 与网页组件会回退到直接 HTTP 探测：

| 组件 | fallback 探测地址 |
| --- | --- |
| `API Service` | `https://api.deepseek.com/v1/models` |
| `Web Chat Service` | `https://chat.deepseek.com` |

直接 HTTP 探测可返回 `Normal`、`Outage` 或 `Unknown`；RSS 仍是首选数据源。

要分别监控三类服务，可在配置中写入：

```json
"components": ["Pro API", "Flash API", "Web Chat Service"]
```

解析会读取 RSS 事件中 `Affected components` 的服务角色词（`Pro`、`Flash` 以及 `Chat Service` / `Chatservice` / 中文对话标签），自动将同一家族下的不同模型版本归到同一角色，并保留 `API Service` 作为全部 API 的聚合视图。部分中断（`Partially Unavailable`、`partial outage`、`部分中断`）映射为 `Degraded`，完全不可用映射为 `Outage`，`monitoring` 状态保持为活动异常直至 `resolved`。

`Pro API` 和 `Flash API` 仅根据 RSS 中的家族标签判定状态：RSS 不可达，或旧事件只标注了笼统的 API 服务时，会返回 `Unknown` 并附带诊断；`API Service` 和 `Web Chat Service` 在 RSS 不可用时会使用上表的直接探测。

[返回语言链接](#isllmalive)


## English

IsLLMAlive is a lightweight Go desktop tray app that monitors LLM provider API availability in the background. It stays in the tray as a single icon colored by the worst enabled monitor status, and sends native notifications when a service enters or recovers from a problem state.

Use it to keep a quiet eye on OpenAI, Claude, Google AI, DeepSeek, Z.ai, or other compatible status endpoints without leaving multiple status pages open.

### Disclaimer
1. This tool is **fully vibe-coded** except for the PRD. It was structured and coded using GPT-5.5@Codex, also planned and coded using Gemini-3.1-pro and Gemini-4-Neon@Agy(VSCode).
2. The human developer uses this tool personally.
3. The developers, both human and LLM, are **not responsible** for any consequences caused by using this tool.

**Please decide whether to use this code and software based on the statements above and your own judgment.**

[MIT License](LICENSE).
User guide by Gemini-3.1-pro and GPT-5.5 (xhigh).

### Features

- Native system tray app for Windows, macOS, and Linux.
- Polls enabled monitors concurrently.
- Uses `config.json` as the settings file and hot-reloads on save.
- Displays per-monitor status in the tray tooltip and right-click menu.
- Sends native desktop notifications on meaningful status transitions.
- Generates and opens `diagnostics.txt` from the tray menu for debugging.

### Install

Download pre-built binaries from [GitHub Releases](../../releases), or build from source with Go 1.27.5.

Linux builds need GTK and AppIndicator headers:

```bash
sudo apt-get update && sudo apt-get install -y pkg-config libgtk-3-dev libayatana-appindicator3-dev
```

Build on Windows (Git Bash; `GOFIPS140=v1.0.0` avoids Go 1.27's extra 32 MiB static buffer):

```bash
GOFIPS140=v1.0.0 CGO_ENABLED=0 go build -trimpath -mod=readonly -ldflags "-s -w -H=windowsgui" -o isllmalive.exe ./cmd/isllmalive
```

Build on Linux or macOS:

```bash
GOFIPS140=v1.0.0 go build -trimpath -mod=readonly -ldflags "-s -w" -o isllmalive ./cmd/isllmalive
```

### Run

Start the built executable (for example, `.\isllmalive.exe`). On first launch, IsLLMAlive creates a default `config.json` next to the executable. Subsequent launches load the existing file as-is; edit it manually or delete it if you want to regenerate defaults.

The app defaults to `GOGC=25` for lower resident memory; override it by setting the `GOGC` environment variable before launch.

### Tray Status

The tray icon reflects the worst enabled monitor status. Alongside icon color, the right-click menu and tooltip also show status text.

| Tray signal | Provider Status | Meaning |
| --- | --- | --- |
| Green | `Normal` | At least one enabled monitor is operational, with no `Degraded` or `Outage` monitor. |
| Yellow | `Degraded` | At least one enabled monitor reports degraded performance or a partial outage. |
| Red | `Outage` | At least one enabled monitor reports a major outage or maintenance interruption. |
| Gray | `Unknown` | All enabled monitors failed to fetch status (for example, during network loss). |

The tooltip lists only items that need attention: `Degraded`, `Outage`, or `Unknown`.

### Configuration

`config.json` contains global settings and a `monitors` array.

| Field | Type | Default | Description |
| --- | --- | --- | --- |
| `language` | String | `"en-US"` | Interface language: `"en-US"` or `"zh-CN"`. |
| `refresh_interval_minutes` | Int | `10` | Poll interval in minutes. |
| `global_notify_on` | Bool | `true` | Global desktop notification switch (also toggleable from the tray menu). |

Each monitor supports these fields:

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `type` | String | Yes | Provider type: `statuspage`, `openai`, `google`, `deepseek`, or `apiget`. |
| `name` | String | Yes | Display name in the tray menu and notifications. |
| `enabled` | Bool | Yes | Set to `false` to pause this monitor. |
| `notify_on` | Bool | Yes | Per-monitor notification switch. |
| `endpoint` | String | Provider-specific | Status endpoint: page root for `statuspage`, RSS feed for `deepseek`, or HTTP probe URL / host for `apiget`. |
| `status_page` | String | No | Human-readable status page opened from the tray menu. |
| `components` | String array | No | Component names to aggregate (worst confirmed fault wins; otherwise any `Unknown` yields `Unknown`). Omit or use `["none"]` for page-level status. |
| `component` | String | No | Legacy single-component field, used when `components` is empty. |

```json
"components": ["API Service", "Web Chat Service"]
```

Hovering a monitor in the right-click menu expands selected components whose status is `Degraded`, `Outage`, or `Unknown`, along with their details.

Default monitors cover OpenAI, Claude, Google AI, DeepSeek, and Z.ai using the `components` field: DeepSeek monitors `API Service` and `Web Chat Service`, while the other component-aware defaults use `["none"]` (page level).

### Supported Components

Component filtering applies to `statuspage`, `openai`, `google`, and `deepseek` (`apiget` probes the configured HTTP endpoint directly).

| Provider | Components |
| --- | --- |
| OpenAI (`openai`) | See the recommended values grouped by the official status page below. |
| Anthropic (`statuspage`) | `claude.ai`, `Claude Console (platform.claude.com)`, `Claude API (api.anthropic.com)`, `Claude Code`, `Claude Cowork`, `Claude for Government`, `Claude Platform on AWS`, `Claude in Microsoft Foundry`, `Claude Models on Google Cloud (Anthropic managed)`, `Claude on Cloud Platforms` |
| Google (`google`) | `api`, `multimodal live api`, `google ai studio`; each component and page level also support `(Paid Tier)` / `(Free Tier)` (for example `API (Paid Tier)`, `paid api`, `free api`, `paid`, `free`). |
| DeepSeek (`deepseek`) | `Pro API`, `Flash API`, `Web Chat Service`; `API Service` aggregates all APIs. |
| Kimi (`statuspage`) | `Kimi`, `Website`, `Open API`, `API Service`, `Open Platform Portal`, `SaaS`, `Sign In / Sign Up`, `File uploads`, `Search`, `Model`, `Vision Model`, `Thinking Model`, `Text Model`, `Research Model`, `K2 Model`, `Agentic Model` |
| Minimax (`statuspage`) | `Large Language Models (LLM)`, `Text-to-Speech`, `Video Generation`, `Music Generation` |

#### OpenAI Components

Unique components can be configured by component name alone. The two duplicate `Login` entries are best written as `APIs/Login` or `ChatGPT/Login` (unqualified `Login` aggregates both). Qualified names such as `Codex/Codex API` also work, with `Codex API` recommended as shorthand.

| Official group | Recommended `components` values |
| --- | --- |
| APIs | `Chat Completions`, `Responses`, `Agents`, `Decisions`, `Fine-tuning`, `Embeddings`, `Images`, `Batch`, `Audio`, `Moderations`, `Realtime`, `Files`, `APIs/Login`, `Live` |
| ChatGPT | `Conversations`, `ChatGPT/Login`, `ChatGPT Work`, `Codex in ChatGPT Desktop`, `Compliance API`, `Search`, `File uploads`, `Voice mode`, `Image Generation`, `Deep Research`, `Agent`, `Dots`, `Space`, `Sites`, `Plugins` |
| Codex | `Codex on Web`, `Codex API`, `CLI`, `VS Code extension` |
| FedRAMP | `FedRAMP` |
| Ads Platform | `Ads Manager`, `Ads API` |

Verified against the [official OpenAI status proxy JSON](https://status.openai.com/proxy/status.openai.com) (2026-12-31; 36 components across 5 groups). Matching uses exact component name or `Group/Component` (case-insensitive, surrounding whitespace ignored), joining `summary.components` with `summary.affected_components`; unlisted names evaluate to `Unknown`.

#### Google Components and Response Fields

The `google` provider queries the `MakerSuiteService/ListIncidentsHistory` endpoint used by the [Google AI Studio status page](https://aistudio.google.com/status), supporting both component filtering and Paid (`CRITICAL`) / Free (`SHEDDABLE`) traffic-tier filtering.

| `components` value | Scope |
| --- | --- |
| `none` (or omitted) | Page level, all components and all tiers (`ALL`) |
| `api` / `multimodal live api` / `google ai studio` | Corresponding component (ID `1/2/3`), all tiers |
| `paid` / `free` | Page level across all components for Paid (`CRITICAL`) / Free (`SHEDDABLE`) tier |
| `<component> (Paid Tier)` / `<component> (Free Tier)` | Specific component filtered to Paid / Free tier (for example `API (Paid Tier)`, `Google AI Studio (Free Tier)`) |
| `paid <component>` / `free <component>` | Shorthand aliases (for example `paid api`, `free api`, `paid multimodal live api`) |

Full exact aliases such as `paid tier`, `billed`, `billed tier`, `billed / paid tier (critical)`, `free tier`, and `free tier (sheddable)` are also accepted (case-insensitive with collapsed whitespace).

The response uses positional arrays: `raw[0][0]` holds incidents, where `[1]` is the title, `[2]` severity (`1`=`Degraded`, `2`=`Outage`), `[3]` status updates (codes `1..5`; latest `[0]==4` means resolved), `[5]` affected component IDs (`1`=API, `2`=Multimodal Live API, `3`=Google AI Studio), and `[6]` affected tiers (`0`=Unspecified, `1`=All Tiers, `2`=Paid/CRITICAL, `3`=Free/SHEDDABLE). When `[6]` is omitted, empty, or includes `0`/`1`, the incident applies to both tiers; `[2]`-only or `[3]`-only incidents apply only to the corresponding tier and append `[Paid Tier Only]` or `[Free Tier Only]` to the status message. Unrecognized values keep any confirmed active fault and report `Unknown` with diagnostic details.

### DeepSeek Notes

The `deepseek` provider prefers `https://status.deepseek.com/feed.rss`, automatically retrying with a Chrome-like uTLS fingerprint if the standard Go HTTP client is disconnected. When RSS is unavailable, aggregate API and web components fall back to direct HTTP probes:

| Component | Fallback probe |
| --- | --- |
| `API Service` | `https://api.deepseek.com/v1/models` |
| `Web Chat Service` | `https://chat.deepseek.com` |

Direct HTTP probes report `Normal`, `Outage`, or `Unknown`; RSS remains the preferred source.

To monitor each service separately, configure:

```json
"components": ["Pro API", "Flash API", "Web Chat Service"]
```

Parsing matches service-role words in each RSS item's `Affected components` (`Pro`, `Flash`, and chat labels such as `Chat Service` / `Chatservice` / Chinese equivalents), grouping model versions within the same family while keeping `API Service` as the aggregate view. Partial outages (`Partially Unavailable`, `partial outage`, or Chinese equivalents) map to `Degraded`, full unavailability maps to `Outage`, and `monitoring` stays active until `resolved`.

`Pro API` and `Flash API` derive status exclusively from RSS family tags (reporting `Unknown` with diagnostics when RSS is unreachable or an older incident lists only generic API service). `API Service` and `Web Chat Service` fall back to the direct probes above when RSS is unavailable.

[Back to language links](#isllmalive)
