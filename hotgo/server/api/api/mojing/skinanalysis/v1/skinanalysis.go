package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/model/input/mojingin"
)

type ByRequestReq struct {
	g.Meta    `path:"/mojing/skin-analyses/by-request" method:"get" tags:"Mojing皮肤分析" summary:"按任务请求读取皮肤分析展示内容"`
	TaskID    string `json:"task_id" in:"query" v:"required" dc:"任务ID"`
	SessionID string `json:"session_id" in:"query" v:"required" dc:"会话ID"`
	MessageID string `json:"message_id" in:"query" v:"required" dc:"消息ID"`
}

type ByRequestRes struct {
	*mojingin.SkinAnalysisCardModel
}

type DetailReq struct {
	g.Meta     `path:"/mojing/skin-analyses/{analysis_id}" method:"get" tags:"Mojing皮肤分析" summary:"读取当前用户皮肤分析详情"`
	AnalysisID string `json:"analysis_id" in:"path" v:"required" dc:"皮肤分析内容ID"`
}

type DetailRes struct {
	*mojingin.SkinAnalysisCardModel
}

type ByTaskReq struct {
	g.Meta `path:"/mojing/skin-analyses/by-task/{task_id}" method:"get" tags:"Mojing皮肤分析" summary:"按任务读取皮肤分析展示内容"`
	TaskID string `json:"task_id" in:"path" v:"required" dc:"任务ID"`
}

type ByTaskRes struct {
	*mojingin.SkinAnalysisCardModel
}
