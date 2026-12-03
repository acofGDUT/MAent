package media

import apimedia "hotgo/api/api/mojing/media"

type ControllerV1 struct{}

func NewV1() apimedia.IMediaV1 {
	return &ControllerV1{}
}
