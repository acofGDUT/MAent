package shared

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
)

func Fail(code gcode.Code, message string) error {
	return gerror.NewCode(code, message)
}

func IsExpectedClientError(err error) bool {
	if err == nil {
		return false
	}
	switch gerror.Code(err).Code() {
	case gcode.CodeInvalidParameter.Code(),
		gcode.CodeNotAuthorized.Code(),
		gcode.CodeNotFound.Code(),
		gcode.CodeBusinessValidationFailed.Code():
		return true
	default:
		return false
	}
}

func StringField(req g.Map, key string) string {
	return strings.TrimSpace(g.NewVar(req[key]).String())
}

func IntField(req g.Map, key string) int {
	return g.NewVar(req[key]).Int()
}

func MapField(req g.Map, key string) g.Map {
	if value, ok := req[key].(g.Map); ok {
		return value
	}
	if value, ok := req[key].(map[string]interface{}); ok {
		return g.Map(value)
	}
	return g.Map{}
}

func PtrStringField(req g.Map, key string) interface{} {
	value, ok := req[key]
	if !ok || value == nil {
		return nil
	}
	text := strings.TrimSpace(g.NewVar(value).String())
	if text == "" {
		return nil
	}
	return text
}

func NullText(value string) interface{} {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return value
}

func NullablePositiveInt64(value int64) interface{} {
	if value > 0 {
		return value
	}
	return nil
}

func NilIfEmpty(value interface{}) interface{} {
	v := g.NewVar(value)
	if v.IsNil() || v.String() == "" {
		return nil
	}
	return v.Val()
}

func HashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func CodeHash(targetType, target, code string) string {
	sum := sha256.Sum256([]byte("mojing:" + targetType + ":" + target + ":" + code))
	return hex.EncodeToString(sum[:])
}

func HashShort(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])[:12]
}

func RandomToken() string {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return strings.ReplaceAll(uuid.NewString(), "-", "")
	}
	return hex.EncodeToString(buf)
}

func NormalizeIdentity(targetType, value string) string {
	value = strings.TrimSpace(value)
	switch targetType {
	case "email", "username":
		return strings.ToLower(value)
	default:
		return value
	}
}

func NormalizePlatform(platform string) string {
	platform = strings.TrimSpace(platform)
	if platform == "" {
		return "mobile_app"
	}
	return platform
}

func ChannelFromPlatform(platform string) string {
	switch NormalizePlatform(platform) {
	case "wechat_miniprogram", "wechat_miniapp":
		return "miniapp"
	case "web":
		return "web"
	default:
		return "app"
	}
}

func SourceFromPlatform(platform string) string {
	switch NormalizePlatform(platform) {
	case "wechat_miniprogram", "wechat_miniapp":
		return "miniapp"
	default:
		return "app"
	}
}

func MapIdentitySubjectType(identityType string) string {
	switch identityType {
	case "phone":
		return "mobile"
	case "email":
		return "email"
	case "username":
		return "username"
	default:
		return "sub"
	}
}

func PasswordUpdatedAt(hash string) interface{} {
	if strings.TrimSpace(hash) == "" {
		return nil
	}
	return time.Now()
}

func MaskMobile(value string) string {
	if len(value) < 7 {
		return value
	}
	return value[:3] + "****" + value[len(value)-4:]
}

func MaskEmail(value string) string {
	parts := strings.Split(value, "@")
	if len(parts) != 2 || parts[0] == "" {
		return value
	}
	prefix := parts[0]
	if len(prefix) > 2 {
		prefix = prefix[:2] + "***"
	} else {
		prefix += "***"
	}
	return prefix + "@" + parts[1]
}

func IsIn(value string, allowed ...string) bool {
	for _, item := range allowed {
		if value == item {
			return true
		}
	}
	return false
}

func NumericResult(data g.Map, key string) (int, bool) {
	raw, ok := data[key]
	if !ok || raw == nil {
		return 0, false
	}
	switch v := raw.(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case json.Number:
		i, err := v.Int64()
		return int(i), err == nil
	case string:
		i, err := strconv.Atoi(v)
		return i, err == nil
	default:
		return 0, false
	}
}

func FirstText(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return ""
}

func ISOTime(value interface{}) interface{} {
	if value == nil {
		return nil
	}
	t := g.NewVar(value).Time()
	if t.IsZero() {
		return nil
	}
	return t.Format(time.RFC3339Nano)
}

func SSEBytes(events []g.Map) []byte {
	var builder strings.Builder
	for _, event := range events {
		eventName := FirstText(g.NewVar(event["event"]).String(), "message")
		payload, _ := json.Marshal(event["data"])
		builder.WriteString("event: ")
		builder.WriteString(eventName)
		builder.WriteString("\n")
		builder.WriteString("data: ")
		builder.Write(payload)
		builder.WriteString("\n\n")
	}
	return []byte(builder.String())
}
