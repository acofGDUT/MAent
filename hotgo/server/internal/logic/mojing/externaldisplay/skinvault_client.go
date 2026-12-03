package externaldisplay

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"

	"hotgo/internal/model/input/mojingin"
)

type SkinVaultClient interface {
	ListProducts(ctx context.Context, req SkinVaultListProductsRequest) (*SkinVaultProductList, error)
	BatchGetProducts(ctx context.Context, req SkinVaultBatchGetProductsRequest) (map[string]*SkinVaultProduct, []string, error)
	GetProduct(ctx context.Context, req SkinVaultProductDetailRequest) (*SkinVaultProduct, error)
	CreateProduct(ctx context.Context, req SkinVaultProductCreateRequest) (*SkinVaultProduct, error)
	UpdateProduct(ctx context.Context, req SkinVaultProductUpdateRequest) (*SkinVaultProduct, error)
	ConfirmProduct(ctx context.Context, req SkinVaultProductConfirmRequest) (*SkinVaultProduct, error)
	DeleteProduct(ctx context.Context, req SkinVaultProductDeleteRequest) error
}

type SkinVaultBatchGetProductsRequest struct {
	UserID     string
	ProductIDs []string
}

type SkinVaultListProductsRequest struct {
	UserID   string
	Category string
	Scope    string
	Limit    int
	Offset   int
}

type SkinVaultProductList struct {
	Products []*SkinVaultProduct
	Total    int
}

type SkinVaultProduct struct {
	ID                string
	Brand             string
	ProductName       string
	Spec              string
	Category          string
	UsageStatus       string
	UsageStatusSource string
	UsageConfirmedAt  string
	IdentityStatus    string
	InCabinet         bool
	BackupQuantity    *int
	Version           int
	EfficacyTags      []string
	CoreIngredients   []string
	RiskIngredients   []map[string]interface{}
	CommercialImg     string
	UserPhoto         string
	OpenedDate        string
	OpenedExpiry      string
	ExpirationDate    string
	StorageCond       string
	DaysUntilExpiry   int
	CreateTime        string
	UpdatedAt         string
}

type skinVaultHTTPClient struct {
	baseURL string
	client  *http.Client
}

func NewSkinVaultHTTPClient(baseURL string, client *http.Client) SkinVaultClient {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &skinVaultHTTPClient{
		baseURL: normalizedBaseURL(baseURL),
		client:  client,
	}
}

func (c *skinVaultHTTPClient) ListProducts(ctx context.Context, req SkinVaultListProductsRequest) (*SkinVaultProductList, error) {
	if c.baseURL == "" {
		return nil, errExternalServiceUnavailable("SKIN_VAULT_BASE_URL_REQUIRED")
	}
	values := url.Values{}
	values.Set("user_id", strings.TrimSpace(req.UserID))
	scope := strings.TrimSpace(req.Scope)
	if scope == "" {
		scope = "in_cabinet"
	}
	values.Set("scope", scope)
	endpointPath := "/api/v2/cabinet/products"
	if req.Category != "" {
		values.Set("category", req.Category)
	}
	if req.Limit > 0 {
		values.Set("limit", fmt.Sprintf("%d", req.Limit))
	}
	if req.Offset > 0 {
		values.Set("offset", fmt.Sprintf("%d", req.Offset))
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+endpointPath+"?"+values.Encode(), nil)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, errExternalServiceFailed("SKIN_VAULT_REQUEST_FAILED", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, errExternalServiceFailed("SKIN_VAULT_BAD_STATUS", fmt.Errorf("status %d", resp.StatusCode))
	}
	var raw map[string]interface{}
	decoder := json.NewDecoder(resp.Body)
	decoder.UseNumber()
	if err := decoder.Decode(&raw); err != nil {
		return nil, errExternalServiceFailed("SKIN_VAULT_BAD_JSON", err)
	}
	data := firstMap(raw, "data")
	if len(data) == 0 {
		data = raw
	}
	items := firstArray(data, "products", "list")
	products := make([]*SkinVaultProduct, 0, len(items))
	for _, item := range items {
		record, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		products = append(products, mapSkinVaultProduct(record))
	}
	total := firstInt(data, "total", "count")
	if total == 0 {
		total = len(products)
	}
	return &SkinVaultProductList{Products: products, Total: total}, nil
}

