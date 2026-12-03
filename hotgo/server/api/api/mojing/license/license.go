package license

import (
	"context"

	v1 "hotgo/api/api/mojing/license/v1"
)

type ILicenseV1 interface {
	Status(ctx context.Context, req *v1.StatusReq) (*v1.MapRes, error)
}
