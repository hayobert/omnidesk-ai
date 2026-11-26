// Package pagination 提供跨模块复用的分页参数与分页响应结构。
package pagination

const (
	// DefaultPageSize 是未指定或非法 pageSize 时的默认值。
	DefaultPageSize = 20
	// MaxPageSize 是 pageSize 的上限，避免一次性拉取过多数据。
	MaxPageSize = 100
)

// Params 是列表接口的统一分页入参。
type Params struct {
	Page     int
	PageSize int
}

// Normalize 将分页参数收敛到合法范围，page 从 1 开始。
func (p Params) Normalize() Params {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = DefaultPageSize
	}
	if p.PageSize > MaxPageSize {
		p.PageSize = MaxPageSize
	}
	return p
}

// Offset 返回数据库查询用的 offset。
func (p Params) Offset() int { return Offset(p.Page, p.PageSize) }

// Offset 返回未归一化的分页 offset；调用方负责保证参数已校验。
func Offset(page, pageSize int) int { return (page - 1) * pageSize }

// TotalPages 返回 total 条数据按 pageSize 分页后的总页数。
func TotalPages(total int64, pageSize int) int64 {
	return (total + int64(pageSize) - 1) / int64(pageSize)
}

// Pagination 是统一的 HTTP 分页元信息。
type Pagination struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"pageSize"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"totalPages"`
}

// PageData 是统一的分页响应数据体。
type PageData[T any] struct {
	Items      []T        `json:"items"`
	Pagination Pagination `json:"pagination"`
}

// New 根据当前页、每页条数与总数构造分页元信息。
func New(page, pageSize int, total int64) Pagination {
	totalPages := 0
	if pageSize > 0 && total > 0 {
		totalPages = int(TotalPages(total, pageSize))
	}
	return Pagination{Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages}
}
