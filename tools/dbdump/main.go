// dbdump 是开发辅助工具：只读打开 openDitto 数据库并列出最近的历史条目，
// 用于运行时验证监听收录是否正常。
//
//	go run ./tools/dbdump [数据库路径]
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"openditto/internal/storage"
)

func main() {
	path := filepath.Join(os.Getenv("APPDATA"), "openDitto", "openditto.db")
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	ctx := context.Background()
	repo, err := storage.Open(ctx, path)
	if err != nil {
		log.Fatal(err)
	}
	defer repo.Close()
	clips, err := repo.List(ctx, 10)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("共 %d 条（最近 10 条）:\n", len(clips))
	for _, c := range clips {
		fmt.Printf("  [%d] %s | %s | %s | 使用%d次\n", c.ID, c.Kind, c.LastUsedAt.Format("15:04:05"), c.Preview, c.UseCount)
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
