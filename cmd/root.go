package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"java-version-manage/internal/config"
	"java-version-manage/internal/downloader"
	"java-version-manage/internal/installer"
	"java-version-manage/internal/log"
	"java-version-manage/internal/remote"
	"java-version-manage/internal/versionmanager"
	"java-version-manage/pkg/util"
)

var rootCmd = &cobra.Command{
	Use:   "jvm",
	Short: "Java 版本管理工具",
	Long: `jvm 是一个 Java 版本管理工具，参考 nvm 的设计理念。
支持安装、卸载、切换和管理多个 JDK 版本。

下载源：清华大学 Adoptium 镜像站
支持版本：8, 11, 17, 18, 19, 20, 21, 25`,
}

// Execute 执行根命令
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(installCmd)
	rootCmd.AddCommand(uninstallCmd)
	rootCmd.AddCommand(useCmd)
	rootCmd.AddCommand(defaultCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(listRemoteCmd)
	rootCmd.AddCommand(currentCmd)
}

// ---------- install 命令 ----------

var installCmd = &cobra.Command{
	Use:   "install <版本号>",
	Short: "安装指定 JDK 版本",
	Long: `从清华大学 Adoptium 镜像站下载并安装指定 JDK 版本。
支持简写：jvm install 21 会自动查找最新的 JDK 21。

示例：
  jvm install 21        安装最新的 JDK 21
  jvm install 17        安装最新的 JDK 17
  jvm install 8         安装最新的 JDK 8`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		version := util.NormalizeVersion(args[0])
		doInstall(version)
	},
}

func doInstall(version string) {
	log.Info("正在安装 Java %s", version)
	arch, platform := installer.PlatformInfo()
	log.Debug("平台: %s/%s", arch, platform)

	// 根据用户输入的版本号，找出对应的大版本和具体版本
	entries, err := findVersionEntry(version, arch, platform)
	if err != nil || len(entries) == 0 {
		log.Warn("未找到版本 %s，使用远程列表: jvm list-remote 查看更多", version)
		os.Exit(1)
	}

	entry := entries[0]
	log.Info("选中版本: %s (build %s, 大小 %s)", entry.Version, entry.BuildNum, util.FormatSize(entry.Size))

	// 下载
	log.Info("正在下载...")
	archivePath, err := downloader.Download(entry.URL, os.TempDir())
	if err != nil {
		log.Error("下载失败: %v", err)
		os.Exit(1)
	}
	log.Info("下载完成: %s", archivePath)

	// 安装
	log.Info("正在安装...")
	if err := installer.Install(archivePath, version); err != nil {
		log.Error("安装失败: %v", err)
		os.Exit(1)
	}

	// 更新配置
	cfg, err := config.Load()
	if err != nil {
		log.Warn("更新配置失败: %v", err)
		return
	}
	cfg.AddInstalled(version)
	if err := cfg.Save(); err != nil {
		log.Warn("保存配置失败: %v", err)
	}
	log.Info("配置已更新: installed=%d 个版本", len(cfg.Installed))

	log.Info("安装成功！当前版本: %s", version)
}

// findVersionEntry 在远程版本列表中找到匹配的版本
func findVersionEntry(input string, arch string, platform string) ([]remote.VersionEntry, error) {
	// 如果是简写如 "21"，搜索该大版本下的所有版本
	majorVersion := util.ParseMajorVersion(input)
	if majorVersion != 0 {
		return remote.GetVersions(majorVersion, arch, platform)
	}

	// 如果是完整版本号如 "21.0.11"，搜索所有大版本
	return remote.GetAllVersions(arch, platform)
}

// ---------- uninstall 命令 ----------

var uninstallCmd = &cobra.Command{
	Use:   "uninstall <版本号>",
	Short: "卸载指定 JDK 版本",
	Long: `卸载已安装的指定 JDK 版本。

示例：
  jvm uninstall 21        卸载 JDK 21
  jvm uninstall 17.0.9    卸载 JDK 17.0.9`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		version := util.NormalizeVersion(args[0])
		doUninstall(version)
	},
}

