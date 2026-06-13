package app

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gabriel-vasile/mimetype"
	"golang.org/x/image/webp"
)

func RegisterMediaRoutes(r *gin.Engine, configStore *ConfigStore, businessStore *BusinessStateStore) {
	media := r.Group("/api/media")
	media.Use(RequireAuthWithStore(businessStore))

	media.GET("", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		c.JSON(http.StatusOK, SuccessResponse("media-list", businessStore.ListMediaAssets(auth.UserID)))
	})

	media.GET("/:id", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4052, Message: "invalid media id", RequestID: "media-id-invalid"})
			return
		}
		for _, item := range businessStore.ListMediaAssets(auth.UserID) {
			if item.ID == id {
				c.JSON(http.StatusOK, SuccessResponse("media-detail", item))
				return
			}
		}
		c.JSON(http.StatusNotFound, APIResponse{Code: 4053, Message: "media not found", RequestID: "media-not-found"})
	})

	media.POST("", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		var payload CreateMediaAssetRequest
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4050, Message: err.Error(), RequestID: "media-create-invalid"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("media-created", businessStore.CreateMediaAsset(auth.UserID, payload)))
	})

	media.POST("/upload", func(c *gin.Context) {
		auth, _ := GetAuthContext(c)
		file, header, err := c.Request.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4051, Message: "请选择要上传的图片素材", RequestID: "media-upload-file-required"})
			return
		}
		defer file.Close()

		config, err := configStore.LoadPublicSiteConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5053, Message: "上传配置读取失败", RequestID: "media-upload-config-failed"})
			return
		}
		storage := config.OperationsSettings.Storage
		maxBytes := int64(storage.MaxUploadMB)
		if maxBytes <= 0 {
			maxBytes = 20
		}
		maxBytes = maxBytes * 1024 * 1024
		if header.Size > maxBytes {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4057, Message: fmt.Sprintf("文件不能超过 %dMB", storage.MaxUploadMB), RequestID: "media-upload-too-large"})
			return
		}

		raw, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
		if err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5052, Message: "上传文件读取失败", RequestID: "media-upload-read-failed"})
			return
		}
		if int64(len(raw)) > maxBytes {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4058, Message: fmt.Sprintf("文件不能超过 %dMB", storage.MaxUploadMB), RequestID: "media-upload-body-too-large"})
			return
		}
		img, contentType, ext, decodeErr := decodeAndValidateUploadImage(raw)
		if decodeErr != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4056, Message: "仅支持真实 PNG、JPEG 或 WebP 图片", RequestID: "media-upload-type-denied"})
			return
		}
		if len(storage.AllowedTypes) > 0 && !containsString(storage.AllowedTypes, contentType) {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4056, Message: "文件类型不支持", RequestID: "media-upload-type-denied"})
			return
		}
		encoded, encodeErr := encodeUploadImage(img, contentType)
		if encodeErr != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4059, Message: "图片无法安全重编码", RequestID: "media-upload-encode-failed"})
			return
		}

		uploadDir := storage.LocalUploadDir
		if uploadDir == "" {
			uploadDir = localUploadDirPath()
		}
		if err := os.MkdirAll(uploadDir, 0o750); err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5050, Message: "上传目录不可用", RequestID: "media-upload-dir-failed"})
			return
		}

		fileName := fmt.Sprintf("asset-%s-%s%s", time.Now().UTC().Format("20060102150405.000000000"), newRandomToken(""), ext)
		fileName = strings.ReplaceAll(fileName, ":", "")
		target := filepath.Join(uploadDir, fileName)
		if err := os.WriteFile(target, encoded, 0o640); err != nil {
			c.JSON(http.StatusInternalServerError, APIResponse{Code: 5052, Message: "上传文件保存失败", RequestID: "media-upload-save-failed"})
			return
		}
		size := int64(len(encoded))

		url := "/uploads/" + fileName
		if storage.CDNDomain != "" {
			url = strings.TrimRight(storage.CDNDomain, "/") + url
		}
		record := businessStore.CreateMediaAsset(auth.UserID, CreateMediaAssetRequest{
			Name:        header.Filename,
			URL:         url,
			ContentType: contentType,
			SizeBytes:   size,
			SceneCode:   c.PostForm("scene_code"),
			Purpose:     c.PostForm("purpose"),
		})
		c.JSON(http.StatusOK, SuccessResponse("media-uploaded", record))
	})
}

func mimeTypeFromExt(fileName string) string {
	switch strings.ToLower(filepath.Ext(fileName)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	default:
		return "image/png"
	}
}

func decodeAndValidateUploadImage(raw []byte) (image.Image, string, string, error) {
	if len(raw) == 0 {
		return nil, "", "", fmt.Errorf("empty image")
	}
	kind := mimetype.Detect(raw).String()
	switch kind {
	case "image/png":
		img, err := png.Decode(bytes.NewReader(raw))
		return img, "image/png", ".png", err
	case "image/jpeg":
		img, err := jpeg.Decode(bytes.NewReader(raw))
		return img, "image/jpeg", ".jpg", err
	case "image/webp":
		img, err := webp.Decode(bytes.NewReader(raw))
		return img, "image/webp", ".png", err
	default:
		return nil, "", "", fmt.Errorf("unsupported image type: %s", kind)
	}
}

func encodeUploadImage(img image.Image, contentType string) ([]byte, error) {
	if img == nil {
		return nil, fmt.Errorf("nil image")
	}
	var out bytes.Buffer
	switch contentType {
	case "image/jpeg":
		if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 92}); err != nil {
			return nil, err
		}
	default:
		if err := png.Encode(&out, img); err != nil {
			return nil, err
		}
	}
	return out.Bytes(), nil
}
