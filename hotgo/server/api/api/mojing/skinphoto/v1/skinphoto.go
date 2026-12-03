package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/model/input/mojingin"
)

type ProcessReq struct {
	g.Meta   `path:"/mojing/skin-photos/process" method:"post" tags:"Mojing图片处理" summary:"处理皮肤图片并返回稳定图片地址"`
	ImageURL string `json:"imageUrl" v:"required" dc:"稳定图片URL"`
	Region   string `json:"region" dc:"处理区域，默认额头"`
}

type ProcessRes struct {
	*mojingin.SkinPhotoProcessModel
}