func doUninstall(version string) {
	log.Info("正在卸载 Java %s", version)

	// 检查是否已安装
	cfg, err := config.Load()
	if err != nil {
		log.Error("无法读取配置: %v", err)
		os.Exit(1)
	}

	if !slices.Contains(cfg.Installed, version) {
		log.Warn("版本 %s 未安装", version)
		return
	}
	log.Debug("配置中已安装: %d 个版本", len(cfg.Installed))

	// 检查是否是当前/默认版本
	if cfg.Current == version {
		log.Warn("正在卸载当前正在使用的版本 %s", version)
	}
	if cfg.Default == version {
		log.Warn("正在卸载默认版本 %s", version)
	}

	// 删除安装目录
	installDir := util.JVMInstallDir(version)
	log.Info("删除目录: %s", installDir)
	if err := os.RemoveAll(installDir); err != nil {
		log.Error("删除安装目录失败: %v", err)
		os.Exit(1)
	}

	// 更新配置
	cfg.RemoveInstalled(version)
	if err := cfg.Save(); err != nil {
		log.Warn("保存配置失败: %v", err)
	} else {
		log.Info("配置已更新: 剩余 %d 个版本", len(cfg.Installed))
	}

	log.Info("已卸载 Java %s", version)
}

// ---------- use 命令 ----------

var useCmd = &cobra.Command{
	Use:   "use <版本号>",
	Short: "切换 JDK 版本（持久化生效）",
	Long: `切换并设置默认 JDK 版本。
该命令会持久化设置，所有新终端都会使用指定版本。

示例：
  jvm use 21        切换到 JDK 21
  jvm use 8         切换到 JDK 8`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		version := util.NormalizeVersion(args[0])
		doUse(version)
	},
}

func doUse(version string) {
	log.Info("正在切换到 Java %s", version)

	// 读取配置
	cfg, err := config.Load()
	if err != nil {
		log.Error("无法读取配置: %v", err)
		os.Exit(1)
	}
	log.Debug("已读取配置: current=%s, default=%s, installed=%d 个", cfg.Current, cfg.Default, len(cfg.Installed))

	// 检查是否已安装
	if !slices.Contains(cfg.Installed, version) {
		log.Warn("版本 %s 未安装，请先使用 jvm install 安装", version)
		os.Exit(1)
	}

	// 查找实际 JDK 目录
	javaHome := findJavaHome(version)
	if javaHome == "" {
		log.Error("找不到版本 %s 的安装目录 (%s)", version, util.JVMInstallDir(version))
		os.Exit(1)
	}
	log.Debug("找到 JDK 目录: %s", javaHome)

	// 备份旧 JAVA_HOME
	oldJavaHome := os.Getenv("JAVA_HOME")
	if oldJavaHome != "" && oldJavaHome != javaHome {
		log.Info("JAVA_HOME 变更: %s -> %s", oldJavaHome, javaHome)
	} else if oldJavaHome == "" {
		log.Info("JAVA_HOME 未设置，将设置为 %s", javaHome)
	} else {
		log.Debug("JAVA_HOME 已是 %s，无需更改", javaHome)
	}

	// 写入注册表 / shell 配置
	if err := versionmanager.SetDefault(version); err != nil {
		log.Error("设置默认版本失败: %v", err)
		os.Exit(1)
	}
	log.Info("注册表写入成功")

	// 设置当前进程环境变量
	os.Setenv("JAVA_HOME", javaHome)
	updatePath()

	// 保存配置
	cfg.Current = version
	cfg.Default = version
	if err := cfg.Save(); err != nil {
		log.Warn("保存配置失败: %v", err)
	} else {
		log.Info("配置已更新: current=%s, default=%s", cfg.Current, cfg.Default)
	}

	log.Info("已切换到 Java %s", version)
	log.Debug("  JAVA_HOME=%s", javaHome)
}

// findJavaHome 查找指定版本的实际 JDK 根目录
func findJavaHome(version string) string {
	javaHome := util.JVMInstallDir(version)
	entries, err := os.ReadDir(javaHome)
	if err != nil || len(entries) == 0 {
		return ""
	}
	if len(entries) == 1 && entries[0].IsDir() {
		return filepath.Join(javaHome, entries[0].Name())
	}
	return javaHome
}

