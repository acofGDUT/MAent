package mojingin

type RealtimeTokenInp struct {
	Authorization string
	Channels      []string
	TraceID       string
}

type RealtimeTokenModel struct {
	Token     string   `json:"token"`
	UserID    string   `json:"user_id"`
	Channels  []string `json:"channels"`
	ExpiresAt string   `json:"expires_at"`
}
