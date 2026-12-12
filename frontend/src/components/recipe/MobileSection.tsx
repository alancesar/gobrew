import { ChevronRight } from "lucide-react";
import { useState, type ReactNode } from "react";
import { useIsMobile } from "../../lib/useIsMobile";

/**
 * On the mobile layout a section is a row with a one-line summary that opens
 * the full card in place; on desktop it is the card itself.
 */
export function MobileSection({ title, summary, children }: { title: string; summary: string; children: ReactNode }) {
  const mobile = useIsMobile();
  const [open, setOpen] = useState(false);

  if (!mobile) return <>{children}</>;

  return (
    <div className="border-b border-border">
      <button
        type="button"
        aria-expanded={open}
        onClick={() => setOpen(!open)}
        className="flex w-full items-center gap-3 py-4 text-left"
      >
        <span className="flex min-w-0 flex-1 flex-col gap-0.5">
          <span className="text-base font-semibold">{title}</span>
          <span className="truncate text-sm text-muted-foreground">{summary}</span>
        </span>
        <ChevronRight className={`size-4 shrink-0 text-muted-foreground transition-transform ${open ? "rotate-90" : ""}`} />
      </button>
      {open && <div className="-mx-1 overflow-x-auto pb-4">{children}</div>}
    </div>
  );
}
