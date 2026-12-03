// Package router
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package router

import (
	"bytes"
	"context"
	"errors"
	"hotgo/internal/consts"
	"hotgo/internal/controller/api/member"
	mojingauth "hotgo/internal/controller/api/mojing/auth"
	mojingbehavior "hotgo/internal/controller/api/mojing/behavior"
	mojingchat "hotgo/internal/controller/api/mojing/chat"
	mojingdeepreport "hotgo/internal/controller/api/mojing/deepreport"
	mojingdevice "hotgo/internal/controller/api/mojing/device"
	mojingfirmware "hotgo/internal/controller/api/mojing/firmware"
	mojinglicense "hotgo/internal/controller/api/mojing/license"
	mojingmedia "hotgo/internal/controller/api/mojing/media"
	mojingrealtime "hotgo/internal/controller/api/mojing/realtime"
	mojingskinanalysis "hotgo/internal/controller/api/mojing/skinanalysis"
	mojingskincarecabinet "hotgo/internal/controller/api/mojing/skincarecabinet"
	mojingskindiary "hotgo/internal/controller/api/mojing/skindiary"
	mojingskinphoto "hotgo/internal/controller/api/mojing/skinphoto"
	mojingtask "hotgo/internal/controller/api/mojing/task"
	"hotgo/internal/controller/api/pay"
	"hotgo/internal/service"
	"hotgo/utility/simple"
	"io"
	"net/http"

	"github.com/gogf/gf/v2/net/ghttp"
)

const appBehaviorMaxBodyBytes int64 = 512 * 1024

func limitAppBehaviorRequestBody(r *ghttp.Request) {
	limitedBody := http.MaxBytesReader(r.Response.BufferWriter, r.Body, appBehaviorMaxBodyBytes)
	body, err := io.ReadAll(limitedBody)
	if err != nil {
		status := http.StatusBadRequest
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			status = http.StatusRequestEntityTooLarge
		}
		r.Response.WriteStatus(status)
		r.ExitAll()
		return
	}
	_ = r.Body.Close()
	r.Body = io.NopCloser(bytes.NewReader(body))
	r.ContentLength = int64(len(body))
	r.Middleware.Next()
}

// Api 前台路由
func Api(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group(simple.RouterPrefix(ctx, consts.AppApi), func(group *ghttp.RouterGroup) {
		group.Bind(
			pay.NewV1(), // 支付异步通知
			mojingauth.NewV1(),
			mojingdevice.NewV1(),
			mojingfirmware.NewV1(),
			mojinglicense.NewV1(),
			mojingmedia.NewV1(),
			mojingchat.NewV1(),
			mojingrealtime.NewV1(),
			mojingtask.NewV1(),
			mojingdeepreport.NewV1(),
			mojingskindiary.NewV1(),
			mojingskinphoto.NewV1(),
			mojingskinanalysis.NewV1(),
			mojingskincarecabinet.NewV1(),
		)
		group.Group("/", func(behaviorGroup *ghttp.RouterGroup) {
			behaviorGroup.Middleware(limitAppBehaviorRequestBody)
			behaviorGroup.Bind(mojingbehavior.NewV1())
		})
		group.Middleware(service.Middleware().ApiAuth)
		group.Bind(
			member.NewV1(), // 管理员
		)
	})
}
