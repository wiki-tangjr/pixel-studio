package app

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func RegisterShowcaseRoutes(r *gin.Engine) {
	showcases := DefaultShowcases()

	r.GET("/api/showcases", func(c *gin.Context) {
		c.JSON(http.StatusOK, SuccessResponse("showcase-list", showcases))
	})

	r.GET("/api/showcases/:id", func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{
				Code:      4020,
				Message:   "invalid showcase id",
				RequestID: "showcase-id-invalid",
			})
			return
		}

		for _, item := range showcases {
			if item.ID == id {
				c.JSON(http.StatusOK, SuccessResponse("showcase-detail", item))
				return
			}
		}

		c.JSON(http.StatusNotFound, APIResponse{
			Code:      4047,
			Message:   "showcase not found",
			RequestID: "showcase-not-found",
		})
	})

	r.POST("/api/showcases/:id/favorite", RequireAuth(), func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4021, Message: "invalid showcase id", RequestID: "showcase-favorite-id-invalid"})
			return
		}
		c.JSON(http.StatusOK, SuccessResponse("showcase-favorite", gin.H{
			"showcase_id": id,
			"favorited":   true,
		}))
	})

	r.POST("/api/showcases/:id/reuse", RequireAuth(), func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, APIResponse{Code: 4022, Message: "invalid showcase id", RequestID: "showcase-reuse-id-invalid"})
			return
		}
		for _, item := range showcases {
			if item.ID == id {
				c.JSON(http.StatusOK, SuccessResponse("showcase-reuse", gin.H{
					"scene_code": item.SceneCode,
					"prompt":     item.PromptExcerpt,
					"title":      item.Title,
				}))
				return
			}
		}
		c.JSON(http.StatusNotFound, APIResponse{Code: 4048, Message: "showcase not found", RequestID: "showcase-reuse-not-found"})
	})
}
