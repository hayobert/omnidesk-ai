package tenant

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

// ParseInviteToken 只做邀请 token 的格式/租户解析，供 handler 与 logic 共用。
// 行为与原实现保持一致：按第一个 "." 拆分租户 ID 与 token，token 至少 40 字符。
func ParseInviteToken(token string) (uuid.UUID, string, error) {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 || len(parts[1]) < 40 {
		return uuid.Nil, "", errors.New("invalid invitation token")
	}
	tid, err := uuid.Parse(parts[0])
	return tid, token, err
}
