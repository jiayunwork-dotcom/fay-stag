package input

import "errors"

var (
	ErrMissingRequired = errors.New("缺少必填字段")

	ErrInvalidJSON = errors.New("JSON 解析失败")
)

func IsMissingRequired(err error) bool {
	return errors.Is(err, ErrMissingRequired)
}

func IsInvalidJSON(err error) bool {
	return errors.Is(err, ErrInvalidJSON)
}
