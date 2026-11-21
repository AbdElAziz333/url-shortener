import { Outlet } from "react-router-dom"
import { useAuth } from "../context/AuthContext"

// Used for pages that work for both guests and users. It waits until the
// session check finishes, and remounts the page when the identity switches
// (guest <-> user) so stale data from the previous identity never lingers.
export function AuthGate() {
    const { user, loading } = useAuth()

    if (loading) return <div>Loading...</div>

    return <Outlet key={user ? "user" : "guest"} />
}