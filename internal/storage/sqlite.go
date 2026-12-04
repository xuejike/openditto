// Package storage 用 MyGo 官方 SQLite 插件（免 cgo 的预编译原生模块）
// 实现 core.Repository。FTS5 已启用，但 MVP 搜索用 LIKE，
// 中文分词友好且历史量级（数百条）下性能足够。
// 拼音搜索：clips 表带 pinyin/initials 索引列，ASCII 查询同时匹配它们。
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
		pinyin       TEXT,
		initials     TEXT,
		created_at   INTEGER NOT NULL,
		last_used_at INTEGER NOT NULL,
		use_count    INTEGER NOT NULL DEFAULT 1,
		pinned       INTEGER NOT NULL DEFAULT 0,
		tags         TEXT NOT NULL DEFAULT ''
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
	if err := migratePinyin(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("迁移拼音索引: %w", err)
	}
	if err := migrateTags(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("迁移标签列: %w", err)
	}
	return &Repo{db: db}, nil
}

// migrateTags 为旧版数据库补充标签列（默认空串，无需回填）。
func migrateTags(ctx context.Context, db *sqlite.DB) error {
	rows, err := db.Query(ctx, `PRAGMA table_info(clips)`)
	if err != nil {
		return err
	}
	for _, row := range rows.Values {
		if name, _ := row[1].(string); name == "tags" {
			return nil // 已是新结构
		}
	}
	_, err = db.Execute(ctx, `ALTER TABLE clips ADD COLUMN tags TEXT NOT NULL DEFAULT ''`)
	return err
}

// migratePinyin 为旧版数据库补充拼音索引列，并回填已有条目。
// 以 pinyin 列是否存在判断新旧；旧行该列为 NULL，回填后不再重复处理。
func migratePinyin(ctx context.Context, db *sqlite.DB) error {
	rows, err := db.Query(ctx, `PRAGMA table_info(clips)`)
	if err != nil {
		return err
	}
	for _, row := range rows.Values {
		if name, _ := row[1].(string); name == "pinyin" {
			return nil // 已是新结构
		}
	}
	for _, stmt := range []string{
		`ALTER TABLE clips ADD COLUMN pinyin TEXT`,
		`ALTER TABLE clips ADD COLUMN initials TEXT`,
	} {
		if _, err := db.Execute(ctx, stmt); err != nil {
			return err
		}
	}
	// 回填只取文本前 PinyinMaxRunes 个字符，与新条目索引上限一致。
	rows, err = db.Query(ctx,
		fmt.Sprintf(`SELECT id, preview, substr(text, 1, %d) FROM clips WHERE pinyin IS NULL`, core.PinyinMaxRunes))
	if err != nil {
		return err
	}
	stmts := make([]sqlite.Statement, 0, len(rows.Values))
	for _, row := range rows.Values {
		id, _ := row[0].(int64)
		preview, _ := row[1].(string)
		text, _ := row[2].(string)
		src := text
		if src == "" {
			src = preview
		}
		full, initials := core.PinyinIndex(src)
		stmts = append(stmts, sqlite.Statement{
			SQL:  `UPDATE clips SET pinyin = ?, initials = ? WHERE id = ?`,
			Args: []any{full, initials, id},
		})
	}
	if len(stmts) > 0 {
		if _, err := db.Transaction(ctx, stmts); err != nil {
			return err
		}
	}
	return nil
}

// Close 关闭数据库连接。
func (r *Repo) Close() error { return r.db.Close() }

