package http

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// QueryInt 严格解析整型查询参数：空值取 fallback，非法或越界返回统一文案的错误。
func QueryInt(c *gin.Context, key string, fallback, min, max int) (int, error) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < min || value > max {
		return 0, fmt.Errorf("%s is outside the allowed range", key)
	}
	return value, nil
}

// QueryIntAliases 按传入顺序解析第一个非空的整型查询参数。
// keys[0] 是规范名，其余为兼容别名；错误文案始终使用规范名。
func QueryIntAliases(c *gin.Context, keys []string, fallback, min, max int) (int, error) {
	for i, key := range keys {
		if strings.TrimSpace(c.Query(key)) == "" {
			continue
		}
		value, err := QueryInt(c, key, fallback, min, max)
		if err != nil && i > 0 {
			return 0, fmt.Errorf("%s is outside the allowed range", keys[0])
		}
		return value, err
	}
	return fallback, nil
}

// QueryAlias 按传入顺序返回第一个非空的字符串查询参数。
func QueryAlias(c *gin.Context, keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(c.Query(key)); value != "" {
			return value
		}
	}
	return ""
}

// QueryInt64 是 QueryInt 的 int64 版本。
func QueryInt64(c *gin.Context, key string, fallback, min, max int64) (int64, error) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value < min || value > max {
		return 0, fmt.Errorf("%s is outside the allowed range", key)
	}
	return value, nil
}

// QueryIntOrFallback 在参数非法或越界时回退到 fallback，用于宽松分页端点。
func QueryIntOrFallback(c *gin.Context, key string, fallback, min, max int) int {
	value, err := QueryInt(c, key, fallback, min, max)
	if err != nil {
		return fallback
	}
	return value
}
