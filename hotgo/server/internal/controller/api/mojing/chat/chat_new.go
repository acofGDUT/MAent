package chat

import apichat "hotgo/api/api/mojing/chat"

type ControllerV1 struct{}

func NewV1() apichat.IChatV1 {
	return &ControllerV1{}
}
