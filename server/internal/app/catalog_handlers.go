package app

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SceneRecord struct {
	Code         string `json:"code"`
	Label        string `json:"label"`
	Description  string `json:"description"`
	HeroImageURL string `json:"hero_image_url"`
}

func RegisterCatalogRoutes(r *gin.Engine, businessStore *BusinessStateStore) {
	scenes := DefaultScenes()

	r.GET("/api/scenes", func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("scene-list", scenes))
	})

	r.GET("/api/scenes/:code", func(c *gin.Context) {
		for _, scene := range scenes {
			if scene.Code == c.Param("code") {
				c.JSON(http.StatusOK, SuccessResponse("scene-detail", scene))
				return
			}
		}
		c.JSON(http.StatusNotFound, APIResponse{Code: 4062, Message: "scene not found", RequestID: "scene-not-found"})
	})

	r.GET("/api/scenes/:code/templates", func(c *gin.Context) {
		items := make([]PromptTemplateRecord, 0)
		for _, item := range businessStore.ListPromptTemplates() {
			if item.SceneCode == c.Param("code") && item.Enabled {
				items = append(items, item)
			}
		}
		c.JSON(http.StatusOK, SuccessResponse("scene-templates", items))
	})

	r.GET("/api/templates/:id", func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4063, Message: "invalid template id", RequestID: "template-id-invalid"})
			return
		}
		for _, item := range businessStore.ListPromptTemplates() {
			if item.ID == id {
				c.JSON(http.StatusOK, SuccessResponse("template-detail", item))
				return
			}
		}
		c.JSON(http.StatusNotFound, APIResponse{Code: 4064, Message: "template not found", RequestID: "template-not-found"})
	})

	r.POST("/api/templates/:id/favorite", RequireAuth(), func(c *gin.Context) {
		id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		c.JSON(http.StatusOK, SuccessResponse("template-favorite", gin.H{"template_id": id, "favorited": true}))
	})

	r.POST("/api/templates/:id/copy", RequireAuth(), func(c *gin.Context) {
		id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		c.JSON(http.StatusOK, SuccessResponse("template-copy", gin.H{"template_id": id, "copied": true}))
	})
}

func DefaultScenes() []SceneRecord {
	return []SceneRecord{
		{Code: "ecommerce", Label: "电商 / 品牌零售", Description: "淘宝、天猫、京东、闲鱼和直播电商常用的商品主图、详情图和高转化商业物料。", HeroImageURL: "/generated-showcases/china-ecommerce-product-hero.png"},
		{Code: "fashion_beauty", Label: "服装鞋包美妆", Description: "中国模特图、国货美妆大片、穿搭场景和小红书种草视觉。", HeroImageURL: "/generated-showcases/china-fashion-model-campaign-hero.png"},
		{Code: "photo_studio", Label: "摄影影楼 / 修图机构", Description: "中国证件照、婚纱样片、室内外写真和旧照修复。", HeroImageURL: "/generated-showcases/china-studio-wedding-hero.png"},
		{Code: "interior_design", Label: "装修 / 室内设计 / 软装", Description: "中国住宅客厅、厨房、儿童房、软装方案和新中式空间效果图。", HeroImageURL: "/generated-showcases/china-interior-living-room-hero.png"},
		{Code: "graphic_design", Label: "广告设计 / 品牌营销", Description: "国货品牌 KV、茶饮餐饮视觉、电商大促、包装样机和品牌 IP 设定。", HeroImageURL: "/generated-showcases/china-brand-skincare-kv-hero.png"},
		{Code: "property_hotel", Label: "房产 / 民宿 / 酒店营销", Description: "中国房源封面、精品民宿、酒店大堂、短租卧室和商业空间招商视觉。", HeroImageURL: "/generated-showcases/china-property-hotel-lobby-hero.png"},
	}
}
