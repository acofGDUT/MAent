package mojingin

type SkincareCabinetProductListModel struct {
	List  []*SkincareCabinetProductModel `json:"list"`
	Total int                            `json:"total"`
}

type SkincareCabinetProductListInp struct {
	DiaryID       string
	Authorization string
	Category      string
	Scope         string
	Date          string
	Limit         int
	Offset        int
}

type SkincareCabinetProductDetailInp struct {
	Authorization string
	ProductID     string
}

type SkincareCabinetProductCreateInp struct {
	Authorization string
	Product       SkincareCabinetProductMutationModel
}

type SkincareCabinetProductUpdateInp struct {
	Authorization string
	ProductID     string
	Product       SkincareCabinetProductMutationModel
}

type SkincareCabinetProductConfirmInp struct {
	Authorization   string
	ProductID       string
	UsageStatus     string
	ExpectedVersion int
}

type SkincareCabinetProductDeleteInp struct {
	Authorization string
	ProductID     string
}

type SkincareCabinetProductModel struct {
	ID                string                   `json:"id"`
	Brand             string                   `json:"brand"`
	ProductName       string                   `json:"productName"`
	Spec              string                   `json:"spec,omitempty"`
	Category          string                   `json:"category"`
	UsageStatus       string                   `json:"usageStatus"`
	UsageStatusSource string                   `json:"usageStatusSource,omitempty"`
	UsageConfirmedAt  string                   `json:"usageConfirmedAt,omitempty"`
	IdentityStatus    string                   `json:"identityStatus,omitempty"`
	InCabinet         bool                     `json:"inCabinet"`
	BackupQuantity    *int                     `json:"backupQuantity"`
	Version           int                      `json:"version"`
	EfficacyTags      []string                 `json:"efficacyTags,omitempty"`
	CoreIngredients   []string                 `json:"coreIngredients,omitempty"`
	RiskIngredients   []map[string]interface{} `json:"riskIngredients,omitempty"`
	CommercialImg     string                   `json:"commercialImg,omitempty"`
	UserPhoto         string                   `json:"userPhoto,omitempty"`
	OpenedDate        string                   `json:"openedDate,omitempty"`
	OpenedExpiry      string                   `json:"openedExpiry,omitempty"`
	ExpirationDate    string                   `json:"expirationDate,omitempty"`
	StorageCond       string                   `json:"storageCond,omitempty"`
	DaysUntilExpiry   int                      `json:"daysUntilExpiry,omitempty"`
	CreateTime        string                   `json:"createTime,omitempty"`
	UpdatedAt         string                   `json:"updatedAt,omitempty"`
}

type SkincareCabinetProductMutationModel struct {
	APIVersion       int                      `json:"apiVersion,omitempty"`
	ExpectedVersion  int                      `json:"expectedVersion,omitempty"`
	BackupQuantity   *int                     `json:"backupQuantity,omitempty"`
	ClearFields      []string                 `json:"clearFields,omitempty"`
	ConfirmInCabinet bool                     `json:"confirmInCabinet,omitempty"`
	Brand            string                   `json:"brand,omitempty"`
	ProductName      string                   `json:"productName,omitempty"`
	Spec             string                   `json:"spec,omitempty"`
	Category         string                   `json:"category,omitempty"`
	UsageStatus      string                   `json:"usageStatus,omitempty"`
	EfficacyTags     []string                 `json:"efficacyTags,omitempty"`
	CoreIngredients  []string                 `json:"coreIngredients,omitempty"`
	RiskIngredients  []map[string]interface{} `json:"riskIngredients,omitempty"`
	CommercialImg    string                   `json:"commercialImg,omitempty"`
	UserPhoto        string                   `json:"userPhoto,omitempty"`
	OpenedDate       string                   `json:"openedDate,omitempty"`
	OpenedExpiry     string                   `json:"openedExpiry,omitempty"`
	ExpirationDate   string                   `json:"expirationDate,omitempty"`
	StorageCond      string                   `json:"storageCond,omitempty"`
}

type SkincareCabinetCategoryModel struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
}

type SkincareCabinetTodayItemModel struct {
	StepID                     string                       `json:"stepId"`
	StepOrder                  int                          `json:"stepOrder"`
	StepTitle                  string                       `json:"stepTitle"`
	Usage                      string                       `json:"usage,omitempty"`
	Effect                     string                       `json:"effect,omitempty"`
	FocusArea                  string                       `json:"focusArea,omitempty"`
	CabinetProductID           string                       `json:"cabinetProductId,omitempty"`
	ProductVersionAtGeneration int                          `json:"productVersionAtGeneration,omitempty"`
	SelectionReason            string                       `json:"selectionReason,omitempty"`
	Product                    *SkincareCabinetProductModel `json:"product"`
	Availability               string                       `json:"availability"`
	ChangeStatus               string                       `json:"changeStatus"`
}

type SkincareCabinetTodayModel struct {
	BusinessDate    string                           `json:"businessDate"`
	Timezone        string                           `json:"timezone"`
	PlanStatus      string                           `json:"planStatus"`
	DiaryID         string                           `json:"diaryId,omitempty"`
	PlanVersion     int                              `json:"planVersion,omitempty"`
	DiaryStateLabel string                           `json:"diaryStateLabel"`
	Morning         []*SkincareCabinetTodayItemModel `json:"morning"`
	Evening         []*SkincareCabinetTodayItemModel `json:"evening"`
	HasPlacement    bool                             `json:"hasPlacement"`
	RequiresReview  bool                             `json:"requiresReview"`
	Generation      map[string]interface{}           `json:"generation"`
	Warnings        []map[string]interface{}         `json:"warnings,omitempty"`
}
