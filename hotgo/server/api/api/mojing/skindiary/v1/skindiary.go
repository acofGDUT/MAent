package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/model/input/mojingin"
)

type ByRequestReq struct {
	g.Meta    `path:"/mojing/skin-diaries/by-request" method:"get" tags:"Mojing肌肤日记" summary:"按任务请求读取肌肤日记展示内容"`
	TaskID    string `json:"task_id" in:"query" v:"required" dc:"任务ID"`
	SessionID string `json:"session_id" in:"query" v:"required" dc:"会话ID"`
	MessageID string `json:"message_id" in:"query" v:"required" dc:"消息ID"`
}

type ByRequestRes struct {
	*mojingin.SkinDiaryModel
}

type LatestReq struct {
	g.Meta `path:"/mojing/skin-diaries/latest" method:"get" tags:"Mojing肌肤日记" summary:"读取当前用户最新肌肤日记"`
}

type LatestRes struct {
	*mojingin.SkinDiaryModel
}

type DetailReq struct {
	g.Meta  `path:"/mojing/skin-diaries/{diary_id}" method:"get" tags:"Mojing肌肤日记" summary:"读取当前用户肌肤日记详情"`
	DiaryID string `json:"diary_id" in:"path" v:"required" dc:"肌肤日记内容ID"`
}

type DetailRes struct {
	*mojingin.SkinDiaryModel
}

type HistoryReq struct {
	g.Meta   `path:"/mojing/skin-diaries/history" method:"get" tags:"Mojing肌肤日记" summary:"读取当前用户肌肤日记历史"`
	PageNo   int `json:"pageNo" in:"query" dc:"页码"`
	PageSize int `json:"pageSize" in:"query" dc:"每页条数"`
}

type HistoryRes struct {
	*mojingin.SkinDiaryHistoryModel
}
