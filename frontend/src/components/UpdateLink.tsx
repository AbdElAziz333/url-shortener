import { useState } from "react"
import { useForm, type SubmitHandler } from "react-hook-form"
import { toISO } from "../utils/date"
import { descriptionRules, parseMaxClicks, validateExpiry, validateMaxClicks } from "../utils/linkValidation"
import type { LinkDto, UpdateLinkRequest } from "../types/linkTypes"
import "../styles/ui.css"

interface UpdateLinkProps {
    link: LinkDto
    // Resolves to true when the update succeeded.
    onSubmit: (request: UpdateLinkRequest) => Promise<boolean>
}

export default function UpdateLink({ link, onSubmit }: UpdateLinkProps) {
    const [open, setOpen] = useState(false)

    if (!open) {
        return <button className="btn" onClick={() => setOpen(true)}>edit link</button>
    }
    return <UpdateLinkForm link={link} onSubmit={onSubmit} onClose={() => setOpen(false)} />
}

// Mounted only while editing, so the defaults always reflect the current link.
function UpdateLinkForm({ link, onSubmit, onClose }: UpdateLinkProps & { onClose: () => void }) {
    const {
        register,
        handleSubmit,
        formState: { errors, isSubmitting },
    } = useForm<UpdateLinkRequest>({
        defaultValues: {
            description: link.description ?? "",
            maxClicks: link.maxClicks,
            expiresAt: link.expiresAt?.slice(0, 10) ?? "", // date input wants YYYY-MM-DD
        },
    })

    const submit: SubmitHandler<UpdateLinkRequest> = async (data) => {
        const ok = await onSubmit({
            description: data.description?.trim() || null,
            maxClicks: data.maxClicks ?? null,
            expiresAt: data.expiresAt ? toISO(data.expiresAt) || null : null,
        })
        if (ok) onClose()
    }

    return (
        <form className="form edit-form" onSubmit={handleSubmit(submit)}>
            <label className="field">
                <span className="field-label">Description</span>
                <input className="input" type="text" {...register("description", descriptionRules)} />
                {errors.description && <p className="field-error" role="alert">{errors.description.message}</p>}
            </label>

            <label className="field">
                <span className="field-label">Max clicks (empty = unlimited)</span>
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
                <span className="field-label">Expires on (empty = never)</span>
                <input className="input" type="date" {...register("expiresAt", { validate: validateExpiry })} />
                {errors.expiresAt && <p className="field-error" role="alert">{errors.expiresAt.message}</p>}
            </label>

            <div className="btn-row">
                <button className="btn btn-primary" type="submit" disabled={isSubmitting}>save</button>
                <button className="btn" type="button" onClick={onClose} disabled={isSubmitting}>cancel</button>
            </div>
        </form>
    )
}