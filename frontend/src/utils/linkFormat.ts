import { formatDate } from "./date"

// Renders a nullable ISO date, or a fallback such as "never".
export function formatOptionalDate(value: string | null | undefined, fallback: string): string {
    return value ? formatDate(value) : fallback
}

// "3 / 10" when the link has a click limit, otherwise just "3".
export function formatClicks(count: number, max: number | null): string {
    return max == null ? String(count) : `${count} / ${max}`
}