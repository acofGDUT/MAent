package device

import (
	"context"

	v1 "hotgo/api/api/mojing/device/v1"
)

type IDeviceV1 interface {
	MyDevices(ctx context.Context, req *v1.MyDevicesReq) (*v1.MapRes, error)
	CreatePairingSession(ctx context.Context, req *v1.CreatePairingSessionReq) (*v1.MapRes, error)
	ConfirmPairingWiFiSent(ctx context.Context, req *v1.ConfirmPairingWiFiSentReq) (*v1.MapRes, error)
	CancelPairingSession(ctx context.Context, req *v1.CancelPairingSessionReq) (*v1.MapRes, error)
	PairingSessionStatus(ctx context.Context, req *v1.PairingSessionStatusReq) (*v1.MapRes, error)
	BindDevice(ctx context.Context, req *v1.BindDeviceReq) (*v1.MapRes, error)
	UnbindDevice(ctx context.Context, req *v1.UnbindDeviceReq) (*v1.MapRes, error)
	SetDefaultDevice(ctx context.Context, req *v1.SetDefaultDeviceReq) (*v1.MapRes, error)
	DeviceSnapshot(ctx context.Context, req *v1.DeviceSnapshotReq) (*v1.MapRes, error)
	CreateDeviceCommand(ctx context.Context, req *v1.CreateDeviceCommandReq) (*v1.MapRes, error)
	GetDeviceCommand(ctx context.Context, req *v1.GetDeviceCommandReq) (*v1.MapRes, error)
}
