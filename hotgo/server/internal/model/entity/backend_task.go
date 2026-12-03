package entity

import "github.com/gogf/gf/v2/os/gtime"

type BackendTask struct {
	Id                 string      `json:"id" orm:"id"`
	TaskId             string      `json:"taskId" orm:"task_id"`
	UserId             string      `json:"userId" orm:"user_id"`
	SessionId          string      `json:"sessionId" orm:"session_id"`
	MessageId          string      `json:"messageId" orm:"message_id"`
	ServiceDomain      string      `json:"serviceDomain" orm:"service_domain"`
	TaskType           string      `json:"taskType" orm:"task_type"`
	Status             string      `json:"status" orm:"status"`
	Stage              string      `json:"stage" orm:"stage"`
	StatusChangedAt    *gtime.Time `json:"statusChangedAt" orm:"status_changed_at"`
	Title              string      `json:"title" orm:"title"`
	ResultSummary      string      `json:"resultSummary" orm:"result_summary"`
	ContentId          string      `json:"contentId" orm:"content_id"`
	RenderViewId       string      `json:"renderViewId" orm:"render_view_id"`
	DetailUrl          string      `json:"detailUrl" orm:"detail_url"`
	ResultReadAt       *gtime.Time `json:"resultReadAt" orm:"result_read_at"`
	FailureCode        string      `json:"failureCode" orm:"failure_code"`
	FailureMessage     string      `json:"failureMessage" orm:"failure_message"`
	Retryable          bool        `json:"retryable" orm:"retryable"`
	TraceId            string      `json:"traceId" orm:"trace_id"`
	LastEventType      string      `json:"lastEventType" orm:"last_event_type"`
	LastEventMsgId     string      `json:"lastEventMsgId" orm:"last_event_msg_id"`
	LastIdempotencyKey string      `json:"lastIdempotencyKey" orm:"last_idempotency_key"`
	LastEventAt        *gtime.Time `json:"lastEventAt" orm:"last_event_at"`
	LastEventSequence  int         `json:"lastEventSequence" orm:"last_event_sequence"`
	CreatedAt          *gtime.Time `json:"createdAt" orm:"created_at"`
	UpdatedAt          *gtime.Time `json:"updatedAt" orm:"updated_at"`
	Deleted            bool        `json:"deleted" orm:"deleted"`
}
