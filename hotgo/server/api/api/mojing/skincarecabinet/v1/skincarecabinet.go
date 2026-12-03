package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/model/input/mojingin"
)

type ListProductsReq struct {
	g.Meta   `path:"/mojing/skincare-cabinet/products" method:"get" tags:"Mojing护肤柜" summary:"读取当前用户护肤柜产品列表"`
	Category string `json:"category" in:"query" dc:"分类"`
	Scope    string `json:"scope" in:"query" dc:"产品范围：in_cabinet、researched_not_recorded、all_researched"`
	Limit    int    `json:"limit" in:"query" dc:"返回条数，默认20，最大100"`
	Offset   int    `json:"offset" in:"query" dc:"偏移量"`
}

type ListProductsRes struct {
	*mojingin.SkincareCabinetProductListModel
}

type ProductDetailReq struct {
	g.Meta    `path:"/mojing/skincare-cabinet/products/{product_id}" method:"get" tags:"Mojing护肤柜" summary:"读取当前用户护肤柜产品详情"`
	ProductID string `json:"product_id" in:"path" dc:"产品ID"`
}

type ProductDetailRes struct {
	*mojingin.SkincareCabinetProductModel
}

type CreateProductReq struct {
	g.Meta `path:"/mojing/skincare-cabinet/products" method:"post" tags:"Mojing护肤柜" summary:"新增护肤柜产品"`
	mojingin.SkincareCabinetProductMutationModel
}

type CreateProductRes struct {
	*mojingin.SkincareCabinetProductModel
}

type UpdateProductReq struct {
	g.Meta    `path:"/mojing/skincare-cabinet/products/{product_id}" method:"patch" tags:"Mojing护肤柜" summary:"更新护肤柜产品"`
	ProductID string `json:"product_id" in:"path" dc:"产品ID"`
	mojingin.SkincareCabinetProductMutationModel
}

type UpdateProductRes struct {
	*mojingin.SkincareCabinetProductModel
}

type ConfirmProductReq struct {
	g.Meta          `path:"/mojing/skincare-cabinet/products/{product_id}/confirm" method:"post" tags:"Mojing护肤柜" summary:"确认护肤柜产品状态"`
	ProductID       string `json:"product_id" in:"path" dc:"产品ID"`
	UsageStatus     string `json:"usageStatus" dc:"确认后的使用状态"`
	ExpectedVersion int    `json:"expectedVersion" dc:"产品版本；新版状态确认必填"`
}

type ConfirmProductRes struct {
	*mojingin.SkincareCabinetProductModel
}

type DeleteProductReq struct {
	g.Meta    `path:"/mojing/skincare-cabinet/products/{product_id}" method:"delete" tags:"Mojing护肤柜" summary:"删除护肤柜产品"`
	ProductID string `json:"product_id" in:"path" dc:"产品ID"`
}

type DeleteProductRes struct {
	Deleted bool `json:"deleted"`
}

type ListCategoriesReq struct {
	g.Meta `path:"/mojing/skincare-cabinet/categories" method:"get" tags:"Mojing护肤柜" summary:"读取护肤柜分类统计"`
}

type ListCategoriesRes struct {
	List []*mojingin.SkincareCabinetCategoryModel `json:"list"`
}

type TodayReq struct {
	DiaryID string `json:"diaryId" in:"query" dc:"指定日记方案，避免切换到另一份有效日记"`
	g.Meta  `path:"/mojing/skincare-cabinet/today" method:"get" tags:"Mojing护肤柜" summary:"读取护肤柜今日定制"`
	Date    string `json:"date" in:"query" dc:"业务日期 YYYY-MM-DD，默认上海时区今天"`
}

type TodayRes struct {
	*mojingin.SkincareCabinetTodayModel
}

type ProductCountReq struct {
	g.Meta `path:"/mojing/skincare-cabinet/products/count" method:"get" tags:"Mojing护肤柜" summary:"读取护肤柜产品总数"`
}

type ProductCountRes struct {
	Count int `json:"count"`
}

type RecognizeProductReq struct {
	g.Meta `path:"/mojing/skincare-cabinet/recognize" method:"post" tags:"Mojing护肤柜" summary:"识别产品并返回待确认资料，不入柜" mime:"multipart/form-data"`
}
type RecognizeProductRes struct {
	*mojingin.SkincareCabinetProductModel
}

type ResearchProductReq struct {
	g.Meta `path:"/mojing/skincare-cabinet/research/{taskId}/product" method:"get" tags:"Mojing护肤柜" summary:"读取本次调研任务的产品"`
	TaskID string `json:"taskId" in:"path" v:"required|max-length:255"`
}
type ResearchProductRes struct {
	*mojingin.SkincareCabinetProductModel
}
