package service

import (
	"context"

	"hotgo/internal/model/input/mojingin"
)

type IMojingExternalDisplay interface {
	SkinVaultResearchProduct(ctx context.Context, authorization, taskID string) (*mojingin.SkincareCabinetProductModel, error)
	SkinVaultRecognize(ctx context.Context, authorization string, image []byte) (*mojingin.SkincareCabinetProductModel, error)
	SkinDiaryByRequest(ctx context.Context, in *mojingin.SkinDiaryByRequestInp) (res *mojingin.SkinDiaryModel, err error)
	SkinDiaryLatest(ctx context.Context, in *mojingin.SkinDiaryLatestInp) (res *mojingin.SkinDiaryModel, err error)
	SkinDiaryHistory(ctx context.Context, in *mojingin.SkinDiaryHistoryInp) (res *mojingin.SkinDiaryHistoryModel, err error)
	SkinDiaryDetail(ctx context.Context, in *mojingin.SkinDiaryDetailInp) (res *mojingin.SkinDiaryModel, err error)
	ProcessSkinPhoto(ctx context.Context, in *mojingin.SkinPhotoProcessInp) (res *mojingin.SkinPhotoProcessModel, err error)
	SkinAnalysisByRequest(ctx context.Context, in *mojingin.SkinAnalysisByRequestInp) (res *mojingin.SkinAnalysisCardModel, err error)
	SkinAnalysisDetail(ctx context.Context, in *mojingin.SkinAnalysisDetailInp) (res *mojingin.SkinAnalysisCardModel, err error)
	SkinAnalysisByTask(ctx context.Context, in *mojingin.SkinAnalysisByTaskInp) (res *mojingin.SkinAnalysisCardModel, err error)
	SkinVaultProductList(ctx context.Context, in *mojingin.SkincareCabinetProductListInp) (res *mojingin.SkincareCabinetProductListModel, err error)
	SkinVaultProductDetail(ctx context.Context, in *mojingin.SkincareCabinetProductDetailInp) (res *mojingin.SkincareCabinetProductModel, err error)
	SkinVaultProductCreate(ctx context.Context, in *mojingin.SkincareCabinetProductCreateInp) (res *mojingin.SkincareCabinetProductModel, err error)
	SkinVaultProductUpdate(ctx context.Context, in *mojingin.SkincareCabinetProductUpdateInp) (res *mojingin.SkincareCabinetProductModel, err error)
	SkinVaultProductConfirm(ctx context.Context, in *mojingin.SkincareCabinetProductConfirmInp) (res *mojingin.SkincareCabinetProductModel, err error)
	SkinVaultProductDelete(ctx context.Context, in *mojingin.SkincareCabinetProductDeleteInp) (err error)
	SkinVaultCategories(ctx context.Context, in *mojingin.SkincareCabinetProductListInp) (res []*mojingin.SkincareCabinetCategoryModel, err error)
	SkinVaultToday(ctx context.Context, in *mojingin.SkincareCabinetProductListInp) (res *mojingin.SkincareCabinetTodayModel, err error)
	SkinVaultProductCount(ctx context.Context, in *mojingin.SkincareCabinetProductListInp) (res int, err error)
}

var localMojingExternalDisplay IMojingExternalDisplay

func MojingExternalDisplay() IMojingExternalDisplay {
	if localMojingExternalDisplay == nil {
		panic("implement not found for interface IMojingExternalDisplay, forgot register?")
	}
	return localMojingExternalDisplay
}

func RegisterMojingExternalDisplay(i IMojingExternalDisplay) {
	localMojingExternalDisplay = i
}
