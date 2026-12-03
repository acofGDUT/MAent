package externaldisplay

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"hotgo/internal/model/input/mojingin"
)

func TestSkinVaultProductListBuildsCabinetProductDTO(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/cabinet/products" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("user_id") != "user-1" || r.URL.Query().Get("scope") != "in_cabinet" {
			t.Fatalf("unexpected query = %s", r.URL.RawQuery)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"ok":    true,
			"count": 1,
			"products": []interface{}{
				map[string]interface{}{
					"id":                 "product-1",
					"brand":              "Lumira",
					"product_name":       "Barrier Serum",
					"specifications":     "30ml",
					"category":           "精华",
					"usage_status":       "using",
					"core_efficacy":      []interface{}{"修护", "保湿"},
					"core_ingredients":   []interface{}{"神经酰胺", "泛醇"},
					"commercial_image":   "https://cdn.example/p.jpg",
					"storage_conditions": "阴凉避光",
					"days_until_expiry":  12,
					"risk_ingredients": []interface{}{
						map[string]interface{}{"name": "香精", "desc": "敏感肌谨慎"},
					},
				},
			},
		})
	}))
	defer upstream.Close()

	service := NewService(Dependencies{
		SkinVault: NewSkinVaultHTTPClient(upstream.URL, upstream.Client()),
	})
	list, err := service.SkinVaultProductList(context.Background(), SkinVaultProductListRequest{
		UserID: "user-1",
		Limit:  20,
	})
	if err != nil {
		t.Fatalf("SkinVaultProductList() error = %v", err)
	}
	if list.Total != 1 || len(list.List) != 1 {
		t.Fatalf("list total/len = %d/%d", list.Total, len(list.List))
	}
	product := list.List[0]
	if product.ID != "product-1" || product.ProductName != "Barrier Serum" || product.UsageStatus != "using" {
		t.Fatalf("product = %#v", product)
	}
	if product.Spec != "30ml" || product.CommercialImg != "https://cdn.example/p.jpg" || product.StorageCond != "阴凉避光" {
		t.Fatalf("product display fields = %#v", product)
	}
	if len(product.EfficacyTags) != 2 || product.EfficacyTags[0] != "修护" {
		t.Fatalf("efficacy tags = %#v", product.EfficacyTags)
	}
	if len(product.CoreIngredients) != 2 || product.CoreIngredients[0] != "神经酰胺" {
		t.Fatalf("core ingredients = %#v", product.CoreIngredients)
	}
	if len(product.RiskIngredients) != 1 || product.RiskIngredients[0]["name"] != "香精" {
		t.Fatalf("risk ingredients = %#v", product.RiskIngredients)
	}
}

func TestSkinVaultProductDetailUsesProductEndpoint(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/cabinet/products/42" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet || r.URL.Query().Get("user_id") != "user-1" {
			t.Fatalf("unexpected request = %s %s", r.Method, r.URL.String())
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"ok": true,
			"product": map[string]interface{}{
				"id":           "42",
				"brand":        "Lumira",
				"product_name": "Barrier Serum",
				"usage_status": "using",
			},
		})
	}))
	defer upstream.Close()

	service := NewService(Dependencies{
		SkinVault: NewSkinVaultHTTPClient(upstream.URL, upstream.Client()),
	})
	product, err := service.SkinVaultProductDetail(context.Background(), SkinVaultProductDetailRequest{
		UserID:    "user-1",
		ProductID: "42",
	})
	if err != nil {
		t.Fatalf("SkinVaultProductDetail() error = %v", err)
	}
	if product.ID != "42" || product.ProductName != "Barrier Serum" {
		t.Fatalf("product = %#v", product)
	}
}

func TestSkinVaultProductWriteActionsUseExplicitEndpoints(t *testing.T) {
	var calls []string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		var body map[string]interface{}
		if r.Method != http.MethodDelete {
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("bad body: %v", err)
			}
			if body["user_id"] != "user-1" {
				t.Fatalf("missing user_id body = %#v", body)
			}
		}
		if r.Method == http.MethodDelete {
			if r.URL.Query().Get("user_id") != "user-1" {
				t.Fatalf("delete query = %s", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ok": true, "deleted": true})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"ok": true,
			"product": map[string]interface{}{
				"id":           firstNonEmpty(firstString(body, "id"), "42"),
				"brand":        firstString(body, "brand"),
				"product_name": firstString(body, "product_name"),
				"usage_status": firstString(body, "usage_status"),
			},
		})
	}))
	defer upstream.Close()

	service := NewService(Dependencies{
		SkinVault: NewSkinVaultHTTPClient(upstream.URL, upstream.Client()),
	})
	_, err := service.SkinVaultProductCreate(context.Background(), SkinVaultProductCreateRequest{
		UserID: "user-1",
		Product: mojingin.SkincareCabinetProductMutationModel{
			Brand:       "Lumira",
			ProductName: "Barrier Serum",
			Category:    "精华",
			UsageStatus: "using",
		},
	})
	if err != nil {
		t.Fatalf("SkinVaultProductCreate() error = %v", err)
	}
	_, err = service.SkinVaultProductUpdate(context.Background(), SkinVaultProductUpdateRequest{
		UserID:    "user-1",
		ProductID: "42",
		Product: mojingin.SkincareCabinetProductMutationModel{
			UsageStatus: "unopened",
		},
	})
	if err != nil {
		t.Fatalf("SkinVaultProductUpdate() error = %v", err)
	}
	_, err = service.SkinVaultProductConfirm(context.Background(), SkinVaultProductConfirmRequest{
		UserID:      "user-1",
		ProductID:   "42",
		UsageStatus: "finished",
	})
	if err != nil {
		t.Fatalf("SkinVaultProductConfirm() error = %v", err)
	}
	if err := service.SkinVaultProductDelete(context.Background(), SkinVaultProductDeleteRequest{
		UserID:    "user-1",
		ProductID: "42",
	}); err != nil {
		t.Fatalf("SkinVaultProductDelete() error = %v", err)
	}

	want := []string{
		"POST /api/cabinet/products",
		"PATCH /api/cabinet/products/42",
		"POST /api/cabinet/products/42/confirm",
		"DELETE /api/cabinet/products/42",
	}
	if len(calls) != len(want) {
		t.Fatalf("calls = %#v", calls)
	}
	for i := range want {
		if calls[i] != want[i] {
			t.Fatalf("calls[%d] = %q, want %q; all calls = %#v", i, calls[i], want[i], calls)
		}
	}
}
