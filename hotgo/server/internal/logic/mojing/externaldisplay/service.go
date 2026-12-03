package externaldisplay

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"time"

	"hotgo/internal/model/input/mojingin"
)

type Dependencies struct {
	DeepResearch  DeepResearchClient
	SkinDiary     SkinDiaryClient
	SkinPhoto     SkinPhotoClient
	SkinProcessor SkinProcessorClient
	SkinVault     SkinVaultClient
}

type Service struct {
	deepResearch  DeepResearchClient
	skinDiary     SkinDiaryClient
	skinPhoto     SkinPhotoClient
	skinProcessor SkinProcessorClient
	skinVault     SkinVaultClient
}

type DeepReportDetailRequest struct {
	UserID   string
	ReportID string
}

type DeepReportListRequest struct {
	UserID string
	Limit  int
	Offset int
}

type SkinDiaryByRequestRequest struct {
	UserID    string
	TaskID    string
	SessionID string
	MessageID string
}

type SkinDiaryListRequest struct {
	UserID string
	Limit  int
	Offset int
}

type SkinDiaryDetailRequest struct {
	UserID    string
	ContentID string
}

type SkinPhotoProcessRequest struct {
	ImageURL string
	Region   string
}

type SkinAnalysisByRequestRequest struct {
	UserID    string
	TaskID    string
	SessionID string
	MessageID string
}

type SkinAnalysisDetailRequest struct {
	UserID     string
	AnalysisID string
}

type SkinAnalysisByTaskRequest struct {
	UserID string
	TaskID string
}

type SkinVaultProductListRequest struct {
	DiaryID      string
	UserID       string
	Category     string
	Scope        string
	Limit        int
	Offset       int
	BusinessDate string
}

type SkinVaultProductDetailRequest struct {
	UserID    string
	ProductID string
}

type SkinVaultProductCreateRequest struct {
	UserID  string
	Product mojingin.SkincareCabinetProductMutationModel
}

type SkinVaultProductUpdateRequest struct {
	UserID    string
	ProductID string
	Product   mojingin.SkincareCabinetProductMutationModel
}

type SkinVaultProductConfirmRequest struct {
	UserID          string
	ProductID       string
	UsageStatus     string
	ExpectedVersion int
}

type SkinVaultProductDeleteRequest struct {
	UserID    string
	ProductID string
}

func NewService(deps Dependencies) *Service {
	return &Service{
		deepResearch:  deps.DeepResearch,
		skinDiary:     deps.SkinDiary,
		skinPhoto:     deps.SkinPhoto,
		skinProcessor: deps.SkinProcessor,
		skinVault:     deps.SkinVault,
	}
}

