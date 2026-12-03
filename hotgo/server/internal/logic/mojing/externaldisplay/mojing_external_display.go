package externaldisplay

import (
	"context"

	mojingauth "hotgo/internal/logic/mojing/auth"
	"hotgo/internal/model/input/mojingin"
	"hotgo/internal/model/mojingconfig"
	"hotgo/internal/service"
)

type sMojingExternalDisplay struct{}

func init() {
	service.RegisterMojingExternalDisplay(NewMojingExternalDisplay())
}

func NewMojingExternalDisplay() service.IMojingExternalDisplay {
	return &sMojingExternalDisplay{}
}

func (s *sMojingExternalDisplay) SkinDiaryByRequest(ctx context.Context, in *mojingin.SkinDiaryByRequestInp) (*mojingin.SkinDiaryModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	diary, err := NewService(depsFromConfig(ctx)).SkinDiaryByRequest(ctx, SkinDiaryByRequestRequest{
		UserID:    auth.UserID,
		TaskID:    in.TaskID,
		SessionID: in.SessionID,
		MessageID: in.MessageID,
	})
	if err != nil {
		return nil, err
	}
	return restoreStableSkinDiaryMediaURLs(ctx, auth.UserID, diary), nil
}

func (s *sMojingExternalDisplay) SkinDiaryLatest(ctx context.Context, in *mojingin.SkinDiaryLatestInp) (*mojingin.SkinDiaryModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	history, err := NewService(depsFromConfig(ctx)).SkinDiaryList(ctx, SkinDiaryListRequest{
		UserID: auth.UserID,
		Limit:  1,
		Offset: 0,
	})
	if err != nil || history == nil || len(history.List) == 0 {
		return nil, err
	}
	return restoreStableSkinDiaryMediaURLs(ctx, auth.UserID, history.List[0]), nil
}

func (s *sMojingExternalDisplay) SkinDiaryHistory(ctx context.Context, in *mojingin.SkinDiaryHistoryInp) (*mojingin.SkinDiaryHistoryModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	pageNo := in.PageNo
	if pageNo <= 0 {
		pageNo = 1
	}
	pageSize := boundedLimit(in.PageSize)
	offset := (pageNo - 1) * pageSize
	history, err := NewService(depsFromConfig(ctx)).SkinDiaryList(ctx, SkinDiaryListRequest{
		UserID: auth.UserID,
		Limit:  pageSize,
		Offset: offset,
	})
	if err != nil || history == nil {
		return history, err
	}
	for _, diary := range history.List {
		restoreStableSkinDiaryMediaURLs(ctx, auth.UserID, diary)
	}
	return history, nil
}

func (s *sMojingExternalDisplay) SkinDiaryDetail(ctx context.Context, in *mojingin.SkinDiaryDetailInp) (*mojingin.SkinDiaryModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	diary, err := NewService(depsFromConfig(ctx)).SkinDiaryDetail(ctx, SkinDiaryDetailRequest{
		UserID:    auth.UserID,
		ContentID: in.DiaryID,
	})
	if err != nil {
		return nil, err
	}
	return restoreStableSkinDiaryMediaURLs(ctx, auth.UserID, diary), nil
}

func restoreStableSkinDiaryMediaURLs(ctx context.Context, userID string, diary *mojingin.SkinDiaryModel) *mojingin.SkinDiaryModel {
	if diary == nil {
		return nil
	}
	for index, rawURL := range diary.SourceImageURLs {
		diary.SourceImageURLs[index] = restoreStableMediaURL(ctx, userID, rawURL)
	}
	return diary
}

func (s *sMojingExternalDisplay) ProcessSkinPhoto(ctx context.Context, in *mojingin.SkinPhotoProcessInp) (*mojingin.SkinPhotoProcessModel, error) {
	if _, err := mojingauth.AuthenticateBearer(ctx, in.Authorization); err != nil {
		return nil, err
	}
	return NewService(depsFromConfig(ctx)).ProcessSkinPhoto(ctx, SkinPhotoProcessRequest{
		ImageURL: in.ImageURL,
		Region:   in.Region,
	})
}

func (s *sMojingExternalDisplay) SkinAnalysisByRequest(ctx context.Context, in *mojingin.SkinAnalysisByRequestInp) (*mojingin.SkinAnalysisCardModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	return NewService(depsFromConfig(ctx)).SkinAnalysisByRequest(ctx, SkinAnalysisByRequestRequest{
		UserID:    auth.UserID,
		TaskID:    in.TaskID,
		SessionID: in.SessionID,
		MessageID: in.MessageID,
	})
}

func (s *sMojingExternalDisplay) SkinAnalysisDetail(ctx context.Context, in *mojingin.SkinAnalysisDetailInp) (*mojingin.SkinAnalysisCardModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	return NewService(depsFromConfig(ctx)).SkinAnalysisDetail(ctx, SkinAnalysisDetailRequest{
		UserID:     auth.UserID,
		AnalysisID: in.AnalysisID,
	})
}

func (s *sMojingExternalDisplay) SkinAnalysisByTask(ctx context.Context, in *mojingin.SkinAnalysisByTaskInp) (*mojingin.SkinAnalysisCardModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	return NewService(depsFromConfig(ctx)).SkinAnalysisByTask(ctx, SkinAnalysisByTaskRequest{
		UserID: auth.UserID,
		TaskID: in.TaskID,
	})
}

