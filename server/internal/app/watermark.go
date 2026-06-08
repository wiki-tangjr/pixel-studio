package app

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// aiImplicitLabel 隐式标识文案，写入图片元数据（即便可见水印被会员去掉，隐式标识仍保留，符合深度合成管理规定）。
const aiImplicitLabel = "AI生成"

// applyVideoWatermark 视频水印接口（M2 留接口，待接入）。
// 视频需用 ffmpeg 叠帧（drawtext/overlay）渲染「AI生成 · 品牌」，属部署依赖较重的异步处理；
// 当前未接入：返回 nil（视频暂不加可见水印），接入时在此调用 ffmpeg 处理并替换产物。
// 注意：无论是否加可见水印，视频的 AI 显式标识/合规标注仍应在交付侧或元数据补齐。
func applyVideoWatermark(_ string, _ WatermarkSettingsConfig) error {
	// TODO(接入): ffmpeg 叠帧水印。需服务器安装 ffmpeg；异步处理后替换 /generated 下视频文件。
	return nil
}

// addJPEGComment 在 JPEG 的 SOI 之后插入 COM(0xFFFE) 注释段（隐式标识）。非 JPEG 原样返回。
func addJPEGComment(data []byte, text string) []byte {
	if len(data) < 2 || data[0] != 0xFF || data[1] != 0xD8 {
		return data
	}
	comment := []byte(text)
	segLen := len(comment) + 2
	if segLen > 0xFFFF {
		return data
	}
	seg := []byte{0xFF, 0xFE, byte(segLen >> 8), byte(segLen & 0xFF)}
	seg = append(seg, comment...)
	out := make([]byte, 0, len(data)+len(seg))
	out = append(out, data[:2]...)
	out = append(out, seg...)
	out = append(out, data[2:]...)
	return out
}

// addPNGTextChunk 在 PNG 的 IHDR 之后插入一个 tEXt 文本块（隐式标识）。非 PNG 原样返回。
func addPNGTextChunk(data []byte, keyword, text string) []byte {
	sig := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}
	if len(data) < 33 || !bytes.Equal(data[:8], sig) {
		return data
	}
	payload := append([]byte(keyword), 0x00)
	payload = append(payload, []byte(text)...)
	chunkType := []byte("tEXt")
	crc := crc32.ChecksumIEEE(append(append([]byte{}, chunkType...), payload...))

	var chunk bytes.Buffer
	_ = binary.Write(&chunk, binary.BigEndian, uint32(len(payload)))
	chunk.Write(chunkType)
	chunk.Write(payload)
	_ = binary.Write(&chunk, binary.BigEndian, crc)

	ihdrLen := binary.BigEndian.Uint32(data[8:12])
	insertAt := 8 + 4 + 4 + int(ihdrLen) + 4 // sig + (len+type+data+crc) of IHDR
	if insertAt > len(data) {
		return data
	}
	out := make([]byte, 0, len(data)+chunk.Len())
	out = append(out, data[:insertAt]...)
	out = append(out, chunk.Bytes()...)
	out = append(out, data[insertAt:]...)
	return out
}

// 平台水印引擎（M2）：在网站系统端给生成图片叠加「AI 显式标识 + 品牌」可见水印。
// 默认对所有产出加 AI 标识；watermark_removable 会员下载时可去 AI 标识仅留品牌。
// 渲染中文用内嵌字体（assets/watermark-font.otf）。

//go:embed assets/watermark-font.otf
var watermarkFontBytes []byte

var (
	watermarkFontOnce sync.Once
	watermarkFont     *opentype.Font
	watermarkFontErr  error
)

func loadWatermarkFont() (*opentype.Font, error) {
	watermarkFontOnce.Do(func() {
		watermarkFont, watermarkFontErr = opentype.Parse(watermarkFontBytes)
	})
	return watermarkFont, watermarkFontErr
}

// composeWatermarkText 组装水印文案：默认「AI生成 · 品牌」；去 AI 标识时仅「品牌」。
func composeWatermarkText(cfg WatermarkSettingsConfig, removeAILabel bool) string {
	ai := strings.TrimSpace(cfg.AILabel)
	brand := strings.TrimSpace(cfg.BrandText)
	if removeAILabel {
		return brand // 仅品牌（高档会员）
	}
	switch {
	case ai != "" && brand != "":
		return ai + " · " + brand
	case ai != "":
		return ai
	default:
		return brand
	}
}

