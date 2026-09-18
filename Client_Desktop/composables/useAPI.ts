export function useAPI() {
  const config = useRuntimeConfig()
  const base = config.public.apiBase
  const tokenCookie = useCookie('token')

  function authHeaders(): Record<string, string> {
    const token = tokenCookie.value
    return token ? { Authorization: `Bearer ${token}` } : {}
  }

  function throwApiError({ response }: any) {
    const data = response?._data
    throw { code: data?.code || 0, message: data?.message || 'Network error' }
  }

  async function get(path: string, params?: Record<string, string>) {
    const query = params ? '?' + new URLSearchParams(params).toString() : ''
    const res = await $fetch<ApiResponse>(base + path + query, {
      headers: authHeaders(),
      onResponseError: throwApiError,
    })
    return res
  }

  async function post(path: string, body?: any) {
    const res = await $fetch<ApiResponse>(base + path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', ...authHeaders() },
      body,
      onResponseError: throwApiError,
    })
    return res
  }

  async function del(path: string) {
    const res = await $fetch<ApiResponse>(base + path, {
      method: 'DELETE',
      headers: authHeaders(),
      onResponseError: throwApiError,
    })
    return res
  }

  async function patch(path: string, body: any) {
    const res = await $fetch<ApiResponse>(base + path, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json', ...authHeaders() },
      body,
      onResponseError: throwApiError,
    })
    return res
  }

  // Auth
  function register(username: string, email: string, password: string, altchaPayload?: string) {
    return post('/auth/register', { username, email, password, altcha: altchaPayload || '' })
  }
  function login(username: string, password: string, altchaPayload?: string) {
    return post('/auth/login', { username, password, altcha: altchaPayload || '' })
  }
  function getAltchaEnabled() {
    return get('/auth/altcha-status')
  }
  function me() {
    return get('/auth/me')
  }
  function verifyEmail(email: string, code: string) {
    return post('/auth/verify-email', { email, code })
  }
  function resendCode(email: string, type: string) {
    return post('/auth/resend-code', { email, type })
  }
  function updateSettings(data: { private_favorites?: boolean; preferred_language?: string }) {
    return patch('/auth/settings', data)
  }
  function updateProfile(form: FormData) {
    return $fetch<ApiResponse>(`${base}/auth/profile`, {
      method: 'POST',
      headers: authHeaders(),
      body: form,
      onResponseError: throwApiError,
    })
  }

  function getUser(id: number) {
    return get(`/users/${id}`)
  }
  function getUserWorkflows(id: number, page = 1, pageSize = 20) {
    return get(`/users/${id}/workflows`, { page: String(page), page_size: String(pageSize) })
  }
  function getUserFavorites(id: number, page = 1, pageSize = 20) {
    return get(`/users/${id}/favorites`, { page: String(page), page_size: String(pageSize) })
  }

  function upload(path: string, form: FormData) {
    return $fetch<ApiResponse>(base + path, {
      method: 'POST',
      headers: authHeaders(),
      body: form,
      onResponseError: throwApiError,
    })
  }

	// Models (Civitai)
	function searchModels(params: Record<string, string>) {
		return get('/models/search', params)
	}
	function getModel(id: number) {
		return get(`/models/${id}`)
	}
	function getModelSummary(id: number) {
		return get(`/models/${id}/summary`)
	}
	function getModelVersion(id: number) {
		return get(`/models/versions/${id}`)
	}
  function downloadByURL(fileDownloadUrl: string) {
    const token = tokenCookie.value
    return $fetch<ApiResponse>(`${base}/models/download-url`, {
      headers: { Authorization: `Bearer ${token}` },
      params: { url: fileDownloadUrl },
      onResponseError: throwApiError,
    })
  }

  // Workflows
  function listWorkflows(params?: Record<string, string>) {
    return get('/workflows', params)
  }
  function getWorkflow(id: number) {
    return get(`/workflows/${id}`)
  }
  function createWorkflow(data: any) {
    return post('/workflows', data)
  }
  function updateWorkflow(id: number, data: any) {
    return $fetch<ApiResponse>(`${base}/workflows/${id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json', ...authHeaders() },
      body: data,
      onResponseError: throwApiError,
    })
  }
  function deleteWorkflow(id: number) {
    return $fetch<ApiResponse>(`${base}/workflows/${id}`, {
      method: 'DELETE',
      headers: authHeaders(),
      onResponseError: throwApiError,
    })
  }
  function likeWorkflow(id: number) {
    return post(`/workflows/${id}/like`)
  }
  function unlikeWorkflow(id: number) {
    return del(`/workflows/${id}/like`)
  }
  function starWorkflow(id: number) {
    return post(`/workflows/${id}/star`)
  }
  function unstarWorkflow(id: number) {
    return del(`/workflows/${id}/star`)
  }

  function getComments(workflowId: number, page = 1, pageSize = 20) {
    return get(`/workflows/${workflowId}/comments`, { page: String(page), page_size: String(pageSize) })
  }
  function createComment(workflowId: number, content: string, parentId?: number) {
    return post(`/workflows/${workflowId}/comments`, { content, parent_id: parentId || null })
  }
  function deleteComment(workflowId: number, commentId: number) {
    return del(`/workflows/${workflowId}/comments/${commentId}`)
  }

  function starModel(civitaiModelId: number) {
    return post(`/models/${civitaiModelId}/star`)
  }
  function unstarModel(civitaiModelId: number) {
    return del(`/models/${civitaiModelId}/star`)
  }
  function isModelStarred(civitaiModelId: number) {
    return get(`/models/${civitaiModelId}/starred`)
  }

	return {
		register, login, me, verifyEmail, resendCode, updateSettings, updateProfile, getAltchaEnabled,
		getUser, getUserWorkflows, getUserFavorites,
		searchModels, getModel, getModelSummary, getModelVersion, downloadByURL,
		listWorkflows, getWorkflow, createWorkflow, updateWorkflow, deleteWorkflow,
		likeWorkflow, unlikeWorkflow, starWorkflow, unstarWorkflow,
		getComments, createComment, deleteComment,
		starModel, unstarModel, isModelStarred,
		upload,
	}
}

export interface ApiResponse {
  code: number
  message: string
  data: any
}
