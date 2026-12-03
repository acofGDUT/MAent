package firmware

import apifirmware "hotgo/api/api/mojing/firmware"

type ControllerV1 struct{}

func NewV1() apifirmware.IFirmwareV1 {
	return &ControllerV1{}
}
