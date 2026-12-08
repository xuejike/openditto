// Package update 查询 GitHub Releases 判断是否有新版本（纯 Go，无 cgo）。
// 只做"检查+提示"，下载/安装交给用户点击 Release 页或安装包，避免静默替换运行中的二进制。
package update

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// DefaultRepo 是本项目 GitHub 仓库（owner/name）。
const DefaultRepo = "xuejike/openditto"

// Release 描述一个比当前版本新的发布。
type Release struct {
	Version  string // 去掉 v 前缀的版本号
	Tag      string // 原始 tag，如 v0.3.0
	PageURL  string // Release 页面
	AssetURL string // 本平台安装包直链（Windows exe / macOS dmg）；无则回退页面
	Notes    string // Release 说明
}

// Compare 比较语义化版本 a 与 b，返回 -1/0/1。
// 忽略 v 前缀；数字段逐段比较；数字相同时带预发布后缀者低于正式版。
func Compare(a, b string) int {
	an, ap := splitVersion(a)
	bn, bp := splitVersion(b)
	for i := 0; i < 3; i++ {
		if an[i] != bn[i] {
			if an[i] < bn[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case ap == "" && bp == "":
		return 0
	case ap == "":
		return 1
	case bp == "":
		return -1
	case ap < bp:
		return -1
	case ap > bp:
		return 1
	}
	return 0
}

// splitVersion 拆出三段数字与预发布后缀。
func splitVersion(v string) ([3]int, string) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	pre := ""
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		pre = v[i+1:]
		v = v[:i]
	}
	var nums [3]int
	for i, part := range strings.SplitN(v, ".", 3) {
		if i > 2 {
			break
		}
		n, _ := strconv.Atoi(part)
		nums[i] = n
	}
	return nums, pre
}

// githubRelease 是 GitHub API releases/latest 的最小子集。
type githubRelease struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
	Body    string `json:"body"`
	Assets  []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

// Check 查询 repo 的最新 Release；比 current 新则返回 Release，否则返回 nil。
// client 可为 nil（用带超时的默认客户端）。
func Check(ctx context.Context, client *http.Client, repo, current string) (*Release, error) {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("查询更新: HTTP %d", resp.StatusCode)
	}
	var gr githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&gr); err != nil {
		return nil, err
	}
	if gr.TagName == "" || Compare(gr.TagName, current) <= 0 {
		return nil, nil
	}
	r := &Release{
		Version:  strings.TrimPrefix(gr.TagName, "v"),
		Tag:      gr.TagName,
		PageURL:  gr.HTMLURL,
		AssetURL: gr.HTMLURL,
		Notes:    gr.Body,
	}
	// 优先本平台安装包直链，便于用户一键下载。
	for _, a := range gr.Assets {
		if isInstaller(runtime.GOOS, a.Name) {
			r.AssetURL = a.URL
			break
		}
	}
	return r, nil
}

// isInstaller 判断资产是否为 goos 平台的安装包：Windows 为 setup-*.exe，macOS 为 .dmg；其他平台无直链。
func isInstaller(goos, name string) bool {
	switch goos {
	case "windows":
		return strings.Contains(name, "setup-") && strings.HasSuffix(name, ".exe")
	case "darwin":
		return strings.HasSuffix(name, ".dmg")
	}
	return false
}
