import axios, { type AxiosError, type InternalAxiosRequestConfig } from "axios"

const API_GATEWAY_URL = import.meta.env.VITE_API_GATEWAY_URL

export const ACCESS_TOKEN_KEY = "access_token"
export const SESSION_EXPIRED_EVENT = "auth:session-expired"

// Auth endpoints where a 401 is a real answer, not an expired token.
const NO_REFRESH_PATHS = ["/login", "/signup", "/refresh", "/logout"]

type RetriableConfig = InternalAxiosRequestConfig & { _retry?: boolean }

let refreshPromise: Promise<string> | null = null

// Single-flight: concurrent 401s share one refresh call, which matters because
// the backend rotates refresh tokens (the old one is consumed on use).
export function refreshAccessToken(): Promise<string> {
    refreshPromise ??= axios
        .post(`${API_GATEWAY_URL}/auth/refresh`, null, { withCredentials: true })
        .then((res) => {
            const token = res.headers["access_token"] as string | undefined
            if (!token) throw new Error("refresh response has no access token")
            localStorage.setItem(ACCESS_TOKEN_KEY, token)
            return token
        })
        .finally(() => {
            refreshPromise = null
        })
    return refreshPromise
}

function createApi(path: string) {
    const instance = axios.create({
        baseURL: `${API_GATEWAY_URL}${path}`,
        withCredentials: true, // needed for the guest_id and refresh_token cookies
    })

    instance.interceptors.request.use((config) => {
        const token = localStorage.getItem(ACCESS_TOKEN_KEY)
        if (token) {
            config.headers.Authorization = `Bearer ${token}`
        }
        return config
    })

    instance.interceptors.response.use(undefined, async (error: AxiosError) => {
        const original = error.config as RetriableConfig | undefined

        const sentToken = !!original?.headers?.Authorization
        const shouldRefresh =
            error.response?.status === 401 &&
            original &&
            !original._retry &&
            sentToken &&
            !NO_REFRESH_PATHS.includes(original.url ?? "")

        if (!shouldRefresh) throw error

        original._retry = true
        try {
            const token = await refreshAccessToken()
            original.headers.Authorization = `Bearer ${token}`
            return await instance(original)
        } catch (retryErr) {
            // Refresh failed: the session is gone. Fall back to guest.
            if (axios.isAxiosError(retryErr) && retryErr.response?.status === 401) {
                localStorage.removeItem(ACCESS_TOKEN_KEY)
                window.dispatchEvent(new Event(SESSION_EXPIRED_EVENT))
            }
            throw retryErr
        }
    })

    return instance
}

export const authServiceApi = createApi("/auth")
export const linkServiceApi = createApi("/shortener/api/links")