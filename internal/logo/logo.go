// Package logo 以纯 Go 光栅化 openDitto 品牌图形（与 resources/logo.svg 同一设计）：
// 蓝色圆角 tile + 白色剪贴板 + 偏移的半透明"复写页"（呼应 Ditto = 再复制一次）。
// 提供全色 logo（窗口/打包图标）与小尺寸托盘简化版（含 macOS 单色模板版）。
package logo

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

type rgba struct{ r, g, b float64 }

var (
	tileTop    = rgba{0x5B, 0x8C, 0xFF}
	tileBottom = rgba{0x3D, 0x63, 0xE8}
	white      = rgba{255, 255, 255}
	blue       = rgba{0x4F, 0x7C, 0xFF}
	black      = rgba{0, 0, 0}
)

// rect 是 512 设计坐标下的圆角矩形。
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

func toNRGBA(c rgba, a float64) color.NRGBA {
	return color.NRGBA{uint8(c.r + 0.5), uint8(c.g + 0.5), uint8(c.b + 0.5), uint8(a*255 + 0.5)}
}

// Render 光栅化全色 logo 到 size×size（tile 外透明）。
func Render(size int) *image.NRGBA {
	scale := float64(size) / 512
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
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
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			dx, dy := (float64(px)+0.5)/scale, (float64(py)+0.5)/scale
			if !tile.inside(dx, dy) {
				continue
			}
			c, a := tileColor(dy), 1.0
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
			img.SetNRGBA(px, py, toNRGBA(c, a))
		}
	}
	return img
}

// Tray 光栅化托盘简化版：去掉内容线与夹子孔、加粗板身，保证 16–32px 可读。
// template 为 true 时输出单色（黑）剪影供 macOS 模板着色，不含蓝色 tile。
func Tray(size int, template bool) *image.NRGBA {
	scale := float64(size) / 512
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	tile := rect{32, 32, 448, 448, 96}
	echo := rect{196, 196, 200, 240, 24}
	board := rect{136, 140, 220, 260, 24}
	clip := rect{196, 112, 100, 52, 16}
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			dx, dy := (float64(px)+0.5)/scale, (float64(py)+0.5)/scale
			var c rgba
			var a float64
			if template {
				// 单色剪影：复写页半透明、板身与夹子实心。
				if echo.inside(dx, dy) {
					c, a = blend(c, a, black, 0.4)
				}
				if board.inside(dx, dy) || clip.inside(dx, dy) {
					c, a = blend(c, a, black, 1)
				}
			} else {
				if !tile.inside(dx, dy) {
					continue
				}
				c, a = tileColor(dy), 1
				if echo.inside(dx, dy) {
					c, a = blend(c, a, white, 0.35)
				}
				if board.inside(dx, dy) || clip.inside(dx, dy) {
					c, a = blend(c, a, white, 1)
				}
			}
			if a == 0 {
				continue
			}
			img.SetNRGBA(px, py, toNRGBA(c, a))
		}
	}
	return img
}

// PNG 返回全色 logo 的 PNG 字节。
func PNG(size int) []byte { return encode(Render(size)) }

// TrayPNG 返回托盘简化版的 PNG 字节。
func TrayPNG(size int, template bool) []byte { return encode(Tray(size, template)) }

func encode(img image.Image) []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}
