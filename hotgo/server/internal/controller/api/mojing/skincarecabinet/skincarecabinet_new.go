package skincarecabinet

import "hotgo/api/api/mojing/skincarecabinet"

type ControllerV1 struct{}

func NewV1() skincarecabinet.ISkincareCabinetV1 {
	return &ControllerV1{}
}
