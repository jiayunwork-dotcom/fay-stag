package input

import "errors"

// 预定义的包级错误，供调用方用 errors.Is 判断失败类别。
var (
	// ErrMissingRequired 表示必填物理量（radius_m/rho_inf/velocity_ms）缺失。
	ErrMissingRequired = errors.New("缺少必填字段")

	// ErrInvalidJSON 表示算例 JSON 无法解析。
	ErrInvalidJSON = errors.New("JSON 解析失败")
)

// IsMissingRequired 判断错误是否源于必填字段缺失。
func IsMissingRequired(err error) bool {
	return errors.Is(err, ErrMissingRequired)
}

// IsInvalidJSON 判断错误是否源于 JSON 语法非法。
func IsInvalidJSON(err error) bool {
	return errors.Is(err, ErrInvalidJSON)
}