func (s *Service) DeepReportList(ctx context.Context, req DeepReportListRequest) (*mojingin.DeepReportListModel, error) {
	if s.deepResearch == nil {
		return nil, errExternalServiceUnavailable("DEEP_RESEARCH_CLIENT_NOT_CONFIGURED")
	}
	limit := boundedLimit(req.Limit)
	offset := boundedOffset(req.Offset)
	list, err := s.deepResearch.ListReports(ctx, DeepResearchListReportsRequest{
		UserID: strings.TrimSpace(req.UserID),
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	reports := make([]*mojingin.DeepReportSimpleModel, 0, len(list.Reports))
	for _, report := range list.Reports {
		reports = append(reports, &mojingin.DeepReportSimpleModel{
			ReportID:     report.ReportID,
			Summary:      report.Summary,
			ReadStatus:   report.ReadStatus,
			CreateTime:   report.CreateTime,
			OverallScore: report.OverallScore,
			SignalNames:  report.SignalNames,
			SkinImageURL: report.SkinImageURL,
		})
	}
	return &mojingin.DeepReportListModel{
		Reports: reports,
		Limit:   limit,
		Offset:  offset,
		Total:   list.Total,
	}, nil
}

func (s *Service) DeepReportDetail(ctx context.Context, req DeepReportDetailRequest) (*mojingin.DeepReportDetailModel, error) {
	reportID := strings.TrimSpace(req.ReportID)
	if reportID == "" {
		return nil, errInvalidRequest("DEEP_REPORT_ID_REQUIRED")
	}
	if s.deepResearch == nil {
		return nil, errExternalServiceUnavailable("DEEP_RESEARCH_CLIENT_NOT_CONFIGURED")
	}
	report, err := s.deepResearch.GetReport(ctx, DeepResearchReportRequest{
		UserID:   strings.TrimSpace(req.UserID),
		ReportID: reportID,
	})
	if err != nil {
		return nil, err
	}
	markdownBody, references := projectDeepReportOverview(report.Content)
	skinAnalysisPageData := s.deepReportSkinAnalysisPageData(ctx, strings.TrimSpace(req.UserID), report)
	pageData := projectDeepReportPageDataWithFallback(
		report,
		strings.TrimSpace(markdownBody) != "",
		skinAnalysisPageData,
	)
	return &mojingin.DeepReportDetailModel{
		ReportID:     report.ReportID,
		Summary:      report.Summary,
		Content:      report.Content,
		ReadStatus:   report.ReadStatus,
		CreateTime:   report.CreateTime,
		HasOverview:  strings.TrimSpace(markdownBody) != "",
		MarkdownBody: markdownBody,
		References:   references,
		PageData:     pageData,
	}, nil
}

func projectDeepReportPageData(report *DeepResearchReport, hasMarkdownOverview bool) map[string]interface{} {
	return projectDeepReportPageDataWithFallback(report, hasMarkdownOverview, nil)
}

func (s *Service) deepReportSkinAnalysisPageData(
	ctx context.Context,
	userID string,
	report *DeepResearchReport,
) map[string]interface{} {
	if s.skinProcessor == nil || report == nil {
		return nil
	}
	taskID := firstString(report.Track, "image_analysis_task_id", "imageAnalysisTaskId")
	if taskID == "" || userID == "" {
		return nil
	}
	content, err := s.skinProcessor.GetByTask(ctx, SkinProcessorServiceContentByTaskRequest{
		UserID: userID,
		TaskID: taskID,
	})
	if err != nil || content == nil {
		return nil
	}
	return map[string]interface{}{
		"overview": firstMap(content.ContentJSON, "overview", "overview_json", "overviewJson"),
		"decode":   firstMap(content.ContentJSON, "decode", "decode_json", "decodeJson"),
		"secret":   firstMap(content.ContentJSON, "secret", "secret_json", "secretJson"),
		"track":    firstMap(content.ContentJSON, "track", "track_json", "trackJson"),
	}
}

func projectDeepReportPageDataWithFallback(
	report *DeepResearchReport,
	hasMarkdownOverview bool,
	fallbackPageData map[string]interface{},
) map[string]interface{} {
	overview := mergeDeepReportMaps(report.Overview, firstMap(fallbackPageData, "overview"))
	decode := mergeDeepReportDecode(report.Decode, firstMap(fallbackPageData, "decode"))
	secret := copyInterfaceMap(report.Secret)
	track := copyInterfaceMap(report.Track)
	if len(secret) == 0 {
		secret = copyInterfaceMap(firstMap(fallbackPageData, "secret"))
	}
	if len(track) == 0 {
		track = copyInterfaceMap(firstMap(fallbackPageData, "track"))
	}
	// 历史任务在找不到 SkinProcessor 页面投影时会留下空 overview，
	// 但 decode/secret 已经生成。用已有信号构造最小可展示概览，
	// 避免把有结果的报告渲染成全是横杠的空白页。
	signals := firstArray(decode, "signals")
	if len(overview) == 0 && len(signals) > 0 {
		names := deepReportSignalNames(signals)
		overview["introText"] = "本次深层分析已完成，五维概览指标暂未完整生成，可先查看“深层破译”和“魔法秘典”。"
		overview["signal"] = map[string]interface{}{
			"count":  len(signals),
			"tags":   names,
			"footer": "本次共识别出" + strconv.Itoa(len(signals)) + "个重点肌肤信号，可前往深层破译查看完整分析。",
		}
	}
	overview["radarDimensions"] = normalizeDeepReportRadarDimensions(
		firstArray(overview, "radarDimensions", "radar_dimensions"),
	)
	if _, exists := overview["hasDeepOverview"]; !exists {
		overview["hasDeepOverview"] = hasMarkdownOverview
	}

	return map[string]interface{}{
		"overview": overview,
		"decode":   decode,
		"secret":   secret,
		"track":    track,
	}
}

func mergeDeepReportMaps(primary, fallback map[string]interface{}) map[string]interface{} {
	result := copyInterfaceMap(primary)
	for key, value := range fallback {
		if deepReportValueEmpty(result[key]) {
			result[key] = value
		}
	}
	return result
}

func mergeDeepReportDecode(primary, fallback map[string]interface{}) map[string]interface{} {
	result := mergeDeepReportMaps(primary, fallback)
	primarySignals := firstArray(primary, "signals")
	fallbackSignals := firstArray(fallback, "signals")
	if len(primarySignals) == 0 {
		primarySignals = fallbackSignals
		fallbackSignals = nil
	}

	fallbackByName := make(map[string]map[string]interface{}, len(fallbackSignals))
	for _, item := range fallbackSignals {
		record, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if key := deepReportSignalNameKey(record); key != "" {
			fallbackByName[key] = record
		}
	}

	mergedSignals := make([]interface{}, 0, len(primarySignals))
	for _, item := range primarySignals {
		record, ok := item.(map[string]interface{})
		if !ok {
			mergedSignals = append(mergedSignals, item)
			continue
		}
		merged := copyInterfaceMap(record)
		if fallbackRecord := matchingDeepReportSignal(merged, fallbackByName); fallbackRecord != nil {
			merged = mergeDeepReportMaps(merged, fallbackRecord)
		}
		name := firstString(merged, "name", "label", "signalCode", "signal_code")
		merged["type"] = normalizeDeepReportSignalType(firstString(merged, "type", "category"), name)
		mergedSignals = append(mergedSignals, merged)
	}
	result["signals"] = mergedSignals
	return result
}

func matchingDeepReportSignal(
	signal map[string]interface{},
	fallbackByName map[string]map[string]interface{},
) map[string]interface{} {
	key := deepReportSignalNameKey(signal)
	if record := fallbackByName[key]; record != nil {
		return record
	}
	for fallbackKey, record := range fallbackByName {
		if key != "" && fallbackKey != "" && (strings.Contains(key, fallbackKey) || strings.Contains(fallbackKey, key)) {
			return record
		}
	}
	return nil
}

func deepReportSignalNameKey(signal map[string]interface{}) string {
	name := strings.ToLower(firstString(signal, "name", "label", "signalCode", "signal_code"))
	replacer := strings.NewReplacer(
		"轻度", "", "中度", "", "重度", "", "严重", "",
		"（", "", "）", "", "(", "", ")", "", "【", "", "】", "",
		" ", "", "\t", "", "-", "", "_", "",
	)
	return replacer.Replace(name)
}

func normalizeDeepReportSignalType(value, name string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "structural", "structure", "texture", "textural":
		return "structural"
	case "inflammatory", "inflammation", "vascular":
		return "inflammatory"
	case "pigment", "pigmentation", "pigmented":
		return "pigment"
	case "other":
		return "other"
	}
	for _, keyword := range []string{"黑头", "毛孔", "闭口", "粉刺", "皱纹", "细纹", "粗糙", "痘坑"} {
		if strings.Contains(name, keyword) {
			return "structural"
		}
	}
	for _, keyword := range []string{"痘痘", "痤疮", "丘疹", "泛红", "红血丝", "敏感", "红肿", "炎症"} {
		if strings.Contains(name, keyword) {
			return "inflammatory"
		}
	}
	for _, keyword := range []string{"色斑", "雀斑", "黄褐斑", "色沉", "暗沉", "痘印", "晒斑", "黑变"} {
		if strings.Contains(name, keyword) {
			return "pigment"
		}
	}
	return "other"
}

var deepReportScoreRangePattern = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*[-~～至]\s*(\d+(?:\.\d+)?)\s*分`)
var deepReportScorePattern = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*分`)
var deepReportLevelPattern = regexp.MustCompile(`([1-9])\s*级`)

