package skinanalysis

import "hotgo/api/api/mojing/skinanalysis"

type ControllerV1 struct{}

func NewV1() skinanalysis.ISkinAnalysisV1 {
	return &ControllerV1{}
}
