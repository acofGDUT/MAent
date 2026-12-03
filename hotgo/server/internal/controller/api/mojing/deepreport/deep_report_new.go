package deepreport

import "hotgo/api/api/mojing/deepreport"

type ControllerV1 struct{}

func NewV1() deepreport.IDeepReportV1 {
	return &ControllerV1{}
}