func (s *sMojingExternalDisplay) SkinVaultProductList(ctx context.Context, in *mojingin.SkincareCabinetProductListInp) (*mojingin.SkincareCabinetProductListModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	return NewService(depsFromConfig(ctx)).SkinVaultProductList(ctx, SkinVaultProductListRequest{
		UserID:   auth.UserID,
		Category: in.Category,
		Scope:    in.Scope,
		Limit:    in.Limit,
		Offset:   in.Offset,
	})
}

func (s *sMojingExternalDisplay) SkinVaultProductDetail(ctx context.Context, in *mojingin.SkincareCabinetProductDetailInp) (*mojingin.SkincareCabinetProductModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	return NewService(depsFromConfig(ctx)).SkinVaultProductDetail(ctx, SkinVaultProductDetailRequest{
		UserID:    auth.UserID,
		ProductID: in.ProductID,
	})
}

func (s *sMojingExternalDisplay) SkinVaultProductCreate(ctx context.Context, in *mojingin.SkincareCabinetProductCreateInp) (*mojingin.SkincareCabinetProductModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	return NewService(depsFromConfig(ctx)).SkinVaultProductCreate(ctx, SkinVaultProductCreateRequest{
		UserID:  auth.UserID,
		Product: in.Product,
	})
}

func (s *sMojingExternalDisplay) SkinVaultProductUpdate(ctx context.Context, in *mojingin.SkincareCabinetProductUpdateInp) (*mojingin.SkincareCabinetProductModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	return NewService(depsFromConfig(ctx)).SkinVaultProductUpdate(ctx, SkinVaultProductUpdateRequest{
		UserID:    auth.UserID,
		ProductID: in.ProductID,
		Product:   in.Product,
	})
}

func (s *sMojingExternalDisplay) SkinVaultProductConfirm(ctx context.Context, in *mojingin.SkincareCabinetProductConfirmInp) (*mojingin.SkincareCabinetProductModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	return NewService(depsFromConfig(ctx)).SkinVaultProductConfirm(ctx, SkinVaultProductConfirmRequest{
		UserID:          auth.UserID,
		ProductID:       in.ProductID,
		UsageStatus:     in.UsageStatus,
		ExpectedVersion: in.ExpectedVersion,
	})
}

func (s *sMojingExternalDisplay) SkinVaultProductDelete(ctx context.Context, in *mojingin.SkincareCabinetProductDeleteInp) error {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return err
	}
	return NewService(depsFromConfig(ctx)).SkinVaultProductDelete(ctx, SkinVaultProductDeleteRequest{
		UserID:    auth.UserID,
		ProductID: in.ProductID,
	})
}

func (s *sMojingExternalDisplay) SkinVaultCategories(ctx context.Context, in *mojingin.SkincareCabinetProductListInp) ([]*mojingin.SkincareCabinetCategoryModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	return NewService(depsFromConfig(ctx)).SkinVaultCategories(ctx, SkinVaultProductListRequest{
		UserID: auth.UserID,
		Limit:  in.Limit,
	})
}

func (s *sMojingExternalDisplay) SkinVaultToday(ctx context.Context, in *mojingin.SkincareCabinetProductListInp) (*mojingin.SkincareCabinetTodayModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return nil, err
	}
	return NewService(depsFromConfig(ctx)).SkinVaultToday(ctx, SkinVaultProductListRequest{
		UserID:       auth.UserID,
		Limit:        in.Limit,
		BusinessDate: in.Date,
		DiaryID:      in.DiaryID,
	})
}

func (s *sMojingExternalDisplay) SkinVaultProductCount(ctx context.Context, in *mojingin.SkincareCabinetProductListInp) (int, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, in.Authorization)
	if err != nil {
		return 0, err
	}
	return NewService(depsFromConfig(ctx)).SkinVaultProductCount(ctx, SkinVaultProductListRequest{
		UserID: auth.UserID,
		Limit:  in.Limit,
	})
}

func depsFromConfig(ctx context.Context) Dependencies {
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return Dependencies{}
	}
	external := config.ExternalServices
	return Dependencies{
		DeepResearch:  NewDeepResearchHTTPClient(external.DeepResearch.BaseURL, nil),
		SkinDiary:     NewSkinDiaryHTTPClient(external.SkinDiary.BaseURL, nil),
		SkinPhoto:     NewSkinPhotoHTTPClient(external.SkinPhotoProcessor.BaseURL, nil),
		SkinProcessor: NewSkinProcessorHTTPClient(external.SkinProcessor.BaseURL, nil),
		SkinVault:     NewSkinVaultHTTPClient(external.SkinVault.BaseURL, nil),
	}
}

func (s *sMojingExternalDisplay) SkinVaultRecognize(ctx context.Context, authorization string, image []byte) (*mojingin.SkincareCabinetProductModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, authorization)
	if err != nil {
		return nil, err
	}
	client, ok := depsFromConfig(ctx).SkinVault.(*skinVaultHTTPClient)
	if !ok {
		return nil, errExternalServiceUnavailable("产品识别服务暂不可用")
	}
	product, err := client.RecognizeProduct(ctx, auth.UserID, image)
	if err != nil {
		return nil, err
	}
	return mapSkinVaultProductModel(product), nil
}

func (s *sMojingExternalDisplay) SkinVaultResearchProduct(ctx context.Context, authorization, taskID string) (*mojingin.SkincareCabinetProductModel, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, authorization)
	if err != nil {
		return nil, err
	}
	client, ok := depsFromConfig(ctx).SkinVault.(*skinVaultHTTPClient)
	if !ok {
		return nil, errExternalServiceUnavailable("产品资料暂不可用")
	}
	product, err := client.ResearchProduct(ctx, auth.UserID, taskID)
	if err != nil {
		return nil, err
	}
	return mapSkinVaultProductModel(product), nil
}
