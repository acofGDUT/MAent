// Package cmd
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"hotgo/internal/global"
	"hotgo/internal/library/queue"
	"hotgo/internal/model/mojingconfig"
	_ "hotgo/internal/queues"
	"hotgo/utility/simple"
)

var (
	Queue = &gcmd.Command{
		Name:        "queue",
		Brief:       "消息队列",
		Description: ``,
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			// 服务日志处理
			config, configErr := mojingconfig.Load(ctx)
			if configErr != nil || !config.Runtime.SkipGlobalInit {
				queue.Logger().SetHandlers(global.LoggingServeLogHandler)
			}

			mojingStatusWorkers, err := startMojingStatusWorkers(ctx)
			if err != nil {
				return err
			}
			if mojingStatusWorkers != nil {
				defer func() {
					if shutdownErr := mojingStatusWorkers.Shutdown(ctx); shutdownErr != nil {
						queue.Logger().Warningf(ctx, "Mojing status worker shutdown err:%+v", shutdownErr)
					}
				}()
			}

			if g.Cfg().MustGet(ctx, "queue.switch", true).Bool() {
				simple.SafeGo(ctx, func(ctx context.Context) {
					queue.Logger().Debug(ctx, "start queue consumer..")
					queue.StartConsumersListener(ctx)
					queue.Logger().Debug(ctx, "start queue consumer success..")
				})
			}

			serverWg.Add(1)

			// 信号监听
			signalListen(ctx, signalHandlerForOverall)

			<-serverCloseSignal
			queue.Logger().Debug(ctx, "queue successfully closed ..")
			serverWg.Done()
			return
		},
	}
)
