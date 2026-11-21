import { useEffect, useState } from "react"
import { Link } from "react-router-dom"
import { deleteLink, getLinks } from "../../services/linkService"
import type { LinkDto } from "../../types/linkTypes"
import { formatDate } from "../../utils/date"
import { formatClicks, formatOptionalDate } from "../../utils/linkFormat"
import { useAuth } from "../../context/AuthContext"
import "../../styles/ui.css"
import "./LinksPage.css"

const PAGE_SIZE = 10

export default function LinksPage() {
    const { logout } = useAuth()
    const [links, setLinks] = useState<LinkDto[]>([])
    const [page, setPage] = useState(1)
    const [loading, setLoading] = useState(true)
    const [error, setError] = useState("")

    useEffect(() => {
        let cancelled = false // ignore stale responses when page changes / unmounts

        async function load() {
            setLoading(true)
            setError("")

            try {
                const data = await getLinks(PAGE_SIZE, (page - 1) * PAGE_SIZE)
                if (!cancelled) setLinks(data)
            } catch (err) {
                console.error("error fetching links:", err)
                if (!cancelled) setError("Failed to load links")
            } finally {
                if (!cancelled) setLoading(false)
            }
        }

        load()
        return () => {
            cancelled = true
        }
    }, [page])

    async function handleDelete(code: string) {
        setError("")
        try {
            await deleteLink(code)
            setLinks((prev) => prev.filter((l) => l.code !== code))
        } catch (err) {
            console.error("error deleting link:", err)
            setError("Failed to delete link")
        }
    }

    async function handleLogout() {
        try {
            await logout()
        } catch (err) {
            console.error("error logging out:", err)
        }
    }

    return (
        <div className="page">
            <header className="page-header">
                <h1 className="page-title">My links</h1>
                <Link to="/link/create" className="btn btn-primary">Create link</Link>
            </header>

            {error && <p className="alert" role="alert">{error}</p>}
            {loading && <p className="muted">Loading...</p>}
            {!loading && !error && links.length === 0 && <div className="card empty-state">No links yet</div>}

            <ul className="links-list">
                {links.map((link) => (
                    <li key={link.code} className="link-card">
                        <div className="link-card-top">
                            <Link to={`/link/${link.code}`} className="link-card-code">{link.code}</Link>
                            <button className="btn btn-danger btn-sm" onClick={() => handleDelete(link.code)}>delete</button>
                        </div>
                        <a
                            className="link-card-url"
                            href={link.originalUrl}
                            target="_blank"
                            rel="noopener noreferrer"
                        >
                            {link.originalUrl}
                        </a>
                        {link.description && <p className="link-card-description">{link.description}</p>}
                        <div className="link-card-meta">
                            <span>Clicks: {formatClicks(link.clickCount, link.maxClicks)}</span>
                            <span>Expires: {formatOptionalDate(link.expiresAt, "never")}</span>
                            <span>Last accessed: {formatOptionalDate(link.lastAccessedAt, "never")}</span>
                            <span>Created: {formatDate(link.createdAt)}</span>
                        </div>
                    </li>
                ))}
            </ul>

            <div className="pagination">
                <button className="btn btn-sm" onClick={() => setPage((p) => p - 1)} disabled={page === 1 || loading}>
                    Previous
                </button>
                <span>Page {page}</span>
                <button
                    className="btn btn-sm"
                    onClick={() => setPage((p) => p + 1)}
                    disabled={links.length < PAGE_SIZE || loading}
                >
                    Next
                </button>
            </div>

            <nav className="page-nav">
                <button className="btn btn-sm" onClick={handleLogout}>Logout</button>
            </nav>

            <nav className="page-nav">
                <Link to="/home">Home</Link>
            </nav>
        </div>
    )
}