// applyImageWatermark 给图片字节叠加水印，返回新图片字节。removeAILabel=true 时仅渲染品牌。
// 文案为空（如去标识且未配品牌）或水印关闭时，原样返回。支持 png/jpeg，输出沿用原格式。
func applyImageWatermark(src []byte, cfg WatermarkSettingsConfig, removeAILabel bool) ([]byte, error) {
	if !cfg.Enabled {
		return src, nil
	}
	text := composeWatermarkText(cfg, removeAILabel)
	if text == "" {
		return src, nil
	}
	img, format, err := image.Decode(bytes.NewReader(src))
	if err != nil {
		return nil, fmt.Errorf("水印：图片解码失败: %w", err)
	}
	bounds := img.Bounds()
	rgba := image.NewRGBA(bounds)
	draw.Draw(rgba, bounds, img, bounds.Min, draw.Src)

	parsed, err := loadWatermarkFont()
	if err != nil {
		return nil, fmt.Errorf("水印：字体加载失败: %w", err)
	}
	// 字号按图片宽度自适应（基准 1024 宽），夹紧到合理范围。
	base := cfg.FontSize
	if base <= 0 {
		base = 28
	}
	size := base * float64(bounds.Dx()) / 1024.0
	if size < 12 {
		size = 12
	}
	if size > 120 {
		size = 120
	}
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil, fmt.Errorf("水印：字体 face 创建失败: %w", err)
	}
	defer face.Close()

	opacity := cfg.Opacity
	if opacity <= 0 || opacity > 1 {
		opacity = 0.85
	}
	alpha := uint8(opacity * 255)

	measurer := &font.Drawer{Face: face}
	textWidth := measurer.MeasureString(text).Ceil()
	metrics := face.Metrics()
	ascent := metrics.Ascent.Ceil()
	descent := metrics.Descent.Ceil()
	textHeight := ascent + descent
	margin := int(size * 0.6)

	var x, y int // y 为基线
	switch strings.ToLower(strings.TrimSpace(cfg.Position)) {
	case "bottom-left":
		x = bounds.Min.X + margin
		y = bounds.Max.Y - margin - descent
	case "top-left":
		x = bounds.Min.X + margin
		y = bounds.Min.Y + margin + ascent
	case "top-right":
		x = bounds.Max.X - margin - textWidth
		y = bounds.Min.Y + margin + ascent
	default: // bottom-right
		x = bounds.Max.X - margin - textWidth
		y = bounds.Max.Y - margin - descent
	}
	if x < bounds.Min.X+2 {
		x = bounds.Min.X + 2
	}
	if y < bounds.Min.Y+textHeight {
		y = bounds.Min.Y + textHeight
	}

	// 阴影增强可读性（深色描边偏移 1px）+ 白色正文。
	shadow := &font.Drawer{Dst: rgba, Src: image.NewUniform(color.RGBA{0, 0, 0, alpha}), Face: face}
	for _, off := range [][2]int{{1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
		shadow.Dot = fixed.P(x+off[0], y+off[1])
		shadow.DrawString(text)
	}
	body := &font.Drawer{Dst: rgba, Src: image.NewUniform(color.RGBA{255, 255, 255, alpha}), Face: face}
	body.Dot = fixed.P(x, y)
	body.DrawString(text)

	var out bytes.Buffer
	if format == "jpeg" {
		if err := jpeg.Encode(&out, rgba, &jpeg.Options{Quality: 90}); err != nil {
			return nil, fmt.Errorf("水印：jpeg 编码失败: %w", err)
		}
		// 隐式标识：写入 JPEG COM 注释段。
		return addJPEGComment(out.Bytes(), aiImplicitLabel), nil
	} else {
		if err := png.Encode(&out, rgba); err != nil {
			return nil, fmt.Errorf("水印：png 编码失败: %w", err)
		}
		// 隐式标识：写入 PNG 元数据 tEXt（即便会员去掉可见 AI 标识，元数据仍标注 AI 生成）。
		return addPNGTextChunk(out.Bytes(), "Comment", aiImplicitLabel), nil
	}
}
