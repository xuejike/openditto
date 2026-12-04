package core

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestFromFormatsText(t *testing.T) {
	now := time.Now()
	c, ok := FromFormats([]Format{{Name: FormatText, Data: []byte("  hello \n world  ")}}, nil, now)
	if !ok {
		t.Fatal("文本内容应被收录")
	}
	if c.Kind != KindText || c.Preview != "hello world" || c.Text != "  hello \n world  " {
		t.Errorf("kind=%s preview=%q text=%q", c.Kind, c.Preview, c.Text)
	}
	if c.Hash == "" || c.UseCount != 1 {
		t.Errorf("hash=%q useCount=%d", c.Hash, c.UseCount)
	}
}

func TestFromFormatsKindPriority(t *testing.T) {
	now := time.Now()
	png := []byte{0x89, 'P', 'N', 'G'} // 非法 PNG 也要识别为图片类型
	c, _ := FromFormats([]Format{
		{Name: FormatText, Data: []byte("fallback")},
		{Name: FormatPNG, Data: png},
	}, nil, now)
	if c.Kind != KindImage {
		t.Errorf("有图片时应判定为图片，got %s", c.Kind)
	}
	c, _ = FromFormats([]Format{
		{Name: FormatText, Data: []byte("x")},
		{Name: FormatHTML, Data: []byte("<b>x</b>")},
	}, nil, now)
	if c.Kind != KindHTML {
		t.Errorf("有 HTML 时应判定为 HTML，got %s", c.Kind)
	}
	c, _ = FromFormats([]Format{{Name: FormatURIList, Data: []byte("file:///a.txt")}}, []string{"/a.txt"}, now)
	if c.Kind != KindFiles || c.Preview != "1 个文件：a.txt" {
		t.Errorf("kind=%s preview=%q", c.Kind, c.Preview)
	}
}

func TestFromFormatsEmpty(t *testing.T) {
	if _, ok := FromFormats(nil, nil, time.Now()); ok {
		t.Error("空内容不应收录")
	}
	if _, ok := FromFormats([]Format{{Name: FormatText}}, nil, time.Now()); ok {
		t.Error("空字节不应收录")
	}
}

