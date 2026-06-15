package versionmanager

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/sys/windows/registry"
	"java-version-manage/internal/log"
)

// Switch 切换 JDK 版本（修改当前进程的 JAVA_HOME 和 PATH）
func Switch(version string) error {
	log.Info("Switch: 正在切换到 Java %s", version)
	javaHome, err := findJavaHome(version)
	if err != nil {
		return fmt.Errorf("找不到版本 %s 的安装目录: %w", version, err)
	}

	// 设置当前进程的环境变量
	os.Setenv("JAVA_HOME", javaHome)
	updatePath(javaHome)

	log.Info("已切换到 Java %s", version)
	log.Debug("  JAVA_HOME=%s", javaHome)

	return nil
}

// SetDefault 设置默认 JDK 版本（持久化到系统/shell 配置）
func SetDefault(version string) error {
	log.Info("SetDefault: 正在设置默认版本为 Java %s", version)
	javaHome, err := findJavaHome(version)
	if err != nil {
		return fmt.Errorf("找不到版本 %s 的安装目录: %w", version, err)
	}

	switch runtime.GOOS {
	case "windows":
		return setDefaultWindows(version, javaHome)
	case "darwin", "linux":
		return setDefaultUnix(version, javaHome)
	default:
		return fmt.Errorf("不支持的平台: %s", runtime.GOOS)
	}
}

// GetCurrent 获取当前正在使用的 JDK 版本
func GetCurrent() string {
	javaHome := os.Getenv("JAVA_HOME")
	if javaHome == "" {
		return "未设置"
	}

	// 从路径中提取版本号
	// ~/.jvm/21.0.11/jdk-21.0.11 -> 21.0.11
	base := filepath.Base(filepath.Dir(filepath.Dir(javaHome)))
	if strings.HasPrefix(base, "jdk-") {
		return strings.TrimPrefix(base, "jdk-")
	}
	return base
}

// findJavaHome 在安装目录中找到实际的 JDK 根目录
func findJavaHome(version string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("无法获取用户目录: %w", err)
	}

	installDir := filepath.Join(home, ".jvm", version)
	if _, err := os.Stat(installDir); os.IsNotExist(err) {
		return "", fmt.Errorf("版本 %s 未安装", version)
	}

	entries, err := os.ReadDir(installDir)
	if err != nil {
		return "", err
	}

	if len(entries) == 1 && entries[0].IsDir() {
		return filepath.Join(installDir, entries[0].Name()), nil
	}
	return installDir, nil
}

// updatePath 更新当前进程的 PATH，将 JDK 的 bin 目录放在前面
func updatePath(javaHome string) {
	binDir := filepath.Join(javaHome, "bin")
	path := os.Getenv("PATH")

	// 移除已有的 JDK bin 目录
	var cleaned []string
	for _, p := range filepath.SplitList(path) {
		if !strings.Contains(strings.ToLower(p), ".jvm") {
			cleaned = append(cleaned, p)
		}
	}
	// 将新的 bin 目录添加到最前面
	cleaned = append([]string{binDir}, cleaned...)
	os.Setenv("PATH", filepath.Join(cleaned...))
}