func normalizeDeepReportRadarDimensions(items []interface{}) []interface{} {
	normalized := make([]interface{}, 0, len(items))
	for _, item := range items {
		record, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		dimension := copyInterfaceMap(record)
		score := firstInt(dimension, "score")
		level := firstString(dimension, "level")
		if score <= 0 {
			score = deepReportScoreFromLevel(level)
		}
		status := firstString(dimension, "status")
		if status == "" {
			status = deepReportStatusFromLevel(level, score)
		}
		if score > 0 {
			dimension["score"] = score
		}
		if status != "" {
			dimension["status"] = status
		}
		if firstString(dimension, "statusType", "status_type") == "" {
			dimension["statusType"] = deepReportStatusType(status)
		}
		normalized = append(normalized, dimension)
	}
	return normalized
}

func deepReportScoreFromLevel(level string) int {
	if score, err := strconv.ParseFloat(strings.TrimSpace(level), 64); err == nil {
		return int(score)
	}
	if matches := deepReportScoreRangePattern.FindStringSubmatch(level); len(matches) == 3 {
		lower, _ := strconv.ParseFloat(matches[1], 64)
		upper, _ := strconv.ParseFloat(matches[2], 64)
		return int((lower + upper) / 2)
	}
	if matches := deepReportScorePattern.FindStringSubmatch(level); len(matches) == 2 {
		score, _ := strconv.ParseFloat(matches[1], 64)
		return int(score)
	}
	if matches := deepReportLevelPattern.FindStringSubmatch(level); len(matches) == 2 {
		levelNumber, _ := strconv.Atoi(matches[1])
		scores := map[int]int{1: 95, 2: 85, 3: 70, 4: 50, 5: 25}
		if score := scores[levelNumber]; score > 0 {
			return score
		}
	}
	switch {
	case strings.Contains(level, "超棒"), strings.Contains(level, "优秀"), strings.Contains(level, "低风险"):
		return 90
	case strings.Contains(level, "稳定"), strings.Contains(level, "良好"), strings.Contains(level, "中风险"):
		return 65
	case strings.Contains(level, "需留意"), strings.Contains(level, "轻度风险"):
		return 40
	case strings.Contains(level, "待提升"), strings.Contains(level, "高风险"):
		return 20
	default:
		return 0
	}
}

func deepReportStatusFromLevel(level string, score int) string {
	for _, status := range []string{"超棒", "稳定", "需留意", "待提升"} {
		if strings.Contains(level, status) {
			return status
		}
	}
	if score >= 75 {
		return "超棒"
	}
	if score >= 50 {
		return "稳定"
	}
	if score >= 25 {
		return "需留意"
	}
	if score > 0 {
		return "待提升"
	}
	return ""
}

func deepReportStatusType(status string) string {
	switch status {
	case "超棒":
		return "excellent"
	case "稳定":
		return "stable"
	case "需留意":
		return "attention"
	case "待提升":
		return "improve"
	default:
		return ""
	}
}

func deepReportValueEmpty(value interface{}) bool {
	switch typed := value.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(typed) == ""
	case []interface{}:
		return len(typed) == 0
	case map[string]interface{}:
		return len(typed) == 0
	default:
		return false
	}
}

func deepReportSignalNames(signals []interface{}) []string {
	names := make([]string, 0, len(signals))
	for _, item := range signals {
		switch value := item.(type) {
		case map[string]interface{}:
			if name := firstString(value, "name", "label"); name != "" {
				names = append(names, name)
			}
		case string:
			if name := strings.TrimSpace(value); name != "" {
				names = append(names, name)
			}
		}
	}
	return names
}

func copyInterfaceMap(source map[string]interface{}) map[string]interface{} {
	target := make(map[string]interface{}, len(source))
	for key, value := range source {
		target[key] = value
	}
	return target
}

