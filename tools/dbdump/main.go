// dbdump 是开发辅助工具：只读打开 openDitto 数据库并列出最近的历史条目，
// 用于运行时验证监听收录与搜索是否正常。
//
//	go run ./tools/dbdump             # 列出最近 10 条
//	go run ./tools/dbdump -s nihao    # 按关键词/拼音搜索
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"openditto/internal/core"
	"openditto/internal/storage"
)

func main() {
	path := filepath.Join(os.Getenv("APPDATA"), "openDitto", "openditto.db")
	query := ""
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "-s" {
		if len(args) < 2 {
			log.Fatal("用法: dbdump -s 查询词 [数据库路径]")
		}
		query = args[1]
		args = args[2:]
	}
	if len(args) > 0 {
		path = args[0]
	}
	ctx := context.Background()
	repo, err := storage.Open(ctx, path)
	if err != nil {
		log.Fatal(err)
	}
	defer repo.Close()
	var clips []core.Clip
	if query == "" {
		clips, err = repo.List(ctx, 10)
	} else {
		clips, err = repo.Search(ctx, query, 10)
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("共 %d 条:\n", len(clips))
	for _, c := range clips {
		fmt.Printf("  [%d] %s | %s | %s | 使用%d次\n", c.ID, c.Kind, c.LastUsedAt.Format("15:04:05"), c.Preview, c.UseCount)
		if query != "" {
			fmt.Printf("        拼音: %s | 首字母: %s\n", short(c.Pinyin), short(c.Initials))
		}
		formats, err := repo.LoadFormats(ctx, c.ID)
		if err != nil {
			log.Print(err)
			continue
		}
		for _, f := range formats {
			fmt.Printf("        - %s (%d 字节)\n", f.Name, len(f.Data))
		}
	}
}

// short 截断过长的索引显示。
func short(s string) string {
	r := []rune(s)
	if len(r) <= 80 {
		return s
	}
	return string(r[:80]) + "…"
}
