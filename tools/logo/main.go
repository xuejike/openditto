// logo 把 resources/logo.svg 的同一设计光栅化为 PNG（纯 Go，无外部依赖）。
// 设计坐标基于 512×512，按输出尺寸等比缩放。
//
//	go run ./tools/logo            # 生成 resources/logo.png (512)
//	go run ./tools/logo -size 1024 -o resources/logo@2x.png
package main

import (
	"flag"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
)

type rgba struct{ r, g, b float64 }

var (
	tileTop    = rgba{0x5B, 0x8C, 0xFF}
	tileBottom = rgba{0x3D, 0x63, 0xE8}
	white      = rgba{255, 255, 255}
	blue       = rgba{0x4F, 0x7C, 0xFF}
)

// rect 是设计坐标下的圆角矩形。
type rect struct{ x, y, w, h, r float64 }

func (rc rect) inside(px, py float64) bool {
	if px < rc.x || px > rc.x+rc.w || py < rc.y || py > rc.y+rc.h {
		return false
	}
	cx := clamp(px, rc.x+rc.r, rc.x+rc.w-rc.r)
	cy := clamp(py, rc.y+rc.r, rc.y+rc.h-rc.r)
	dx, dy := px-cx, py-cy
	return dx*dx+dy*dy <= rc.r*rc.r
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func lerp(a, b rgba, t float64) rgba {
	return rgba{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}

// tileColor 返回 tile 垂直渐变在高度 py 处的颜色。
func tileColor(py float64) rgba {
	return lerp(tileTop, tileBottom, clamp((py-32)/448, 0, 1))
}

func main() {
	size := flag.Int("size", 512, "输出边长（像素）")
	out := flag.String("o", "resources/logo.png", "输出 PNG 路径")
	flag.Parse()

	scale := float64(*size) / 512
	img := image.NewNRGBA(image.Rect(0, 0, *size, *size))

	tile := rect{32, 32, 448, 448, 96}
	echo := rect{186, 186, 200, 240, 22}
	board := rect{146, 150, 200, 240, 22}
	clip := rect{206, 126, 80, 44, 14}
	hole := rect{226, 140, 40, 16, 8}
	lines := []rect{
		{176, 210, 140, 14, 7},
		{176, 246, 140, 14, 7},
		{176, 282, 96, 14, 7},
	}

	for py := 0; py < *size; py++ {
		for px := 0; px < *size; px++ {
			dx, dy := (float64(px)+0.5)/scale, (float64(py)+0.5)/scale
			var c rgba
			var a float64
			switch {
			case tile.inside(dx, dy):
				c, a = tileColor(dy), 1
			default:
				continue // tile 外透明
			}
			// 依次叠加：半透明复写页 → 板身 → 夹子 → 夹子孔 → 内容线
			if echo.inside(dx, dy) {
				c, a = blend(c, a, white, 0.35)
			}
			if board.inside(dx, dy) {
				c, a = blend(c, a, white, 1)
			}
			if clip.inside(dx, dy) {
				c, a = blend(c, a, white, 1)
			}
			if hole.inside(dx, dy) {
				c, a = blend(c, a, tileColor(dy), 1)
			}
			for _, ln := range lines {
				if ln.inside(dx, dy) {
					c, a = blend(c, a, blue, 1)
				}
			}
			img.SetNRGBA(px, py, colorNRGBA(c, a))
		}
	}

	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}

// blend 把 src（不透明度 sa）叠在 dst（不透明度 da）上，返回合成色与不透明度。
func blend(dst rgba, da float64, src rgba, sa float64) (rgba, float64) {
	oa := sa + da*(1-sa)
	if oa == 0 {
		return rgba{}, 0
	}
	r := (src.r*sa + dst.r*da*(1-sa)) / oa
	g := (src.g*sa + dst.g*da*(1-sa)) / oa
	b := (src.b*sa + dst.b*da*(1-sa)) / oa
	return rgba{r, g, b}, oa
}

func colorNRGBA(c rgba, a float64) color.NRGBA {
	return color.NRGBA{uint8(c.r + 0.5), uint8(c.g + 0.5), uint8(c.b + 0.5), uint8(a*255 + 0.5)}
}
