import type {
  ApproveReviewItemResponse,
  AskQuestionResponse,
  Conversation,
  ConversationMessage,
  KnowledgeEntry,
  LoginResponse,
  Project,
  QAPair,
  ReviewItem,
  ReviewStatus,
  UploadDocumentResponse,
  User
} from '@shared/types'

const baseURL = '/api'

export class ApiError extends Error {
  status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

export class ApiClient {
  private token: () => string | null

  constructor(token: () => string | null) {
    this.token = token
  }

  login(username: string, password: string) {
    return this.request<LoginResponse>('/auth/login', {
      method: 'POST',
      body: { username, password },
      auth: false
    })
  }

  listProjects() {
    return this.request<Project[]>('/projects')
  }

  createProject(name: string) {
    return this.request<Project>('/admin/projects', { method: 'POST', body: { name } })
  }

  listUsers() {
    return this.request<User[]>('/admin/users')
  }

  createUser(payload: { username: string; password: string; role: 'admin' | 'operator'; project_id?: string | null }) {
    return this.request<User>('/admin/users', { method: 'POST', body: payload })
  }

  uploadDocument(projectID: string, file: File) {
    const body = new FormData()
    body.append('file', file)
    return this.request<UploadDocumentResponse>(`/admin/projects/${projectID}/documents`, {
      method: 'POST',
      formData: body
    })
  }

  listKnowledgeEntries(projectID: string) {
    return this.request<KnowledgeEntry[]>(`/projects/${projectID}/knowledge-entries`)
  }

  listConversations(projectID: string) {
    return this.request<Conversation[]>(`/projects/${projectID}/conversations`)
  }

  createConversation(projectID: string, title: string) {
    return this.request<Conversation>(`/projects/${projectID}/conversations`, {
      method: 'POST',
      body: { title }
    })
  }

  listMessages(projectID: string, conversationID: string) {
    return this.request<ConversationMessage[]>(`/projects/${projectID}/conversations/${conversationID}/messages`)
  }

  askQuestion(projectID: string, conversationID: string, content: string) {
    return this.request<AskQuestionResponse>(`/projects/${projectID}/conversations/${conversationID}/messages`, {
      method: 'POST',
      body: { content }
    })
  }

  draftCrystallization(projectID: string, conversationID: string, messageIDs: string[]) {
    return this.request<QAPair>(`/projects/${projectID}/conversations/${conversationID}/crystallizations/draft`, {
      method: 'POST',
      body: { message_ids: messageIDs }
    })
  }

  submitReviewItem(projectID: string, conversationID: string, pair: QAPair) {
    return this.request<ReviewItem>(`/projects/${projectID}/conversations/${conversationID}/review-items`, {
      method: 'POST',
      body: pair
    })
  }

  listReviewItems(status?: ReviewStatus) {
    const query = status ? `?status=${status}` : ''
    return this.request<ReviewItem[]>(`/admin/review-items${query}`)
  }

  approveReviewItem(reviewItemID: string) {
    return this.request<ApproveReviewItemResponse>(`/admin/review-items/${reviewItemID}/approve`, {
      method: 'POST'
    })
  }

  rejectReviewItem(reviewItemID: string, reason: string) {
    return this.request<ReviewItem>(`/admin/review-items/${reviewItemID}/reject`, {
      method: 'POST',
      body: { reason }
    })
  }

  private async request<T>(
    path: string,
    options: { method?: string; body?: unknown; formData?: FormData; auth?: boolean } = {}
  ): Promise<T> {
    const headers = new Headers()
    const init: RequestInit = {
      method: options.method ?? 'GET',
      headers
    }

    if (options.auth !== false) {
      const token = this.token()
      if (token) headers.set('Authorization', `Bearer ${token}`)
    }

    if (options.formData) {
      init.body = options.formData
    } else if (options.body !== undefined) {
      headers.set('Content-Type', 'application/json')
      init.body = JSON.stringify(options.body)
    }

    const response = await fetch(`${baseURL}${path}`, init)
    if (!response.ok) {
      throw new ApiError(response.status, await readError(response))
    }
    return response.json() as Promise<T>
  }
}

async function readError(response: Response) {
  try {
    const payload = (await response.json()) as { error?: string }
    return payload.error || response.statusText
  } catch {
    return response.statusText
  }
}
