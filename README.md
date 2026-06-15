# jvm — Java 版本管理工具

[![Go](https://img.shields.io/badge/Go-1.25-brightgreen)](https://go.dev/)

> 参考 nvm 设计思想的 Java 版本管理工具，支持安装、卸载、切换和管理多个 JDK 版本。

## 特性

- 📦 一键安装指定 JDK 版本（支持简写，如 `21` → 最新 JDK 21）
- 🔄 切换当前终端的 JDK 版本
- 🔒 设置系统默认 JDK 版本（持久化生效）
- 📋 查看已安装版本和远程可用版本
- 🌍 下载源：清华大学 Adoptium 镜像站，国内高速下载
- 🖥️ 支持 Windows、macOS、Linux
- 📝 结构化日志记录到 `~/.jvm/logs/`

## 支持的 JDK 版本

| 大版本 | 说明 |
|--------|------|
| 8 | LTS |
| 11 | LTS |
| 17 | LTS |
| 18 | |
| 19 | |
| 20 | |
| 21 | LTS |
| 25 | LTS |

## 安装

### 从源码编译

```bash
go build -o jvm
```

### 从构建产物使用

将编译好的 `jvm`（Windows 为 `jvm.exe`）加入系统 PATH。

## 使用方法

### 查看所有命令

```bash
jvm --help
```

### 安装 JDK

```bash
# 安装最新 JDK 21（自动查找最新版本）
jvm install 21

# 安装最新 JDK 17
jvm install 17

# 安装最新 JDK 8
jvm install 8
```

### 切换 JDK 版本

```bash
# 切换到 JDK 21（仅当前终端生效）
jvm use 21
```

### 设置默认 JDK

```bash
# 设置 JDK 21 为系统默认版本（新终端自动生效）
jvm default 21
```

### 查看已安装版本

```bash
jvm list
```

输出示例：

```
版本                当前状态        默认版本        安装路径
--------------------------------------------------------------------------------
21.0.11             *               21.0.11         C:\Users\You\.jvm\21.0.11
17.0.9                                                                   C:\Users\You\.jvm\17.0.9
8.0.492              d               C:\Users\You\.jvm\8.0.492
```

- `*` 表示当前正在使用的版本
- `d` 表示默认版本

### 查看远程可用版本

```bash
jvm list-remote
```

### 查看当前 JDK

```bash
jvm current
```

### 卸载 JDK

```bash
jvm uninstall 21
```

## 命令速查表

| 命令 | 说明 | 示例 |
|------|------|------|
| `jvm install <版本>` | 安装指定 JDK 版本 | `jvm install 21` |
| `jvm uninstall <版本>` | 卸载指定 JDK 版本 | `jvm uninstall 21` |
| `jvm use <版本>` | 切换当前终端的 JDK 版本 | `jvm use 17` |
| `jvm default <版本>` | 设置默认 JDK 版本 | `jvm default 21` |
| `jvm list` (`ls`) | 列出已安装的版本 | `jvm list` |
| `jvm list-remote` | 列出远程可用版本 | `jvm list-remote` |
| `jvm current` | 显示当前 JDK 版本 | `jvm current` |

## 配置

工具将所有配置存储在用户家目录下的 `~/.jvm` 目录中：

| 路径 | 说明 |
|------|------|
| `~/.jvm/config.json` | 配置文件（记录当前版本、默认版本、已安装列表） |
| `~/.jvm/21.0.11/` | JDK 21 安装目录 |
| `~/.jvm/17.0.9/` | JDK 17 安装目录 |

配置文件格式（JSON）：

```json
{
  "current": "21.0.11",
  "default": "21.0.11",
  "installed": ["21.0.11", "17.0.9", "8.0.492"]
}
```

### 默认版本持久化原理

| 平台 | 持久化方式 |
|------|-----------|
| Windows | 写入注册表 `HKCU\Environment`（JAVA_HOME 和 Path），通过 `golang.org/x/sys/windows/registry` 直接操作注册表 |
| macOS | 追加到 `~/.zshrc`（zsh）或 `~/.bash_profile`（bash） |
| Linux | 追加到 `~/.bashrc` 或 `~/.config/fish/config.fish` |

## 日志

工具使用 [Zap](https://github.com/uber-go/zap) 结构化日志，输出到两个位置：

| 位置 | 级别 | 格式 | 说明 |
|------|------|------|------|
| 控制台 | DEBUG 及以上 | 人类可读（带颜色） | 正常模式下显示，调试用 |
| `~/.jvm/logs/YYYY-MM-DD.log` | INFO 及以上 | JSON 结构化 | 始终写入，按天归档 |

### 静默模式

使用 `--quiet` 或 `-q` 参数隐藏控制台输出，只显示结果：

```bash
jvm --quiet install 21
jvm -q default 21
```

静默模式下，控制台无日志输出，但日志仍会写入文件。

## 下载源

所有 JDK 安装包从**清华大学 Adoptium 镜像站**下载：

```
https://mirrors.tuna.tsinghua.edu.cn/Adoptium/
```

该镜像是 Adoptium 项目的官方国内镜像，下载速度远快于原始源。

## 技术栈

| 项目 | 说明 |
|------|------|
| **语言** | Go 1.25 |
| **CLI 框架** | [Cobra](https://github.com/spf13/cobra) |
| **日志** | [Uber Zap](https://github.com/uber-go/zap) |
| **下载源** | 清华大学 Adoptium 镜像 |
| **注册表操作** | `golang.org/x/sys/windows/registry` |
| **压缩包格式** | ZIP（Windows）、tar.gz（macOS/Linux） |

## 常见问题

### Q: `jvm install 21` 会自动安装哪个具体版本？

A: 会自动查找并安装该大版本下最新的发布版本。可通过 `jvm list-remote` 查看可用的具体版本。

### Q: `jvm use` 和 `jvm default` 有什么区别？

A:
- `jvm use`：仅对当前终端会话生效，关闭终端后失效
- `jvm default`：写入系统配置（注册表或 shell 配置文件），所有新终端都会自动使用该版本

### Q: 支持 ARM 架构吗？

A: 支持。工具会自动检测系统架构（`x64` / `aarch64`）并下载对应的 JDK 包。

### Q: 如何查看可用的具体版本？

A: 运行 `jvm list-remote` 即可看到所有可下载的 JDK 版本、构建号和文件大小。

### Q: 如何调试工具的行为？

A: 正常模式下控制台会输出 DEBUG 级别的详细日志。如需仅看结果不显示过程，使用 `--quiet` 参数。完整的日志记录在 `~/.jvm/logs/YYYY-MM-DD.log`。

## 项目结构

```
.
├── main.go                     # 程序入口
├── cmd/root.go                 # CLI 命令定义（Cobra）
├── internal/
│   ├── config/config.go        # 配置管理
│   ├── downloader/downloader.go # 文件下载与解压
│   ├── installer/installer.go   # JDK 安装与卸载
│   ├── log/logger.go           # 日志系统（Zap）
│   ├── remote/remote.go         # 远程版本列表获取
│   └── versionmanager/
│       └── versionmanager.go    # 版本切换与默认设置
└── pkg/util/util.go            # 工具函数
```

## License

MIT
