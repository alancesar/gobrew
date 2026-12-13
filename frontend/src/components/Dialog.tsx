import { useEffect, useRef, type ReactNode } from "react";

/** A modal on the native <dialog>: Esc and the backdrop close it. */
export function Dialog({
  open,
  onClose,
  title,
  children,
}: {
  open: boolean;
  onClose: () => void;
  title: string;
  children: ReactNode;
}) {
  const ref = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    if (open && !el.open) el.showModal();
    if (!open && el.open) el.close();
  }, [open]);

  return (
    <dialog
      ref={ref}
      onClose={onClose}
      onClick={(e) => e.target === ref.current && onClose()}
      aria-label={title}
      className="m-auto w-[440px] max-w-[calc(100vw-32px)] rounded-xl border border-border bg-background p-0 text-foreground backdrop:bg-foreground/30 max-lg:m-0! max-lg:mt-auto! max-lg:max-h-[92dvh] max-lg:w-full max-lg:max-w-none max-lg:rounded-b-none max-lg:rounded-t-2xl"
    >
      {open && (
        <div className="flex flex-col gap-3.5 p-6 max-lg:px-5 max-lg:pb-8">
          <span aria-hidden className="mx-auto -mt-2 h-1 w-9 rounded-full bg-border lg:hidden" />
          <h2 className="text-lg font-semibold">{title}</h2>
          {children}
        </div>
      )}
    </dialog>
  );
}

export const field =
  "h-9 w-full rounded-md border border-input bg-background px-3 text-sm outline-none focus:border-ring";

export const buttonGhost =
  "flex h-9 items-center gap-2 rounded-md border border-border px-4 text-sm font-medium hover:bg-muted disabled:opacity-60";

export const buttonPrimary =
  "flex h-9 items-center gap-2 rounded-md bg-primary px-4 text-sm font-medium text-primary-foreground hover:opacity-90 disabled:opacity-60";

export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <label className="flex flex-1 flex-col gap-1 text-xs text-muted-foreground">
      {label}
      {children}
    </label>
  );
}
