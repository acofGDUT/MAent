package skindiary

import "hotgo/api/api/mojing/skindiary"

type ControllerV1 struct{}

func NewV1() skindiary.ISkinDiaryV1 {
	return &ControllerV1{}
}