var deepReportReferenceDefinition = regexp.MustCompile(`(?m)^\[\^(\d+)\]:\s*(.*?)\s*\|\s*(https?://\S+)\s*$`)
var deepReportReferenceMarker = regexp.MustCompile(`\[\^(\d+)\]`)

func projectDeepReportOverview(markdown string) (string, []*mojingin.DeepReportReferenceModel) {
	references := make([]*mojingin.DeepReportReferenceModel, 0)
	for _, match := range deepReportReferenceDefinition.FindAllStringSubmatch(markdown, -1) {
		index, err := strconv.Atoi(match[1])
		if err != nil {
			continue
		}
		references = append(references, &mojingin.DeepReportReferenceModel{
			Index: index,
			Title: strings.TrimSpace(match[2]),
			URL:   strings.TrimSpace(match[3]),
		})
	}
	body := deepReportReferenceDefinition.ReplaceAllString(markdown, "")
	body = deepReportReferenceMarker.ReplaceAllString(body, "[[$1]](#ref-$1)")
	return strings.TrimSpace(body), references
}

func (s *Service) SkinDiaryByRequest(ctx context.Context, req SkinDiaryByRequestRequest) (*mojingin.SkinDiaryModel, error) {
	if s.skinDiary == nil {
		return nil, errExternalServiceUnavailable("SKIN_DIARY_CLIENT_NOT_CONFIGURED")
	}
	content, err := s.skinDiary.GetByRequest(ctx, SkinDiaryServiceContentsRequest{
		UserID:    strings.TrimSpace(req.UserID),
		TaskID:    strings.TrimSpace(req.TaskID),
		SessionID: strings.TrimSpace(req.SessionID),
		MessageID: strings.TrimSpace(req.MessageID),
	})
	if err != nil {
		return nil, err
	}
	return skinDiaryModelFromContent(content), nil
}

func (s *Service) SkinDiaryList(ctx context.Context, req SkinDiaryListRequest) (*mojingin.SkinDiaryHistoryModel, error) {
	if s.skinDiary == nil {
		return nil, errExternalServiceUnavailable("SKIN_DIARY_CLIENT_NOT_CONFIGURED")
	}
	list, err := s.skinDiary.List(ctx, SkinDiaryServiceContentsListRequest{
		UserID: strings.TrimSpace(req.UserID),
		Limit:  boundedLimit(req.Limit),
		Offset: boundedOffset(req.Offset),
	})
	if err != nil {
		return nil, err
	}
	items := make([]*mojingin.SkinDiaryModel, 0, len(list.Contents))
	for _, content := range list.Contents {
		if model := skinDiaryModelFromContent(content); model != nil {
			items = append(items, model)
		}
	}
	return &mojingin.SkinDiaryHistoryModel{List: items, Total: list.Total}, nil
}

func (s *Service) SkinDiaryDetail(ctx context.Context, req SkinDiaryDetailRequest) (*mojingin.SkinDiaryModel, error) {
	contentID := strings.TrimSpace(req.ContentID)
	if contentID == "" {
		return nil, errInvalidRequest("SKIN_DIARY_CONTENT_ID_REQUIRED")
	}
	if s.skinDiary == nil {
		return nil, errExternalServiceUnavailable("SKIN_DIARY_CLIENT_NOT_CONFIGURED")
	}
	content, err := s.skinDiary.GetByID(ctx, SkinDiaryServiceContentDetailRequest{
		UserID:    strings.TrimSpace(req.UserID),
		ContentID: contentID,
	})
	if err != nil {
		return nil, err
	}
	return skinDiaryModelFromContent(content), nil
}

func (s *Service) ProcessSkinPhoto(ctx context.Context, req SkinPhotoProcessRequest) (*mojingin.SkinPhotoProcessModel, error) {
	if s.skinPhoto == nil {
		return nil, errExternalServiceUnavailable("SKIN_PHOTO_CLIENT_NOT_CONFIGURED")
	}
	result, err := s.skinPhoto.Process(ctx, SkinPhotoProcessServiceRequest{
		ImageURL: strings.TrimSpace(req.ImageURL),
		Region:   strings.TrimSpace(req.Region),
	})
	if err != nil {
		return nil, err
	}
	return &mojingin.SkinPhotoProcessModel{
		ImageURL: result.URL,
		Region:   result.Region,
		Size:     result.Size,
		Width:    result.Width,
		Height:   result.Height,
	}, nil
}

func (s *Service) SkinAnalysisByRequest(ctx context.Context, req SkinAnalysisByRequestRequest) (*mojingin.SkinAnalysisCardModel, error) {
	if s.skinProcessor == nil {
		return nil, errExternalServiceUnavailable("SKIN_PROCESSOR_CLIENT_NOT_CONFIGURED")
	}
	content, err := s.skinProcessor.GetByRequest(ctx, SkinProcessorServiceContentsRequest{
		UserID:    strings.TrimSpace(req.UserID),
		TaskID:    strings.TrimSpace(req.TaskID),
		SessionID: strings.TrimSpace(req.SessionID),
		MessageID: strings.TrimSpace(req.MessageID),
	})
	if err != nil {
		return nil, err
	}
	return skinAnalysisCardFromContent(content), nil
}

