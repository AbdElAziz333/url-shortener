import axios from "axios"
import { Link, useNavigate } from "react-router-dom"
import { useForm, type SubmitHandler } from "react-hook-form"
import { createLink } from "../../services/linkService"
import { toISO } from "../../utils/date"
import { descriptionRules, parseMaxClicks, validateExpiry, validateMaxClicks } from "../../utils/linkValidation"
import type { CreateLinkRequest } from "../../types/linkTypes"
import "../../styles/ui.css"

// Mirrors the backend rule (and the DB CHECK constraint) for link codes.
const CODE_PATTERN = /^[a-z0-9_-]{4,50}$/

export default function CreateLinkPage() {
    const navigate = useNavigate()
    const {
        register,
        handleSubmit,
        setError,
        formState: { errors, isSubmitting },
    } = useForm<CreateLinkRequest>()

    const onSubmit: SubmitHandler<CreateLinkRequest> = async (data) => {
        try {
            const link = await createLink({
                code: data.code?.trim() || null,
                originalUrl: data.originalUrl,
                description: data.description?.trim() || null,
                maxClicks: data.maxClicks ?? null,
                expiresAt: data.expiresAt ? toISO(data.expiresAt) || null : null,
            })
            navigate(`/link/${link.code}`)
        } catch (err) {
            console.error("error creating link:", err)
            // 409 = the custom code is already taken
            if (axios.isAxiosError(err) && err.response?.status === 409) {
                setError("code", { message: "this code is already in use" })
            } else {
                setError("root", { message: "Failed to create link" })
            }
        }
    }

    return (
        <div className="page">
            <header className="page-header">
                <h1 className="page-title">Create link</h1>
            </header>

            <form className="card form" onSubmit={handleSubmit(onSubmit)}>
                {errors.root && <p className="alert" role="alert">{errors.root.message}</p>}

                <label className="field">
                    <span className="field-label">Original URL</span>
                    <input
                        className="input"
                        type="url"
                        placeholder="https://example.com"
                        {...register("originalUrl", {
                            required: "url is required",
                            pattern: { value: /^https?:\/\/.+/, message: "must start with http:// or https://" },
                            maxLength: { value: 2048, message: "url is too long" },
                        })}
                    />
                    {errors.originalUrl && <p className="field-error" role="alert">{errors.originalUrl.message}</p>}
                </label>

                <label className="field">
                    <span className="field-label">Custom code <span className="muted">(optional)</span></span>
                    <input
                        className="input"
                        type="text"
                        placeholder="my-alias (generated if empty)"
                        autoComplete="off"
                        {...register("code", {
                            validate: (v) =>
                                !v?.trim() ||
                                CODE_PATTERN.test(v.trim()) ||
                                "4-50 characters: lowercase letters, digits, _ or -",
                        })}
                    />
                    {errors.code && <p className="field-error" role="alert">{errors.code.message}</p>}
                </label>

                <label className="field">
                    <span className="field-label">Description <span className="muted">(optional)</span></span>
                    <input
                        className="input"
                        type="text"
                        placeholder="What is this link for?"
                        {...register("description", descriptionRules)}
                    />
                    {errors.description && <p className="field-error" role="alert">{errors.description.message}</p>}
                </label>

                <label className="field">
                    <span className="field-label">Max clicks <span className="muted">(optional)</span></span>
                    <input
                        className="input"
                        type="number"
                        min={1}
                        step={1}
                        placeholder="unlimited"
                        {...register("maxClicks", { setValueAs: parseMaxClicks, validate: validateMaxClicks })}
                    />
                    {errors.maxClicks && <p className="field-error" role="alert">{errors.maxClicks.message}</p>}
                </label>

                <label className="field">
                    <span className="field-label">Expires on <span className="muted">(optional)</span></span>
                    <input className="input" type="date" {...register("expiresAt", { validate: validateExpiry })} />
                    {errors.expiresAt && <p className="field-error" role="alert">{errors.expiresAt.message}</p>}
                </label>

                <button className="btn btn-primary" type="submit" disabled={isSubmitting}>
                    {isSubmitting ? "Creating..." : "Create link"}
                </button>
            </form>

            <nav className="page-nav">
                <Link to="/links">My links</Link>
                <Link to="/home">Home</Link>
            </nav>
        </div>
    )
}