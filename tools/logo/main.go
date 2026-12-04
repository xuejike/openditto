// logo 把 internal/logo 的品牌图形光栅化为 PNG（纯 Go，无外部依赖）。
// 设计坐标基于 512×512，按输出尺寸等比缩放；与 resources/logo.svg 同一设计。
//
//	go run ./tools/logo                       # 全色 logo → resources/logo.png (512)
//	go run ./tools/logo -size 1024 -o resources/logo@2x.png
//	go run ./tools/logo -tray -size 32 -o build/tray.png
//	go run ./tools/logo -tray -template -size 32 -o build/tray-template.png
package main

import (
	"flag"
	"log"
	"os"

	"openditto/internal/logo"
)

func main() {
	size := flag.Int("size", 512, "输出边长（像素）")
	out := flag.String("o", "resources/logo.png", "输出 PNG 路径")
	tray := flag.Bool("tray", false, "输出托盘简化版（去内容线/夹子孔、加粗板身）")
	template := flag.Bool("template", false, "托盘单色模板版（macOS 着色用），需配合 -tray")
	flag.Parse()

	var data []byte
	if *tray {
		data = logo.TrayPNG(*size, *template)
	} else {
		data = logo.PNG(*size)
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		log.Fatal(err)
	}
}