func (s *Service) SkinAnalysisDetail(ctx context.Context, req SkinAnalysisDetailRequest) (*mojingin.SkinAnalysisCardModel, error) {
	analysisID := strings.TrimSpace(req.AnalysisID)
	if analysisID == "" {
		return nil, errInvalidRequest("SKIN_ANALYSIS_ID_REQUIRED")
	}
	if s.skinProcessor == nil {
		return nil, errExternalServiceUnavailable("SKIN_PROCESSOR_CLIENT_NOT_CONFIGURED")
	}
	content, err := s.skinProcessor.GetByID(ctx, SkinProcessorServiceContentDetailRequest{
		UserID:    strings.TrimSpace(req.UserID),
		ContentID: analysisID,
	})
	if err != nil {
		return nil, err
	}
	return skinAnalysisCardFromContent(content), nil
}

func (s *Service) SkinAnalysisByTask(ctx context.Context, req SkinAnalysisByTaskRequest) (*mojingin.SkinAnalysisCardModel, error) {
	taskID := strings.TrimSpace(req.TaskID)
	if taskID == "" {
		return nil, errInvalidRequest("SKIN_ANALYSIS_TASK_ID_REQUIRED")
	}
	if s.skinProcessor == nil {
		return nil, errExternalServiceUnavailable("SKIN_PROCESSOR_CLIENT_NOT_CONFIGURED")
	}
	content, err := s.skinProcessor.GetByTask(ctx, SkinProcessorServiceContentByTaskRequest{
		UserID: strings.TrimSpace(req.UserID),
		TaskID: taskID,
	})
	if err != nil {
		return nil, err
	}
	return skinAnalysisCardFromContent(content), nil
}

func (s *Service) SkinVaultProductList(ctx context.Context, req SkinVaultProductListRequest) (*mojingin.SkincareCabinetProductListModel, error) {
	if s.skinVault == nil {
		return nil, errExternalServiceUnavailable("SKIN_VAULT_CLIENT_NOT_CONFIGURED")
	}
	products, err := s.skinVault.ListProducts(ctx, SkinVaultListProductsRequest{
		UserID:   strings.TrimSpace(req.UserID),
		Category: strings.TrimSpace(req.Category),
		Scope:    strings.TrimSpace(req.Scope),
		Limit:    boundedLimit(req.Limit),
		Offset:   boundedOffset(req.Offset),
	})
	if err != nil {
		return nil, err
	}
	list := make([]*mojingin.SkincareCabinetProductModel, 0, len(products.Products))
	for _, product := range products.Products {
		list = append(list, mapSkinVaultProductModel(product))
	}
	return &mojingin.SkincareCabinetProductListModel{
		List:  list,
		Total: products.Total,
	}, nil
}

func (s *Service) SkinVaultProductDetail(ctx context.Context, req SkinVaultProductDetailRequest) (*mojingin.SkincareCabinetProductModel, error) {
	productID := strings.TrimSpace(req.ProductID)
	if productID == "" {
		return nil, errInvalidRequest("SKIN_VAULT_PRODUCT_ID_REQUIRED")
	}
	if s.skinVault == nil {
		return nil, errExternalServiceUnavailable("SKIN_VAULT_CLIENT_NOT_CONFIGURED")
	}
	product, err := s.skinVault.GetProduct(ctx, SkinVaultProductDetailRequest{
		UserID:    strings.TrimSpace(req.UserID),
		ProductID: productID,
	})
	if err != nil {
		return nil, err
	}
	return mapSkinVaultProductModel(product), nil
}

func (s *Service) SkinVaultProductCreate(ctx context.Context, req SkinVaultProductCreateRequest) (*mojingin.SkincareCabinetProductModel, error) {
	if s.skinVault == nil {
		return nil, errExternalServiceUnavailable("SKIN_VAULT_CLIENT_NOT_CONFIGURED")
	}
	product, err := s.skinVault.CreateProduct(ctx, SkinVaultProductCreateRequest{
		UserID:  strings.TrimSpace(req.UserID),
		Product: req.Product,
	})
	if err != nil {
		return nil, err
	}
	return mapSkinVaultProductModel(product), nil
}

func (s *Service) SkinVaultProductUpdate(ctx context.Context, req SkinVaultProductUpdateRequest) (*mojingin.SkincareCabinetProductModel, error) {
	productID := strings.TrimSpace(req.ProductID)
	if productID == "" {
		return nil, errInvalidRequest("SKIN_VAULT_PRODUCT_ID_REQUIRED")
	}
	if s.skinVault == nil {
		return nil, errExternalServiceUnavailable("SKIN_VAULT_CLIENT_NOT_CONFIGURED")
	}
	product, err := s.skinVault.UpdateProduct(ctx, SkinVaultProductUpdateRequest{
		UserID:    strings.TrimSpace(req.UserID),
		ProductID: productID,
		Product:   req.Product,
	})
	if err != nil {
		return nil, err
	}
	return mapSkinVaultProductModel(product), nil
}

func (s *Service) SkinVaultProductConfirm(ctx context.Context, req SkinVaultProductConfirmRequest) (*mojingin.SkincareCabinetProductModel, error) {
	productID := strings.TrimSpace(req.ProductID)
	if productID == "" {
		return nil, errInvalidRequest("SKIN_VAULT_PRODUCT_ID_REQUIRED")
	}
	if s.skinVault == nil {
		return nil, errExternalServiceUnavailable("SKIN_VAULT_CLIENT_NOT_CONFIGURED")
	}
	product, err := s.skinVault.ConfirmProduct(ctx, SkinVaultProductConfirmRequest{
		UserID:          strings.TrimSpace(req.UserID),
		ProductID:       productID,
		UsageStatus:     strings.TrimSpace(req.UsageStatus),
		ExpectedVersion: req.ExpectedVersion,
	})
	if err != nil {
		return nil, err
	}
	return mapSkinVaultProductModel(product), nil
}

