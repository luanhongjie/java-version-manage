package downloader

import (
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"java-version-manage/internal/log"
)

const (
	// userAgent HTTP User-Agent
	userAgent = "jvm/1.0"
)

// Download 从指定 URL 下载文件到目标路径，返回下载后的完整文件路径
func Download(url, destDir string) (string, error) {
	// 确保目标目录存在
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return "", fmt.Errorf("创建下载目录失败: %w", err)
	}

	// 从 URL 中提取文件名
	fileName := filepath.Base(url)

	destPath := filepath.Join(destDir, fileName)

	// 如果文件已存在，跳过下载
	if _, err := os.Stat(destPath); err == nil {
		log.Debug("文件已存在，跳过下载: %s", destPath)
		return destPath, nil
	}

	// 创建 HTTP 客户端，禁用自动重定向以便我们能看到 302
	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	// 下载文件
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	log.Debug("正在下载: %s -> %s", url, destPath)

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载失败: %w", err)
	}
	defer resp.Body.Close()

	// 处理 302 重定向
	if resp.StatusCode == http.StatusFound || resp.StatusCode == http.StatusMovedPermanently {
		location := resp.Header.Get("Location")
		if location != "" {
			log.Debug("发现重定向: %s", location)
			// 跟随重定向
			finalReq, err := http.NewRequest("GET", location, nil)
			if err != nil {
				return "", fmt.Errorf("创建重定向请求失败: %w", err)
			}
			finalReq.Header.Set("User-Agent", userAgent)
			finalResp, err := client.Do(finalReq)
			if err != nil {
				return "", fmt.Errorf("下载失败: %w", err)
			}
			defer finalResp.Body.Close()
			if finalResp.StatusCode != http.StatusOK {
				return "", fmt.Errorf("下载失败，状态码: %d", finalResp.StatusCode)
			}
			return saveFile(finalResp.Body, destPath)
		}
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载失败，状态码: %d", resp.StatusCode)
	}

	return saveFile(resp.Body, destPath)
}

// saveFile 将响应体保存到文件
func saveFile(body io.Reader, destPath string) (string, error) {
	log.Debug("保存文件: %s", destPath)
	outFile, err := os.Create(destPath)
	if err != nil {
		return "", fmt.Errorf("创建文件失败: %w", err)
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, body)
	if err != nil {
		os.Remove(destPath)
		return "", fmt.Errorf("保存文件失败: %w", err)
	}

	return destPath, nil
}

// Extract 解压文件到目标目录
func Extract(archivePath, destDir string) error {
	log.Debug("开始解压: %s -> %s", archivePath, destDir)
	ext := strings.ToLower(archivePath)

	switch {
	case strings.HasSuffix(ext, ".zip"):
		return extractZip(archivePath, destDir)
	case strings.HasSuffix(ext, ".tar.gz") || strings.HasSuffix(ext, ".tgz"):
		log.Debug("使用 tar 命令解压 tar.gz 文件")
		return extractTarGz(archivePath, destDir)
	default:
		return fmt.Errorf("不支持的文件格式: %s", archivePath)
	}
}

// extractZip 解压 zip 文件（使用 Go 标准库）
func extractZip(archivePath, destDir string) error {
	log.Debug("使用 Go 标准库解压 zip 文件")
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

// extractTarGz 解压 tar.gz 文件（使用 tar 命令）
func extractTarGz(archivePath, destDir string) error {
	cmd := exec.Command("tar", "-xzf", archivePath, "-C", destDir)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("执行 tar 解压失败: %w", err)
	}
	return nil
}
