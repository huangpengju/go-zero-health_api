// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"context"
	"fmt"

	"health_api/internal/svc"
	"health_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReadyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// Readiness check
func NewReadyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReadyLogic {
	return &ReadyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ReadyLogic) Ready() (resp *types.ReadyResp, err error) {
	// todo: add your logic here and delete this line
	checks := map[string]string{
		"self": "Ok",
	}

	dbChecker := l.svcCtx.DBChecker()
	if dbChecker.Enabled() {
		if err := dbChecker.Ping(l.ctx); err != nil {
			checks["db"] = fmt.Sprintf("fail: %v", err)
			return &types.ReadyResp{
				Ready:  false,
				Checks: checks,
			}, nil
		}
		checks["db"] = "ok"
	} else {
		checks["db"] = "跳过"
	}

	return &types.ReadyResp{
		Ready:  true,
		Checks: checks,
	}, nil
}
