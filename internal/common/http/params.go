package http

import (
	nethttp "net/http"

	"github.com/gin-gonic/gin"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
)

// invalidQueryError 构造统一的参数解析错误：状态码固定 400，文案取错误码对应的安全默认值。
func invalidQueryError(code string) *apperrors.AppError {
	return apperrors.New(code, apperrors.MessageFor(code), nethttp.StatusBadRequest)
}

// ParseIntQuery 严格解析整型查询参数，失败时返回标准 *AppError（400）。
func ParseIntQuery(c *gin.Context, key string, fallback, min, max int, code string) (int, *apperrors.AppError) {
	value, err := QueryInt(c, key, fallback, min, max)
	if err != nil {
		return 0, invalidQueryError(code)
	}
	return value, nil
}

// ParseIntQueryAliases 按传入顺序解析第一个非空的整型查询参数，失败时返回标准 *AppError（400）。
func ParseIntQueryAliases(c *gin.Context, keys []string, fallback, min, max int, code string) (int, *apperrors.AppError) {
	value, err := QueryIntAliases(c, keys, fallback, min, max)
	if err != nil {
		return 0, invalidQueryError(code)
	}
	return value, nil
}

// ParseInt64Query 是 ParseIntQuery 的 int64 版本。
func ParseInt64Query(c *gin.Context, key string, fallback, min, max int64, code string) (int64, *apperrors.AppError) {
	value, err := QueryInt64(c, key, fallback, min, max)
	if err != nil {
		return 0, invalidQueryError(code)
	}
	return value, nil
}

// ParsePageLimit 解析 page/page_size（兼容 page_size 与 pageSize），失败时返回标准 *AppError（400）。
func ParsePageLimit(c *gin.Context, maxPage int) (int, int, *apperrors.AppError) {
	page, appErr := ParseIntQuery(c, "page", 1, 1, maxPage, apperrors.CodeInvalidPage)
	if appErr != nil {
		return 0, 0, appErr
	}
	size, appErr := ParseIntQueryAliases(c, []string{"page_size", "pageSize"}, 20, 1, 100, apperrors.CodeInvalidPageSize)
	if appErr != nil {
		return 0, 0, appErr
	}
	return page, size, nil
}
