package api

import (
	"bbs-go/internal/handlers/render"
	"bbs-go/internal/pkg/ginx"

	"github.com/gin-gonic/gin"
	"github.com/mlogclub/simple/web"

	"bbs-go/internal/pkg/config"
	"bbs-go/internal/services"
)

func ConfigConfigs(ctx *gin.Context) {

	cfg := config.Instance

	var b *web.RspBuilder
	if sysConfig := services.SysConfigService.BuildOpenConfig(); sysConfig != nil {
		b = web.NewRspBuilder(sysConfig)
	} else {
		b = web.NewEmptyRspBuilder()
	}
	b.Put("installed", cfg.Installed)
	b.Put("language", services.SysConfigService.GetLanguage())
	ginx.WriteJSON(ctx, b.Build())

}

func ConfigAbout(ctx *gin.Context) {

	ginx.WriteJSON(ctx, render.BuildAboutPage(services.SysConfigService.GetAboutPageConfig()))

}