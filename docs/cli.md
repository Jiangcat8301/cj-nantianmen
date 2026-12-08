# CLI 使用文档

南天门 CLI（`nantianmen`）是对 Admin API 的命令行封装。除 `help` / `quit` 外，每个子命令执行前会先探测 `${HOST}:${PORT}/v1/health`，未就绪时自动 fork server 子进程。

**v0.2.14 起**：CLI 启动任何子命令前都会先做 Server/Client **严格版本握手**（读取 `/v1/health` 的 `version` 字段与 CLI 自身 `cli/package.json` 的 version 比对）。不匹配立即退出码 1 并打印双方版本（例如：`✗ Server/Client version mismatch: CLI 0.2.14, Server 0.2.13. Stop the existing Server and start the matching version.`）。**LLM 第三方调用不受影响**，仅 CLI 客户端命令触发。

## 常用命令

```bash
# 首次自动启动 server（如未运行），然后保存 host/port/db/admin password
nantianmen setup

# 健康检查（命令前探测；无 server 时 CLI 会自动 fork）
nantianmen health
nantianmen -H 127.0.0.1 --port 38271 health

# 改密码（内部 md5 后传 server；old + new ×2）
nantianmen -P 'oldpass' password

# Provider 与模型管理
nantianmen provider ls
nantianmen provider add
nantianmen provider models <pid>            # 列出模型（含定价）
nantianmen provider models-refresh <pid>    # 从上游刷新
nantianmen provider model-add <pid> <name>  # 手动添加（v0.3.15+ 交互提示 Capability: chat|embedding [chat]，默认 chat；输入 embedding 或 e 切换）
nantianmen provider model-edit <pid> <mid> --input=0.1 --output=0.5 --cache=0.01
nantianmen provider default <pid> <mid>     # 设为默认

# 模型管理（跨 provider 全局视图）
nantianmen models ls                        # 列出全部模型；向量模型追加 dim=768 / dim=native 列
nantianmen models rm <pid> <mid>            # 删除模型
nantianmen models setdefault <pid> <mid>    # 设为默认 chat 模型
nantianmen models setdefault-embedding <pid> <mid>   # 设为默认向量模型
nantianmen models setdim <pid> <mid> <dim>  # 向量模型的截断目标维度（0=不截断用原生维度，1..2048）

# API Key
nantianmen apikey new                            # 交互: name/note + 授权模型多选
nantianmen apikey ls                             # 含 auth: N (授权数)
nantianmen apikey edit <id> --auth=1,3           # 非交互: 仅改授权列表
nantianmen apikey edit <id> --assigned=2         # 指定模型 (model_id, 必须在授权列表里)
nantianmen apikey edit <id> --assigned=-         # 清除指定模型
nantianmen apikey edit <id>                      # 交互: name/note + 提示当前授权/指定模型

# 统计（支持 --range=today|7d|30d）
nantianmen stats --range=today

# 通信日志
nantianmen log ls [--provider ID] [--model NAME] [--user ID]
nantianmen log enable|disable|clear|config

# 系统设置
nantianmen settings          # 查看
nantianmen settings set --port=8380  # 修改端口

# 全局 flags 解析顺序：--flag > $NANTIANMEN_* > ~/.cj-nantianmen/config.json > 报错
```

**自动启动 server**：除 `help` / `quit` 外，每个子命令执行前先探测 `${HOST}:${PORT}/v1/health`。若未就绪，按 `--server-bin`（或 fallback 到 `../server/index.js`，或 `$NANTIANMEN_SERVER_BIN`）fork 一份子进程，detached 独立存在；CLI 退出不影响 server 寿命。

## 命令行参数

server 接受两个路径 flag：

| Flag | 长名 | 作用 |
|------|------|------|
| `-c <path>` | `--config-path=<path>` | conf 文件路径（绝对或相对，相对以 server binary 目录为基准） |
| `-D <path>` | `--database-path=<path>` | sqlite3 db 文件路径（同上） |

不传：fallback 到家目录下的 `.cj-nantianmen/`（Win `C:\Users\<you>\.cj-nantianmen\`、macOS `/Users/<you>/.cj-nantianmen/`、Linux `/home/<you>/.cj-nantianmen/`）。三端统一，CLI/Desktop/server 默认共享同一份数据。