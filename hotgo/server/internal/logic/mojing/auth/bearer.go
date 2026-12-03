package auth

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"hotgo/internal/dao"
	"hotgo/internal/logic/mojing/shared"
	"hotgo/internal/model/input/mojingin"
)

func AuthenticateBearer(ctx context.Context, authorization string) (*mojingin.AppUserContext, error) {
	token := bearerToken(authorization)
	if token == "" {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "AUTH_TOKEN_REQUIRED")
	}

	cols := dao.AuthTokens.Columns()
	record, err := dao.AuthTokens.Ctx(ctx).
		Fields("id::text as token_id", "user_id::text as user_id", cols.ClientPlatform).
		Where(cols.AccessTokenHash, shared.HashSecret(token)).
		Where(cols.Deleted, false).
		WhereNull(cols.RevokedAt).
		Where("access_expires_at > now()").
		One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "AUTH_TOKEN_INVALID")
	}

	auth := &mojingin.AppUserContext{
		TokenID:  record["token_id"].String(),
		UserID:   record["user_id"].String(),
		Platform: record[cols.ClientPlatform].String(),
	}
	_, _ = dao.AuthTokens.Ctx(ctx).
		Where(cols.Id, auth.TokenID).
		Data(g.Map{
			cols.LastUsedAt: gtime.Now(),
			cols.UpdatedAt:  gtime.Now(),
		}).
		Update()
	return auth, nil
}

func bearerToken(authorization string) string {
	header := strings.TrimSpace(authorization)
	if header == "" {
		return ""
	}
	token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	if token == header {
		return ""
	}
	return token
}
