package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/model/input/mojingin"
)

type ListReq struct {
	g.Meta   `path:"/mojing/tasks" method:"get" tags:"Mojing任务" summary:"读取当前用户任务列表"`
	Limit    int    `json:"limit" in:"query" dc:"返回条数，默认20，最大100"`
	Offset   int    `json:"offset" in:"query" dc:"偏移量"`
	TaskType string `json:"task_type" in:"query" dc:"按任务类型筛选后分页"`
	Status   string `json:"status" in:"query" dc:"按任务状态筛选后分页"`
}

type ListRes struct {
	*mojingin.TaskListModel
}

type DetailReq struct {
	g.Meta `path:"/mojing/tasks/{task_id}" method:"get" tags:"Mojing任务" summary:"读取当前用户任务详情"`
	TaskID string `json:"task_id" in:"path" v:"required" dc:"任务ID"`
}

type DetailRes struct {
	Task *mojingin.TaskModel `json:"task"`
}

type ResultReq struct {
	g.Meta `path:"/mojing/tasks/{task_id}/result" method:"get" tags:"Mojing任务" summary:"读取当前用户任务结果入口"`
	TaskID string `json:"task_id" in:"path" v:"required" dc:"任务ID"`
}

type ResultRes struct {
	Result *mojingin.TaskResultModel `json:"result"`
}

type ActionReq struct {
	g.Meta         `path:"/mojing/tasks/{task_id}/{action}" method:"post" tags:"Mojing任务" summary:"重试、取消或关闭自己的任务卡"`
	TaskID         string `json:"task_id" in:"path" v:"required"`
	Action         string `json:"action" in:"path" v:"required|in:retry,cancel,dismiss"`
	IdempotencyKey string `json:"idempotency_key" v:"required|max-length:200"`
}

type ActionRes struct {
	TaskID string `json:"task_id"`
	Status string `json:"status"`
}