func (s *Service) SkinVaultProductDelete(ctx context.Context, req SkinVaultProductDeleteRequest) error {
	productID := strings.TrimSpace(req.ProductID)
	if productID == "" {
		return errInvalidRequest("SKIN_VAULT_PRODUCT_ID_REQUIRED")
	}
	if s.skinVault == nil {
		return errExternalServiceUnavailable("SKIN_VAULT_CLIENT_NOT_CONFIGURED")
	}
	return s.skinVault.DeleteProduct(ctx, SkinVaultProductDeleteRequest{
		UserID:    strings.TrimSpace(req.UserID),
		ProductID: productID,
	})
}

func (s *Service) SkinVaultCategories(ctx context.Context, req SkinVaultProductListRequest) ([]*mojingin.SkincareCabinetCategoryModel, error) {
	counts := map[string]int{}
	for offset := 0; ; {
		list, err := s.SkinVaultProductList(ctx, SkinVaultProductListRequest{UserID: strings.TrimSpace(req.UserID), Limit: 100, Offset: offset})
		if err != nil {
			return nil, err
		}
		for _, product := range list.List {
			category := strings.TrimSpace(product.Category)
			if category == "" {
				category = "其他"
			}
			counts[category]++
		}
		offset += len(list.List)
		if offset >= list.Total || len(list.List) == 0 {
			break
		}
	}
	categories := make([]*mojingin.SkincareCabinetCategoryModel, 0, len(counts))
	for category, count := range counts {
		categories = append(categories, &mojingin.SkincareCabinetCategoryModel{Category: category, Count: count})
	}
	return categories, nil
}

func (s *Service) SkinVaultToday(ctx context.Context, req SkinVaultProductListRequest) (*mojingin.SkincareCabinetTodayModel, error) {
	if s.skinDiary == nil {
		return nil, errExternalServiceUnavailable("SKIN_DIARY_CLIENT_NOT_CONFIGURED")
	}
	businessDate := strings.TrimSpace(req.BusinessDate)
	if businessDate == "" {
		location, _ := time.LoadLocation("Asia/Shanghai")
		businessDate = time.Now().In(location).Format("2006-01-02")
	}
	var planResponse *SkinDiaryCarePlanResponse
	var err error
	if strings.TrimSpace(req.DiaryID) != "" {
		planResponse, err = s.skinDiary.GetCarePlanByDiary(ctx, strings.TrimSpace(req.UserID), strings.TrimSpace(req.DiaryID))
	} else {
		planResponse, err = s.skinDiary.GetActiveCarePlan(ctx, strings.TrimSpace(req.UserID), businessDate)
	}
	if err != nil {
		return nil, err
	}
	if planResponse == nil || len(planResponse.Plan) == 0 {
		return &mojingin.SkincareCabinetTodayModel{
			BusinessDate: businessDate,
			Timezone:     "Asia/Shanghai",
			PlanStatus:   "no_plan",
			Morning:      []*mojingin.SkincareCabinetTodayItemModel{},
			Evening:      []*mojingin.SkincareCabinetTodayItemModel{},
			Generation:   planResponseGeneration(planResponse),
		}, nil
	}
	productIDs := carePlanProductIDs(planResponse.Plan)
	products := map[string]*SkinVaultProduct{}
	warnings := make([]map[string]interface{}, 0)
	productLookupFailed := false
	if len(productIDs) > 0 {
		if s.skinVault == nil {
			productLookupFailed = true
		} else {
			products, _, err = s.skinVault.BatchGetProducts(ctx, SkinVaultBatchGetProductsRequest{
				UserID: strings.TrimSpace(req.UserID), ProductIDs: productIDs,
			})
			if err != nil {
				productLookupFailed = true
				products = map[string]*SkinVaultProduct{}
			}
		}
	}
	if productLookupFailed {
		warnings = append(warnings, map[string]interface{}{"code": "CABINET_UNAVAILABLE", "retryable": true})
	}
	morning, morningReview, morningPlacement := projectCarePlanSteps(firstArray(planResponse.Plan, "morning_steps", "morningSteps"), products, businessDate, productLookupFailed)
	evening, eveningReview, eveningPlacement := projectCarePlanSteps(firstArray(planResponse.Plan, "evening_steps", "eveningSteps"), products, businessDate, productLookupFailed)
	planStatus := "ready"
	if planResponse.LinkStatus == "legacy_unlinked" {
		planStatus = "legacy_unlinked"
	}
	return &mojingin.SkincareCabinetTodayModel{
		BusinessDate:   firstNonEmpty(firstString(planResponse.Plan, "business_date", "businessDate"), businessDate),
		Timezone:       firstNonEmpty(firstString(planResponse.Plan, "timezone"), "Asia/Shanghai"),
		PlanStatus:     planStatus,
		DiaryID:        firstString(planResponse.Plan, "diary_id", "diaryId", "content_id", "contentId"),
		PlanVersion:    firstInt(planResponse.Plan, "plan_version", "planVersion"),
		Morning:        morning,
		Evening:        evening,
		HasPlacement:   morningPlacement || eveningPlacement,
		RequiresReview: morningReview || eveningReview,
		Generation:     planResponseGeneration(planResponse),
		Warnings:       warnings,
	}, nil
}

