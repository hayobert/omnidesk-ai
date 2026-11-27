package contract

import (
	errors "errors"
	uuid "github.com/google/uuid"
	io "io"
	time "time"
)

var KnowledgeErrIndexJobCancelled = errors.New("knowledge index job was cancelled")

// KnowledgeSearchResult 是知识库检索的跨层结果。
type KnowledgeSearchResult struct {
	KnowledgeBaseID   uuid.UUID
	KnowledgeBaseName string
	ChunkID           uuid.UUID
	DocumentID        uuid.UUID
	Filename          string
	Content           string
	Score             float64
	SemanticScore     float64
	LexicalScore      float64
	ChunkIndex        int32
	Source            string
}

// KnowledgeSearchCandidate 在 KnowledgeSearchResult 之上附加原始排名，供 RRF 融合使用。
type KnowledgeSearchCandidate struct {
	KnowledgeSearchResult
	Rank int
}

// KnowledgeStatusCount 是 group by status 的计数结果。
type KnowledgeStatusCount struct {
	Status string
	Count  int64
}

// KnowledgeIndexJobRow 是索引任务列表的跨层视图。
type KnowledgeIndexJobRow struct {
	ID          uuid.UUID
	DocumentID  uuid.UUID
	Filename    string
	Status      string
	Attempts    int32
	LastError   *string
	AvailableAt time.Time
	StartedAt   *time.Time
	CompletedAt *time.Time
	CreatedAt   time.Time
}

// KnowledgeSearchPage 是检索接口的结果集合。
type KnowledgeSearchPage struct {
	Items []KnowledgeSearchResult
	Query string
	TopK  int
	Mode  string
}

// KnowledgeDocumentPage 是文档列表的分页结果。
type KnowledgeDocumentPage struct {
	Items      []APIDocument
	Page       int
	PageSize   int
	Total      int64
	TotalPages int64
}

// KnowledgeIndexJobsPage 是索引任务列表的分页结果。
type KnowledgeIndexJobsPage struct {
	Items      []KnowledgeIndexJobRow
	Page       int
	PageSize   int
	Total      int64
	TotalPages int64
}

// KnowledgeIndexStats 是知识库索引统计结果。
type KnowledgeIndexStats struct {
	KnowledgeBaseID uuid.UUID
	Documents       map[string]int64
	Jobs            map[string]int64
	Chunks          int64
}

// KnowledgeStatusResult 用于 id + status 形式的响应。
type KnowledgeStatusResult struct {
	ID     uuid.UUID
	Status string
}

// KnowledgeIngestTextResult 是纯文本入库的结果。
type KnowledgeIngestTextResult struct {
	DocumentID uuid.UUID
	Filename   string
	Status     string
	IndexJobID uuid.UUID
}

// KnowledgeUploadDocumentResult 是新文件上传的结果。
type KnowledgeUploadDocumentResult struct {
	DocumentID      uuid.UUID
	KnowledgeBaseID uuid.UUID
	Filename        string
	MimeType        string
	FileSize        int
	ChecksumSHA256  string
	Status          string
	IndexJobID      uuid.UUID
}

// KnowledgeUploadVersionResult 是新版本上传的结果。
type KnowledgeUploadVersionResult struct {
	DocumentID uuid.UUID
	Version    int32
	Filename   string
	Status     string
	IndexJobID uuid.UUID
}

// KnowledgeQueuedResult 是重新入队类操作的结果。
type KnowledgeQueuedResult struct {
	JobID      uuid.UUID
	DocumentID uuid.UUID
	Status     string
}

// KnowledgeRetryResult 是批量重试入队的结果。
type KnowledgeRetryResult struct {
	Queued int64
}

// KnowledgeDocumentVersionsResult 是版本列表的结果。
type KnowledgeDocumentVersionsResult struct {
	CurrentVersion int32
	Items          []APIDocumentVersion
}

// KnowledgeRestoreResult 是历史版本恢复的结果。
type KnowledgeRestoreResult struct {
	DocumentID uuid.UUID
	Version    int32
	IndexJobID uuid.UUID
	Status     string
}

// KnowledgeStoredObject 是对象存储读取句柄，logic 层负责 Stat 校验，handler 只负责流式拷贝。
type KnowledgeStoredObject struct {
	Body     io.ReadCloser
	MimeType string
	Filename string
	FileSize int64
}

// KnowledgeClaimedIndexJob 是 worker 从队列认领到的任务。
type KnowledgeClaimedIndexJob struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	KnowledgeBaseID uuid.UUID
	DocumentID      uuid.UUID
}

// KnowledgeIndexContext 是 worker 处理任务时读取的租户内上下文。
type KnowledgeIndexContext struct {
	Document APIDocument
	Base     APIKnowledgeBase
	Content  string
}

type ConversationConversationItem struct {
	APIConversation
	CustomerName *string
	ChannelName  string
	AssigneeName *string
}

// ConversationAssignResult 是会话指派/转派结果，含是否未变更及指派记录。
type ConversationAssignResult struct {
	ConversationID uuid.UUID
	AgentID        uuid.UUID
	Unchanged      bool
	Assignment     APIConversationAssignment
}

// ConversationSendMessageResult 区分新建消息与 client_message_id 命中的幂等返回。
type ConversationSendMessageResult struct {
	Message    APIMessage
	Idempotent bool
}

type ConversationMessagePage struct {
	Items             []APIMessage
	NextAfterSequence int64
	HasMore           bool
}

type AttachmentAttachmentItem struct {
	ID        uuid.UUID
	MessageID uuid.UUID
	Filename  string
	MimeType  string
	FileSize  int64
	CreatedAt time.Time
}

// AttachmentUploadFile 是 handler 从 multipart 请求中解析出的文件内容。
type AttachmentUploadFile struct {
	File     io.ReadSeeker
	Filename string
	Size     int64
}

type AttachmentUploadResult struct {
	ID             uuid.UUID
	MessageID      uuid.UUID
	Filename       string
	MimeType       string
	FileSize       int64
	ChecksumSHA256 string
}

// AttachmentStoredObject 是对象存储中已打开的对象，logic 用 Stat 判断对象是否存在。
type AttachmentStoredObject struct {
	Body    io.ReadCloser
	statErr func() error
}

// AttachmentNewStoredObject 构造已打开的存储对象；statErr 用于校验远端对象是否存在。
func AttachmentNewStoredObject(body io.ReadCloser, statErr func() error) *AttachmentStoredObject {
	return &AttachmentStoredObject{Body: body, statErr: statErr}
}

func (o *AttachmentStoredObject) Read(p []byte) (int, error) { return o.Body.Read(p) }
func (o *AttachmentStoredObject) Close() error               { return o.Body.Close() }
func (o *AttachmentStoredObject) Stat() error {
	if o.statErr == nil {
		return nil
	}
	return o.statErr()
}

type AttachmentDownloadResult struct {
	Row    APIMessageAttachment
	Object *AttachmentStoredObject
}
