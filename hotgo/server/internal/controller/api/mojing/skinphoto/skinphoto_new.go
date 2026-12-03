package skinphoto

import "hotgo/api/api/mojing/skinphoto"

type ControllerV1 struct{}

func NewV1() skinphoto.ISkinPhotoV1 {
	return &ControllerV1{}
}
