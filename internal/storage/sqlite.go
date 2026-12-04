// Package storage 用 MyGo 官方 SQLite 插件（免 cgo 的预编译原生模块）
// 实现 core.Repository。FTS5 已启用，但 MVP 搜索用 LIKE，
// 中文分词友好且历史量级（数百条）下性能足够。
package storage

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"

	"openditto/internal/core"
)

// Repo 是 core.Repository 的 SQLite 实现。连接可被任意 goroutine 使用。
type Repo struct {
	db *sqlite.DB
}

// 建表语句逐条执行：插件的 Execute 只接受单条语句。
var schema = []string{
	`CREATE TABLE IF NOT EXISTS clips (
		id           INTEGER PRIMARY KEY AUTOINCREMENT,
		hash         TEXT NOT NULL UNIQUE,
		kind         TEXT NOT NULL,
		preview      TEXT NOT NULL,
		text         TEXT NOT NULL DEFAULT '',
		created_at   INTEGER NOT NULL,
		last_used_at INTEGER NOT NULL,
		use_count    INTEGER NOT NULL DEFAULT 1,
		pinned       INTEGER NOT NULL DEFAULT 0
	)`,
	`CREATE TABLE IF NOT EXISTS clip_formats (
		clip_id INTEGER NOT NULL REFERENCES clips(id) ON DELETE CASCADE,
		format  TEXT NOT NULL,
		data    BLOB NOT NULL,
		PRIMARY KEY (clip_id, format)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_clips_used ON clips(pinned DESC, last_used_at DESC)`,
	`CREATE TABLE IF NOT EXISTS settings (
		key   TEXT PRIMARY KEY,
		value TEXT NOT NULL
	)`,
}

// Open 打开（或创建）数据库并初始化表结构。path 的父目录必须已存在。
func Open(ctx context.Context, path string) (*Repo, error) {
	db, err := sqlite.Open(ctx, path, sqlite.OpenOptions{})
	if err != nil {
		return nil, err
	}
	for _, stmt := range schema {
		if _, err := db.Execute(ctx, stmt); err != nil {
			db.Close()
			return nil, fmt.Errorf("初始化表结构: %w", err)
		}
	}
	return &Repo{db: db}, nil
}

// Close 关闭数据库连接。
func (r *Repo) Close() error { return r.db.Close() }