// setDefaultWindows 在 Windows 上设置默认版本（直接操作注册表）
func setDefaultWindows(version string, javaHome string) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("打开注册表 HKCU\\Environment 失败: %w", err)
	}
	defer key.Close()

	// 写入 JAVA_HOME
	if err := key.SetStringValue("JAVA_HOME", javaHome); err != nil {
		return fmt.Errorf("写入 JAVA_HOME 失败: %w", err)
	}

	// 用 golang.org/x/sys/windows/registry 直接读取用户级 PATH（不解析文本）
	currentPath, _, err := key.GetStringValue("Path")
	if err != nil {
		// 没有 Path 项，直接返回（不需要修改 PATH）
		log.Info("已将 Java %s 设为默认版本（Windows 注册表）", version)
		log.Debug("HKCU\\Environment 下没有 Path 项，只设置了 JAVA_HOME")
		return nil
	}

	// 检查是否已包含 %JAVA_HOME%\bin
	jvmBin := "%JAVA_HOME%\\bin"
	if strings.Contains(currentPath, jvmBin) {
		log.Debug("PATH 已包含 %s，无需追加", jvmBin)
		log.Info("已将 Java %s 设为默认版本（Windows 注册表）", version)
		return nil
	}

	// 追加到 PATH 开头
	newPath := jvmBin + ";" + currentPath
	log.Debug("当前 PATH 长度: %d, 新 PATH 长度: %d", len(currentPath), len(newPath))
	if err := key.SetStringValue("Path", newPath); err != nil {
		return fmt.Errorf("写入注册表 PATH 失败: %w", err)
	}

	log.Info("已将 Java %s 设为默认版本（Windows 注册表）", version)
	log.Debug("注意：新终端会自动生效，当前终端请重新加载")
	return nil
}

// setDefaultUnix 在 macOS/Linux 上设置默认版本（写入 shell 配置文件）
func setDefaultUnix(version string, javaHome string) error {
	shell := detectShell()
	var configPath string

	switch shell {
	case "zsh":
		configPath = filepath.Join(os.Getenv("HOME"), ".zshrc")
	case "bash":
		// 优先使用 ~/.bash_profile（macOS）或 ~/.bashrc（Linux）
		if _, err := os.Stat(filepath.Join(os.Getenv("HOME"), ".bash_profile")); err == nil {
			configPath = filepath.Join(os.Getenv("HOME"), ".bash_profile")
		} else {
			configPath = filepath.Join(os.Getenv("HOME"), ".bashrc")
		}
	case "fish":
		configPath = filepath.Join(os.Getenv("HOME"), ".config", "fish", "config.fish")
	default:
		return fmt.Errorf("无法检测使用的 shell，请手动配置")
	}

	exportLine := fmt.Sprintf("\nexport JAVA_HOME=%s\nexport PATH=$JAVA_HOME/bin:$PATH\n", javaHome)

	// 读取配置文件
	content, err := os.ReadFile(configPath)
	if err != nil {
		// 文件不存在，创建新文件
		if os.IsNotExist(err) {
			if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
				return fmt.Errorf("创建配置文件目录失败: %w", err)
			}
			if err := os.WriteFile(configPath, []byte(exportLine), 0644); err != nil {
				return fmt.Errorf("写入配置文件失败: %w", err)
			}
			log.Info("已将 Java %s 设为默认版本", version)
			log.Debug("配置文件: %s", configPath)
			log.Debug("下次打开终端自动生效")
			return nil
		}
		return fmt.Errorf("读取配置文件失败: %w", err)
	}

	// 检查是否已存在
	if strings.Contains(string(content), javaHome) {
		log.Debug("版本 %s 已是默认设置，跳过", version)
		return nil
	}

	// 追加配置
	if err := os.WriteFile(configPath, append(content, []byte(exportLine)...), 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}

	log.Info("已将 Java %s 设为默认版本", version)
	log.Debug("配置文件: %s", configPath)
	log.Debug("下次打开终端自动生效，或执行 source %s 立即生效", configPath)
	return nil
}

// detectShell 检测用户使用的 shell
func detectShell() string {
	shell := os.Getenv("SHELL")
	if shell != "" {
		// 取最后一段作为 shell 名
		parts := strings.Split(shell, "/")
		return parts[len(parts)-1]
	}

	// Windows 下 SHELL 可能为空，返回 bash 作为默认
	if runtime.GOOS == "windows" {
		return "bash"
	}

	// 尝试通过 ps 获取
	if cmd, err := exec.Command("ps", "-p", "0", "-o", "comm=").Output(); err == nil {
		output := strings.TrimSpace(string(cmd))
		for _, s := range []string{"bash", "zsh", "fish", "sh"} {
			if strings.HasSuffix(output, s) {
				return s
			}
		}
	}

	return "bash"
}
