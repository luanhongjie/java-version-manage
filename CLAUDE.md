# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**jvm** — a Java version management tool written in Go, inspired by nvm. It downloads, installs, switches, and manages multiple JDK versions from Tsinghua's Adoptium mirror.

- **Binary name**: `jvm`
- **Download source**: Tsinghua Adoptium mirror (`https://mirrors.tuna.tsinghua.edu.cn/Adoptium/`)
- **Config directory**: `~/.jvm`
- **Config file**: `~/.jvm/config.json`
- **Supported JDK versions**: 8, 11, 17, 18, 19, 20, 21, 25

## Build & Run

```bash
go build -o jvm.exe    # Build the binary (Windows)
go build -o jvm        # Build the binary (macOS/Linux)
./jvm                  # Run the tool
./jvm --help           # Show help
```

Development dependencies are only Cobra and pflag. No vendor directory; use Go modules.

## Commands

| Command | Description |
|---------|-------------|
| `jvm install <version>` | Download and install a JDK version (e.g., `jvm install 21`) |
| `jvm uninstall <version>` | Uninstall a JDK version |
| `jvm use <version>` | Switch JDK version for current terminal session |
| `jvm default <version>` | Set persistent default JDK version |
| `jvm list` (alias `ls`) | List installed versions, mark current (`*`) and default (`d`) |
| `jvm list-remote` | List all available remote JDK versions from mirror |
| `jvm current` | Show the currently active JDK version |

## Architecture

```
main.go                         → Entry point: calls cmd.Execute()

cmd/root.go                     → CLI definitions (Cobra commands)
                                 → Orchestrates install/uninstall/use/default/list/list-remote/current flows
                                 → Handles user-facing I/O, version normalization, and error messages

internal/config/config.go       → Config management: Load(), Save(), AddInstalled(), RemoveInstalled()
                                 → Stores current, default, installed[] in JSON at ~/.jvm/config.json

internal/downloader/downloader.go → HTTP download with 302 redirect handling
                                  → Archive extraction: zip (Go stdlib) and tar.gz (system tar command)
                                  → Zip extraction includes directory-traversal protection

internal/installer/installer.go   → Install/uninstall JDK archives to ~/.jvm/<version>
                                  → extractZip/extractTarGz (duplicate of downloader's extract — consider consolidation)
                                  → FindJavaDir() resolves wrapper directory after extraction
                                  → PlatformInfo() maps GOOS/GOARCH to Adoptium platform names (x64, aarch64, windows, mac, linux)

internal/remote/remote.go         → Fetches Adoptium mirror HTML directory listings
                                  → Parses filenames to extract version, build number, big version
                                  → Two naming format regexes: JDK 8 (8u492b09) and JDK 11+ (21.0.11_10)
                                  → GetVersions(major, arch, platform) and GetAllVersions(arch, platform)

internal/versionmanager/versionmanager.go → Switch() — set JAVA_HOME and PATH for current process
                                            → SetDefault() — persist to Windows registry or shell config (~/.bashrc, ~/.zshrc, ~/.config/fish/config.fish)
                                            → GetCurrent() — derive version from JAVA_HOME env var
                                            → updatePath() — cleans existing .jvm entries from PATH, prepends new bin dir
                                            → detectShell() — inspects $SHELL, falls back to bash

pkg/util/util.go                  → NormalizeVersion(), ParseMajorVersion() — version string utilities
                                    → FormatSize() — human-readable file size
                                    → FormatVersion() — display formatting with current/default markers
                                    → DetectArch(), DetectPlatform(), DetectFileExtension() — platform detection
                                    → JVMInstallDir() — resolves ~/.jvm/<version>
                                    → FindActualJavaHome(), FindJavaBin() — locate java binary in PATH
```

### Key design notes

1. **No cross-module import cycles**: `cmd` imports all internal packages and `pkg/util`. Internal packages never import each other.
2. **Duplicate extract logic**: `downloader.Extract()` and `installer.extract()` are near-identical. Consider consolidating.
3. **Platform mapping inconsistency**: `installer.PlatformInfo()` and `pkg/util.DetectArch()`/`DetectPlatform()` do the same mapping. Consolidate.
4. **Error handling style**: Commands use `os.Exit(1)` directly for fatal errors. Consider returning errors up to a central handler.
5. **Remote version listing**: Parses HTML directory listings (Adoptium mirror's autoindex) via regex — fragile if mirror HTML structure changes.
