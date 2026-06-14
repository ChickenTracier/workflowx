export function useAPI() {
  const config = useRuntimeConfig()
  const base = config.public.apiBase
  const tokenCookie = useCookie('token')

  function authHeaders() {
    const token = tokenCookie.value
    return token ? { Authorization: `Bearer ${token}` } : {}
  }

  async function get(path: string, params?: Record<string, string>) {
    const query = params ? '?' + new URLSearchParams(params).toString() : ''
    const res = await $fetch<ApiResponse>(base + path + query, {
      headers: authHeaders(),
    })
    return res
  }

  async function post(path: string, body?: any) {
    const res = await $fetch<ApiResponse>(base + path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', ...authHeaders() },
      body,
    })
    return res
  }

  // Auth
  function register(username: string, email: string, password: string) {
    return post('/auth/register', { username, email, password })
  }
  function login(username: string, password: string) {
    return post('/auth/login', { username, password })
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

  function upload(path: string, form: FormData) {
    return $fetch<ApiResponse>(base + path, {
      method: 'POST',
      headers: authHeaders(),
      body: form,
    })
  }

  // Models (Civitai)
  function searchModels(params: Record<string, string>) {
    return get('/models/search', params)
  }
  function getModel(id: number) {
    return get(`/models/${id}`)
  }
  function getModelVersion(id: number) {
    return get(`/models/versions/${id}`)
  }
  function getDownloadURL(id: number, type = 'json') {
    const token = tokenCookie.value
    return $fetch<ApiResponse>(`${base}/models/download/${id}`, {
      headers: { Authorization: `Bearer ${token}` },
      params: { type },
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
    })
  }
  function deleteWorkflow(id: number) {
    return $fetch<ApiResponse>(`${base}/workflows/${id}`, {
      method: 'DELETE',
      headers: authHeaders(),
    })
  }
  function likeWorkflow(id: number) {
    return post(`/workflows/${id}/like`)
  }
  function unlikeWorkflow(id: number) {
    return $fetch<ApiResponse>(`${base}/workflows/${id}/like`, {
      method: 'DELETE',
      headers: authHeaders(),
    })
  }
  function starWorkflow(id: number) {
    return post(`/workflows/${id}/star`)
  }
  function unstarWorkflow(id: number) {
    return $fetch<ApiResponse>(`${base}/workflows/${id}/star`, {
      method: 'DELETE',
      headers: authHeaders(),
    })
  }

  return {
    register, login, me, verifyEmail, resendCode,
    searchModels, getModel, getModelVersion, getDownloadURL,
    listWorkflows, getWorkflow, createWorkflow, updateWorkflow, deleteWorkflow,
    likeWorkflow, unlikeWorkflow, starWorkflow, unstarWorkflow,
    upload,
  }
}

export interface ApiResponse {
  code: number
  message: string
  data: any
}