func TestComputeHashStable(t *testing.T) {
	a := []Format{{Name: FormatText, Data: []byte("x")}, {Name: FormatHTML, Data: []byte("<b>")}}
	b := []Format{{Name: FormatHTML, Data: []byte("<b>")}, {Name: FormatText, Data: []byte("x")}}
	if ComputeHash(a) != ComputeHash(b) {
		t.Error("格式顺序不应影响哈希")
	}
	c := []Format{{Name: FormatText, Data: []byte("y")}}
	if ComputeHash(a) == ComputeHash(c) {
		t.Error("不同内容哈希不应相同")
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("你好世界", 3); got != "你好世…" {
		t.Errorf("got %q", got)
	}
	if got := truncate("短", 10); got != "短" {
		t.Errorf("got %q", got)
	}
}

// fakeRepo 是内存版 Repository，用于测试历史服务逻辑。
type fakeRepo struct {
	clips    map[int64]*Clip
	formats  map[int64][]Format
	nextID   int64
	settings map[string]string
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{clips: map[int64]*Clip{}, formats: map[int64][]Format{}, settings: map[string]string{}}
}

func (r *fakeRepo) Insert(_ context.Context, c *Clip) error {
	r.nextID++
	c.ID = r.nextID
	clone := *c
	r.clips[c.ID] = &clone
	r.formats[c.ID] = c.Formats
	return nil
}

func (r *fakeRepo) FindByHash(_ context.Context, hash string) (Clip, bool, error) {
	for _, c := range r.clips {
		if c.Hash == hash {
			return *c, true, nil
		}
	}
	return Clip{}, false, nil
}

func (r *fakeRepo) Touch(_ context.Context, id int64, at time.Time) error {
	if c, ok := r.clips[id]; ok {
		c.LastUsedAt = at
		c.UseCount++
	}
	return nil
}

func (r *fakeRepo) sorted() []Clip {
	out := make([]Clip, 0, len(r.clips))
	for _, c := range r.clips {
		out = append(out, *c)
	}
	slices.SortFunc(out, func(a, b Clip) int {
		if a.Pinned != b.Pinned {
			if a.Pinned {
				return -1
			}
			return 1
		}
		return b.LastUsedAt.Compare(a.LastUsedAt)
	})
	return out
}

func (r *fakeRepo) List(_ context.Context, limit int) ([]Clip, error) {
	out := r.sorted()
	return out[:min(limit, len(out))], nil
}

func (r *fakeRepo) Search(_ context.Context, q string, limit int) ([]Clip, error) {
	var out []Clip
	for _, c := range r.sorted() {
		if strings.Contains(c.Preview, q) || strings.Contains(c.Text, q) {
			out = append(out, c)
		}
	}
	return out[:min(limit, len(out))], nil
}

func (r *fakeRepo) LoadFormats(_ context.Context, id int64) ([]Format, error) {
	return r.formats[id], nil
}

func (r *fakeRepo) Delete(_ context.Context, id int64) error {
	delete(r.clips, id)
	delete(r.formats, id)
	return nil
}

func (r *fakeRepo) Clear(_ context.Context) error {
	r.clips = map[int64]*Clip{}
	r.formats = map[int64][]Format{}
	return nil
}

func (r *fakeRepo) Trim(_ context.Context, keep int) error {
	var unpinned []Clip
	for _, c := range r.sorted() {
		if !c.Pinned {
			unpinned = append(unpinned, c)
		}
	}
	for _, c := range unpinned[min(keep, len(unpinned)):] {
		delete(r.clips, c.ID)
		delete(r.formats, c.ID)
	}
	return nil
}

func (r *fakeRepo) SetPinned(_ context.Context, id int64, pinned bool) error {
	if c, ok := r.clips[id]; ok {
		c.Pinned = pinned
	}
	return nil
}

func (r *fakeRepo) SetTags(_ context.Context, id int64, tags []string) error {
	if c, ok := r.clips[id]; ok {
		c.Tags = tags
	}
	return nil
}

func (r *fakeRepo) Count(_ context.Context) (int, error) { return len(r.clips), nil }

func (r *fakeRepo) GetSetting(_ context.Context, key string) (string, error) {
	return r.settings[key], nil
}

func (r *fakeRepo) SetSetting(_ context.Context, key, value string) error {
	r.settings[key] = value
	return nil
}

func TestHistoryDedup(t *testing.T) {
	ctx := context.Background()
	h := NewHistory(newFakeRepo(), 10)
	now := time.Now()
	c1, _ := FromFormats([]Format{{Name: FormatText, Data: []byte("same")}}, nil, now)
	if _, isNew, err := h.Add(ctx, c1); err != nil || !isNew {
		t.Fatalf("首次收录: isNew=%v err=%v", isNew, err)
	}
	c2, _ := FromFormats([]Format{{Name: FormatText, Data: []byte("same")}}, nil, now.Add(time.Minute))
	got, isNew, err := h.Add(ctx, c2)
	if err != nil || isNew {
		t.Fatalf("重复内容应去重: isNew=%v err=%v", isNew, err)
	}
	if got.UseCount != 2 || !got.LastUsedAt.Equal(now.Add(time.Minute)) {
		t.Errorf("去重后应更新使用信息: %+v", got)
	}
	n, _ := h.Count(ctx)
	if n != 1 {
		t.Errorf("count=%d, want 1", n)
	}
}

func TestHistoryTrimKeepsPinned(t *testing.T) {
	ctx := context.Background()
	h := NewHistory(newFakeRepo(), 10) // 先用大容量收录，避免置顶前被裁剪
	base := time.Now()
	var ids []int64
	for i := range 4 {
		c, _ := FromFormats([]Format{{Name: FormatText, Data: []byte{byte('a' + i)}}}, nil, base.Add(time.Duration(i)*time.Minute))
		got, _, err := h.Add(ctx, c)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, got.ID)
	}
	// 置顶最旧的一条，容量裁剪不应删除它
	if err := h.SetPinned(ctx, ids[0], true); err != nil {
		t.Fatal(err)
	}
	if err := h.SetLimit(ctx, 2); err != nil {
		t.Fatal(err)
	}
	clips, _ := h.Recent(ctx, 10)
	if len(clips) != 3 { // 2 条未置顶 + 1 条置顶
		t.Fatalf("len=%d, want 3", len(clips))
	}
	if !clips[0].Pinned || clips[0].ID != ids[0] {
		t.Errorf("置顶条目应排最前: %+v", clips[0])
	}
}

func TestHistorySearch(t *testing.T) {
	ctx := context.Background()
	h := NewHistory(newFakeRepo(), 10)
	now := time.Now()
	for _, s := range []string{"hello world", "你好世界", "golang clipboard"} {
		c, _ := FromFormats([]Format{{Name: FormatText, Data: []byte(s)}}, nil, now)
		if _, _, err := h.Add(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	got, err := h.Search(ctx, "你好", 10)
	if err != nil || len(got) != 1 || got[0].Text != "你好世界" {
		t.Errorf("中文搜索: %v %+v", err, got)
	}
	got, _ = h.Search(ctx, "clip", 10)
	if len(got) != 1 {
		t.Errorf("子串搜索: %+v", got)
	}
}