func (c *skinVaultHTTPClient) BatchGetProducts(ctx context.Context, req SkinVaultBatchGetProductsRequest) (map[string]*SkinVaultProduct, []string, error) {
	ids := make([]interface{}, 0, len(req.ProductIDs))
	for _, id := range req.ProductIDs {
		id = strings.TrimSpace(id)
		if id != "" {
			ids = append(ids, id)
		}
	}
	raw, err := c.doJSON(ctx, http.MethodPost, c.baseURL+"/api/v2/cabinet/products:batch-get", map[string]interface{}{
		"user_id":     strings.TrimSpace(req.UserID),
		"product_ids": ids,
	})
	if err != nil {
		return nil, nil, err
	}
	data := firstMap(raw, "data")
	products := make(map[string]*SkinVaultProduct)
	for _, item := range firstArray(data, "products") {
		record, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		product := mapSkinVaultProduct(record)
		products[product.ID] = product
	}
	return products, firstStringSlice(data, "missing_ids", "missingIds"), nil
}

func (c *skinVaultHTTPClient) GetProduct(ctx context.Context, req SkinVaultProductDetailRequest) (*SkinVaultProduct, error) {
	if c.baseURL == "" {
		return nil, errExternalServiceUnavailable("SKIN_VAULT_BASE_URL_REQUIRED")
	}
	productID := strings.TrimSpace(req.ProductID)
	if productID == "" {
		return nil, errInvalidRequest("SKIN_VAULT_PRODUCT_ID_REQUIRED")
	}
	values := url.Values{}
	values.Set("user_id", strings.TrimSpace(req.UserID))
	endpointPath := "/api/v2/cabinet/products/"
	raw, err := c.doJSON(ctx, http.MethodGet, c.baseURL+endpointPath+url.PathEscape(productID)+"?"+values.Encode(), nil)
	if err != nil {
		return nil, err
	}
	return productFromSkinVaultResponse(raw), nil
}

func (c *skinVaultHTTPClient) CreateProduct(ctx context.Context, req SkinVaultProductCreateRequest) (*SkinVaultProduct, error) {
	if c.baseURL == "" {
		return nil, errExternalServiceUnavailable("SKIN_VAULT_BASE_URL_REQUIRED")
	}
	body := skinVaultProductMutationPayload(req.UserID, req.Product, true)
	endpoint := "/api/cabinet/products"
	if req.Product.APIVersion == 2 {
		endpoint = "/api/v2/cabinet/products"
		delete(body, "in_cabinet")
	}
	raw, err := c.doJSON(ctx, http.MethodPost, c.baseURL+endpoint, body)
	if err != nil {
		return nil, err
	}
	return productFromSkinVaultResponse(raw), nil
}

func (c *skinVaultHTTPClient) UpdateProduct(ctx context.Context, req SkinVaultProductUpdateRequest) (*SkinVaultProduct, error) {
	if c.baseURL == "" {
		return nil, errExternalServiceUnavailable("SKIN_VAULT_BASE_URL_REQUIRED")
	}
	productID := strings.TrimSpace(req.ProductID)
	if productID == "" {
		return nil, errInvalidRequest("SKIN_VAULT_PRODUCT_ID_REQUIRED")
	}
	body := skinVaultProductMutationPayload(req.UserID, req.Product, false)
	endpoint := "/api/cabinet/products/"
	if req.Product.APIVersion == 2 || req.Product.ExpectedVersion > 0 {
		if req.Product.ExpectedVersion <= 0 {
			return nil, errInvalidRequest("请刷新产品后再编辑")
		}
		endpoint = "/api/v2/cabinet/products/"
		body["expected_version"] = req.Product.ExpectedVersion
		body["confirm_in_cabinet"] = req.Product.ConfirmInCabinet
	}
	raw, err := c.doJSON(ctx, http.MethodPatch, c.baseURL+endpoint+url.PathEscape(productID), body)
	if err != nil {
		return nil, err
	}
	return productFromSkinVaultResponse(raw), nil
}

func (c *skinVaultHTTPClient) ConfirmProduct(ctx context.Context, req SkinVaultProductConfirmRequest) (*SkinVaultProduct, error) {
	if c.baseURL == "" {
		return nil, errExternalServiceUnavailable("SKIN_VAULT_BASE_URL_REQUIRED")
	}
	productID := strings.TrimSpace(req.ProductID)
	if productID == "" {
		return nil, errInvalidRequest("SKIN_VAULT_PRODUCT_ID_REQUIRED")
	}
	body := map[string]interface{}{
		"user_id": strings.TrimSpace(req.UserID),
	}
	if status := strings.TrimSpace(req.UsageStatus); status != "" {
		body["usage_status"] = status
	}
	endpointPath := "/api/cabinet/products/"
	if req.ExpectedVersion > 0 {
		endpointPath = "/api/v2/cabinet/products/"
		body["expected_version"] = req.ExpectedVersion
	}
	raw, err := c.doJSON(ctx, http.MethodPost, c.baseURL+endpointPath+url.PathEscape(productID)+"/confirm", body)
	if err != nil {
		return nil, err
	}
	return productFromSkinVaultResponse(raw), nil
}

