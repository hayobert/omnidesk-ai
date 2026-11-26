export interface ApiEnvelope<T> {
  code: string
  message: string
  data: T
  traceId: string
}

export interface PageData<T> {
  items: T[]
  pagination?: { page: number; pageSize: number; total: number; totalPages: number }
}

export interface AuthUser {
  id: string
  email: string
  display_name: string
  avatar?: string | null
  status: string
}

export interface Tenant {
  id: string
  name: string
  slug: string
}

export interface AuthResult {
  access_token: string
  refresh_token: string
  token_type: string
  expires_in: number
  user: AuthUser
  tenant: Tenant
}

/** A workspace (tenant) the current member can switch to. */
export interface Workspace {
  tenant_id: string
  name: string
  slug: string
  member_id: string
  is_personal: boolean
  role_codes: string[]
}

/** Result of creating a reusable workspace invitation link. */
export interface InviteLinkResult {
  invitation_id: string
  invite_token: string
  invite_url: string
  expires_at: string
  role_ids: string[]
}

/** Public information shown before a member accepts an invitation. */
export interface InvitationPreview {
  tenant_name: string
  tenant_slug: string
  role_names: string[]
}

export interface Conversation {
  id: string
  customer_id: string
  customer_name?: string | null
  channel_id: string
  channel_name?: string
  subject?: string | null
  status: string
  handling_mode: 'ai' | 'human' | string
  priority: number
  assigned_user_id?: string | null
  assignee_name?: string | null
  team_id?: string | null
  last_message_at?: string | null
  created_at: string
}

export interface Message {
  id: string
  conversation_id: string
  sender_type: string
  message_type: string
  content?: string | null
  sequence_no: number
  status: string
  created_at: string
}

export interface Customer {
  id: string
  display_name?: string | null
  email?: string | null
  phone?: string | null
  created_at: string
  updated_at: string
  lifecycle_stage?: string
  lifecycle_updated_at?: string
  owner_user_id?: string | null
  last_contact_at?: string | null
}

export interface Channel {
  id: string
  name: string
  type: string
  status: string
  public_key?: string
  config?: Record<string, unknown> | null
  created_at: string
}

export interface KnowledgeBase {
  id: string
  name: string
  description?: string | null
  status: string
  embedding_model?: string | null
  created_at: string
}

export interface Ticket {
  id: string
  ticket_no: number
  customer_id: string
  conversation_id?: string | null
  subject: string
  description: string
  status: string
  priority: string
  source: string
  assigned_user_id?: string | null
  due_at?: string | null
  resolved_at?: string | null
  closed_at?: string | null
  created_at: string
  updated_at: string
}

export interface TicketComment {
  id: string
  ticket_id: string
  author_type: string
  author_id?: string | null
  body: string
  is_internal: boolean
  created_at: string
}
