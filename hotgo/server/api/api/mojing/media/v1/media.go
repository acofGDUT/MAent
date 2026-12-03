package v1

import "github.com/gogf/gf/v2/frame/g"

type MapRes struct {
	Result g.Map `json:"result"`
}

type CreateMediaAssetReq struct {
	g.Meta     `path:"/mojing/media/assets" method:"post" tags:"Mojing media" summary:"创建媒体资产"`
	DeviceID   string `json:"device_id"`
	SourceType string `json:"source_type"`
	MediaType  string `json:"media_type"`
	ObjectKey  string `json:"object_key"`
	MimeType   string `json:"mime_type"`
	ByteSize   int    `json:"byte_size"`
	Quality    string `json:"quality"`
}

type UploadMediaAssetReq struct {
	g.Meta `path:"/mojing/media/assets/upload" method:"post" tags:"Mojing media" summary:"上传媒体文件并创建资产"`
}

type GetMediaAssetReq struct {
	g.Meta  `path:"/mojing/media/assets/{asset_id}" method:"get" tags:"Mojing media" summary:"读取媒体资产"`
	AssetID string `p:"asset_id" v:"required"`
}

type CompleteMediaAssetReq struct {
	g.Meta  `path:"/mojing/media/assets/{asset_id}/complete" method:"post" tags:"Mojing media" summary:"确认媒体文件上传完成"`
	AssetID string `p:"asset_id" v:"required"`
}
