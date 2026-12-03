package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/model/input/mojingin"
)

type TokenReq struct {
	g.Meta   `path:"/mojing/realtime/token" method:"post" tags:"Mojing realtime" summary:"Issue a Centrifuge token for the current App user"`
	Channels []string `json:"channels"`
}

type TokenRes struct {
	*mojingin.RealtimeTokenModel
}
