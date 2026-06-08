package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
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

func TestImplicitLabelInWatermarkedPNG(t *testing.T) {
	cfg := WatermarkSettingsConfig{Enabled: true, AILabel: "AI生成", BrandText: "像素工坊", FontSize: 28, Opacity: 0.85}
	src := makeTestPNG(256, 256)
	out, _ := applyImageWatermark(src, cfg, false)
	if !bytes.Contains(out, []byte("tEXt")) || !bytes.Contains(out, []byte("AI生成")) {
		t.Fatal("watermarked PNG must carry implicit AI label in metadata")
	}
	// 去 AI 标识版（会员）：可见标识为品牌（像素），但隐式 AI 标识(元数据)仍在
	brand, _ := applyImageWatermark(src, cfg, true)
	if !bytes.Contains(brand, []byte("AI生成")) {
		t.Fatal("implicit AI label must survive even when visible label removed")
	}
}

func TestAddJPEGComment(t *testing.T) {
	jpegData := []byte{0xFF, 0xD8, 0xFF, 0xD9} // SOI + EOI 极简
	out := addJPEGComment(jpegData, "AI生成")
	if out[2] != 0xFF || out[3] != 0xFE || !bytes.Contains(out, []byte("AI生成")) {
		t.Fatalf("COM segment with implicit label must follow SOI: %x", out)
	}
	if !bytes.Equal(addJPEGComment([]byte("not jpeg"), "AI生成"), []byte("not jpeg")) {
		t.Fatal("non-JPEG must be returned unchanged")
	}
}

func TestAddPNGTextChunkNonPNG(t *testing.T) {
	if got := addPNGTextChunk([]byte("not a png at all"), "Comment", "AI生成"); !bytes.Equal(got, []byte("not a png at all")) {
		t.Fatal("non-PNG input must be returned unchanged")
	}
}

func TestIsSafeAssetName(t *testing.T) {
	ok := []string{"model-1-1-123.png", "site-9-9.html"}
	bad := []string{"", "../etc/passwd", "a/b.png", "a\\b.png", "..", "x..png/../y"}
	for _, n := range ok {
		if !isSafeAssetName(n) {
			t.Fatalf("expected safe: %q", n)
		}
	}
	for _, n := range bad {
		if isSafeAssetName(n) {
			t.Fatalf("expected unsafe (path traversal): %q", n)
		}
	}
}

func TestCleanAssetName(t *testing.T) {
	// 内存态 []string
	md1 := map[string]interface{}{"clean_assets": []string{"a.png", "b.png"}}
	if cleanAssetName(md1, 0) != "a.png" || cleanAssetName(md1, 1) != "b.png" {
		t.Fatal("[]string indexing wrong")
	}
	if cleanAssetName(md1, 5) != "" || cleanAssetName(md1, -1) != "" {
		t.Fatal("out-of-range must return empty")
	}
	// Postgres JSON 回读态 []interface{}
	md2 := map[string]interface{}{"clean_assets": []interface{}{"x.png"}}
	if cleanAssetName(md2, 0) != "x.png" {
		t.Fatal("[]interface{} indexing wrong")
	}
	if cleanAssetName(nil, 0) != "" || cleanAssetName(map[string]interface{}{}, 0) != "" {
		t.Fatal("missing must return empty")
	}
}

func TestInjectAIContentLabelHTML(t *testing.T) {
	withBody := injectAIContentLabelHTML("<html><body><h1>hi</h1></body></html>")
	if !strings.Contains(withBody, "本内容由 AI 生成") {
		t.Fatal("label must be injected")
	}
	if strings.Index(withBody, "本内容由 AI 生成") > strings.Index(strings.ToLower(withBody), "</body>") {
		t.Fatal("label must be before </body>")
	}
	noBody := injectAIContentLabelHTML("<div>x</div>")
	if !strings.HasSuffix(noBody, "本内容由 AI 生成</div>") {
		t.Fatal("label must be appended when no body tag")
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
