package logo

import (
	"image/color"
	"testing"
)

// 全色 logo：尺寸正确、tile 内不透明、tile 外透明、中心为白色板身。
func TestRender(t *testing.T) {
	const size = 64
	img := Render(size)
	if b := img.Bounds(); b.Dx() != size || b.Dy() != size {
		t.Fatalf("尺寸=%v, want %d", b, size)
	}
	// 角落（tile 外）应透明。
	if _, _, _, a := img.At(1, 1).RGBA(); a != 0 {
		t.Errorf("tile 外角落应透明, alpha=%d", a)
	}
	// tile 内边缘（非圆角处）应不透明。
	if _, _, _, a := img.At(size/2, 4).RGBA(); a == 0 {
		t.Errorf("tile 内应不透明")
	}
	// 板身空白处（避开内容线）应为白色。
	r, g, b, a := img.At(size*200/512, size*320/512).RGBA()
	if a == 0 || r < 0xf000 || g < 0xf000 || b < 0xf000 {
		t.Errorf("中心应为白色板身, got rgba=%d,%d,%d,%d", r, g, b, a)
	}
}

// 托盘彩色版：tile 内不透明、中心白色；模板版：无 tile、中心黑色剪影、角落透明。
func TestTray(t *testing.T) {
	const size = 32
	col := Tray(size, false)
	if _, _, _, a := col.At(1, 1).RGBA(); a != 0 {
		t.Errorf("彩色托盘 tile 外应透明")
	}
	if _, _, _, a := col.At(size/2, size/2).RGBA(); a == 0 {
		t.Errorf("彩色托盘中心应不透明")
	}
	tpl := Tray(size, true)
	if _, _, _, a := tpl.At(1, 1).RGBA(); a != 0 {
		t.Errorf("模板版角落应透明")
	}
	r, g, b, a := tpl.At(size/2, size/2).RGBA()
	if a == 0 || r > 0x1000 || g > 0x1000 || b > 0x1000 {
		t.Errorf("模板版中心应为黑色剪影, got rgba=%d,%d,%d,%d", r, g, b, a)
	}
	// 模板版不应含蓝色 tile：取 tile 边缘一点（彩色版不透明处）应为透明或黑。
	rr, gg, bb, _ := tpl.At(size/2, 2).RGBA()
	if rr > 0x1000 || gg > 0x1000 || bb > 0x1000 {
		t.Errorf("模板版不应有彩色 tile")
	}
}

// PNG 字节非空且为合法 PNG 魔数。
func TestPNG(t *testing.T) {
	for _, data := range [][]byte{PNG(32), TrayPNG(32, false), TrayPNG(32, true)} {
		if len(data) < 8 || string(data[1:4]) != "PNG" {
			t.Errorf("非法 PNG 头: %v", data[:8])
		}
	}
}

// 确保 toNRGBA 不溢出（alpha=1 → 255）。
func TestToNRGBA(t *testing.T) {
	c := toNRGBA(rgba{255, 255, 255}, 1)
	if c != (color.NRGBA{R: 255, G: 255, B: 255, A: 255}) {
		t.Errorf("toNRGBA 白=%v", c)
	}
}