func planResponseGeneration(response *SkinDiaryCarePlanResponse) map[string]interface{} {
	if response == nil || response.Generation == nil {
		return map[string]interface{}{"status": "idle", "taskId": nil, "errorCode": nil, "retryable": false}
	}
	return map[string]interface{}{
		"status":    firstNonEmpty(firstString(response.Generation, "status"), "idle"),
		"taskId":    nullableString(response.Generation, "task_id", "taskId"),
		"errorCode": nullableString(response.Generation, "error_code", "errorCode"),
		"retryable": firstBool(response.Generation, "retryable"),
	}
}

func nullableString(value map[string]interface{}, keys ...string) interface{} {
	for _, key := range keys {
		if raw, exists := value[key]; exists {
			if raw == nil {
				return nil
			}
			if text := strings.TrimSpace(firstString(value, key)); text != "" {
				return text
			}
			return nil
		}
	}
	return nil
}

func carePlanProductIDs(plan map[string]interface{}) []string {
	seen := map[string]bool{}
	ids := make([]string, 0)
	for _, key := range []string{"morning_steps", "evening_steps", "morningSteps", "eveningSteps"} {
		for _, raw := range firstArray(plan, key) {
			step, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			id := firstString(step, "cabinet_product_id", "cabinetProductId")
			if id != "" && !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	return ids
}

func projectCarePlanSteps(rawSteps []interface{}, products map[string]*SkinVaultProduct, businessDate string, lookupFailed bool) ([]*mojingin.SkincareCabinetTodayItemModel, bool, bool) {
	items := make([]*mojingin.SkincareCabinetTodayItemModel, 0, len(rawSteps))
	requiresReview := false
	hasPlacement := false
	for index, raw := range rawSteps {
		step, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		productID := firstString(step, "cabinet_product_id", "cabinetProductId")
		generatedVersion := firstInt(step, "product_version_at_generation", "productVersionAtGeneration")
		availability := "general_step"
		changeStatus := "unchanged"
		var productModel *mojingin.SkincareCabinetProductModel
		if productID != "" {
			product := products[productID]
			if lookupFailed {
				availability, changeStatus = "unknown", "unknown"
			} else if product == nil {
				availability = "missing"
			} else {
				productModel = mapSkinVaultProductModel(product)
				availability = productAvailability(product, businessDate)
				if generatedVersion > 0 && product.Version != generatedVersion {
					changeStatus = "changed"
				}
			}
			if availability == "available" {
				hasPlacement = true
			} else {
				requiresReview = true
			}
		}
		items = append(items, &mojingin.SkincareCabinetTodayItemModel{
			StepID:    firstNonEmpty(firstString(step, "step_id", "stepId"), "step-"+strconv.Itoa(index+1)),
			StepOrder: firstInt(step, "order", "step_order", "stepOrder"),
			StepTitle: firstString(step, "title", "step_title", "stepTitle"),
			Usage:     firstString(step, "usage"), Effect: firstString(step, "effect"),
			FocusArea:        firstString(step, "focus_area", "focusArea"),
			CabinetProductID: productID, ProductVersionAtGeneration: generatedVersion,
			SelectionReason: firstString(step, "selection_reason", "selectionReason"),
			Product:         productModel, Availability: availability, ChangeStatus: changeStatus,
		})
	}
	return items, requiresReview, hasPlacement
}

func productAvailability(product *SkinVaultProduct, businessDate string) string {
	if product == nil {
		return "missing"
	}
	if !product.InCabinet {
		return "not_recorded"
	}
	if product.IdentityStatus != "confirmed" || product.UsageStatusSource != "user_confirmed" {
		return "unconfirmed"
	}
	switch product.UsageStatus {
	case "paused", "finished", "unopened":
		return product.UsageStatus
	case "using":
		for _, value := range []string{product.OpenedExpiry, product.ExpirationDate} {
			if value != "" && value[:min(len(value), 10)] < businessDate {
				return "expired"
			}
		}
		return "available"
	default:
		return "unconfirmed"
	}
}

func (s *Service) SkinVaultProductCount(ctx context.Context, req SkinVaultProductListRequest) (int, error) {
	list, err := s.SkinVaultProductList(ctx, SkinVaultProductListRequest{
		UserID: strings.TrimSpace(req.UserID),
		Limit:  boundedLimit(req.Limit),
	})
	if err != nil {
		return 0, err
	}
	return list.Total, nil
}

func mapSkinVaultProductModel(product *SkinVaultProduct) *mojingin.SkincareCabinetProductModel {
	if product == nil {
		return nil
	}
	return &mojingin.SkincareCabinetProductModel{
		ID:                product.ID,
		Brand:             product.Brand,
		ProductName:       product.ProductName,
		Spec:              product.Spec,
		Category:          product.Category,
		UsageStatus:       product.UsageStatus,
		UsageStatusSource: product.UsageStatusSource,
		UsageConfirmedAt:  product.UsageConfirmedAt,
		IdentityStatus:    product.IdentityStatus,
		InCabinet:         product.InCabinet,
		BackupQuantity:    product.BackupQuantity,
		Version:           product.Version,
		EfficacyTags:      product.EfficacyTags,
		CoreIngredients:   product.CoreIngredients,
		RiskIngredients:   product.RiskIngredients,
		CommercialImg:     product.CommercialImg,
		UserPhoto:         product.UserPhoto,
		OpenedDate:        product.OpenedDate,
		OpenedExpiry:      product.OpenedExpiry,
		ExpirationDate:    product.ExpirationDate,
		StorageCond:       product.StorageCond,
		DaysUntilExpiry:   product.DaysUntilExpiry,
		CreateTime:        product.CreateTime,
		UpdatedAt:         product.UpdatedAt,
	}
}

func skinDiaryModelFromContent(content *SkinDiaryServiceContent) *mojingin.SkinDiaryModel {
	if content == nil {
		return nil
	}
	payload := content.ContentJSON
	state := normalizeSkinDiaryState(firstString(payload, "state"))
	return &mojingin.SkinDiaryModel{
		ID:              content.ID,
		ContentID:       firstString(payload, "service_content_id", "serviceContentId"),
		State:           state,
		StateLabel:      firstNonEmpty(firstString(payload, "stateLabel", "state_label"), skinDiaryStateLabel(state)),
		Summary:         firstNonEmpty(firstString(payload, "summary", "content_summary"), content.Summary),
		IsYesterday:     firstBool(payload, "isYesterday", "is_yesterday"),
		AnalyzedAt:      firstString(payload, "analyzedAt", "analyzed_at", "updated_at", "created_at", "content_date"),
		Chips:           mapList(firstArray(payload, "chips")),
		MorningSteps:    mapList(firstArray(payload, "morningSteps", "morning_steps")),
		EveningSteps:    mapList(firstArray(payload, "eveningSteps", "evening_steps")),
		SourceImageURLs: firstStringSlice(payload, "sourceImageUrls", "source_image_urls"),
	}
}

func normalizeSkinDiaryState(state string) string {
	switch strings.TrimSpace(state) {
	case "concern", "fluctuating", "stable", "improving", "excellent":
		return strings.TrimSpace(state)
	default:
		return "stable"
	}
}

func skinDiaryStateLabel(state string) string {
	switch normalizeSkinDiaryState(state) {
	case "concern":
		return "今日有情况！"
	case "fluctuating":
		return "今日出现波动～"
	case "improving":
		return "解锁好皮肤！"
	case "excellent":
		return "皮肤状态太棒啦！"
	default:
		return "今日状态稳定！"
	}
}

func skinAnalysisCardFromContent(content *SkinProcessorServiceContent) *mojingin.SkinAnalysisCardModel {
	if content == nil {
		return nil
	}
	payload := normalizedSkinAnalysisPayload(content)
	return &mojingin.SkinAnalysisCardModel{
		AnalysisID: firstNonEmpty(firstString(payload, "analysisId", "analysis_id"), content.ID),
		ImageURL:   firstString(payload, "imageUrl", "image_url"),
		Content:    firstNonEmpty(firstString(payload, "content", "summary"), content.Summary),
		CardIntro:  firstString(payload, "cardIntro", "card_intro"),
		Results:    mapList(firstArray(payload, "results")),
		Advice:     firstString(payload, "advice", "suggestion"),
	}
}

func normalizedSkinAnalysisPayload(content *SkinProcessorServiceContent) map[string]interface{} {
	payload := cloneMap(content.ContentJSON)
	copyFirstNonEmpty(payload, "analysisId", content.ID)
	copyFirstNonEmpty(payload, "content", content.Summary)
	copyFirstNonEmpty(payload, "summary", content.Summary)
	decode := firstMap(payload, "decode_json", "decodeJson")
	signals := firstArray(decode, "signals")
	if len(signals) == 0 {
		signals = firstArray(payload, "signals")
	}
	if len(firstArray(payload, "results")) == 0 && len(signals) > 0 {
		payload["results"] = skinAnalysisResultsFromSignals(signals)
	}
	copyFirstNonEmpty(payload, "imageUrl", firstSignalImageURL(signals))
	copyFirstNonEmpty(payload, "advice", firstSignalAdvice(signals))
	copyFirstNonEmpty(payload, "cardIntro", "初步分析结果")
	return payload
}

func skinAnalysisResultsFromSignals(signals []interface{}) []interface{} {
	results := make([]interface{}, 0, len(signals))
	for _, item := range signals {
		signal, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		label := firstNonEmpty(firstString(signal, "label", "name", "signalCode", "signal_code"), "皮肤信号")
		value := firstNonEmpty(firstString(signal, "value", "locationText", "location_text", "severity"), firstString(signal, "aiLevelDetail", "ai_level_detail"))
		results = append(results, map[string]interface{}{
			"label": label,
			"value": value,
			"color": firstNonEmpty(firstString(signal, "color"), "#E58A8A"),
		})
	}
	return results
}

func firstSignalImageURL(signals []interface{}) string {
	for _, item := range signals {
		signal, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		for _, image := range firstArray(signal, "images") {
			record, ok := image.(map[string]interface{})
			if !ok {
				continue
			}
			if url := firstString(record, "url", "imageUrl", "image_url"); url != "" {
				return url
			}
		}
	}
	return ""
}

func firstSignalAdvice(signals []interface{}) string {
	for _, item := range signals {
		signal, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if advice := firstString(signal, "advice", "suggestion", "aiLevelDetail", "ai_level_detail"); advice != "" {
			return advice
		}
	}
	return ""
}

func boundedLimit(limit int) int {
	if limit <= 0 {
		return 20
	}
	if limit > 100 {
		return 100
	}
	return limit
}

func boundedOffset(offset int) int {
	if offset < 0 {
		return 0
	}
	return offset
}
