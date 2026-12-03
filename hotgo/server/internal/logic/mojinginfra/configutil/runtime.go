package configutil

import (
	"context"
	"strings"

	"hotgo/internal/logic/mojing/shared"
	"hotgo/internal/model/mojingconfig"
)

func StableMediaURL(ctx context.Context, assetID string) string {
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return "http://127.0.0.1:18082/media/assets/" + assetID
	}
	base := shared.FirstText(config.Runtime.StableMediaBaseURL, "http://127.0.0.1:18082/media/assets")
	return strings.TrimRight(base, "/") + "/" + assetID
}

func InstanceID(ctx context.Context) string {
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return "local-acceptance"
	}
	return shared.FirstText(config.Runtime.InstanceID, "local-acceptance")
}