// Insert 在一个事务里写入剪辑元数据与全部格式，回填 c.ID。
func (r *Repo) Insert(ctx context.Context, c *core.Clip) error {
	stmts := []sqlite.Statement{{
		SQL: `INSERT INTO clips (hash, kind, preview, text, created_at, last_used_at, use_count, pinned)
		      VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		Args: []any{c.Hash, string(c.Kind), c.Preview, c.Text,
			c.CreatedAt.Unix(), c.LastUsedAt.Unix(), c.UseCount, boolInt(c.Pinned)},
	}}
	results, err := r.db.Transaction(ctx, stmts)
	if err != nil {
		return err
	}
	c.ID = results[0].LastInsertID
	if len(c.Formats) == 0 {
		return nil
	}
	stmts = stmts[:0]
	for _, f := range c.Formats {
		stmts = append(stmts, sqlite.Statement{
			SQL:  `INSERT INTO clip_formats (clip_id, format, data) VALUES (?, ?, ?)`,
			Args: []any{c.ID, f.Name, f.Data},
		})
	}
	_, err = r.db.Transaction(ctx, stmts)
	return err
}

// FindByHash 按哈希查找元数据。
func (r *Repo) FindByHash(ctx context.Context, hash string) (core.Clip, bool, error) {
	rows, err := r.db.Query(ctx, `SELECT `+clipCols+` FROM clips WHERE hash = ?`, hash)
	if err != nil {
		return core.Clip{}, false, err
	}
	if len(rows.Values) == 0 {
		return core.Clip{}, false, nil
	}
	return scanClip(rows.Values[0]), true, nil
}

// Touch 更新最近使用时间并累加使用次数。
func (r *Repo) Touch(ctx context.Context, id int64, at time.Time) error {
	_, err := r.db.Execute(ctx,
		`UPDATE clips SET last_used_at = ?, use_count = use_count + 1 WHERE id = ?`,
		at.Unix(), id)
	return err
}

const clipCols = `id, hash, kind, preview, text, created_at, last_used_at, use_count, pinned`

// List 置顶优先，其余按最近使用倒序。
func (r *Repo) List(ctx context.Context, limit int) ([]core.Clip, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+clipCols+` FROM clips ORDER BY pinned DESC, last_used_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	return scanClips(rows.Values), nil
}

// Search 对预览与完整文本做不区分大小写的包含匹配。
func (r *Repo) Search(ctx context.Context, query string, limit int) ([]core.Clip, error) {
	pattern := "%" + escapeLike(query) + "%"
	rows, err := r.db.Query(ctx,
		`SELECT `+clipCols+` FROM clips
		 WHERE preview LIKE ? ESCAPE '\' OR text LIKE ? ESCAPE '\'
		 ORDER BY pinned DESC, last_used_at DESC LIMIT ?`,
		pattern, pattern, limit)
	if err != nil {
		return nil, err
	}
	return scanClips(rows.Values), nil
}

// LoadFormats 加载一条剪辑的全部原始格式。
func (r *Repo) LoadFormats(ctx context.Context, id int64) ([]core.Format, error) {
	rows, err := r.db.Query(ctx,
		`SELECT format, data FROM clip_formats WHERE clip_id = ? ORDER BY format`, id)
	if err != nil {
		return nil, err
	}
	formats := make([]core.Format, 0, len(rows.Values))
	for _, row := range rows.Values {
		name, _ := row[0].(string)
		data, _ := row[1].([]byte)
		formats = append(formats, core.Format{Name: name, Data: data})
	}
	return formats, nil
}

// Delete 删除一条剪辑（格式行由外键级联删除）。
func (r *Repo) Delete(ctx context.Context, id int64) error {
	_, err := r.db.Execute(ctx, `DELETE FROM clips WHERE id = ?`, id)
	return err
}

// Clear 清空全部历史。
func (r *Repo) Clear(ctx context.Context) error {
	_, err := r.db.Execute(ctx, `DELETE FROM clips`)
	return err
}

// Trim 只保留最近 keep 条未置顶剪辑。
func (r *Repo) Trim(ctx context.Context, keep int) error {
	_, err := r.db.Execute(ctx,
		`DELETE FROM clips WHERE pinned = 0 AND id NOT IN (
			SELECT id FROM clips WHERE pinned = 0 ORDER BY last_used_at DESC LIMIT ?
		)`, keep)
	return err
}

// SetPinned 切换置顶状态。
func (r *Repo) SetPinned(ctx context.Context, id int64, pinned bool) error {
	_, err := r.db.Execute(ctx, `UPDATE clips SET pinned = ? WHERE id = ?`, boolInt(pinned), id)
	return err
}

// Count 返回历史总条数。
func (r *Repo) Count(ctx context.Context) (int, error) {
	rows, err := r.db.Query(ctx, `SELECT COUNT(*) FROM clips`)
	if err != nil {
		return 0, err
	}
	n, _ := rows.Values[0][0].(int64)
	return int(n), nil
}

// GetSetting 读取设置项；不存在时返回空串。
func (r *Repo) GetSetting(ctx context.Context, key string) (string, error) {
	rows, err := r.db.Query(ctx, `SELECT value FROM settings WHERE key = ?`, key)
	if err != nil {
		return "", err
	}
	if len(rows.Values) == 0 {
		return "", nil
	}
	v, _ := rows.Values[0][0].(string)
	return v, nil
}

// SetSetting 保存设置项（存在则覆盖）。
func (r *Repo) SetSetting(ctx context.Context, key, value string) error {
	_, err := r.db.Execute(ctx,
		`INSERT INTO settings (key, value) VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

// scanClip 把一行查询结果转为剪辑元数据。
// 列序与 clipCols 一致：id, hash, kind, preview, text, created_at, last_used_at, use_count, pinned。
func scanClip(row []any) core.Clip {
	id, _ := row[0].(int64)
	hash, _ := row[1].(string)
	kind, _ := row[2].(string)
	preview, _ := row[3].(string)
	text, _ := row[4].(string)
	created, _ := row[5].(int64)
	used, _ := row[6].(int64)
	count, _ := row[7].(int64)
	pinned, _ := row[8].(int64)
	return core.Clip{
		ID:         id,
		Hash:       hash,
		Kind:       core.Kind(kind),
		Preview:    preview,
		Text:       text,
		CreatedAt:  time.Unix(created, 0),
		LastUsedAt: time.Unix(used, 0),
		UseCount:   int(count),
		Pinned:     pinned != 0,
	}
}

func scanClips(rows [][]any) []core.Clip {
	clips := make([]core.Clip, 0, len(rows))
	for _, row := range rows {
		clips = append(clips, scanClip(row))
	}
	return clips
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// escapeLike 转义 LIKE 通配符，配合 ESCAPE '\' 使用。
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
