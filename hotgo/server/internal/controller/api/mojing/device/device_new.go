package device

import apidevice "hotgo/api/api/mojing/device"

type ControllerV1 struct{}

func NewV1() apidevice.IDeviceV1 {
	return &ControllerV1{}
}
