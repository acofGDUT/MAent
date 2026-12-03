package service

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type MojingRequestContext struct {
	Authorization string
	TraceID       string
	RemoteIP      string
	UserAgent     string
	// RequestTiming 是可选的单次请求计时对象，由需要细化链路的入口创建并沿处理链路传递。
	RequestTiming *RequestTiming
}

// RequestTiming 记录 HotGo 可直接观察到的请求阶段时间；不记录 Agent 内部耗时，也不代表客户端实际收到时间。
type RequestTiming struct {
	// RequestReceivedAt 是 A2A 请求进入 HotGo Handler 的时间，是 request_elapsed_ms 的统一起点；不包含进入 Handler 之前的网络或框架耗时。
	RequestReceivedAt time.Time
	// RequestAuthenticatedAt 是 HotGo 完成 API Key、设备解析和设备绑定关系校验的时间；鉴权失败时该时间为空。
	RequestAuthenticatedAt time.Time
	// ResponseStartedAt 是 HotGo 开始尝试向阿里百炼写回 submitted/working 状态响应的时间；不表示响应已经成功写出。
	ResponseStartedAt time.Time
	// DownstreamRequestSentAt 是 HotGo 开始调用下游 Agent HTTP 接口的时间，记录在 http.Client.Do 前；不表示底层网络已完成发包。
	DownstreamRequestSentAt time.Time
	// DownstreamResponseReceivedAt 是 HotGo 收到下游 Agent HTTP 响应头的时间，发生在 http.Client.Do 成功返回后；不表示已读到响应体。
	DownstreamResponseReceivedAt time.Time
	// DownstreamFirstByteReceivedAt 是 HotGo 从下游 Agent 响应体读取到第一个字节的时间。
	DownstreamFirstByteReceivedAt time.Time
	// DownstreamFirstEventReceivedAt 是 HotGo 从下游 SSE 响应解析出第一个完整 data 事件块的时间；不表示事件包含有效回答内容。
	DownstreamFirstEventReceivedAt time.Time
	// FirstOutputSentAt 是 HotGo 成功向阿里百炼写出首个有效 artifact 内容的时间；不表示客户端已经收到该内容。
	FirstOutputSentAt time.Time
	// DownstreamResponseCompletedAt 是 HotGo 完成下游 SSE 响应读取和解析的时间；不包含之后向阿里百炼写 completed 状态的时间。
	DownstreamResponseCompletedAt time.Time
	// ResponseFinishedAt 是 HotGo 完成本次 A2A Handler 响应处理的时间；不表示客户端已经完成网络接收。
	ResponseFinishedAt time.Time
}

// NewRequestTiming 创建请求计时对象，并记录请求进入 HotGo 的时间。
func NewRequestTiming() *RequestTiming {
	return &RequestTiming{RequestReceivedAt: time.Now()}
}

type MojingDeviceAuthContext struct {
	TokenID    string
	DeviceID   string
	DeviceCode string
}

type MojingCommandRecord struct {
	ID          string
	CommandID   string
	DeviceID    string
	DeviceCode  string
	UserID      string
	Source      string
	CommandName string
}

type MojingDeviceCommandInput struct {
	CommandID string
	DeviceID  string
	UserID    string
	Source    string
	Command   string
	Data      g.Map
	TraceID   string
	MarkSent  bool
}

type MojingMediaAssetInput struct {
	UserID          string
	DeviceID        string
	SourceCommandID string
	SourceType      string
	MediaType       string
	ObjectKey       string
	ExternalURL     string
	MimeType        string
	ByteSize        int64
	Quality         string
	UploadStatus    string
	AccessPolicy    string
}
