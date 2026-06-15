package installer

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"java-version-manage/internal/log"
)

const jvmHome = ".jvm"

// Install 安装 JDK 到指定版本目录
func Install(archivePath, version string) error {
	destDir := filepath.Join(homeDir(), jvmHome, version)

	// 如果目录已存在，跳过
	if _, err := os.Stat(destDir); err == nil {
		log.Info("版本 %s 已安装，跳过", version)
		return nil
	}

	// 确保目标目录存在
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("创建安装目录失败: %w", err)
	}
	log.Debug("创建安装目录: %s", destDir)

	// 解压文件
	log.Info("正在解压: %s", archivePath)
	if err := extract(archivePath, destDir); err != nil {
		log.Warn("解压失败，清理目录: %s", destDir)
		os.RemoveAll(destDir)
		return fmt.Errorf("解压失败: %w", err)
	}

	// 清理压缩包
	os.Remove(archivePath)
	log.Debug("已清理临时文件: %s", archivePath)

	log.Info("版本 %s 安装成功: %s", version, destDir)
	return nil
}

// Uninstall 卸载指定版本的 JDK
func Uninstall(version string) error {
	destDir := filepath.Join(homeDir(), jvmHome, version)

	if _, err := os.Stat(destDir); os.IsNotExist(err) {
		return fmt.Errorf("版本 %s 未安装", version)
	}
	log.Debug("卸载目录: %s", destDir)

	if err := os.RemoveAll(destDir); err != nil {
		return fmt.Errorf("卸载失败: %w", err)
	}

	// 清理空目录
	parent := filepath.Dir(destDir)
	if dir, err := os.Open(parent); err == nil {
		names, _ := dir.Readdirnames(0)
		dir.Close()
		// 如果只剩一个子目录（jdk 目录），清理它
		if len(names) == 1 {
			_ = os.RemoveAll(parent)
		}
	}

	log.Info("版本 %s 已卸载", version)
	return nil
}

// extract 解压文件（支持 zip 和 tar.gz）
func extract(archivePath, destDir string) error {
	log.Debug("开始解压: %s -> %s", archivePath, destDir)
	ext := strings.ToLower(archivePath)

	switch {
	case strings.HasSuffix(ext, ".zip"):
		return extractZip(archivePath, destDir)
	case strings.HasSuffix(ext, ".tar.gz") || strings.HasSuffix(ext, ".tgz"):
		return extractTarGz(archivePath, destDir)
	default:
		return fmt.Errorf("不支持的文件格式: %s", archivePath)
	}
}

// extractZip 解压 zip 文件
func extractZip(archivePath, destDir string) error {
	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.File {
		fpath := filepath.Join(destDir, f.Name)

		// 防止目录穿越
		if !strings.HasPrefix(fpath, filepath.Clean(destDir)+string(os.PathSeparator)) {
			return fmt.Errorf("非法文件路径: %s", f.Name)
		}

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(fpath, 0755); err != nil {
				return err
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(fpath), 0755); err != nil {
			return err
		}

		dstFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return err
		}

		srcFile, err := f.Open()
		if err != nil {
			dstFile.Close()
			return err
		}

		_, err = io.Copy(dstFile, srcFile)
		dstFile.Close()
		srcFile.Close()
		if err != nil {
			return err
		}
	}

	return nil
}

// extractTarGz 解压 tar.gz 文件
func extractTarGz(archivePath, destDir string) error {
	// 使用 tar 命令解压（更可靠，保留权限信息）
	cmd := exec.Command("tar", "-xzf", archivePath, "-C", destDir)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("执行 tar 解压失败: %w", err)
	}
	return nil
}

// FindJavaDir 在安装目录中找到实际的 JDK 目录（处理解压后的一层包装目录）
func FindJavaDir(version string) (string, error) {
	installDir := filepath.Join(homeDir(), jvmHome, version)
	entries, err := os.ReadDir(installDir)
	if err != nil {
		return "", err
	}

	if len(entries) == 1 && entries[0].IsDir() {
		// 只有一个子目录，JDK 根目录在该子目录下
		return filepath.Join(installDir, entries[0].Name()), nil
	}

	return installDir, nil
}

// homeDir 获取用户家目录
func homeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}

// platformInfo 返回当前平台信息
func PlatformInfo() (arch string, platform string) {
	os := runtime.GOOS
	arch = runtime.GOARCH

	// 架构映射
	switch arch {
	case "amd64":
		arch = "x64"
	case "arm64":
		arch = "aarch64"
	}

	// 平台映射
	switch os {
	case "windows":
		platform = "windows"
	case "darwin":
		platform = "mac"
	case "linux":
		platform = "linux"
	}

	return arch, platform
}
