package gorm

import (
	"errors"
	"strings"

	"gorm.io/gorm"
)

// IsDuplicateKey 判断错误是否为唯一键冲突。
// GORM 开启 TranslateError 后会返回 gorm.ErrDuplicatedKey，
// 字符串判断用于兜底未实现翻译的驱动。
func IsDuplicateKey(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}

	message := strings.ToLower(err.Error())
	return strings.Contains(message, "duplicate entry") ||
		strings.Contains(message, "unique constraint failed") ||
		strings.Contains(message, "duplicate key value violates unique constraint")
}
