package license

import apilicense "hotgo/api/api/mojing/license"

type ControllerV1 struct{}

func NewV1() apilicense.ILicenseV1 {
	return &ControllerV1{}
}
