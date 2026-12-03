package skinphoto

import (
	"context"

	"hotgo/api/api/mojing/skinphoto/v1"
)

type ISkinPhotoV1 interface {
	Process(ctx context.Context, req *v1.ProcessReq) (res *v1.ProcessRes, err error)
}
