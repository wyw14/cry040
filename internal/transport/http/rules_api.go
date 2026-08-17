package http

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/wyw14/cry040/internal/domain"
	"github.com/wyw14/cry040/internal/middleware"
	"github.com/wyw14/cry040/internal/repository"
	"github.com/wyw14/cry040/internal/service"
	"go.uber.org/zap"
	"net/http"
)

type publishRules struct {
	SetID   string        `json:"set_id" validate:"required"`
	Version int           `json:"version"`
	Rules   []domain.Rule `json:"rules" validate:"required,min=1"`
}

type previewConflicts struct {
	Rules []domain.Rule `json:"rules" validate:"required,min=2"`
}

func RuleAPI(repo *repository.RulesMemory, log *zap.Logger) *gin.Engine {
	g := gin.New()
	g.Use(gin.Recovery(), middleware.APIGuard())
	g.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"engine": "offline"}) })
	g.GET("/readyz", func(c *gin.Context) { c.Status(204) })
	v := validator.New()
	g.POST("/api/v1/rule-sets/conflicts/preview", func(c *gin.Context) {
		var in previewConflicts
		if c.ShouldBindJSON(&in) != nil || v.Struct(in) != nil {
			c.JSON(422, gin.H{"code": "INVALID_RULE_SET", "message": "规则集字段不合法", "request_id": c.GetString("request_id")})
			return
		}
		c.JSON(http.StatusOK, gin.H{"conflicts": service.DuplicatePatterns(in.Rules)})
	})
	g.POST("/api/v1/rule-sets/publish", func(c *gin.Context) {
		var in publishRules
		if c.ShouldBindJSON(&in) != nil || v.Struct(in) != nil {
			c.JSON(422, gin.H{"code": "INVALID_RULE_SET", "message": "规则集字段不合法", "request_id": c.GetString("request_id")})
			return
		}
		for i := range in.Rules {
			if err := in.Rules[i].Publish(); err != nil {
				c.JSON(422, gin.H{"code": "RULE_VALIDATION_FAILED", "message": err.Error(), "request_id": c.GetString("request_id")})
				return
			}
		}
		if err := repo.Publish(c, in.SetID, in.Version, in.Rules); err != nil {
			log.Info("publish rejected", zap.Error(err))
			c.JSON(409, gin.H{"code": "RULE_CONFLICT", "message": err.Error(), "request_id": c.GetString("request_id")})
			return
		}
		c.JSON(200, gin.H{"published": len(in.Rules)})
	})
	return g
}
