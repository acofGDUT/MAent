package realtime

import "hotgo/api/api/mojing/realtime"

type ControllerV1 struct{}

func NewV1() realtime.IRealtimeV1 {
	return &ControllerV1{}
}
