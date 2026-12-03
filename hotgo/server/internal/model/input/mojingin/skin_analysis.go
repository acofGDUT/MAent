package mojingin

type SkinAnalysisCardModel struct {
	AnalysisID string                   `json:"analysisId,omitempty"`
	ImageURL   string                   `json:"imageUrl,omitempty"`
	Content    string                   `json:"content,omitempty"`
	CardIntro  string                   `json:"cardIntro,omitempty"`
	Results    []map[string]interface{} `json:"results,omitempty"`
	Advice     string                   `json:"advice,omitempty"`
}

type SkinAnalysisByRequestInp struct {
	Authorization string
	TaskID        string
	SessionID     string
	MessageID     string
}

type SkinAnalysisDetailInp struct {
	Authorization string
	AnalysisID    string
}

type SkinAnalysisByTaskInp struct {
	Authorization string
	TaskID        string
}
