package v1

import "github.com/gogf/gf/v2/frame/g"

type MapRes struct {
	Result g.Map `json:"result"`
}

type EmptyRes struct{}

type CreateChatSessionReq struct {
	g.Meta      `path:"/mojing/chat/sessions" method:"post" tags:"Mojing chat" summary:"创建聊天会话"`
	Title       string `json:"title"`
	DeviceID    string `json:"device_id"`
	SessionType string `json:"session_type"`
}

type ListChatSessionsReq struct {
	g.Meta   `path:"/mojing/chat/sessions" method:"get" tags:"Mojing chat" summary:"读取聊天会话列表"`
	PageNo   int `json:"pageNo" in:"query"`
	PageSize int `json:"pageSize" in:"query"`
	Type     int `json:"type" in:"query"`
}

type DeleteChatSessionReq struct {
	g.Meta    `path:"/mojing/chat/sessions/{session_id}" method:"delete" tags:"Mojing chat" summary:"删除聊天会话"`
	SessionID string `p:"session_id" v:"required"`
}

type SendChatMessageReq struct {
	g.Meta         `path:"/mojing/chat/sessions/{session_id}/send" method:"post" tags:"Mojing chat" summary:"发送聊天消息 SSE"`
	SessionID      string           `p:"session_id" v:"required"`
	Content        string           `json:"content"`
	MessageType    string           `json:"message_type"`
	MediaAssetID   string           `json:"media_asset_id"`
	ImageURL       string           `json:"image_url"`
	VoiceURL       string           `json:"voice_url"`
	ReportID       string           `json:"report_id"`
	AnalysisID     string           `json:"analysis_id"`
	CardID         string           `json:"card_id"`
	OptionID       string           `json:"option_id"`
	IdempotencyKey string           `json:"idempotency_key"`
	UserLocation   *UserLocationReq `json:"user_location"`
}

type UserLocationReq struct {
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
	CoordinateType string  `json:"coordinate_type"`
}

type ListChatMessagesReq struct {
	g.Meta    `path:"/mojing/chat/sessions/{session_id}/messages" method:"get" tags:"Mojing chat" summary:"读取会话消息"`
	SessionID string `p:"session_id" v:"required"`
	PageSize  int    `json:"pageSize" in:"query"`
}

type SyncMessagesReq struct {
	g.Meta    `path:"/mojing/messages/sync" method:"post" tags:"Mojing chat" summary:"同步消息"`
	SessionID string `json:"session_id" v:"required"`
	AfterSeq  int64  `json:"after_seq"`
}

// Hardware history is paginated by conversation segment, independently of messages.
type ListHardwareSegmentsReq struct {
	g.Meta           `path:"/mojing/chat/hardware-segments" method:"get" tags:"Mojing chat" summary:"读取硬件对话时段"`
	Before           string `json:"before" in:"query"`
	PageSize         int    `json:"page_size" in:"query"`
	CurrentSessionID string `json:"current_session_id" in:"query"`
}

type HardwareSegmentMessagesReq struct {
	g.Meta        `path:"/mojing/chat/sessions/{session_id}/hardware-segments/{segment_id}/messages" method:"get" tags:"Mojing chat" summary:"展开指定硬件对话时段"`
	SessionID     string `p:"session_id" v:"required"`
	SegmentID     string `p:"segment_id" v:"required"`
	After         string `json:"after" in:"query"`
	PageSize      int    `json:"page_size" in:"query"`
	ExcludeTurnID string `json:"exclude_turn_id" in:"query"`
}
