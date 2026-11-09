// Shared form rules for creating and editing links.

export const MAX_DESCRIPTION_LENGTH = 2048

// The backend requires the expiry to be tomorrow or later (UTC),
// so compare calendar dates in UTC rather than timestamps.
const todayUTC = () => new Date().toISOString().slice(0, 10)

export function validateExpiry(v: string | null | undefined): true | string {
    return !v || v > todayUTC() || "must be tomorrow or later"
}

// Empty number input -> null instead of NaN / "".
export function parseMaxClicks(v: unknown): number | null {
    return v === "" || v == null ? null : Number(v)
}

export function validateMaxClicks(v: number | null | undefined): true | string {
    return v == null || (Number.isInteger(v) && v > 0) || "must be a whole number greater than 0"
}

export const descriptionRules = {
    maxLength: { value: MAX_DESCRIPTION_LENGTH, message: "description is too long" },
}