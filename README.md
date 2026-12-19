# 南天门 (NANTIANMEN)

> **一钥通万仙，协议自在行**
>
> *One Key to Summon All Models, Protocols Bent to Will*

[![Status](https://img.shields.io/badge/status-v0.6.0--alpha-blueviolet)]()
[![License](https://img.shields.io/badge/license-MIT-green)](./LICENSE)
[![Backend](https://img.shields.io/badge/backend-Go%201.26%20%2B%20chi%2Fv5-00ADD8)]()
[![DB](https://img.shields.io/badge/db-SQLite3%20%2B%20modernc.org%2Fsqlite-003B57)]()
[![Desktop](https://img.shields.io/badge/desktop-Electron%2045-47848F)]()
[![CLI](https://img.shields.io/badge/CLI-Go%20binary-00ADD8)]()
[![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-lightgrey)]()

当使用的供应商和模型较多时，即便通过外部工具，频繁修改各种智能体、应用的配置文件，切换不同情境下使用的模型，也是一件非常"不优雅"且"极其麻烦"的事情。我作了这个小工具，希望提供一个快速、简单、可审计地一站式供应商和模型切换方式。

在中国神话中，**南天门**是天界与人间的唯一通道--众仙出入凡间，必经此门。
南天门不裁断是非，只做一件事：**验明来者身份，放行该放的人，拦住该拦的妖。**

**本系统即以此为喻**：每个 AI Agent 带着南天门签发的令牌（`skm-` Key）来到门前，
声明要找哪位"仙"（Provider + Model），南天门验明令牌、翻译来者的"语言"（协议转换），
放行请求到对应仙府，再将回话翻译回来。全程记录谁找了谁、说了多少话。

> 一句话：**一个本地网关，让所有 Agent 用任何协议访问任何 LLM，中间的翻译和记账它全包了。**

> 🚀 **[v0.6.0](https://github.com/Jiangcat8301/cj-nantianmen/releases/tag/v0.6.0) 已发布** — 2026-12-19。详见 [CHANGELOG](./CHANGELOG.md)。
>
> | 产物 | 平台 | 架构 | 大小 | SHA-256 | 下载 |
> | --- | --- | --- | --- | --- | --- |
> | Desktop | Windows | x64 | 114.1 MB | `7ec35633083c84fd35f53290e7150cc22078cd5eceed52efd6ac8b5175af10c5` | [下载](https://github.com/Jiangcat8301/cj-nantianmen/releases/download/v0.6.0/nantianmen-0.6.0-win-x64.exe) |
> | Server (standalone) | Windows | x64 | 11.8 MB | `ad70b75bd8fea5536dfa36ab39775e6d9169b8e7f8cfbbf9fc111b06e98a344b` | [下载](https://github.com/Jiangcat8301/cj-nantianmen/releases/download/v0.6.0/nantianmen-server-v0.6.0-win-x64.exe) |
> | CLI | Windows | x64 | 9.4 MB | `03da891ec160a9f78893ef2325c802b9815ca0e3ae896995ff4ee7fc6a86f08d` | [下载](https://github.com/Jiangcat8301/cj-nantianmen/releases/download/v0.6.0/nantianmen-cli-v0.6.0-win-x64.exe) |
> | Desktop | macOS | arm64 | 117.0 MB | `3d210e01e0e3b1690e2a58f6d49f4a61166b5b3c95bb33928074647f0a3f04ce` | [下载](https://github.com/Jiangcat8301/cj-nantianmen/releases/download/v0.5.5/nantianmen-0.5.5-mac-arm64.dmg) |
> | Server (standalone) | macOS | arm64 | 16.0 MB | `de24cf6c645f92cdad777750e0aa74f5ea0e00788e612b4a352051addea945e0` | [下载](https://github.com/Jiangcat8301/cj-nantianmen/releases/download/v0.5.5/nantianmen-server-v0.5.5-mac-arm64) |
> | CLI | macOS | arm64 | 8.5 MB | `b0b76dc46aac838e914f79b3c83968bb1df05a648a7c1b5379e90c51e932362e` | [下载](https://github.com/Jiangcat8301/cj-nantianmen/releases/download/v0.5.5/nantianmen-cli-v0.5.5-mac-arm64) |
>
> ℹ️ v0.6.0 的 macOS 产物尚未构建（等 tag 后由 GitHub Actions 出），macOS 暂用 v0.5.5；Windows 三个产物为 v0.6.0 本地实测值（SHA-256 与 `releases/` 目录内文件一致）。

---

## ☰ 卷首 · 何谓南天门

> 道教天界正门，诸天仙神、三界生灵觐见天庭的唯一官方通道，由四大天王、天兵轮值镇守，负责核验仙箓、甄别往来访客，阻隔邪祟私自闯入，是天界对外唯一出入口，载于《无上秘要》与传统天界规制体系。

**南天门 (NANTIANMEN)** 是一个**本地化多协议 LLM 代理网关**。
任何 Agent（Hermes / OpenClaw / Codex / 脚本）都可通过 OpenAI 或 Anthropic 协议接入，
由南天门将请求转发到已注册的 LLM Provider（OpenAI / Anthropic / 火山引擎 / 任何兼容服务）。

当 Agent 使用的协议与 Provider 不一致时，南天门自动进行**协议转换**（请求体 + 流式 SSE 实时转换），
响应以流式透传（SSE pipe-through）原样返回，不缓冲、不截断。

两个管理入口：

- **Admin API** (`/api/admin/*`) - Provider / API Key / Stats / 设置/认证/数据库切换，供 Desktop 和 CLI 调用
- **LLM Proxy API** (`/v1/*`) - Agent 请求入口，兼容 OpenAI Chat Completions 与 Anthropic Messages

**首次启动**：server 自动创建 `nantianmen-conf.json`（sqlite3 + 本机 host/port + 管理员密码自动设为 `admin`）。改密码走 `POST /api/admin/password/change`。

**共享数据目录**：三端统一写到家目录下的 `~/.cj-nantianmen/`（cli/desktop/server 全部共享同一份 `nantianmen-conf.json` + `nantianmen.db`）：

| OS | 路径 |
|---|---|
| Windows | `C:\Users\<you>\.cj-nantianmen\` |
| macOS | `/Users/<you>/.cj-nantianmen/` |
| Linux | `/home/<you>/.cj-nantianmen/` |

conf + db 文件在此目录。`-c/-D` 显式指定任意位置仍生效（dev 用法）。

## 架构

```
cj-nantianmen/
├── server/         # Go 服务端（pure Go，chi/v5 + modernc.org/sqlite）
│   ├── cmd/nantianmen-server/  # 入口
│   └── internal/               # api / commlog / conf / db / llm / modelmap / stats
├── cli/            # Go CLI（纯 stdlib，单文件）
│   └── main.go
├── desktop/        # Electron + Vue3 + Vite + Tailwind 桌面管理
│   └── electron/main.cjs # spawn nantianmen-server.exe
└── releases/       # 构建产物（不入 repo）
nantianmen-conf.json          # host/port/password/salt/log_enabled/database/window_state
nantianmen.db                 # SQLite 数据文件（默认，含 communication_log 表）
communication_log.json        # 通信日志（v0.2.7 之前的旧文件，首次启动会被自动迁移到 nantianmen.db 后删除）
~/.cj-nantianmen/config.json  # CLI 客户端缓存（host/port/password_md5）
```

### 三组件职责

| 组件 | 语言 | 启动方式 | conf+db 落点 |
|------|------|---------|----------|
| **server** | Go 1.26 + chi/v5 + modernc.org/sqlite | `cd server && go build -o ../releases/nantianmen-server.exe ./cmd/nantianmen-server/` | 同上（`~/.cj-nantianmen/`） |
| **desktop** | Electron 45 + Vue3 + Vite | `cd desktop && npm install && npm run electron:dev` | 同上（`~/.cj-nantianmen/`） |
| **cli** | Go (stdlib) | `cd cli && go build -o ../releases/nantianmen-cli.exe .` | 同上（探测 127.0.0.1:38271，未起则 spawn） |

**共同规则**：`nantianmen-conf.json` 与 `nantianmen.db` 永远落在 `~/.cj-nantianmen/`，由 server 内 `defaultBaseDir()` 决定（直接取 `os.homedir()` + `.cj-nantianmen`，跨平台一致）。`-c/-D` 显式传任意位置仍生效。

### 通信流程

```
Agent ──(skm-xxx, Authorization: Bearer *** Server
                                                          │
                                            ┌─────────────┴─────────────┐
                                            │ O(1) 内存模型 map          │
                                            │ md5(M+salt) admin auth     │
                                            │ OpenAI ⇄ Anthropic 协议转换 │
                                            │ SSE 流式转换 (Anthropic→OpenAI) │
                                            │ 模型授权检查 (v0.2.14)     │
                                            └─────────────┬─────────────┘
                                                          ▼
                                                  LLM Provider
```

admin 客户端：

```
CLI / Desktop ──(Bearer M=md5(pwd))──► /api/admin/*
```

## 公网穿透（v0.5.0+）

南天门默认仅在 `127.0.0.1:38271` 监听。如需从公网访问，Desktop 与 CLI 已集成 [FRPC](https://github.com/fatedier/frp) 作为独立子进程：

- **Desktop**：侧栏「反向代理」页面 → 首次进入点「下载最新版 FRPC」（自动从 GitHub releases 拉取当前平台对应二进制并解压到 `userData/frpc/`）→ 填写 FRPS 地址 / 端口 / Token / 暴露端口 / 本地端口 → 「启动 FRPC」。
- **CLI**：`nantianmen reverse-proxy download`、`nantianmen reverse-proxy config key=value ...`、`nantianmen reverse-proxy start | stop | status`。

`auto_start` 开启后，desktop 启动会同步拉起 frpc 子进程；desktop 退出时通过 `taskkill /T /F` 杀整树。FRPC 完全独立 — 它的崩溃不影响本地 38271 访问。

⚠️ 部分杀软（Defender SmartScreen / 360 / AVG 等）会把 `frpc.exe` 标记为潜在威胁并自动 quarantine（frp 已知问题 [issue #3637](https://github.com/fatedier/frp/issues/3637)）。下载后如发现 binary 消失，把 `%APPDATA%\cj-nantianmen\frpc\frpc.exe` 加入白名单后重新点击「下载最新版 FRPC」。生产部署建议 FRPS 配置 `tls.force = true` + `allowPorts` 白名单。

## Embedding 维度裁剪

上游 embedding 模型（LM Studio / llama.cpp）**不认任何降维参数** —— `dimensions` 只对 OpenAI 官方 `text-embedding-3` 系列生效，`embedding_dimensions` / `truncate_dim` 同样无效。降维只能在网关侧做：**截前 N 维 + 重新 L2 归一化**（上游给的是归一向量，切片后 norm < 1，不归一下游 cosine 会失真）。

每个向量模型可单独设置截断目标维度：

| 面 | 用法 |
|---|---|
| Admin API | `PUT /api/admin/providers/{id}/models/{modelId}` 传 `embedding_dim`（`0` = 不截断，或 `1..2048`，越界返回 400） |
| CLI | `nantianmen models setdim <provider-id> <model-id> <dim>`；`nantianmen models ls` 对向量模型追加 `dim=768` / `dim=native` 列 |
| Desktop | 「模型管理 → 编辑模型设置」对向量模型显示「向量维度」输入（默认 768、最大 2048、0 = 不截断）；模型列表在模型名后挂维度标签 |

`0` = 不截断（用上游原生维度）。上限 2048 来自 pgvector 的 HNSW 索引天花板（2000 维），再高下游建不出索引。

⚠️ **换 embedding 模型 ≠ 换维度**。存量向量属于旧模型的空间，新查询用的是新模型的空间，跨空间不可比 → 语义检索会**静默劣化**（不报错，只是返回垃圾结果）。换模型必须把下游向量库全量重嵌。

## API 文档

详细端点列表参见 [docs/api.md](./docs/api.md)。

## CLI 文档

详细命令清单参见 [docs/cli.md](./docs/cli.md)。

## 快速开始

### Server

```bash
cd server
go build -o ../releases/nantianmen-server.exe ./cmd/nantianmen-server/
# 启动后监听 http://127.0.0.1:38271，路由全部可用
```

### CLI

```bash
cd cli
go build -o ../releases/nantianmen-cli.exe .
nantianmen-cli.exe setup           # 无 server 时自动 spawn；写入 host/port/db/admin password
nantianmen-cli.exe health          # 探测 server（未运行则 spawn）
nantianmen-cli.exe provider ls     # 列 provider
```

### Desktop

```bash
cd desktop
npm install
npm run electron:dev          # dev：spawn server binary，conf+db 写到 user-data/cj-nantianmen/
npm run electron:build        # 出包到 ../releases/nantianmen-<版本>-win-x64.exe
# 双击 Nantianmen.exe，conf+db 落到 ~/.cj-nantianmen/（持久）
```

## 技术栈

| 层 | 技术 |
|----|------|
| 后端 | Go 1.26 + chi/v5 + modernc.org/sqlite (pure Go) |
| 前端 | Electron / Vue 3 / Vite / Tailwind CSS |
| CLI | Go (stdlib) |
| 数据库 | SQLite3 (modernc.org/sqlite，pure-Go 实现) |
| 配置 | 单文件 JSON，常驻内存 |

## 安全性

- 管理 API 用 `Bearer M` 认证，`M = md5(RAWPASSWORD)`。server 不存原始密码。
- 管理员密码 server 侧存储为 `md5(md5(RAWPASSWORD) + salt)`。salt 是首次启动随机生成的 6 位 `[A-Za-z0-9]`，每次改密码都重生成，旧 md5 立刻失效。
- 服务监听 `0.0.0.0` 时所有 `/api/admin/*` 与 `/v1/chat/*` 都要求带 Token（无 Token 直接 401）。`/v1/health` 公开。
- Provider 的 API Key 仅 server 端使用，admin API 列表时做 `1234...efgh` 遮盖。
- **v0.2.14 新增**：API Key 模型授权系统，调用未授权的模型返回 `403 model not authorized`。

## Provider 命名约束

- Provider 名称不允许包含**空格**
- Provider 名称不允许包含**下划线 `_`**
- 模型名可包含下划线。模型 ID 格式 `{provider}_{model}`。
- 端点：OpenAI base_url 末尾含 `/v1`，Anthropic base_url 不含 `/v1`。

## 测试

```bash
# Go server: build + vet
cd server && go build ./... && go vet ./...
```

## 兼容性

- Windows / Linux / macOS
- Go 1.26+（server + CLI）
- Electron 45+（Desktop）

## License

MIT
