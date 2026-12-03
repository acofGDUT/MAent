package skincarecabinet

import (
	"context"
	"fmt"
	"io"
	"net/http"

	v1 "hotgo/api/api/mojing/skincarecabinet/v1"
	"hotgo/internal/model/input/mojingin"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) ListProducts(ctx context.Context, req *v1.ListProductsReq) (res *v1.ListProductsRes, err error) {
	list, err := service.MojingExternalDisplay().SkinVaultProductList(ctx, &mojingin.SkincareCabinetProductListInp{
		Authorization: authorization(ctx),
		Category:      req.Category,
		Scope:         req.Scope,
		Limit:         req.Limit,
		Offset:        req.Offset,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ListProductsRes{SkincareCabinetProductListModel: list}, nil
}

func (c *ControllerV1) ProductDetail(ctx context.Context, req *v1.ProductDetailReq) (res *v1.ProductDetailRes, err error) {
	product, err := service.MojingExternalDisplay().SkinVaultProductDetail(ctx, &mojingin.SkincareCabinetProductDetailInp{
		Authorization: authorization(ctx),
		ProductID:     req.ProductID,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ProductDetailRes{SkincareCabinetProductModel: product}, nil
}

func (c *ControllerV1) CreateProduct(ctx context.Context, req *v1.CreateProductReq) (res *v1.CreateProductRes, err error) {
	product, err := service.MojingExternalDisplay().SkinVaultProductCreate(ctx, &mojingin.SkincareCabinetProductCreateInp{
		Authorization: authorization(ctx),
		Product:       req.SkincareCabinetProductMutationModel,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateProductRes{SkincareCabinetProductModel: product}, nil
}

func (c *ControllerV1) UpdateProduct(ctx context.Context, req *v1.UpdateProductReq) (res *v1.UpdateProductRes, err error) {
	product, err := service.MojingExternalDisplay().SkinVaultProductUpdate(ctx, &mojingin.SkincareCabinetProductUpdateInp{
		Authorization: authorization(ctx),
		ProductID:     req.ProductID,
		Product:       req.SkincareCabinetProductMutationModel,
	})
	if err != nil {
		return nil, err
	}
	return &v1.UpdateProductRes{SkincareCabinetProductModel: product}, nil
}

func (c *ControllerV1) ConfirmProduct(ctx context.Context, req *v1.ConfirmProductReq) (res *v1.ConfirmProductRes, err error) {
	product, err := service.MojingExternalDisplay().SkinVaultProductConfirm(ctx, &mojingin.SkincareCabinetProductConfirmInp{
		Authorization:   authorization(ctx),
		ProductID:       req.ProductID,
		UsageStatus:     req.UsageStatus,
		ExpectedVersion: req.ExpectedVersion,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ConfirmProductRes{SkincareCabinetProductModel: product}, nil
}

func (c *ControllerV1) DeleteProduct(ctx context.Context, req *v1.DeleteProductReq) (res *v1.DeleteProductRes, err error) {
	if err := service.MojingExternalDisplay().SkinVaultProductDelete(ctx, &mojingin.SkincareCabinetProductDeleteInp{
		Authorization: authorization(ctx),
		ProductID:     req.ProductID,
	}); err != nil {
		return nil, err
	}
	return &v1.DeleteProductRes{Deleted: true}, nil
}

func (c *ControllerV1) ListCategories(ctx context.Context, req *v1.ListCategoriesReq) (res *v1.ListCategoriesRes, err error) {
	categories, err := service.MojingExternalDisplay().SkinVaultCategories(ctx, &mojingin.SkincareCabinetProductListInp{
		Authorization: authorization(ctx),
		Limit:         100,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ListCategoriesRes{List: categories}, nil
}

func (c *ControllerV1) Today(ctx context.Context, req *v1.TodayReq) (res *v1.TodayRes, err error) {
	today, err := service.MojingExternalDisplay().SkinVaultToday(ctx, &mojingin.SkincareCabinetProductListInp{
		Authorization: authorization(ctx),
		Limit:         20,
		Date:          req.Date,
		DiaryID:       req.DiaryID,
	})
	if err != nil {
		return nil, err
	}
	return &v1.TodayRes{SkincareCabinetTodayModel: today}, nil
}

func (c *ControllerV1) ProductCount(ctx context.Context, req *v1.ProductCountReq) (res *v1.ProductCountRes, err error) {
	count, err := service.MojingExternalDisplay().SkinVaultProductCount(ctx, &mojingin.SkincareCabinetProductListInp{
		Authorization: authorization(ctx),
		Limit:         100,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ProductCountRes{Count: count}, nil
}

func authorization(ctx context.Context) string {
	if r := g.RequestFromCtx(ctx); r != nil {
		return r.Header.Get("Authorization")
	}
	return ""
}

func (c *ControllerV1) RecognizeProduct(ctx context.Context, req *v1.RecognizeProductReq) (*v1.RecognizeProductRes, error) {
	request := g.RequestFromCtx(ctx)
	request.Body = http.MaxBytesReader(request.Response.Writer, request.Body, 9*1024*1024)
	file := request.GetUploadFile("file")
	if file == nil || file.Size > 8*1024*1024 {
		return nil, fmt.Errorf("请上传不超过 8MB 的产品图片")
	}
	reader, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	image, err := io.ReadAll(io.LimitReader(reader, 8*1024*1024+1))
	if err != nil {
		return nil, err
	}
	if len(image) > 8*1024*1024 {
		return nil, fmt.Errorf("图片超过 8MB，请压缩后重试")
	}
	mime := http.DetectContentType(image)
	if mime != "image/jpeg" && mime != "image/png" && mime != "image/webp" {
		return nil, fmt.Errorf("请选择 JPG、PNG 或 WebP 图片")
	}
	product, err := service.MojingExternalDisplay().SkinVaultRecognize(ctx, authorization(ctx), image)
	if err != nil {
		return nil, err
	}
	return &v1.RecognizeProductRes{SkincareCabinetProductModel: product}, nil
}

func (c *ControllerV1) ResearchProduct(ctx context.Context, req *v1.ResearchProductReq) (*v1.ResearchProductRes, error) {
	product, err := service.MojingExternalDisplay().SkinVaultResearchProduct(ctx, authorization(ctx), req.TaskID)
	if err != nil {
		return nil, err
	}
	return &v1.ResearchProductRes{SkincareCabinetProductModel: product}, nil
}
