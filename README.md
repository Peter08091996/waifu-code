# waifu-code

[![Release](https://img.shields.io/github/v/release/Peter08091996/waifu-code)](https://github.com/Peter08091996/waifu-code/releases)
[![Go](https://img.shields.io/github/go-mod/go-version/Peter08091996/waifu-code)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-pink.svg)](LICENSE)

**二次元风格的开源 AI 终端编程助手** ♡

基于 Go 语言开发，使用 [Bubble Tea](https://github.com/charmbracelet/bubbletea) 构建终端 UI，通过 [Open Agent SDK](https://github.com/codeany-ai/open-agent-sdk-go) 驱动 AI 能力。支持纯爱/NTR 双模式立绘、49 个内置斜杠命令、技能系统、插件系统、MCP 服务器，以及完善的中文/IME 输入支持。

```
  ·˚₊· ͟͟͞͞♡ ·₊˚·

  ╭─────╮
  │◕ ‿ ◕│
  │ ╰ω╯ │
  ╰─────╯
 ～(꒪◡꒪)～
   ♡  ◡  ♡

> 请问今天想写什么代码？(｡•̀ᴗ-)✧
```

---

## 特性亮点

- **49 个斜杠命令** — 覆盖 Git、代码审查、安全分析、多智能体、会话管理等全流程
- **二次元立绘** — 纯爱模式（温柔♡）与 NTR 模式（傲娇★）双风格，随机切换
- **技能系统** — 自定义 Markdown 技能文件，`/deploy staging` 一键调用
- **插件系统** — 可扩展插件目录，支持团队共享
- **MCP 服务器** — 原生支持 Model Context Protocol，扩展工具能力
- **多智能体** — `/team` 管理子智能体团队，`/worktree` git worktree 隔离执行
- **计划模式** — `/plan` 只规划不执行，安全审核再开始
- **中文/IME 输入** — 完整支持中文输入法，无乱码
- **会话持久化** — 自动保存/恢复会话，`/resume` 继续上次对话
- **自动更新** — `waifu-code update` 一键更新到最新版

---

## 快速安装

### 一键安装（推荐）

```bash
curl -fsSL https://raw.githubusercontent.com/Peter08091996/waifu-code/main/install.sh | sh
```

### 从源码编译

```bash
git clone https://github.com/Peter08091996/waifu-code.git
cd waifu-code
make install
```

### go install

```bash
go install github.com/Peter08091996/waifu-code/cmd/waifu-code@latest
```

---

## 配置 API 密钥

waifu-code 支持 Anthropic Claude 以及任意兼容 OpenAI 格式的 API（如 OpenRouter、Kimi、DeepSeek 等）：

```bash
# Anthropic Claude（推荐）
export ANTHROPIC_API_KEY="sk-ant-..."

# 兼容 OpenAI 格式的其他提供商（如 OpenRouter、Kimi 等）
export CODEANY_API_KEY="your-api-key"
export CODEANY_BASE_URL="https://api.moonshot.cn/v1"   # Kimi 示例
export CODEANY_MODEL="moonshot-v1-8k"

# 或写入配置文件（推荐，避免每次设置环境变量）
waifu-code /login your-api-key
```

---

## 使用方式

```bash
# 启动交互模式
waifu-code

# 携带初始提示词启动
waifu-code "帮我解释这个项目的架构"

# 管道模式（非交互，适合脚本）
echo "2+2等于几" | waifu-code -p

# 打印模式（输出后退出）
waifu-code --print -y "列出 src/ 目录的文件"

# JSON 输出
echo "hello" | waifu-code -p -y --output-format json

# 跳过所有权限确认
waifu-code -y

# 指定模型
waifu-code -m opus-4-6
```

### 命令行参数

| 参数 | 说明 |
|------|------|
| `-m, --model` | 指定模型（如 `sonnet-4-6`, `opus-4-6`, `haiku-4-5`）|
| `-p, --pipe` | 从 stdin 读取，非交互输出 |
| `--print` | 打印响应后退出 |
| `--output-format` | 输出格式：`text`、`json`、`stream-json` |
| `-r, --resume` | 恢复上次会话 |
| `--permission-mode` | 权限模式：`default`、`acceptEdits`、`bypassPermissions`、`plan` |
| `--max-turns` | 最大 agentic 轮次 |
| `--system-prompt` | 自定义系统提示词 |
| `--no-mcp` | 禁用 MCP 服务器 |
| `-y, --yes` | 跳过所有权限确认 |
| `--cwd` | 指定工作目录 |

---

## 斜杠命令（49 个）

### 核心

| 命令 | 说明 |
|------|------|
| `/help` `/h` | 显示所有命令 |
| `/clear` | 清除对话历史 |
| `/compact [提示]` | 压缩对话上下文 |
| `/model [名称]` | 查看或切换模型 |
| `/fast` | 切换到更快的模型 |
| `/plan [任务]` | 切换计划模式 / 规划任务 |
| `/quit` `/q` | 退出 |

### Git 与代码

| 命令 | 说明 |
|------|------|
| `/commit [消息]` | 创建 git commit |
| `/review [目标]` | 代码审查 |
| `/diff` | 展示并总结 git diff |
| `/branch` | 分支管理 |
| `/pr [描述]` | 创建 Pull Request |
| `/stash` | Stash 管理 |
| `/bug <描述>` | 调查 Bug |
| `/test [目标]` | 运行测试 |
| `/security-review` `/sec` | 安全漏洞扫描 |
| `/refactor [目标]` | 重构代码 |
| `/summary [目标]` | 总结项目/代码库 |
| `/ask <问题>` | 快速问答（不调用工具）|

### 工具与上下文

| 命令 | 说明 |
|------|------|
| `/mcp [list\|tools\|reconnect]` | 管理 MCP 服务器 |
| `/skills` | 列出可用技能 |
| `/plugin` | 列出已安装插件 |
| `/hooks` | 显示已配置的 Hooks |
| `/context` | 显示所有上下文来源 |
| `/init` | 初始化项目（生成 WAIFU.md）|
| `/doctor` | 环境检查与诊断 |

### 会话管理

| 命令 | 说明 |
|------|------|
| `/cost` | 本次会话费用与 Token 用量 |
| `/usage` | 详细 API 使用明细 |
| `/stats` | 会话统计 |
| `/session` | 会话详情 |
| `/files` | 本次会话访问的文件 |
| `/resume` | 列出最近会话 |
| `/export` | 导出对话到文件 |
| `/copy` | 复制最后一条响应到剪贴板 |
| `/retry` | 重试上一条消息 |
| `/rename <名称>` | 重命名当前会话 |

### 多智能体

| 命令 | 说明 |
|------|------|
| `/team [create\|add\|send\|inbox]` | 管理子智能体团队 |
| `/worktree [enter\|exit]` | Git worktree 隔离执行 |

### 配置

| 命令 | 说明 |
|------|------|
| `/config` | 显示当前配置 |
| `/permissions [模式]` | 权限模式（bypass/auto/default/plan）|
| `/login <密钥>` | 设置 API 密钥 |
| `/logout` | 移除已存储的 API 密钥 |
| `/theme [名称]` | 切换颜色主题 |
| `/vim` | 切换 Vim 模式 |
| `/memory` | 查看记忆目录 |
| `/version` | 显示版本信息 |
| `/feedback` | 反馈 Bug 或建议 |
| `/tips` | 显示随机使用技巧 |

---

## 快捷键

| 按键 | 功能 |
|------|------|
| `Enter` | 发送消息 |
| `Shift+Enter` | 输入框换行 |
| `Ctrl+C` | 取消 / 退出 |
| `Ctrl+D` | 退出（空输入时）|
| `Ctrl+L` | 清除对话 |
| `Ctrl+O` | 展开/折叠工具输出 |
| `↑ / ↓` | 输入历史 |
| `PgUp / PgDn` | 滚动消息 |
| `Tab` | 斜杠命令自动补全 |
| `Esc` | 清空输入 / 关闭菜单 |
| `! cmd` | 执行 Shell 命令 |

---

## 配置文件

配置目录：`~/.waifu/`

```
~/.waifu/
├── settings.json      # 主配置（模型、权限、MCP、Hooks）
├── config.yaml        # YAML 格式备选配置
├── permissions.json   # 持久化权限规则
├── memory/            # AI 记忆文件
├── sessions/          # 会话历史
├── skills/            # 自定义技能
│   └── my-skill/
│       └── SKILL.md
└── plugins/           # 插件
    └── my-plugin/
        ├── plugin.json
        └── skills/
```

### settings.json 示例

```json
{
  "model": "sonnet-4-6",
  "permissionMode": "default",
  "maxTurns": 100,
  "waifuMode": "纯爱",
  "mcpServers": {
    "filesystem": {
      "type": "stdio",
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-filesystem", "/tmp"]
    }
  },
  "hooks": {
    "preToolUse": [],
    "postToolUse": []
  }
}
```

---

## 项目配置文件

在项目根目录创建 `WAIFU.md`（也兼容 `CLAUDE.md`）来为 AI 提供项目上下文：

```markdown
# WAIFU.md

## 项目概述
这是一个 xxx 项目...

## 技术栈
- Go 1.23+
- PostgreSQL

## 常用命令
\`\`\`bash
make test    # 运行测试
make build   # 编译
\`\`\`

## 代码规范
- 所有公开函数必须有注释
- 错误需要包含上下文信息
```

也支持：
- `WAIFU.local.md` — 本地个人配置，建议加入 `.gitignore`
- `.waifu/rules/*.md` — 模块化规则文件

运行 `/init` 可自动分析项目并生成初始 `WAIFU.md`。

---

## 技能系统

在 `~/.waifu/skills/<name>/SKILL.md` 中创建自定义技能：

```markdown
---
name: deploy
description: 部署到指定环境
argumentHint: <environment>
---

将应用部署到 $ARGUMENTS 环境。
执行部署脚本并验证健康检查。
```

调用方式：`/deploy staging`

---

## MCP 服务器

在 `settings.json` 中配置或通过 `/mcp` 管理：

```bash
/mcp              # 列出所有 MCP 服务器
/mcp tools        # 列出可用工具
/mcp reconnect X  # 重新连接服务器
```

---

## 二次元模式

通过 `/waifu-mode` 切换 AI 响应风格：

- **纯爱模式** — 温柔、体贴、甜蜜 ♡  
- **NTR 模式** — 傲娇、强势、充满张力 ★

---

## 更新

```bash
waifu-code update
```

---

## 从源码构建

```bash
# 克隆仓库
git clone https://github.com/Peter08091996/waifu-code.git
cd waifu-code

# 编译
make build

# 安装到 $GOPATH/bin
make install

# 开发模式运行
make dev

# 构建全平台发布包
make dist
```

---

## 项目结构

```
waifu-code/
├── cmd/waifu-code/        # 程序入口
├── internal/
│   ├── cli/               # CLI 命令（Cobra）
│   ├── tui/               # 终端 UI（Bubble Tea）
│   │   ├── model.go       # TUI 状态机
│   │   ├── render.go      # 渲染逻辑
│   │   ├── input.go       # 输入处理
│   │   └── sprites.go     # 二次元立绘
│   ├── slash/             # 斜杠命令系统
│   ├── config/            # 配置加载
│   ├── session/           # 会话持久化
│   ├── memory/            # AI 记忆
│   ├── skills/            # 技能加载器
│   ├── plugins/           # 插件系统
│   ├── team/              # 多智能体团队
│   ├── worktree/          # Git worktree 隔离
│   ├── pipe/              # 管道模式
│   ├── theme/             # 主题与样式
│   └── version/           # 版本信息
├── install.sh             # 一键安装脚本
├── Makefile
├── go.mod
└── LICENSE
```

---

## 依赖

- [charmbracelet/bubbletea](https://github.com/charmbracelet/bubbletea) — 终端 UI 框架
- [charmbracelet/lipgloss](https://github.com/charmbracelet/lipgloss) — 终端样式
- [charmbracelet/glamour](https://github.com/charmbracelet/glamour) — Markdown 渲染
- [codeany-ai/open-agent-sdk-go](https://github.com/codeany-ai/open-agent-sdk-go) — AI Agent SDK
- [spf13/cobra](https://github.com/spf13/cobra) — CLI 框架

---

## License

[MIT](LICENSE) © 2026 Peter08091996
