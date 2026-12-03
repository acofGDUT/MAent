package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
)

type BackendTasksDao struct {
	table    string
	group    string
	columns  BackendTasksColumns
	handlers []gdb.ModelHandler
}

type BackendTasksColumns struct {
	Id                 string
	TaskId             string
	ExternalTaskId     string
	UserId             string
	SessionId          string
	MessageId          string
	ServiceDomain      string
	TaskType           string
	Status             string
	Stage              string
	ProgressPercent    string
	StatusChangedAt    string
	Title              string
	ResultSummary      string
	CardJson           string
	ContentId          string
	RenderViewId       string
	DetailUrl          string
	ResultReadAt       string
	FailureCode        string
	FailureMessage     string
	Retryable          string
	TraceId            string
	LastEventType      string
	LastEventMsgId     string
	LastIdempotencyKey string
	LastEventAt        string
	LastEventSequence  string
	CreatedBy          string
	CreatedAt          string
	UpdatedBy          string
	UpdatedAt          string
	Deleted            string
}

var backendTasksColumns = BackendTasksColumns{
	Id:                 "id",
	TaskId:             "task_id",
	ExternalTaskId:     "external_task_id",
	UserId:             "user_id",
	SessionId:          "session_id",
	MessageId:          "message_id",
	ServiceDomain:      "service_domain",
	TaskType:           "task_type",
	Status:             "status",
	Stage:              "stage",
	ProgressPercent:    "progress_percent",
	StatusChangedAt:    "status_changed_at",
	Title:              "title",
	ResultSummary:      "result_summary",
	CardJson:           "card_json",
	ContentId:          "content_id",
	RenderViewId:       "render_view_id",
	DetailUrl:          "detail_url",
	ResultReadAt:       "result_read_at",
	FailureCode:        "failure_code",
	FailureMessage:     "failure_message",
	Retryable:          "retryable",
	TraceId:            "trace_id",
	LastEventType:      "last_event_type",
	LastEventMsgId:     "last_event_msg_id",
	LastIdempotencyKey: "last_idempotency_key",
	LastEventAt:        "last_event_at",
	LastEventSequence:  "last_event_sequence",
	CreatedBy:          "created_by",
	CreatedAt:          "created_at",
	UpdatedBy:          "updated_by",
	UpdatedAt:          "updated_at",
	Deleted:            "deleted",
}

func NewBackendTasksDao(handlers ...gdb.ModelHandler) *BackendTasksDao {
	return &BackendTasksDao{
		group:    mojingdb.Group,
		table:    "backend.backend_tasks",
		columns:  backendTasksColumns,
		handlers: handlers,
	}
}

func (dao *BackendTasksDao) DB() gdb.DB {
	return g.DB(dao.group)
}

func (dao *BackendTasksDao) Table() string {
	return dao.table
}

func (dao *BackendTasksDao) Columns() BackendTasksColumns {
	return dao.columns
}

func (dao *BackendTasksDao) Group() string {
	return dao.group
}

func (dao *BackendTasksDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *BackendTasksDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
