# jvm — Java Version Manager

[![Go](https://img.shields.io/badge/Go-1.25-brightgreen)](https://go.dev/)

> A Java version management tool inspired by nvm. Install, switch, and manage multiple JDK versions.

## Features

- 📦 Install JDK versions with one command (shorthand supported, e.g., `21` → latest JDK 21)
- 🔄 Switch JDK version in the current terminal session
- 🔒 Set the system default JDK version (persistent across terminal sessions)
- 📋 List installed and remotely available versions
- 🌍 Download from Tsinghua Adoptium mirror for fast speeds in China
- 🖥️ Supports Windows, macOS, and Linux
- 📝 Structured logging to `~/.jvm/logs/`

## Supported JDK Versions

| Major Version | Description |
|---------------|-------------|
| 8 | LTS |
| 11 | LTS |
| 17 | LTS |
| 18 | |
| 19 | |
| 20 | |
| 21 | LTS |
| 25 | LTS |

## Installation

### Build from source

```bash
go build -o jvm
```

### Use the binary

Add the compiled `jvm` (or `jvm.exe` on Windows) to your system PATH.

## Usage

### View all commands

```bash
jvm --help
```

### Install a JDK

```bash
# Install the latest JDK 21 (automatically resolves to the newest version)
jvm install 21

# Install the latest JDK 17
jvm install 17

# Install the latest JDK 8
jvm install 8
```

### Switch JDK version

```bash
# Switch to JDK 21 (current terminal session only)
jvm use 21
```

### Set the default JDK

```bash
# Set JDK 21 as the system default (takes effect in new terminals)
jvm default 21
```

### List installed versions

```bash
jvm list
```

Example output:

```
VERSION              CURRENT         DEFAULT         INSTALL PATH
--------------------------------------------------------------------------------
21.0.11             *               21.0.11         C:\Users\You\.jvm\21.0.11
17.0.9                                                                   C:\Users\You\.jvm\17.0.9
8.0.492              d               C:\Users\You\.jvm\8.0.492
```

- `*` indicates the currently active version
- `d` indicates the default version

### List remote available versions

```bash
jvm list-remote
```

### Check current JDK

```bash
jvm current
```

### Uninstall a JDK

```bash
jvm uninstall 21
```

## Command Reference

| Command | Description | Example |
|---------|-------------|---------|
| `jvm install <version>` | Install a JDK version | `jvm install 21` |
| `jvm uninstall <version>` | Uninstall a JDK version | `jvm uninstall 21` |
| `jvm use <version>` | Switch JDK in the current terminal | `jvm use 17` |
| `jvm default <version>` | Set the default JDK version | `jvm default 21` |
| `jvm list` (`ls`) | List installed versions | `jvm list` |
| `jvm list-remote` | List remotely available versions | `jvm list-remote` |
| `jvm current` | Show the current JDK version | `jvm current` |

## Configuration

All configuration is stored in the `~/.jvm` directory in your home directory:

| Path | Description |
|------|-------------|
| `~/.jvm/config.json` | Config file (current version, default version, installed list) |
| `~/.jvm/21.0.11/` | JDK 21 installation directory |
| `~/.jvm/17.0.9/` | JDK 17 installation directory |

Config file format (JSON):

```json
{
  "current": "21.0.11",
  "default": "21.0.11",
  "installed": ["21.0.11", "17.0.9", "8.0.492"]
}
```

### Default Version Persistence

| Platform | Method |
|----------|--------|
| Windows | Written to registry `HKCU\Environment` (JAVA_HOME and Path) via `golang.org/x/sys/windows/registry` |
| macOS | Appended to `~/.zshrc` (zsh) or `~/.bash_profile` (bash) |
| Linux | Appended to `~/.bashrc` or `~/.config/fish/config.fish` |

## Logging

The tool uses [Zap](https://github.com/uber-go/zap) structured logging, outputting to two locations:

| Location | Level | Format | Description |
|----------|-------|--------|-------------|
| Console | DEBUG and above | Human-readable (colored) | Shown in normal mode, for debugging |
| `~/.jvm/logs/YYYY-MM-DD.log` | INFO and above | JSON structured | Always written, daily archive |

### Quiet Mode

Use `--quiet` or `-q` to hide console output and show only results:

```bash
jvm --quiet install 21
jvm -q default 21
```

In quiet mode, no log output appears on the console, but logs are still written to the log file.

## Download Source

All JDK packages are downloaded from the **Tsinghua Adoptium Mirror**:

```
https://mirrors.tuna.tsinghua.edu.cn/Adoptium/
```

This is the official Chinese mirror of the Adoptium project, providing significantly faster download speeds.

## Tech Stack

| Technology | Description |
|------------|-------------|
| **Language** | Go 1.25 |
| **CLI Framework** | [Cobra](https://github.com/spf13/cobra) |
| **Logging** | [Uber Zap](https://github.com/uber-go/zap) |
| **Download Source** | Tsinghua Adoptium Mirror |
| **Registry Operations** | `golang.org/x/sys/windows/registry` |
| **Archive Formats** | ZIP (Windows), tar.gz (macOS/Linux) |

## FAQ

### Q: Which specific version does `jvm install 21` install?

A: It automatically resolves to and installs the latest available patch version for that major version. Run `jvm list-remote` to see all available versions.

### Q: What's the difference between `jvm use` and `jvm default`?

A:
- `jvm use`: Only affects the current terminal session. Changes are lost when the terminal closes.
- `jvm default`: Writes to system configuration (registry or shell config). All new terminals will automatically use the specified version.

### Q: Is ARM architecture supported?

A: Yes. The tool automatically detects the system architecture (`x64` / `aarch64`) and downloads the corresponding JDK package.

### Q: How can I see available patch versions?

A: Run `jvm list-remote` to see all downloadable JDK versions, build numbers, and file sizes.

### Q: How can I debug the tool's behavior?

A: In normal mode, the console outputs DEBUG-level detailed logs. To see only results without verbose logs, use the `--quiet` flag. Full logs are recorded in `~/.jvm/logs/YYYY-MM-DD.log`.

## Project Structure

```
.
├── main.go                     # Entry point
├── cmd/root.go                 # CLI command definitions (Cobra)
├── internal/
│   ├── config/config.go        # Configuration management
│   ├── downloader/downloader.go # File download and extraction
│   ├── installer/installer.go   # JDK installation and uninstallation
│   ├── log/logger.go           # Logging system (Zap)
│   ├── remote/remote.go         # Remote version listing
│   └── versionmanager/
│       └── versionmanager.go    # Version switching and default setting
└── pkg/util/util.go            # Utility functions
```

## License

MIT
