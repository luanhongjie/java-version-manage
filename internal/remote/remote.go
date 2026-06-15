package remote

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

const (
	// mirrorBase 清华 Adoptium 镜像源
	mirrorBase = "https://mirrors.tuna.tsinghua.edu.cn/Adoptium"
)

// VersionEntry 表示一个远程可安装的 JDK 版本
type VersionEntry struct {
	Version    string // 完整版本号，如 "21.0.11"
	BigVersion int    // 大版本号，如 21
	BuildNum   string // 构建号，如 "10"
	FileName   string // 文件名
	URL        string // 完整下载 URL
	Size       int64  // 文件大小（字节），0 表示未知
}

// RemoteList 远程版本列表
type RemoteList struct {
	Versions []VersionEntry
}

// getMajorVersions 返回 Adoptium 支持的所有大版本号
func getMajorVersions() []int {
	return []int{8, 11, 17, 18, 19, 20, 21, 25}
}

// fetchURL 获取 URL 内容
func fetchURL(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// fetchFileSize 获取远程文件大小
func fetchFileSize(url string) (int64, error) {
	resp, err := http.Head(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.ContentLength, nil
}

// parseFileList 从 HTML 目录列表中解析文件名
func parseFileList(html string) []string {
	re := regexp.MustCompile(`href="([^"]*?)"`)
	matches := re.FindAllStringSubmatch(html, -1)
	var files []string
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		file := m[1]
		// 跳过目录（以 / 结尾）和静态文件
		if strings.HasSuffix(file, "/") {
			continue
		}
		if strings.HasPrefix(file, "OpenJDK") && (strings.HasSuffix(file, ".zip") || strings.HasSuffix(file, ".tar.gz")) {
			files = append(files, file)
		}
	}
	return files
}

// parseFileName 从文件名解析出版本信息
func parseFileName(fileName string) (version string, bigVersion int, buildNum string) {
	// JDK 8 格式优先匹配: OpenJDK8U-jdk_x64_windows_hotspot_8u492b09.zip
	// 8u492b09 -> 8.0.492+b09
	re8 := regexp.MustCompile(`^OpenJDK(\d+)U-jdk_.*_hotspot_(\d+u\d+)(\w+)[.]`)
	if matches8 := re8.FindStringSubmatch(fileName); matches8 != nil {
		var err error
		bigVersion, err = fmt.Sscanf(matches8[1], "%d", &bigVersion)
		_ = err
		num := strings.TrimPrefix(matches8[2], "8u")
		version = "8.0." + num
		buildNum = "b" + matches8[3]
		return version, bigVersion, buildNum
	}

	// JDK 11+ 格式: OpenJDK{N}U-jdk_..._hotspot_{完整版本}_{构建号}.{扩展名}
	// 例: OpenJDK21U-jdk_x64_windows_hotspot_21.0.11_10.zip
	re := regexp.MustCompile(`^OpenJDK(\d+)U-jdk_.*_hotspot_(.+)_([^.]+)\.(?:zip|tar\.gz|msi|pkg)$`)
	if matches := re.FindStringSubmatch(fileName); matches != nil {
		version = matches[2]
		buildNum = matches[3]
		var err error
		_, err = fmt.Sscanf(matches[1], "%d", &bigVersion)
		if err != nil {
			bigVersion = 0
		}
		return version, bigVersion, buildNum
	}

	return fileName, 0, ""
}

// GetVersions 获取指定大版本号下某个平台的所有远程版本
func GetVersions(majorVersion int, arch string, platform string) ([]VersionEntry, error) {
	// 检查大版本是否在支持列表中
	majors := getMajorVersions()
	found := false
	for _, v := range majors {
		if v == majorVersion {
			found = true
			break
		}
	}
	if !found {
		return nil, nil
	}

	url := mirrorBase + "/" + strconv.Itoa(majorVersion) + "/jdk/" + arch + "/" + platform + "/"
	html, err := fetchURL(url)
	if err != nil || html == "" {
		return nil, nil
	}

	files := parseFileList(html)
	if len(files) == 0 {
		return nil, nil
	}

	var entries []VersionEntry
	for _, file := range files {
		version, _, buildNum := parseFileName(file)
		entryURL := url + file
		size, err := fetchFileSize(entryURL)
		if err != nil {
			size = 0
		}
		entries = append(entries, VersionEntry{
			Version:    version,
			BigVersion: majorVersion,
			BuildNum:   buildNum,
			FileName:   file,
			URL:        entryURL,
			Size:       size,
		})
	}
	return entries, nil
}

// GetAllVersions 获取所有大版本的所有远程版本（用于 list-remote）
func GetAllVersions(arch string, platform string) ([]VersionEntry, error) {
	var all []VersionEntry
	for _, major := range getMajorVersions() {
		entries, err := GetVersions(major, arch, platform)
		if err != nil || entries == nil {
			continue
		}
		all = append(all, entries...)
	}
	return all, nil
}