func (c *skinVaultHTTPClient) DeleteProduct(ctx context.Context, req SkinVaultProductDeleteRequest) error {
	if c.baseURL == "" {
		return errExternalServiceUnavailable("SKIN_VAULT_BASE_URL_REQUIRED")
	}
	productID := strings.TrimSpace(req.ProductID)
	if productID == "" {
		return errInvalidRequest("SKIN_VAULT_PRODUCT_ID_REQUIRED")
	}
	values := url.Values{}
	values.Set("user_id", strings.TrimSpace(req.UserID))
	_, err := c.doJSON(ctx, http.MethodDelete, c.baseURL+"/api/cabinet/products/"+url.PathEscape(productID)+"?"+values.Encode(), nil)
	return err
}

func (c *skinVaultHTTPClient) doJSON(ctx context.Context, method string, endpoint string, body map[string]interface{}) (map[string]interface{}, error) {
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(payload)
	}
	httpReq, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	if body != nil {
		httpReq.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, errExternalServiceFailed("SKIN_VAULT_REQUEST_FAILED", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusConflict {
		var conflict struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}
		_ = json.NewDecoder(io.LimitReader(resp.Body, 64*1024)).Decode(&conflict)
		if conflict.Code == "PRODUCT_ALREADY_EXISTS" {
			return nil, errInvalidRequest("该品牌产品已存在，请在全部产品中修改库存或确认录入")
		}
		return nil, errInvalidRequest("产品已被更新，请刷新后重新确认")
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, errExternalNotFound("产品不存在或已删除")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, errExternalServiceFailed("SKIN_VAULT_BAD_STATUS", fmt.Errorf("status %d", resp.StatusCode))
	}
	var raw map[string]interface{}
	decoder := json.NewDecoder(resp.Body)
	decoder.UseNumber()
	if err := decoder.Decode(&raw); err != nil {
		return nil, errExternalServiceFailed("SKIN_VAULT_BAD_JSON", err)
	}
	return raw, nil
}

func skinVaultProductMutationPayload(userID string, product mojingin.SkincareCabinetProductMutationModel, requireName bool) map[string]interface{} {
	body := map[string]interface{}{
		"user_id": strings.TrimSpace(userID),
	}
	setString(body, "brand", product.Brand)
	setString(body, "product_name", product.ProductName)
	setString(body, "specifications", product.Spec)
	setString(body, "category", product.Category)
	setString(body, "usage_status", product.UsageStatus)
	setString(body, "commercial_image", product.CommercialImg)
	setString(body, "user_photo", product.UserPhoto)
	setString(body, "opened_date", product.OpenedDate)
	setString(body, "opened_expiry", product.OpenedExpiry)
	setString(body, "expiration_date", product.ExpirationDate)
	setString(body, "storage_conditions", product.StorageCond)
	if len(product.EfficacyTags) > 0 {
		body["core_efficacy"] = product.EfficacyTags
	}
	if len(product.CoreIngredients) > 0 {
		body["core_ingredients"] = product.CoreIngredients
	}
	if len(product.RiskIngredients) > 0 {
		body["risk_ingredients"] = product.RiskIngredients
	}
	if product.BackupQuantity != nil {
		body["backup_quantity"] = *product.BackupQuantity
	}
	clearable := map[string]string{"openedDate": "opened_date", "openedExpiry": "opened_expiry", "expirationDate": "expiration_date", "backupQuantity": "backup_quantity", "spec": "specifications"}
	for _, field := range product.ClearFields {
		if key, ok := clearable[field]; ok {
			body[key] = nil
		}
	}
	if requireName {
		body["in_cabinet"] = true
	}
	return body
}

func setString(body map[string]interface{}, key string, value string) {
	value = strings.TrimSpace(value)
	if value != "" {
		body[key] = value
	}
}

func productFromSkinVaultResponse(raw map[string]interface{}) *SkinVaultProduct {
	if data := firstMap(raw, "data"); len(data) > 0 {
		return mapSkinVaultProduct(data)
	}
	if product := firstMap(raw, "product", "record"); product != nil {
		return mapSkinVaultProduct(product)
	}
	return mapSkinVaultProduct(raw)
}

