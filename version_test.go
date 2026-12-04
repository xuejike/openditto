package main

import "testing"

// versionFromConfig 提取 version 字段；缺失或非法 JSON 返回空串。
func TestVersionFromConfig(t *testing.T) {
	if got := versionFromConfig([]byte(`{"version":"1.2.3"}`)); got != "1.2.3" {
		t.Fatalf("version=%q, want 1.2.3", got)
	}
	if got := versionFromConfig([]byte(`{}`)); got != "" {
		t.Fatalf("缺 version 应为空串: %q", got)
	}
	if got := versionFromConfig([]byte(`not json`)); got != "" {
		t.Fatalf("非法 JSON 应为空串: %q", got)
	}
}

// 内嵌 mygo.json 必须能解析出非空版本（纯 go build 的更新检查兜底）。
func TestEmbeddedVersion(t *testing.T) {
	if versionFromConfig(mygoConfigJSON) == "" {
		t.Fatal("内嵌 mygo.json 的 version 不应为空")
	}
}

// appVersion 在任何构建方式下都不应为空。
func TestAppVersion(t *testing.T) {
	if appVersion() == "" {
		t.Fatal("appVersion 不应为空")
	}
}
