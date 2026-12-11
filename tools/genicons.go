//go:build ignore

// 托盘图标生成器：用矢量在指定像素尺寸上重绘，保证小尺寸也清晰。
// 用法：go run tools/genicons.go   （输出到 internal/assets/icons）
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	"golang.org/x/image/vector"
)

const outDir = "internal/assets/icons"

// grid 是设计稿基准网格，所有坐标都按它定义，再缩放到目标像素尺寸
const grid = 64.0

type pt [2]float32

func main() {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}

	writePNG(filepath.Join(outDir, "tray-regular.png"), regular(64))
	writePNG(filepath.Join(outDir, "tray-template.png"), template(64))
	writePNG(filepath.Join(outDir, "preview.png"), preview())
	// .app 图标：1024 起，后续用 iconutil 打成 icns
	writePNG(filepath.Join(outDir, "appicon.png"), regular(1024))
	writeICO(filepath.Join(outDir, "tray.ico"), []int{16, 20, 24, 32, 48, 64, 128})

	fmt.Println("已生成:", outDir)
}

// regular 彩色版：圆角蓝底 + 白色双向箭头（Windows / 通用）
func regular(size int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	roundedRect(img, size, 2, 2, grid-2, grid-2, 15, color.RGBA{0x0A, 0x84, 0xFF, 0xFF})
	arrows(img, size, color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}, 1)
	return img
}

// template 模板版：透明底 + 纯黑箭头，macOS 菜单栏按深浅色自动反相
func template(size int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	arrows(img, size, color.RGBA{0, 0, 0, 0xFF}, 0.92)
	return img
}

// arrows 双向箭头：上排向右、下排向左，象征两台设备来回传
func arrows(img *image.RGBA, size int, c color.Color, scale float64) {
	k := float64(size) / grid
	cx, cy := grid/2, grid/2
	p := func(x, y float64) pt {
		return pt{float32((cx + (x-cx)*scale) * k), float32((cy + (y-cy)*scale) * k)}
	}

	thick := 4.8
	shapes := []func(*vector.Rasterizer){
		rectPath(p(16, 21), p(39, 21+thick)),
		triPath(p(39, 16.4), p(52, 23.4), p(39, 30.4)),
		rectPath(p(25, 42-thick), p(48, 42)),
		triPath(p(25, 32.6), p(12, 39.6), p(25, 46.6)),
	}
	for _, shape := range shapes {
		r := vector.NewRasterizer(size, size)
		shape(r)
		r.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{})
	}
}

func roundedRect(img *image.RGBA, size int, x0, y0, x1, y1, r float64, c color.Color) {
	k := float64(size) / grid
	f := func(v float64) float32 { return float32(v * k) }
	rr := vector.NewRasterizer(size, size)
	rr.MoveTo(f(x0+r), f(y0))
	rr.LineTo(f(x1-r), f(y0))
	rr.QuadTo(f(x1), f(y0), f(x1), f(y0+r))
	rr.LineTo(f(x1), f(y1-r))
	rr.QuadTo(f(x1), f(y1), f(x1-r), f(y1))
	rr.LineTo(f(x0+r), f(y1))
	rr.QuadTo(f(x0), f(y1), f(x0), f(y1-r))
	rr.LineTo(f(x0), f(y0+r))
	rr.QuadTo(f(x0), f(y0), f(x0+r), f(y0))
	rr.ClosePath()
	rr.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{})
}

func rectPath(a, b pt) func(*vector.Rasterizer) {
	return func(r *vector.Rasterizer) {
		r.MoveTo(a[0], a[1])
		r.LineTo(b[0], a[1])
		r.LineTo(b[0], b[1])
		r.LineTo(a[0], b[1])
		r.ClosePath()
	}
}

func triPath(a, b, c pt) func(*vector.Rasterizer) {
	return func(r *vector.Rasterizer) {
		r.MoveTo(a[0], a[1])
		r.LineTo(b[0], b[1])
		r.LineTo(c[0], c[1])
		r.ClosePath()
	}
}

/* ---------- 输出 ---------- */

func writePNG(path string, img *image.RGBA) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		panic(err)
	}
}

// writeICO 把多尺寸 PNG 打包成 ICO，Windows 会按 DPI 挑合适那张
func writeICO(path string, sizes []int) {
	var images [][]byte
	for _, s := range sizes {
		var buf bytes.Buffer
		if err := png.Encode(&buf, regular(s)); err != nil {
			panic(err)
		}
		images = append(images, buf.Bytes())
	}

	var out bytes.Buffer
	out.Write([]byte{0, 0, 1, 0, byte(len(sizes)), 0}) // ICONDIR

	offset := 6 + 16*len(sizes)
	for i, s := range sizes {
		b := byte(s)
		if s >= 256 {
			b = 0
		}
		out.Write([]byte{b, b, 0, 0})
		out.Write([]byte{1, 0, 32, 0})
		writeU32(&out, uint32(len(images[i])))
		writeU32(&out, uint32(offset))
		offset += len(images[i])
	}
	for _, img := range images {
		out.Write(img)
	}

	if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
		panic(err)
	}
}

func writeU32(buf *bytes.Buffer, v uint32) {
	buf.Write([]byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24)})
}

/* ---------- 预览图 ---------- */

// preview 深色底放模板图、浅色底放彩色图，模拟两个系统的托盘观感
func preview() *image.RGBA {
	const pad, cell = 12, 96
	img := image.NewRGBA(image.Rect(0, 0, cell*2+pad*3, cell+pad*2))
	fill(img, img.Bounds(), color.RGBA{0xDD, 0xDD, 0xDD, 0xFF})

	dark := image.Rect(pad, pad, pad+cell, pad+cell)
	fill(img, dark, color.RGBA{0x1C, 0x1C, 0x1E, 0xFF})
	tintInto(img, dark, template(cell), color.RGBA{0xFF, 0xFF, 0xFF, 0xFF})

	light := image.Rect(pad*2+cell, pad, pad*2+cell*2, pad+cell)
	fill(img, light, color.RGBA{0xF3, 0xF3, 0xF5, 0xFF})
	blendInto(img, light, regular(cell))

	return img
}

func fill(dst *image.RGBA, r image.Rectangle, c color.Color) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			dst.Set(x, y, c)
		}
	}
}

func tintInto(dst *image.RGBA, box image.Rectangle, src *image.RGBA, c color.RGBA) {
	for y := 0; y < box.Dy(); y++ {
		for x := 0; x < box.Dx(); x++ {
			_, _, _, sa := src.At(x, y).RGBA()
			if sa == 0 {
				continue
			}
			a := float64(sa) / 65535.0
			dst.Set(box.Min.X+x, box.Min.Y+y, color.RGBA{
				uint8(float64(c.R) * a), uint8(float64(c.G) * a), uint8(float64(c.B) * a), 0xFF,
			})
		}
	}
}

func blendInto(dst *image.RGBA, box image.Rectangle, src *image.RGBA) {
	for y := 0; y < box.Dy(); y++ {
		for x := 0; x < box.Dx(); x++ {
			sr, sg, sb, sa := src.At(x, y).RGBA()
			if sa == 0 {
				continue
			}
			dr, dg, db, _ := dst.At(box.Min.X+x, box.Min.Y+y).RGBA()
			a := float64(sa) / 65535.0
			mix := func(s, d uint32) uint8 {
				return uint8((float64(s)*a + float64(d)*(1-a)) / 257)
			}
			dst.Set(box.Min.X+x, box.Min.Y+y, color.RGBA{mix(sr, dr), mix(sg, dg), mix(sb, db), 0xFF})
		}
	}
}
