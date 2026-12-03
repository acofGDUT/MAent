package behavior

import apibehavior "hotgo/api/api/mojing/behavior"

type ControllerV1 struct{}

func NewV1() apibehavior.IBehaviorV1 {
	return &ControllerV1{}
}
