package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type BackendTask struct {
	g.Meta             `orm:"table:backend.backend_tasks, do:true"`
	Id                 any
	TaskId             any
	ExternalTaskId     any
	UserId             any
	SessionId          any
	MessageId          any
	ServiceDomain      any
	TaskType           any
	Status             any
	Stage              any
	ProgressPercent    any
	StatusChangedAt    *gtime.Time
	Title              any
	ResultSummary      any
	CardJson           any
	ContentId          any
	RenderViewId       any
	DetailUrl          any
	ResultReadAt       *gtime.Time
	FailureCode        any
	FailureMessage     any
	Retryable          any
	TraceId            any
	LastEventType      any
	LastEventMsgId     any
	LastIdempotencyKey any
	LastEventAt        *gtime.Time
	LastEventSequence  any
	CreatedAt          *gtime.Time
	UpdatedAt          *gtime.Time
	Deleted            any
}
