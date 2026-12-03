package externaldisplay

import (
	"fmt"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

func errInvalidRequest(message string) error {
	return gerror.NewCode(gcode.CodeInvalidParameter, message)
}

func errExternalNotFound(message string) error {
	return gerror.NewCode(gcode.CodeNotFound, message)
}

func errExternalServiceUnavailable(message string) error {
	return gerror.NewCode(gcode.CodeBusinessValidationFailed, message)
}

func errDeepReportUnavailable() error {
	return gerror.NewCode(gcode.CodeBusinessValidationFailed, "深度报告系统维护中，请稍后重试")
}

func errExternalServiceFailed(message string, err error) error {
	if err == nil {
		return gerror.NewCode(gcode.CodeBusinessValidationFailed, message)
	}
	return gerror.NewCode(gcode.CodeBusinessValidationFailed, fmt.Sprintf("%s: %v", message, err))
}

func isExternalNotFound(err error) bool {
	return err != nil && gerror.Code(err).Code() == gcode.CodeNotFound.Code()
}
