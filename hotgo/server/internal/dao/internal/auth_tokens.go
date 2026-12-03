package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
)

type AuthTokensDao struct {
	table    string
	group    string
	columns  AuthTokensColumns
	handlers []gdb.ModelHandler
}

type AuthTokensColumns struct {
	Id               string
	UserId           string
	IdentityId       string
	ClientId         string
	ClientPlatform   string
	AccessTokenHash  string
	RefreshTokenHash string
	AccessExpiresAt  string
	RefreshExpiresAt string
	RevokedAt        string
	RevokeReason     string
	LastUsedAt       string
	LastIp           string
	LastUserAgent    string
	CreatedAt        string
	UpdatedAt        string
	Deleted          string
}

var authTokensColumns = AuthTokensColumns{
	Id:               "id",
	UserId:           "user_id",
	IdentityId:       "identity_id",
	ClientId:         "client_id",
	ClientPlatform:   "client_platform",
	AccessTokenHash:  "access_token_hash",
	RefreshTokenHash: "refresh_token_hash",
	AccessExpiresAt:  "access_expires_at",
	RefreshExpiresAt: "refresh_expires_at",
	RevokedAt:        "revoked_at",
	RevokeReason:     "revoke_reason",
	LastUsedAt:       "last_used_at",
	LastIp:           "last_ip",
	LastUserAgent:    "last_user_agent",
	CreatedAt:        "created_at",
	UpdatedAt:        "updated_at",
	Deleted:          "deleted",
}

func NewAuthTokensDao(handlers ...gdb.ModelHandler) *AuthTokensDao {
	return &AuthTokensDao{
		group:    mojingdb.Group,
		table:    "backend.auth_tokens",
		columns:  authTokensColumns,
		handlers: handlers,
	}
}

func (dao *AuthTokensDao) DB() gdb.DB {
	return g.DB(dao.group)
}

func (dao *AuthTokensDao) Table() string {
	return dao.table
}

func (dao *AuthTokensDao) Columns() AuthTokensColumns {
	return dao.columns
}

func (dao *AuthTokensDao) Group() string {
	return dao.group
}

func (dao *AuthTokensDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}
