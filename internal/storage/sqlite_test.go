package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"openditto/internal/core"
)

// openTestRepo 在临时目录打开一个测试数据库。
// 首次运行会下载 SQLite 原生模块（预编译，免 cgo）。
func openTestRepo(t *testing.T) *Repo {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	r, err := Open(context.Background(), path)
	if err != nil {
		t.Skipf("SQLite 原生模块不可用: %v", err)
	}
	t.Cleanup(func() { r.Close() })
	return r
}

func TestInsertAndLoad(t *testing.T) {
	ctx := context.Background()
	r := openTestRepo(t)
	now := time.Now().Truncate(time.Second)
	c, ok := core.FromFormats([]core.Format{
		{Name: core.FormatText, Data: []byte("hello")},
		{Name: core.FormatHTML, Data: []byte("<b>hello</b>")},
	}, nil, now)
	if !ok {
		t.Fatal("归一化失败")
	}
	if err := r.Insert(ctx, &c); err != nil {
		t.Fatal(err)
	}
	if c.ID == 0 {
		t.Fatal("Insert 应回填 ID")
	}
	got, found, err := r.FindByHash(ctx, c.Hash)
	if err != nil || !found {
		t.Fatalf("found=%v err=%v", found, err)
	}
	if got.Preview != "hello" || got.Kind != core.KindHTML || !got.CreatedAt.Equal(now) {
		t.Errorf("元数据不符: %+v", got)
	}
	formats, err := r.LoadFormats(ctx, c.ID)
	if err != nil || len(formats) != 2 {
		t.Fatalf("formats=%v err=%v", formats, err)
	}
	for _, f := range formats {
		if f.Name == core.FormatText && string(f.Data) != "hello" {
			t.Errorf("文本内容损坏: %q", f.Data)
		}
	}
}

func TestSearchAndList(t *testing.T) {
	ctx := context.Background()
	r := openTestRepo(t)
	base := time.Now()
	for i, s := range []string{"hello world", "你好世界", "golang clipboard"} {
		c, _ := core.FromFormats([]core.Format{{Name: core.FormatText, Data: []byte(s)}}, nil, base.Add(time.Duration(i)*time.Minute))
		if err := r.Insert(ctx, &c); err != nil {
			t.Fatal(err)
		}
	}
	got, err := r.Search(ctx, "你好", 10)
	if err != nil || len(got) != 1 || got[0].Text != "你好世界" {
		t.Errorf("中文搜索: %v %+v", err, got)
	}
	// LIKE 通配符应被转义为字面量
	got, _ = r.Search(ctx, "%", 10)
	if len(got) != 0 {
		t.Errorf("%% 不应匹配全部: %+v", got)
	}
	list, err := r.List(ctx, 10)
	if err != nil || len(list) != 3 {
		t.Fatalf("list=%v err=%v", list, err)
	}
	if list[0].Text != "golang clipboard" {
		t.Errorf("应按最近使用倒序: %+v", list[0])
	}
}

func TestTrimAndPinned(t *testing.T) {
	ctx := context.Background()
	r := openTestRepo(t)
	base := time.Now()
	var ids []int64
	for i := range 4 {
		c, _ := core.FromFormats([]core.Format{{Name: core.FormatText, Data: []byte{byte('a' + i)}}}, nil, base.Add(time.Duration(i)*time.Minute))
		if err := r.Insert(ctx, &c); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, c.ID)
	}
	if err := r.SetPinned(ctx, ids[0], true); err != nil {
		t.Fatal(err)
	}
	if err := r.Trim(ctx, 2); err != nil {
		t.Fatal(err)
	}
	list, _ := r.List(ctx, 10)
	if len(list) != 3 {
		t.Fatalf("len=%d, want 3（2 未置顶 + 1 置顶）", len(list))
	}
	if !list[0].Pinned || list[0].ID != ids[0] {
		t.Errorf("置顶应排最前: %+v", list[0])
	}
	// 级联删除格式行
	if err := r.Delete(ctx, ids[3]); err != nil {
		t.Fatal(err)
	}
	formats, _ := r.LoadFormats(ctx, ids[3])
	if len(formats) != 0 {
		t.Errorf("格式行应级联删除: %+v", formats)
	}
}

func TestSettings(t *testing.T) {
	ctx := context.Background()
	r := openTestRepo(t)
	if v, _ := r.GetSetting(ctx, "capacity"); v != "" {
		t.Errorf("未设置时应为空: %q", v)
	}
	if err := r.SetSetting(ctx, "capacity", "300"); err != nil {
		t.Fatal(err)
	}
	if err := r.SetSetting(ctx, "capacity", "800"); err != nil {
		t.Fatal(err)
	}
	if v, _ := r.GetSetting(ctx, "capacity"); v != "800" {
		t.Errorf("覆盖保存失败: %q", v)
	}
}
