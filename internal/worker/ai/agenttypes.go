package ai

import "github.com/google/uuid"

const (
	toolHandoffToHuman        = "handoff_to_human"
	toolLookupCustomerProfile = "lookup_customer_profile"
	toolSearchKnowledgeBase   = "search_knowledge_base"
)

type ragSearchItem struct {
	KnowledgeBaseID   uuid.UUID `json:"knowledge_base_id"`
	KnowledgeBaseName string    `json:"knowledge_base_name"`
	ChunkID           uuid.UUID `json:"chunk_id"`
	DocumentID        uuid.UUID `json:"document_id"`
	Filename          string    `json:"filename"`
	Content           string    `json:"content"`
	Score             float64   `json:"score"`
	SemanticScore     float64   `json:"semantic_score"`
	LexicalScore      float64   `json:"lexical_score"`
	ChunkIndex        int32     `json:"chunk_index"`
	Source            string    `json:"source"`
}
