package controller

import (
	"game/platform"

	"github.com/valyala/fasthttp"
)

type BTIController struct{}

func (that *BTIController) ValidateToken(ctx *fasthttp.RequestCtx) {
	platform.BTIWriteResponse(ctx, "ValidateToken", platform.BTIValidateToken(ctx))
}

func (that *BTIController) Reserve(ctx *fasthttp.RequestCtx) {
	platform.BTIWriteResponse(ctx, "Reserve", platform.BTIReserve(ctx))
}

func (that *BTIController) DebitReserve(ctx *fasthttp.RequestCtx) {
	platform.BTIWriteResponse(ctx, "DebitReserve", platform.BTIDebitReserve(ctx))
}

func (that *BTIController) CancelReserve(ctx *fasthttp.RequestCtx) {
	platform.BTIWriteResponse(ctx, "CancelReserve", platform.BTICancelReserve(ctx))
}

func (that *BTIController) CommitReserve(ctx *fasthttp.RequestCtx) {
	platform.BTIWriteResponse(ctx, "CommitReserve", platform.BTICommitReserve(ctx))
}

func (that *BTIController) DebitCustomer(ctx *fasthttp.RequestCtx) {
	platform.BTIWriteResponse(ctx, "DebitCustomer", platform.BTIDebitCustomer(ctx))
}

func (that *BTIController) CreditCustomer(ctx *fasthttp.RequestCtx) {
	platform.BTIWriteResponse(ctx, "CreditCustomer", platform.BTICreditCustomer(ctx))
}

// RefreshBalance JS端调用刷新余额接口
// GET /api/js/refresh?token=xxx
func (that *BTIController) RefreshBalance(ctx *fasthttp.RequestCtx) {
	resp := platform.BTIRefreshBalance(ctx)
	ctx.Response.Header.Set("Content-Type", "application/json; charset=UTF-8")
	ctx.Response.Header.Set("Access-Control-Allow-Origin", "*")
	ctx.Response.Header.Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	ctx.Response.Header.Set("Access-Control-Allow-Headers", "Content-Type")
	ctx.SetBody(resp.ToJSON())
}