func mapSkinVaultProduct(record map[string]interface{}) *SkinVaultProduct {
	return &SkinVaultProduct{
		ID:                firstString(record, "id"),
		Brand:             firstString(record, "brand"),
		ProductName:       firstString(record, "productName", "product_name"),
		Spec:              firstString(record, "spec", "specifications"),
		Category:          firstString(record, "category"),
		UsageStatus:       firstString(record, "usageStatus", "usage_status"),
		UsageStatusSource: firstString(record, "usageStatusSource", "usage_status_source"),
		UsageConfirmedAt:  firstString(record, "usageConfirmedAt", "usage_confirmed_at"),
		IdentityStatus:    firstString(record, "identityStatus", "identity_status"),
		InCabinet:         firstBool(record, "inCabinet", "in_cabinet"),
		BackupQuantity:    optionalInt(record, "backupQuantity", "backup_quantity"),
		Version:           firstInt(record, "version"),
		EfficacyTags:      firstStringSlice(record, "efficacyTags", "efficacy_tags", "core_efficacy"),
		CoreIngredients:   firstStringSlice(record, "coreIngredients", "core_ingredients"),
		RiskIngredients:   mapList(firstArray(record, "riskIngredients", "risk_ingredients")),
		CommercialImg:     firstString(record, "commercialImg", "commercial_img", "commercial_image"),
		UserPhoto:         firstString(record, "userPhoto", "user_photo"),
		OpenedDate:        firstString(record, "openedDate", "opened_date"),
		OpenedExpiry:      firstString(record, "openedExpiry", "opened_expiry"),
		ExpirationDate:    firstString(record, "expirationDate", "expiration_date"),
		StorageCond:       firstString(record, "storageCond", "storage_cond", "storage_conditions"),
		DaysUntilExpiry:   firstInt(record, "daysUntilExpiry", "days_until_expiry"),
		CreateTime:        firstString(record, "createTime", "created_at"),
		UpdatedAt:         firstString(record, "updatedAt", "updated_at"),
	}
}

func optionalInt(record map[string]interface{}, keys ...string) *int {
	for _, key := range keys {
		if _, exists := record[key]; !exists || record[key] == nil {
			continue
		}
		value := firstInt(record, key)
		return &value
	}
	return nil
}

// Recognition reuses or researches a saved product. Only explicit confirmation adds it to the cabinet.
func (c *skinVaultHTTPClient) RecognizeProduct(ctx context.Context, userID string, content []byte) (*SkinVaultProduct, error) {
	if c.baseURL == "" {
		return nil, errExternalServiceUnavailable("产品识别服务暂不可用")
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", `form-data; name="image"; filename="product.jpg"`)
	header.Set("Content-Type", http.DetectContentType(content))
	part, err := writer.CreatePart(header)
	if err != nil {
		return nil, err
	}
	if _, err = part.Write(content); err != nil {
		return nil, err
	}
	_ = writer.WriteField("recognitionMode", "agent")
	_ = writer.WriteField("user_id", userID)
	if err = writer.Close(); err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v2/cabinet/recognize", &body)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	client := *c.client
	client.Timeout = 180 * time.Second
	response, err := client.Do(request)
	if err != nil {
		return nil, errExternalServiceFailed("识别暂未完成，请重试或重新拍摄", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, errInvalidRequest("识别失败，请重新拍摄")
	}
	var raw map[string]interface{}
	if err = json.NewDecoder(io.LimitReader(response.Body, 4*1024*1024)).Decode(&raw); err != nil {
		return nil, err
	}
	product := productFromSkinVaultResponse(raw)
	if product.ID == "" || product.Brand == "" || product.ProductName == "" {
		return nil, errInvalidRequest("未能确认产品，请重新拍摄")
	}
	details := firstMap(raw, "product")
	if len(product.RiskIngredients) == 0 {
		for _, name := range firstStringSlice(details, "risk_ingredients") {
			product.RiskIngredients = append(product.RiskIngredients, map[string]interface{}{"name": name, "desc": ""})
		}
	}
	return product, nil
}

func (c *skinVaultHTTPClient) ResearchProduct(ctx context.Context, userID, taskID string) (*SkinVaultProduct, error) {
	values := url.Values{"user_id": []string{userID}}
	raw, err := c.doJSON(ctx, http.MethodGet, c.baseURL+"/api/v2/cabinet/tasks/"+url.PathEscape(taskID)+"/product?"+values.Encode(), nil)
	if err != nil {
		return nil, err
	}
	product := productFromSkinVaultResponse(raw)
	if product.ID == "" {
		return nil, errInvalidRequest("产品资料暂未同步")
	}
	return product, nil
}
