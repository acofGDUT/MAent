package auth

import apiauth "hotgo/api/api/mojing/auth"

type ControllerV1 struct{}

func NewV1() apiauth.IAuthV1 {
	return &ControllerV1{}
}