// Insert 在一个事务里写入剪辑元数据与全部格式，回填 c.ID。
func (r *Repo) Insert(ctx context.Context, c *core.Clip) error {
	stmts := []sqlite.Statement{{
		SQL: `INSERT INTO clips (hash, kind, preview, text, pinyin, initials, created_at, last_used_at, use_count, pinned, tags)
		      VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		Args: []any{c.Hash, string(c.Kind), c.Preview, c.Text, c.Pinyin, c.Initials,
			c.CreatedAt.Unix(), c.LastUsedAt.Unix(), c.UseCount, boolInt(c.Pinned), core.JoinTags(c.Tags)},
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

const clipCols = `id, hash, kind, preview, text, created_at, last_used_at, use_count, pinned, pinyin, initials, tags`

// List 置顶优先，其余按最近使用倒序。
func (r *Repo) List(ctx context.Context, limit int) ([]core.Clip, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+clipCols+` FROM clips ORDER BY pinned DESC, last_used_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	return scanClips(rows.Values), nil
}

// Search 对预览与完整文本做不区分大小写的包含匹配；
// 查询归一化（小写、去空白）后同时匹配拼音/首字母索引，
// 让 "nihao"、"nh" 也能找到“你好”。
// 支持 "#标签" 过滤：以 # 开头的词按标签精确匹配，与其余文本条件取交集。
// 排序：首字母命中优先于全拼命中，避免短首字母查询被全拼子串误配淹没。
func (r *Repo) Search(ctx context.Context, query string, limit int) ([]core.Clip, error) {
	tags, rest := core.SplitTagQuery(query)
	if rest == "" && len(tags) == 0 {
		return r.List(ctx, limit)
	}
	var conds []string
	var whereArgs, orderArgs []any
	order := ` ORDER BY pinned DESC, last_used_at DESC LIMIT ?`
	if rest != "" {
		pattern := "%" + escapeLike(rest) + "%"
		textCond := `(preview LIKE ? ESCAPE '\' OR text LIKE ? ESCAPE '\'`
		whereArgs = append(whereArgs, pattern, pattern)
		if py := core.NormalizePinyin(rest); py != "" {
			pyPattern := "%" + escapeLike(py) + "%"
			textCond += ` OR pinyin LIKE ? ESCAPE '\' OR initials LIKE ? ESCAPE '\'`
			whereArgs = append(whereArgs, pyPattern, pyPattern)
			order = ` ORDER BY pinned DESC,
				CASE WHEN initials LIKE ? ESCAPE '\' THEN 0
				     WHEN pinyin LIKE ? ESCAPE '\' THEN 1 ELSE 2 END,
				last_used_at DESC LIMIT ?`
			orderArgs = append(orderArgs, pyPattern, pyPattern)
		}
		textCond += `)`
		conds = append(conds, textCond)
	}
	for _, tag := range tags {
		conds = append(conds, `tags LIKE ? ESCAPE '\'`)
		whereArgs = append(whereArgs, "%,"+escapeLike(tag)+",%")
	}
	sql := `SELECT ` + clipCols + ` FROM clips WHERE ` + strings.Join(conds, " AND ") + order
	args := append(whereArgs, orderArgs...)
	args = append(args, limit)
	rows, err := r.db.Query(ctx, sql, args...)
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

// SetTags 覆盖一条剪辑的标签（哨兵逗号包裹存储）。
func (r *Repo) SetTags(ctx context.Context, id int64, tags []string) error {
	_, err := r.db.Execute(ctx, `UPDATE clips SET tags = ? WHERE id = ?`, core.JoinTags(tags), id)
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
// 列序与 clipCols 一致：id, hash, kind, preview, text, created_at, last_used_at,
// use_count, pinned, pinyin, initials, tags。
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
	pinyin, _ := row[9].(string)
	initials, _ := row[10].(string)
	tags, _ := row[11].(string)
	return core.Clip{
		ID:         id,
		Hash:       hash,
		Kind:       core.Kind(kind),
		Preview:    preview,
		Text:       text,
		Pinyin:     pinyin,
		Initials:   initials,
		CreatedAt:  time.Unix(created, 0),
		LastUsedAt: time.Unix(used, 0),
		UseCount:   int(count),
		Pinned:     pinned != 0,
		Tags:       core.SplitTags(tags),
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
