package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func makeTestPNG(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{40, 80, 160, 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func TestComposeWatermarkText(t *testing.T) {
	cfg := WatermarkSettingsConfig{AILabel: "AI生成", BrandText: "像素工坊"}
	if got := composeWatermarkText(cfg, false); got != "AI生成 · 像素工坊" {
		t.Fatalf("default text got %q", got)
	}
	if got := composeWatermarkText(cfg, true); got != "像素工坊" {
		t.Fatalf("brand-only got %q", got)
	}
}

func TestApplyImageWatermark(t *testing.T) {
	cfg := WatermarkSettingsConfig{Enabled: true, AILabel: "AI生成", BrandText: "像素工坊", Position: "bottom-right", Opacity: 0.85, FontSize: 28}
	src := makeTestPNG(1024, 768)

	// 默认（含 AI 标识）：叠加生效、尺寸保持、可解码
	out, err := applyImageWatermark(src, cfg, false)
	if err != nil {
		t.Fatalf("watermark failed: %v", err)
	}
	if len(out) == 0 || bytes.Equal(out, src) {
		t.Fatal("watermarked output must differ from source")
	}
	img, _, err := image.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("output not decodable: %v", err)
	}
	if img.Bounds().Dx() != 1024 || img.Bounds().Dy() != 768 {
		t.Fatal("dimensions must be preserved")
	}

	// 去 AI 标识（会员）：仍是合法图片，且与含 AI 标识版本不同
	outBrand, err := applyImageWatermark(src, cfg, true)
	if err != nil {
		t.Fatalf("brand-only watermark failed: %v", err)
	}
	if bytes.Equal(outBrand, out) {
		t.Fatal("brand-only must differ from AI-labeled version")
	}

	// 关闭水印：原样返回
	if off, _ := applyImageWatermark(src, WatermarkSettingsConfig{Enabled: false}, false); !bytes.Equal(off, src) {
		t.Fatal("disabled watermark must return source unchanged")
	}
	// 文案为空（去标识且无品牌）：原样返回
	if empty, _ := applyImageWatermark(src, WatermarkSettingsConfig{Enabled: true, AILabel: "AI生成"}, true); !bytes.Equal(empty, src) {
		t.Fatal("empty text must return source unchanged")
	}
}
