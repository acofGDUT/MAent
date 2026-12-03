package service

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type IMojingDevice interface {
	CreatePairingSession(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	ConfirmPairingWiFiSent(ctx context.Context, pairingSessionID string, req g.Map, meta MojingRequestContext) (g.Map, error)
	CancelPairingSession(ctx context.Context, pairingSessionID string, meta MojingRequestContext) (g.Map, error)
	PairingSessionStatus(ctx context.Context, pairingSessionID string, meta MojingRequestContext) (g.Map, error)
	RegisterDevice(ctx context.Context, req g.Map) (g.Map, error)
	ActivateDevice(ctx context.Context, deviceID string) (g.Map, error)
	IssueDeviceToken(ctx context.Context, deviceID string) (g.Map, error)
	AuthenticateDevice(ctx context.Context, req g.Map, meta MojingRequestContext) (*MojingDeviceAuthContext, error)
	MyDevices(ctx context.Context, meta MojingRequestContext) (g.Map, error)
	BindDevice(ctx context.Context, deviceID string, req g.Map, meta MojingRequestContext) (g.Map, error)
	UnbindDevice(ctx context.Context, deviceID string, meta MojingRequestContext) (g.Map, error)
	ForceUnbindDevice(ctx context.Context, deviceID, reason, traceID string) (g.Map, error)
	ResetDeviceToUnpaired(ctx context.Context, deviceSN, reason, traceID string) (g.Map, error)
	ResetDeviceToUnpairedAndClearPublicKey(ctx context.Context, deviceSN, reason, traceID string) (g.Map, error)
	SetDefaultDevice(ctx context.Context, deviceID string, meta MojingRequestContext) (g.Map, error)
	DeviceSnapshot(ctx context.Context, deviceID string, meta MojingRequestContext) (g.Map, error)
	CreateDeviceCommand(ctx context.Context, deviceID string, req g.Map, meta MojingRequestContext) (g.Map, error)
	GetDeviceCommand(ctx context.Context, deviceID, commandID string, meta MojingRequestContext) (g.Map, error)
	MQTTPresence(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	MQTTState(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	MQTTCommandResponse(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	CommandTimeout(ctx context.Context, commandID string, meta MojingRequestContext) (g.Map, error)
	ExpireDeviceCommands(ctx context.Context, limit int) (int, error)
	ExpireDevicePresence(ctx context.Context, staleAfter time.Duration, limit int) (int, error)
	AgentDeviceCommand(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	AgentDeviceStatus(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	CreateInternalCommand(ctx context.Context, in MojingDeviceCommandInput) (g.Map, error)
	EnsureDeviceBound(ctx context.Context, userID, deviceID string) error
	ResolveDeviceIDByCode(ctx context.Context, deviceID, deviceCode string) (string, error)
	ActiveBindingOwner(ctx context.Context, deviceID string) (string, error)
}

var localMojingDevice IMojingDevice

func MojingDevice() IMojingDevice {
	if localMojingDevice == nil {
		panic("implement not found for interface IMojingDevice, forgot register?")
	}
	return localMojingDevice
}

func RegisterMojingDevice(i IMojingDevice) {
	localMojingDevice = i
}
