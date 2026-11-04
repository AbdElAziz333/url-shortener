export interface LinkDto {
    code: string
    original_url: string
    expires_at: string | null
    is_active: boolean
    created_at: string
}

export interface CreateLinkRequest {
    original_url: string
    expires_at?: string | null
}

export interface UpdateExpiryRequest {
    expires_at: string | null
}