/** Standard JSON response envelope wrapping every API result. */
export interface ApiEnvelope<T> {
  code: string
  message: string
  data: T
  traceId: string
}

/** Paginated list payload returned by list endpoints. */
export interface PageData<T> {
  items: T[]
  pagination?: { page: number; pageSize: number; total: number; totalPages: number }
}

/** Member identity embedded in login, refresh and profile responses. */
export interface AuthUser {
  id: string
  email: string
  display_name: string
  avatar?: string | null
  /** Backend member status: active | invited | disabled | locked. */
  status: string
}

/** Tenant (workspace) summary embedded in auth responses. */
export interface Tenant {
  id: string
  name: string
  slug: string
}

/** Token pair and current identity returned by login, refresh and tenant switch. */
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

/** Conversation row returned by conversation list and detail endpoints. */
export interface Conversation {
  id: string
  customer_id: string
  customer_name?: string | null
  channel_id: string
  channel_name?: string
  subject?: string | null
  /** Backend status: open | pending | resolved | closed. */
  status: string
  /** Backend handling mode: ai | human. */
  handling_mode: 'ai' | 'human' | string
  priority: number
  assigned_user_id?: string | null
  assignee_name?: string | null
  team_id?: string | null
  last_message_at?: string | null
  created_at: string
}

/** Message in a conversation timeline. */
export interface Message {
  id: string
  conversation_id: string
  /** Backend sender type: customer | agent | ai | system. */
  sender_type: string
  /** Backend message type: text | image | file | audio | event. */
  message_type: string
  content?: string | null
  sequence_no: number
  /** Backend delivery status: queued | streaming | sent | failed | cancelled. */
  status: string
  created_at: string
}

/** Customer profile returned by customer and CRM endpoints. */
export interface Customer {
  id: string
  display_name?: string | null
  email?: string | null
  phone?: string | null
  created_at: string
  updated_at: string
  /** Backend lifecycle stage: new | active | at_risk | dormant | churned. */
  lifecycle_stage?: string
  lifecycle_updated_at?: string
  owner_user_id?: string | null
  last_contact_at?: string | null
}

/** Messaging channel configured for the current workspace. */
export interface Channel {
  id: string
  name: string
  /** Backend channel type: web | api | whatsapp | telegram. */
  type: string
  /** Backend channel status: active | disabled. */
  status: string
  public_key?: string
  config?: Record<string, unknown> | null
  created_at: string
}

/** Knowledge base row returned by the knowledge endpoints. */
export interface KnowledgeBase {
  id: string
  name: string
  description?: string | null
  /** Backend status: active | disabled | indexing. */
  status: string
  embedding_model?: string | null
  created_at: string
}

/** Support ticket returned by ticket list and detail endpoints. */
export interface Ticket {
  id: string
  ticket_no: number
  customer_id: string
  conversation_id?: string | null
  subject: string
  description: string
  /** Backend status: open | pending | in_progress | resolved | closed. */
  status: string
  /** Backend priority: low | normal | high | urgent. */
  priority: string
  /** Ticket source; the backend currently writes `manual` and has no enum constraint. */
  source: string
  assigned_user_id?: string | null
  due_at?: string | null
  resolved_at?: string | null
  closed_at?: string | null
  created_at: string
  updated_at: string
}

/** Comment posted on a support ticket. */
export interface TicketComment {
  id: string
  ticket_id: string
  /** Backend author type: agent | customer | ai | system. */
  author_type: string
  author_id?: string | null
  body: string
  is_internal: boolean
  created_at: string
}
