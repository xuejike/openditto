package core

import (
	"context"
	"sync"
	"time"
)

// Repository 是历史持久化接口，由 storage 包实现。
// 所有方法都可能被多个 goroutine 调用，实现需自行保证并发安全。
type Repository interface {
	// Insert 写入新剪辑及其全部格式，成功后回填 c.ID。
	Insert(ctx context.Context, c *Clip) error
	// FindByHash 按哈希查找剪辑元数据（不含 Formats）。
	FindByHash(ctx context.Context, hash string) (Clip, bool, error)
	// Touch 更新最近使用时间并将使用次数 +1。
	Touch(ctx context.Context, id int64, at time.Time) error
	// List 返回最近的剪辑元数据：置顶优先，其余按最近使用倒序。
	List(ctx context.Context, limit int) ([]Clip, error)
	// Search 按关键词搜索预览与完整文本，排序规则同 List。
	Search(ctx context.Context, query string, limit int) ([]Clip, error)
	// LoadFormats 加载一条剪辑的全部原始格式，用于回贴。
	LoadFormats(ctx context.Context, id int64) ([]Format, error)
	Delete(ctx context.Context, id int64) error
	Clear(ctx context.Context) error
	// Trim 只保留最近 keep 条未置顶剪辑，置顶剪辑不受影响。
	Trim(ctx context.Context, keep int) error
	SetPinned(ctx context.Context, id int64, pinned bool) error
	// SetTags 覆盖一条剪辑的标签。
	SetTags(ctx context.Context, id int64, tags []string) error
	Count(ctx context.Context) (int, error)
	// 设置项读写（容量、热键等）。
	GetSetting(ctx context.Context, key string) (string, error)
	SetSetting(ctx context.Context, key, value string) error
}

// History 是历史管理服务：去重、容量控制，并在数据变化时通知 UI。
type History struct {
	mu       sync.Mutex
	repo     Repository
	limit    int
	onChange func()
}

// NewHistory 创建历史服务，limit 为未置顶剪辑的容量上限。
func NewHistory(repo Repository, limit int) *History {
	if limit <= 0 {
		limit = 500
	}
	return &History{repo: repo, limit: limit}
}

// SetOnChange 注册数据变化回调（新增/删除/清空/置顶等）。
// 回调可能在任意 goroutine 触发，UI 侧需自行切回主线程。
func (h *History) SetOnChange(fn func()) {
	h.mu.Lock()
	h.onChange = fn
	h.mu.Unlock()
}

func (h *History) notify() {
	h.mu.Lock()
	fn := h.onChange
	h.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// Add 收录一条剪辑：哈希命中则更新使用信息（去重），否则插入并按容量裁剪。
// 返回最终剪辑与是否为新条目。回调在解锁后触发，避免与 UI 侧重入死锁。
func (h *History) Add(ctx context.Context, c Clip) (Clip, bool, error) {
	h.mu.Lock()
	existing, ok, err := h.repo.FindByHash(ctx, c.Hash)
	if err != nil {
		h.mu.Unlock()
		return Clip{}, false, err
	}
	if ok {
		err = h.repo.Touch(ctx, existing.ID, c.LastUsedAt)
		fn := h.onChange
		h.mu.Unlock()
		if err != nil {
			return Clip{}, false, err
		}
		existing.LastUsedAt = c.LastUsedAt
		existing.UseCount++
		if fn != nil {
			fn()
		}
		return existing, false, nil
	}
	err = h.repo.Insert(ctx, &c)
	if err == nil {
		err = h.repo.Trim(ctx, h.limit)
	}
	fn := h.onChange
	h.mu.Unlock()
	if err != nil {
		return Clip{}, false, err
	}
	if fn != nil {
		fn()
	}
	return c, true, nil
}

// Recent 返回最近 n 条剪辑元数据。
func (h *History) Recent(ctx context.Context, n int) ([]Clip, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.repo.List(ctx, n)
}

// Search 按关键词搜索；空关键词等价于 Recent。
func (h *History) Search(ctx context.Context, query string, n int) ([]Clip, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if query == "" {
		return h.repo.List(ctx, n)
	}
	return h.repo.Search(ctx, query, n)
}

// Formats 加载回贴所需的原始格式。
func (h *History) Formats(ctx context.Context, id int64) ([]Format, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.repo.LoadFormats(ctx, id)
}

// Touch 记录一次使用（回贴成功后调用）。
func (h *History) Touch(ctx context.Context, id int64) error {
	h.mu.Lock()
	err := h.repo.Touch(ctx, id, time.Now())
	h.mu.Unlock()
	if err == nil {
		h.notify()
	}
	return err
}

// Delete 删除一条剪辑。
func (h *History) Delete(ctx context.Context, id int64) error {
	h.mu.Lock()
	err := h.repo.Delete(ctx, id)
	h.mu.Unlock()
	if err == nil {
		h.notify()
	}
	return err
}

// Clear 清空全部历史（含置顶）。
func (h *History) Clear(ctx context.Context) error {
	h.mu.Lock()
	err := h.repo.Clear(ctx)
	h.mu.Unlock()
	if err == nil {
		h.notify()
	}
	return err
}

// SetPinned 切换置顶。
func (h *History) SetPinned(ctx context.Context, id int64, pinned bool) error {
	h.mu.Lock()
	err := h.repo.SetPinned(ctx, id, pinned)
	h.mu.Unlock()
	if err == nil {
		h.notify()
	}
	return err
}

// SetTags 覆盖一条剪辑的标签。
func (h *History) SetTags(ctx context.Context, id int64, tags []string) error {
	h.mu.Lock()
	err := h.repo.SetTags(ctx, id, tags)
	h.mu.Unlock()
	if err == nil {
		h.notify()
	}
	return err
}

// Limit 返回当前容量上限。
func (h *History) Limit() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.limit
}

// SetLimit 更新容量上限并立即裁剪。
func (h *History) SetLimit(ctx context.Context, n int) error {
	if n <= 0 {
		n = 500
	}
	h.mu.Lock()
	h.limit = n
	err := h.repo.Trim(ctx, n)
	h.mu.Unlock()
	if err == nil {
		h.notify()
	}
	return err
}

// Count 返回历史总条数。
func (h *History) Count(ctx context.Context) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.repo.Count(ctx)
}

// Setting 读取设置项；不存在时返回 def。
func (h *History) Setting(ctx context.Context, key, def string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	v, err := h.repo.GetSetting(ctx, key)
	if err != nil || v == "" {
		return def
	}
	return v
}

// SaveSetting 保存设置项。
func (h *History) SaveSetting(ctx context.Context, key, value string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.repo.SetSetting(ctx, key, value)
}
