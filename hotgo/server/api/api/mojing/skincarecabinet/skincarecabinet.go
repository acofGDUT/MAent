package skincarecabinet

import (
	"context"

	"hotgo/api/api/mojing/skincarecabinet/v1"
)

type ISkincareCabinetV1 interface {
	ResearchProduct(ctx context.Context, req *v1.ResearchProductReq) (*v1.ResearchProductRes, error)
	RecognizeProduct(ctx context.Context, req *v1.RecognizeProductReq) (*v1.RecognizeProductRes, error)
	ListProducts(ctx context.Context, req *v1.ListProductsReq) (res *v1.ListProductsRes, err error)
	ProductDetail(ctx context.Context, req *v1.ProductDetailReq) (res *v1.ProductDetailRes, err error)
	CreateProduct(ctx context.Context, req *v1.CreateProductReq) (res *v1.CreateProductRes, err error)
	UpdateProduct(ctx context.Context, req *v1.UpdateProductReq) (res *v1.UpdateProductRes, err error)
	ConfirmProduct(ctx context.Context, req *v1.ConfirmProductReq) (res *v1.ConfirmProductRes, err error)
	DeleteProduct(ctx context.Context, req *v1.DeleteProductReq) (res *v1.DeleteProductRes, err error)
	ListCategories(ctx context.Context, req *v1.ListCategoriesReq) (res *v1.ListCategoriesRes, err error)
	Today(ctx context.Context, req *v1.TodayReq) (res *v1.TodayRes, err error)
	ProductCount(ctx context.Context, req *v1.ProductCountReq) (res *v1.ProductCountRes, err error)
}
