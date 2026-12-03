package v1

import (
	"encoding/json"

	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/model/input/mojingin"
)

type BatchReq struct {
	g.Meta `path:"/v1/app-events/batch" method:"post" tags:"Mojing行为事件" summary:"批量接收小程序行为事件"`
	Events []json.RawMessage `json:"events"`
}

type BatchRes struct {
	*mojingin.AppBehaviorBatchModel
}
