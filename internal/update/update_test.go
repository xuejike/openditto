package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
)

// 语义化版本比较：数字段、v 前缀、预发布后缀。
func TestCompare(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.2.0", "0.2.0", 0},
		{"v0.3.0", "0.2.0", 1},
		{"0.2.0", "v0.10.0", -1},
		{"1.0.0", "0.99.99", 1},
		{"0.2.1", "0.2.0", 1},
		{"0.2.0-beta", "0.2.0", -1},
		{"0.2.0", "0.2.0-beta", 1},
		{"0.2.0-alpha", "0.2.0-beta", -1},
	}
	for _, c := range cases {
		if got := Compare(c.a, c.b); got != c.want {
			t.Errorf("Compare(%q,%q)=%d, want %d", c.a, c.b, got, c.want)
		}
	}
}

// Check：更新时返回 Release 并优先安装包直链；不更新返回 nil。
func TestCheck(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"tag_name":"v0.3.0",
			"html_url":"https://example.com/release",
			"body":"notes",
			"assets":[
				{"name":"openDitto-0.3.0-portable.zip","browser_download_url":"https://example.com/zip"},
				{"name":"openditto-setup-0.3.0-amd64.exe","browser_download_url":"https://example.com/setup"},
				{"name":"openditto-0.3.0.dmg","browser_download_url":"https://example.com/dmg"}
			]
		}`))
	}))
	t.Cleanup(srv.Close)
	// 把 API 基址指向测试服务器：通过自定义 client 的 Transport 重写 Host 不便，
	// 这里直接构造一个 RoundTripper 把请求重定向到 srv。
	client := srv.Client()
	client.Transport = rewrite{srv.URL}

	r, err := Check(context.Background(), client, "x/y", "0.2.0")
	if err != nil {
		t.Fatal(err)
	}
	if r == nil || r.Version != "0.3.0" {
		t.Fatalf("应检测到更新: %+v", r)
	}
	want := map[string]string{"windows": "https://example.com/setup", "darwin": "https://example.com/dmg"}[runtime.GOOS]
	if want == "" {
		want = "https://example.com/release"
	}
	if r.AssetURL != want {
		t.Fatalf("应优先本平台安装包直链: got %s, want %s", r.AssetURL, want)
	}

	// 当前已是最新 → nil。
	r, err = Check(context.Background(), client, "x/y", "0.3.0")
	if err != nil || r != nil {
		t.Fatalf("同版本不应提示更新: %+v %v", r, err)
	}
}

// rewrite 把任意请求重写到测试服务器（保留路径无关，服务器返回固定 JSON）。
type rewrite struct{ base string }

func (rw rewrite) RoundTrip(req *http.Request) (*http.Response, error) {
	u := rw.base + req.URL.Path
	nr, err := http.NewRequestWithContext(req.Context(), req.Method, u, nil)
	if err != nil {
		return nil, err
	}
	return http.DefaultTransport.RoundTrip(nr)
}

// isInstaller 按平台挑安装包：Windows 只认 setup-*.exe，macOS 只认 .dmg，其他平台不给直链。
func TestIsInstaller(t *testing.T) {
	cases := []struct {
		goos, name string
		want       bool
	}{
		{"windows", "openditto-setup-0.4.0-amd64.exe", true},
		{"windows", "openditto-0.4.0.dmg", false},
		{"windows", "openDitto-0.4.0-windows-amd64-portable.zip", false},
		{"darwin", "openditto-0.4.0.dmg", true},
		{"darwin", "openditto-setup-0.4.0-amd64.exe", false},
		{"linux", "openditto-0.4.0.dmg", false},
		{"linux", "openditto-setup-0.4.0-amd64.exe", false},
	}
	for _, c := range cases {
		if got := isInstaller(c.goos, c.name); got != c.want {
			t.Errorf("isInstaller(%q, %q)=%v, want %v", c.goos, c.name, got, c.want)
		}
	}
}