// updatePath 在当前进程中设置 PATH，确保 %JAVA_HOME%\bin 在最前面
func updatePath() {
	javaHome := os.Getenv("JAVA_HOME")
	if javaHome == "" {
		log.Debug("JAVA_HOME 未设置，跳过 PATH 更新")
		return
	}
	binVar := "%JAVA_HOME%\\bin"
	oldPath := os.Getenv("PATH")

	// 使用与 versionmanager.updatePath 相同的逻辑：移除所有 .jvm 条目后再统一添加
	var cleaned []string
	for _, p := range filepath.SplitList(oldPath) {
		if !strings.Contains(strings.ToLower(p), ".jvm") {
			cleaned = append(cleaned, p)
		}
	}

	// 如果 PATH 已经是 %JAVA_HOME%\bin 开头，只需确保 .jvm 条目已清理
	if strings.HasPrefix(oldPath, binVar+";") {
		// PATH 已正确设置
		log.Debug("PATH 已包含 %s，无需修改", binVar)
		return
	}

	// 将新的 bin 目录添加到最前面
	cleaned = append([]string{binVar}, cleaned...)
	newPath := strings.Join(cleaned, string(filepath.ListSeparator))
	log.Info("PATH 更新: 已追加 %s 到 PATH 开头", binVar)
	os.Setenv("PATH", newPath)
}

// ---------- default 命令 ----------

var defaultCmd = &cobra.Command{
	Use:   "default <版本号>",
	Short: "设置默认 JDK 版本（持久化生效）",
	Long: `设置系统默认 JDK 版本。
在 macOS/Linux 上会写入 shell 配置文件（~/.bashrc 或 ~/.zshrc）。
在 Windows 上会写入系统注册表环境变量。

示例：
  jvm default 21        设置 JDK 21 为默认版本
  jvm default 17.0.9    设置 JDK 17.0.9 为默认版本`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		version := util.NormalizeVersion(args[0])
		doDefault(version)
	},
}

func doDefault(version string) {
	log.Info("正在设置默认版本为 Java %s", version)

	// 检查是否已安装
	cfg, err := config.Load()
	if err != nil {
		log.Error("无法读取配置: %v", err)
		os.Exit(1)
	}

	if !slices.Contains(cfg.Installed, version) {
		log.Warn("版本 %s 未安装，请先使用 jvm install 安装", version)
		os.Exit(1)
	}

	// 查找实际 JDK 目录
	javaHome := findJavaHome(version)
	if javaHome == "" {
		log.Error("找不到版本 %s 的安装目录", version)
		os.Exit(1)
	}
	log.Debug("JDK 目录: %s", javaHome)

	// 备份旧默认版本
	oldDefault := cfg.Default
	if oldDefault == version {
		log.Debug("默认版本已经是 %s，无需更改", version)
	}

	if err := versionmanager.SetDefault(version); err != nil {
		log.Error("设置默认版本失败: %v", err)
		os.Exit(1)
	}
	log.Info("注册表/配置文件写入成功")

	// 更新配置中的默认版本
	cfg.Default = version
	cfg.Current = version
	if err := cfg.Save(); err != nil {
		log.Warn("保存配置失败: %v", err)
	} else {
		log.Info("配置已更新: default=%s, current=%s", cfg.Default, cfg.Current)
	}

	if oldDefault != version {
		log.Info("默认版本从 %s 更改为 %s", oldDefault, version)
	}
	log.Info("默认版本: %s", version)
}

// ---------- list 命令 ----------

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "列出已安装的 JDK 版本",
	Long:    `列出所有已安装的 JDK 版本，标记当前版本 (*) 和默认版本 (d)。`,
	Run: func(cmd *cobra.Command, args []string) {
		log.Info("正在列出已安装的 JDK 版本")
		cfg, err := config.Load()
		if err != nil {
			log.Error("无法读取配置: %v", err)
			os.Exit(1)
		}
		log.Debug("配置状态: current=%s, default=%s, 已安装 %d 个版本", cfg.Current, cfg.Default, len(cfg.Installed))

		if len(cfg.Installed) == 0 {
			log.Info("未安装任何 JDK 版本")
			fmt.Println("未安装任何 JDK 版本，使用 jvm install <版本号> 安装")
			return
		}

		fmt.Printf("已加载配置: current=%s, default=%s, 已安装 %d 个版本\n", cfg.Current, cfg.Default, len(cfg.Installed))

		fmt.Printf("%-20s %-15s %-15s %s\n", "版本", "当前状态", "默认版本", "安装路径")
		fmt.Println(strings.Repeat("-", 80))
		for _, v := range cfg.Installed {
			// 当前状态
			status := "  "
			if cfg.Current == v {
				status = "  *"
			}

			// 默认版本
			defaultVer := "  "
			if cfg.Default == v {
				defaultVer = "  d"
			}

			// 安装路径
			installPath := util.JVMInstallDir(v)
			if _, err := os.Stat(installPath); os.IsNotExist(err) {
				installPath = "<不存在>"
			}

			fmt.Printf("%-20s %-15s %-15s %s\n", v, status, defaultVer, installPath)
		}
		log.Debug("列出完成: 显示 %d 个已安装版本", len(cfg.Installed))
	},
}

