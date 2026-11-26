// Package workerid 为 Redis 消费组生成跨重启稳定的 consumer 名称。
package workerid

import (
	"os"
	"strings"
)

// ConsumerName 优先使用部署环境提供的实例标识，单机部署回退到固定值。
// 多副本部署应设置 POD_NAME 或 WORKER_CONSUMER_ID，避免多个副本共享同一个 PEL。
func ConsumerName(prefix string) string {
	id := strings.TrimSpace(os.Getenv("POD_NAME"))
	if id == "" {
		id = strings.TrimSpace(os.Getenv("WORKER_CONSUMER_ID"))
	}
	if id == "" {
		id = "local"
	}
	return prefix + "-" + id
}
