package mojingin

type SkinDiaryByRequestInp struct {
	Authorization string
	TaskID        string
	SessionID     string
	MessageID     string
}

type SkinDiaryLatestInp struct {
	Authorization string
}

type SkinDiaryHistoryInp struct {
	Authorization string
	PageNo        int
	PageSize      int
}

type SkinDiaryDetailInp struct {
	Authorization string
	DiaryID       string
}

type SkinDiaryModel struct {
	ContentID       string                   `json:"contentId,omitempty"`
	ID              string                   `json:"id,omitempty"`
	State           string                   `json:"state"`
	StateLabel      string                   `json:"stateLabel"`
	Summary         string                   `json:"summary"`
	IsYesterday     bool                     `json:"isYesterday"`
	AnalyzedAt      string                   `json:"analyzedAt"`
	Chips           []map[string]interface{} `json:"chips"`
	MorningSteps    []map[string]interface{} `json:"morningSteps"`
	EveningSteps    []map[string]interface{} `json:"eveningSteps"`
	SourceImageURLs []string                 `json:"sourceImageUrls"`
}

type SkinDiaryHistoryModel struct {
	List  []*SkinDiaryModel `json:"list"`
	Total int               `json:"total"`
}
