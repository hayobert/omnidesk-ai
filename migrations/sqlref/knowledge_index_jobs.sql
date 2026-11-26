-- Table: knowledge_index_jobs
CREATE TABLE knowledge_index_jobs (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), tenant_id UUID NOT NULL, knowledge_base_id UUID NOT NULL, document_id UUID NOT NULL,
 status VARCHAR(20) NOT NULL DEFAULT 'queued' CHECK (status IN ('queued','processing','completed','failed')),
 attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts>=0), available_at TIMESTAMPTZ NOT NULL DEFAULT now(), locked_at TIMESTAMPTZ,
 last_error TEXT, started_at TIMESTAMPTZ, completed_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 FOREIGN KEY (tenant_id,knowledge_base_id) REFERENCES knowledge_bases(tenant_id,id) ON DELETE CASCADE,
 FOREIGN KEY (tenant_id,document_id) REFERENCES documents(tenant_id,id) ON DELETE CASCADE, UNIQUE (tenant_id,id)
);
CREATE INDEX idx_knowledge_index_jobs_queue ON knowledge_index_jobs(status,available_at,created_at) WHERE status IN ('queued','processing');
