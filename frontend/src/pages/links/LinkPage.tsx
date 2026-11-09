import { useEffect, useState } from "react"
import { Link, useNavigate, useParams } from "react-router-dom"
import { deleteLink, getLink, updateLink } from "../../services/linkService"
import { formatDate } from "../../utils/date"
import { formatClicks, formatOptionalDate } from "../../utils/linkFormat"
import UpdateLink from "../../components/UpdateLink"
import type { LinkDto, UpdateLinkRequest } from "../../types/linkTypes"
import "../../styles/ui.css"

const SHORT_URL_BASE = "http://localhost:8082"

export default function LinkPage() {
    const { code } = useParams<{ code: string }>()
    const navigate = useNavigate()

    const [link, setLink] = useState<LinkDto | null>(null)
    const [loading, setLoading] = useState(true)
    const [error, setError] = useState("")

    useEffect(() => {
        if (!code) return
        let cancelled = false

        async function load(code: string) {
            setLoading(true)
            setError("")

            try {
                const data = await getLink(code)
                if (!cancelled) setLink(data)
            } catch (err) {
                console.error("error fetching link:", err)
                if (!cancelled) setError("Failed to load link")
            } finally {
                if (!cancelled) setLoading(false)
            }
        }

        load(code)
        return () => {
            cancelled = true
        }
    }, [code])

    async function handleUpdateLink(request: UpdateLinkRequest): Promise<boolean> {
        if (!code) return false

        setError("")
        try {
            setLink(await updateLink(code, request))
            return true
        } catch (err) {
            console.error("error updating link:", err)
            setError("Failed to update link")
            return false
        }
    }

    async function handleDelete() {
        if (!code) return

        setError("")
        try {
            await deleteLink(code)
            navigate("/links")
        } catch (err) {
            console.error("error deleting link:", err)
            setError("Failed to delete link")
        }
    }

    if (loading) return <div className="page"><p className="muted">Loading...</p></div>

    const shortUrl = link ? `${SHORT_URL_BASE}/${link.code}` : ""

    return (
        <div className="page">
            <header className="page-header">
                <h1 className="page-title">{link ? link.code : "Link"}</h1>
                {link && (
                    <span className={`badge ${link.isActive ? "badge-active" : "badge-inactive"}`}>
                        {link.isActive ? "Active" : "Inactive"}
                    </span>
                )}
            </header>

            {error && <p className="alert" role="alert">{error}</p>}

            {link && (
                <div className="card">
                    <dl className="detail-list">
                        <dt>Short URL</dt>
                        <dd><a href={shortUrl} target="_blank" rel="noopener noreferrer">{shortUrl}</a></dd>

                        <dt>Original URL</dt>
                        <dd><a href={link.originalUrl} target="_blank" rel="noopener noreferrer">{link.originalUrl}</a></dd>

                        <dt>Description</dt>
                        <dd>{link.description || <span className="muted">none</span>}</dd>

                        <dt>Clicks</dt>
                        <dd>{formatClicks(link.clickCount, link.maxClicks)}</dd>

                        <dt>Max clicks</dt>
                        <dd>{link.maxClicks ?? "unlimited"}</dd>

                        <dt>Expires</dt>
                        <dd>{formatOptionalDate(link.expiresAt, "never")}</dd>

                        <dt>Last accessed</dt>
                        <dd>{formatOptionalDate(link.lastAccessedAt, "never")}</dd>

                        <dt>Created</dt>
                        <dd>{formatDate(link.createdAt)}</dd>

                        <dt>Last updated</dt>
                        <dd>{formatDate(link.updatedAt)}</dd>
                    </dl>

                    <div className="btn-row">
                        <UpdateLink link={link} onSubmit={handleUpdateLink} />
                        <button className="btn btn-danger" onClick={handleDelete}>delete</button>
                    </div>
                </div>
            )}

            <nav className="page-nav">
                <Link to="/links">My links</Link>
                <Link to="/home">Home</Link>
            </nav>
        </div>
    )
}