package dao

import "hotgo/internal/dao/internal"

type authTokensDao struct {
	*internal.AuthTokensDao
}

var AuthTokens = authTokensDao{internal.NewAuthTokensDao()}
