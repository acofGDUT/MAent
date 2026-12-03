package mojingin

type AppUserContext struct {
	UserID   string
	TokenID  string
	Platform string
}

type TaskListInp struct {
	Authorization string
	TaskType      string
	Status        string
	Limit         int
	Offset        int
}

type TaskDetailInp struct {
	Authorization string
	TaskID        string
}

type TaskResultInp struct {
	Authorization string
	TaskID        string
}

type TaskListModel struct {
	Tasks  []*TaskModel `json:"tasks"`
	Limit  int          `json:"limit"`
	Offset int          `json:"offset"`
	Total  int          `json:"total"`
}

type TaskModel struct {
	TaskID          string                 `json:"task_id"`
	TaskType        string                 `json:"task_type"`
	ExternalTaskID  string                 `json:"external_task_id,omitempty"`
	Status          string                 `json:"status"`
	Stage           string                 `json:"stage,omitempty"`
	ProgressPercent int                    `json:"progress_percent"`
	StageLabel      string                 `json:"stage_label,omitempty"`
	StatusLabel     string                 `json:"status_label"`
	Title           string                 `json:"title,omitempty"`
	Message         string                 `json:"message,omitempty"`
	ContentID       string                 `json:"content_id,omitempty"`
	RenderViewID    string                 `json:"render_view_id,omitempty"`
	FailureCode     string                 `json:"failure_code,omitempty"`
	FailureMessage  string                 `json:"failure_message,omitempty"`
	Retryable       bool                   `json:"retryable"`
	TraceID         string                 `json:"trace_id,omitempty"`
	StatusChangedAt string                 `json:"status_changed_at"`
	UpdatedAt       string                 `json:"updated_at"`
	CreatedAt       string                 `json:"created_at"`
	Card            map[string]interface{} `json:"card,omitempty"`
	CardDismissed   bool                   `json:"card_dismissed,omitempty"`
}

type TaskResultModel struct {
	TaskID       string                 `json:"task_id"`
	ContentID    string                 `json:"content_id"`
	RenderViewID string                 `json:"render_view_id,omitempty"`
	DetailURL    string                 `json:"detail_url"`
	Title        string                 `json:"title,omitempty"`
	Summary      string                 `json:"summary,omitempty"`
	TraceID      string                 `json:"trace_id,omitempty"`
	Card         map[string]interface{} `json:"card,omitempty"`
}
