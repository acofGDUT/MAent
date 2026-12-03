package dao

import "hotgo/internal/dao/internal"

type backendTasksDao struct {
	*internal.BackendTasksDao
}

var BackendTasks = backendTasksDao{internal.NewBackendTasksDao()}
