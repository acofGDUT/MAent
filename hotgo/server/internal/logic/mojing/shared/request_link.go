package shared

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
)

// RequestLink is the access-log identity for one gateway turn: TraceId + UserId.
type RequestLink struct {
	TraceID   string
	UserID    string
	IP        string
	Method    string
	Path      string
	StartedAt time.Time
}

func dash(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}
	return value
}

func ResolveTraceID(header string, ctx context.Context) string {
	if traceID := strings.TrimSpace(header); traceID != "" {
		return traceID
	}
	if ctx == nil {
		return ""
	}
	return strings.TrimSpace(gctx.CtxId(ctx))
}

func DeviceMainSessionID(deviceID string) string {
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return ""
	}
	if strings.HasPrefix(deviceID, "main:") {
		return deviceID
	}
	return "main:" + deviceID
}

func NewRequestLink(ctx context.Context, traceID, userID, ip string) RequestLink {
	link := RequestLink{
		TraceID:   strings.TrimSpace(traceID),
		UserID:    strings.TrimSpace(userID),
		IP:        strings.TrimSpace(ip),
		Method:    "-",
		Path:      "-",
		StartedAt: time.Now(),
	}
	if r := ghttp.RequestFromCtx(ctx); r != nil {
		if method := strings.TrimSpace(r.Method); method != "" {
			link.Method = method
		}
		if path := strings.TrimSpace(r.URL.Path); path != "" {
			link.Path = path
		}
		if link.IP == "" {
			link.IP = strings.TrimSpace(r.GetClientIp())
		}
	}
	return link
}

func (l RequestLink) ElapsedMS() int {
	if l.StartedAt.IsZero() {
		return 0
	}
	ms := int(time.Since(l.StartedAt).Milliseconds())
	if ms < 0 {
		return 0
	}
	return ms
}

// ElapsedAt 返回从请求起点到指定时间点的累计耗时毫秒数。
func (l RequestLink) ElapsedAt(at time.Time) int {
	if l.StartedAt.IsZero() || at.IsZero() {
		return 0
	}
	ms := int(at.Sub(l.StartedAt).Milliseconds())
	if ms < 0 {
		return 0
	}
	return ms
}

func (l RequestLink) Line(elapsedMS int, message string) string {
	return fmt.Sprintf(
		"[TraceId:%s] [UserId:%s] %s %s %s 耗时%dms - %s",
		dash(l.TraceID),
		dash(l.UserID),
		dash(l.IP),
		dash(l.Method),
		dash(l.Path),
		elapsedMS,
		message,
	)
}

// PhaseLine 生成包含阶段名称和累计请求耗时的链路日志。
func (l RequestLink) PhaseLine(phase string, elapsedMS int, message string) string {
	return fmt.Sprintf(
		"[TraceId:%s] [UserId:%s] %s %s %s phase=%s request_elapsed_ms=%d - %s",
		dash(l.TraceID),
		dash(l.UserID),
		dash(l.IP),
		dash(l.Method),
		dash(l.Path),
		dash(phase),
		elapsedMS,
		message,
	)
}

func (l RequestLink) Log(ctx context.Context, elapsedMS int, message string) {
	g.Log().Info(ctx, l.Line(elapsedMS, message))
}

// LogPhase 记录一个请求阶段，并使用该阶段时间点计算累计请求耗时。
func (l RequestLink) LogPhase(ctx context.Context, phase string, at time.Time, message string) {
	if at.IsZero() {
		return
	}
	g.Log().Info(ctx, l.PhaseLine(phase, l.ElapsedAt(at), message))
}

func (l RequestLink) LogNow(ctx context.Context, message string) {
	l.Log(ctx, l.ElapsedMS(), message)
}

func (l RequestLink) LogFail(ctx context.Context, code string) {
	l.LogNow(ctx, "网关转给Agent失败("+strings.TrimSpace(code)+")")
}

func (l RequestLink) LogBadStatus(ctx context.Context, status int) {
	l.LogFail(ctx, fmt.Sprintf("AGENT_INGRESS_BAD_STATUS:%d", status))
}

func (l RequestLink) LogTurnFail(ctx context.Context, code string) {
	code = strings.TrimSpace(code)
	if code == "" {
		code = "UNKNOWN"
	}
	l.LogNow(ctx, "网关本轮失败("+code+")")
}

func (l RequestLink) LogInterrupted(ctx context.Context) {
	l.LogNow(ctx, "网关本轮被打断")
}

func (l RequestLink) LogClientGone(ctx context.Context) {
	l.LogNow(ctx, "网关客户端断开")
}

func (l RequestLink) LogUpstreamErr(ctx context.Context, err error, code string) {
	if IsInterrupted(ctx, err) {
		l.LogInterrupted(ctx)
		return
	}
	l.LogFail(ctx, code)
}

func (l RequestLink) LogStreamReadErr(ctx context.Context, err error) {
	if IsInterrupted(ctx, err) {
		l.LogInterrupted(ctx)
		return
	}
	l.LogFail(ctx, "AGENT_INGRESS_STREAM")
}

func (l RequestLink) LogClientWriteErr(ctx context.Context, err error) {
	if IsInterrupted(ctx, err) {
		l.LogInterrupted(ctx)
		return
	}
	l.LogClientGone(ctx)
}

func IsInterrupted(ctx context.Context, err error) bool {
	if err != nil && (errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)) {
		return true
	}
	if ctx == nil {
		return false
	}
	return errors.Is(ctx.Err(), context.Canceled) || errors.Is(ctx.Err(), context.DeadlineExceeded)
}

func ShortCode(err error, fallback string) string {
	fallback = strings.TrimSpace(fallback)
	if fallback == "" {
		fallback = "UNKNOWN"
	}
	if err == nil {
		return fallback
	}
	msg := ""
	if current := gerror.Current(err); current != nil {
		msg = strings.TrimSpace(current.Error())
	}
	if msg == "" {
		msg = strings.TrimSpace(err.Error())
	}
	if i := strings.IndexAny(msg, "\n"); i >= 0 {
		msg = strings.TrimSpace(msg[:i])
	}
	if isLogShortCode(msg) {
		return msg
	}
	return fallback
}

func isLogShortCode(value string) bool {
	if len(value) < 2 || len(value) > 64 {
		return false
	}
	for _, r := range value {
		if r == '_' || r == ':' || unicode.IsUpper(r) || unicode.IsDigit(r) {
			continue
		}
		return false
	}
	return true
}
