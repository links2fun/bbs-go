package admin

import (
	"bbs-go/internal/pkg/ginx"
	"bbs-go/internal/pkg/params"
	"bbs-go/internal/pkg/validate"
	"bbs-go/internal/services"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/mlogclub/simple/web"
)

func EmailLogDetail(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ginx.WriteJSON(ctx, err)
		return
	}

	t := services.EmailLogService.Get(id)
	if t == nil {
		ginx.WriteJSON(ctx, ginx.ErrorMessage("Not found, id="+strconv.FormatInt(id, 10)))
		return
	}
	ginx.WriteJSON(ctx, t)

}

func EmailTestSend(ctx *gin.Context) {
	var req struct {
		ToEmail string `json:"toEmail"`
	}
	if err := ginx.BindJSON(ctx, &req); err != nil {
		ginx.WriteJSON(ctx, err)
		return
	}
	to := strings.TrimSpace(req.ToEmail)
	if err := validate.IsEmail(to); err != nil {
		ginx.WriteJSON(ctx, err)
		return
	}
	if err := services.EmailService.SendTestEmail(to); err != nil {
		ginx.WriteJSON(ctx, err)
		return
	}
	ginx.WriteJSON(ctx, nil)
}

func EmailLogList(ctx *gin.Context) {
	list, paging := services.EmailLogService.FindPageByCnd(params.NewPagedSqlCnd(ctx,
		params.QueryFilter{
			ParamName: "toEmail",
			Op:        params.Like,
		},
		params.QueryFilter{
			ParamName: "bizType",
			Op:        params.Eq,
		},
		params.QueryFilter{
			ParamName: "status",
			Op:        params.Eq,
		},
	).Desc("id"))
	ginx.WriteJSON(ctx, &web.PageResult{Results: list, Page: paging})

}
