package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"openditto/internal/core"
)

// 标签写入/覆盖/读取，以及 #标签 搜索与文本+标签组合搜索。
func TestTagsAndTagSearch(t *testing.T) {
	ctx := context.Background()
	repo, err := Open(ctx, filepath.Join(t.TempDir(), "tags.db"))
	if err != nil {
		t.Skipf("SQLite 原生模块不可用: %v", err)
	}
	t.Cleanup(func() { repo.Close() })

	now := time.Now()
	mk := func(text string, tags []string) core.Clip {
		c, ok := core.FromFormats([]core.Format{{Name: core.FormatText, Data: []byte(text)}}, nil, now)
		if !ok {
			t.Fatal("归一化失败")
		}
		c.Tags = tags
		if err := repo.Insert(ctx, &c); err != nil {
			t.Fatal(err)
		}
		return c
	}
	a := mk("alpha report", []string{"work"})
	mk("beta note", []string{"home"})

	// 读取带标签。
	list, err := repo.List(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, c := range list {
		if c.ID == a.ID {
			found = true
			if len(c.Tags) != 1 || c.Tags[0] != "work" {
				t.Fatalf("标签读取=%v", c.Tags)
			}
		}
	}
	if !found {
		t.Fatal("未找到插入条目")
	}

	// 覆盖标签。
	if err := repo.SetTags(ctx, a.ID, []string{"home", "urgent"}); err != nil {
		t.Fatal(err)
	}
	// #home 应命中两条；#work 不再命中 a。
	home, err := repo.Search(ctx, "#home", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(home) != 2 {
		t.Fatalf("#home 命中=%d, want 2", len(home))
	}
	work, err := repo.Search(ctx, "#work", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(work) != 0 {
		t.Fatalf("#work 命中=%d, want 0", len(work))
	}
	// 标签精确匹配：#hom 不应命中 home（哨兵逗号）。
	hom, err := repo.Search(ctx, "#hom", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hom) != 0 {
		t.Fatalf("#hom 误命中=%d", len(hom))
	}
	// 文本+标签组合。
	comb, err := repo.Search(ctx, "#home alpha", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(comb) != 1 || comb[0].ID != a.ID {
		t.Fatalf("#home alpha 命中=%v", comb)
	}
}
