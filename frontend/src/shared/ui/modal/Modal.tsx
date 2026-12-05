import { useEffect, useRef, type ReactNode } from 'react'

interface Props {
  open: boolean
  title: string
  onClose: () => void
  wide?: boolean
  /** Wider still, for code listings */
  code?: boolean
  /** A large scrolling dialog for forms: it ignores clicks on the backdrop so a stray click cannot throw away edits */
  form?: boolean
  /** A full-height form drawer anchored to the right edge. */
  drawer?: boolean
  children: ReactNode
}

/** Themed modal built on the native <dialog>: focus trap, Esc to close, inert page behind it. */
export function Modal({ open, title, onClose, wide, code, form, drawer, children }: Props) {
  const ref = useRef<HTMLDialogElement>(null)

  useEffect(() => {
    const dialog = ref.current
    if (!dialog) return
    if (open && !dialog.open) dialog.showModal()
    if (!open && dialog.open) dialog.close()
  }, [open])

  return (
    <dialog
      ref={ref}
      className={`modal ${wide ? 'modal-wide' : ''} ${code ? 'modal-code' : ''} ${form ? 'modal-form' : ''} ${drawer ? 'modal-drawer' : ''}`}
      aria-label={title}
      onCancel={(e) => {
        e.preventDefault() // Esc: let React state close it
        onClose()
      }}
      onMouseDown={(e) => {
        if (e.target === e.currentTarget && !form && !drawer) onClose() // press on the backdrop
      }}
    >
      {drawer ? (
        <div className="mb-4 flex items-start justify-between gap-4">
          <h2 className="modal-title min-w-0 wrap-anywhere">{title}</h2>
          <button type="button" className="btn-ghost" onClick={onClose}>Close</button>
        </div>
      ) : <h2 className="modal-title">{title}</h2>}
      {children}
    </dialog>
  )
}