// ---------- list-remote 命令 ----------

var listRemoteCmd = &cobra.Command{
	Use:   "list-remote",
	Short: "列出远程可用的 JDK 版本",
	Long:  `从清华大学 Adoptium 镜像站列出所有可下载的 JDK 版本。`,
	Run: func(cmd *cobra.Command, args []string) {
		arch, platform := installer.PlatformInfo()
		log.Info("正在查询远程版本列表 (平台: %s/%s)", arch, platform)
		entries, err := remote.GetAllVersions(arch, platform)
		if err != nil {
			log.Error("获取远程版本失败: %v", err)
			os.Exit(1)
		}
		log.Debug("原始查询结果: %d 条", len(entries))

		if len(entries) == 0 {
			log.Warn("该平台 (%s/%s) 没有可用的 JDK 版本", platform, arch)
			return
		}
		log.Info("共找到 %d 个版本，去重后显示如下", len(entries))

		// 去重：按大版本+完整版本分组，每个大版本只取最新的
		seen := make(map[string]bool)
		var unique []remote.VersionEntry
		for _, e := range entries {
			key := fmt.Sprintf("%d_%s", e.BigVersion, e.Version)
			if !seen[key] {
				seen[key] = true
				unique = append(unique, e)
			}
		}

		fmt.Printf("%-20s %-20s %-15s %s\n", "完整版本", "构建号", "文件大小", "安装命令")
		fmt.Println(strings.Repeat("-", 75))
		for _, e := range unique {
			sizeStr := util.FormatSize(e.Size)
			installCmd := fmt.Sprintf("jvm install %d", e.BigVersion)
			fmt.Printf("%-20s %-20s %-15s %s\n", e.Version, e.BuildNum, sizeStr, installCmd)
		}
		log.Debug("远程列表显示完成: 展示 %d 个去重版本", len(unique))
	},
}

// ---------- current 命令 ----------

var currentCmd = &cobra.Command{
	Use:   "current",
	Short: "显示当前正在使用的 JDK 版本",
	Long:  `显示当前正在使用的 JDK 版本。`,
	Run: func(cmd *cobra.Command, args []string) {
		log.Info("正在查询当前 JDK 版本")

		// 先从 config 读取
		cfg, err := config.Load()
		currentVersion := "未设置"
		if err == nil {
			currentVersion = cfg.Current
			log.Debug("配置中: current=%s, default=%s", cfg.Current, cfg.Default)
			fmt.Printf("配置中 current=%s, default=%s\n", cfg.Current, cfg.Default)
		} else {
			log.Debug("配置文件读取失败: %v", err)
		}

		// 如果 JAVA_HOME 已设置，优先显示实际 env 的版本
		envVersion := versionmanager.GetCurrent()
		if envVersion != "未设置" {
			currentVersion = envVersion
			log.Debug("环境变量版本: %s", envVersion)
			fmt.Printf("JAVA_HOME 环境变量版本: %s\n", envVersion)
		} else {
			log.Debug("JAVA_HOME 环境变量未设置")
			fmt.Println("JAVA_HOME 未设置")
		}

		fmt.Printf("当前 Java 版本: %s\n", currentVersion)

		javaHome := os.Getenv("JAVA_HOME")
		if javaHome != "" {
			fmt.Printf("  JAVA_HOME = %s\n", javaHome)
		} else {
			fmt.Println("  JAVA_HOME = (未设置)")
		}

		// 同时显示 java 命令的实际版本
		javaPath := util.FindJavaBin()
		if javaPath != "" {
			fmt.Printf("  java 命令路径 = %s\n", javaPath)
			log.Debug("java 命令位置: %s", javaPath)
		} else {
			fmt.Println("  java 命令路径 = (不在 PATH 中)")
			log.Debug("未在 PATH 中找到 java 命令")
		}

		log.Info("当前版本查询完成: %s", currentVersion)
	},
}
