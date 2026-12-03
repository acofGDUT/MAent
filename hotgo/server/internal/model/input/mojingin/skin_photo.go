package mojingin

type SkinPhotoProcessModel struct {
	ImageURL string `json:"imageUrl"`
	Region   string `json:"region,omitempty"`
	Size     int    `json:"size,omitempty"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
}

type SkinPhotoProcessInp struct {
	Authorization string
	ImageURL      string
	Region        string
}
