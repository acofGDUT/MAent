package realtime

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/golang-jwt/jwt/v5"
	mojingauth "hotgo/internal/logic/mojing/auth"
	"hotgo/internal/model/input/mojingin"
	"hotgo/internal/model/mojingconfig"
	"hotgo/internal/service"
)

type sMojingRealtime struct{}

func init() {
	service.RegisterMojingRealtime(New())
}

func New() service.IMojingRealtime {
	return &sMojingRealtime{}
}

func (s *sMojingRealtime) Token(ctx context.Context, in *mojingin.RealtimeTokenInp) (*mojingin.RealtimeTokenModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}

	allowed := allowedChannels(auth.UserID)
	channels := normalizeChannels(in.Channels)
	if len(channels) == 0 {
		channels = allowed
	}
	allowedSet := make(map[string]bool, len(allowed))
	for _, channel := range allowed {
		allowedSet[channel] = true
	}
	for _, channel := range channels {
		if !allowedSet[channel] {
			return nil, gerror.NewCode(gcode.CodeNotAuthorized, "REALTIME_CHANNEL_DENIED")
		}
	}

	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return nil, err
	}
	tokenSecret := strings.TrimSpace(config.Centrifuge.TokenHMACSecretKey)
	if tokenSecret == "" {
		return nil, gerror.NewCode(gcode.CodeInternalError, "REALTIME_TOKEN_SECRET_UNRESOLVED")
	}
	expiresAt := time.Now().Add(15 * time.Minute)
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":      auth.UserID,
		"channels": channels,
		"trace_id": strings.TrimSpace(in.TraceID),
		"iat":      time.Now().Unix(),
		"exp":      expiresAt.Unix(),
	}).SignedString([]byte(tokenSecret))
	if err != nil {
		return nil, err
	}
	return &mojingin.RealtimeTokenModel{
		Token:     token,
		UserID:    auth.UserID,
		Channels:  channels,
		ExpiresAt: expiresAt.Format(time.RFC3339Nano),
	}, nil
}

func allowedChannels(userID string) []string {
	return []string{
		"user:" + userID + ":tasks",
		"user:" + userID + ":devices",
		"user:" + userID + ":messages",
		"user:" + userID + ":notifications",
	}
}

func normalizeChannels(channels []string) []string {
	out := make([]string, 0, len(channels))
	seen := map[string]bool{}
	for _, channel := range channels {
		channel = strings.TrimSpace(channel)
		if channel == "" || seen[channel] {
			continue
		}
		seen[channel] = true
		out = append(out, channel)
	}
	return out
}
