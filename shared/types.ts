/* eslint-disable */
// Generated from shared/openapi.yaml. Regenerate with `npm run generate` when dependencies are available.

export type Role = 'admin' | 'operator'
export type ReviewStatus = 'pending' | 'approved' | 'rejected'
export type MessageRole = 'operator' | 'assistant'

export interface Project {
  id: string
  name: string
  created_at: string
  updated_at: string
}

export interface User {
  id: string
  username: string
  role: Role
  project_id?: string | null
  created_at: string
  updated_at: string
}

export interface Document {
  id: string
  project_id: string
  file_name: string
  content_hash: string
  created_by_id: string
  created_at: string
}

export interface KnowledgeEntry {
  id: string
  project_id: string
  question: string
  answer: string
  source_review_id?: string | null
  created_by_id: string
  created_at: string
}

export interface Conversation {
  id: string
  project_id: string
  operator_id: string
  title: string
  created_at: string
  updated_at: string
}

export interface ConversationMessage {
  id: string
  project_id: string
  conversation_id: string
  role: MessageRole
  content: string
  created_at: string
}

export interface ReviewItem {
  id: string
  project_id: string
  conversation_id: string
  submitted_by_id: string
  question: string
  answer: string
  status: ReviewStatus
  rejection_reason: string
  reviewed_by_id?: string | null
  reviewed_at?: string | null
  created_at: string
  updated_at: string
}

export interface Source {
  type: 'knowledge_entry' | 'document_chunk'
  id: string
  title: string
  content: string
  distance: number
}

export interface QAPair {
  question: string
  answer: string
}

export interface LoginResponse {
  token: string
  user: User
}

export interface UploadDocumentResponse {
  document: Document
  chunk_count: number
}

export interface AskQuestionResponse {
  question: ConversationMessage
  answer: ConversationMessage
  sources: Source[]
}

export interface ApproveReviewItemResponse {
  review_item: ReviewItem
  knowledge_entry: KnowledgeEntry
}
