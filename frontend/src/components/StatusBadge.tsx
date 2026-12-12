import type { Batch } from "../api/types";
import { statusLabel } from "../lib/format";

const tone: Record<Batch["status"], string> = {
  planned: "border border-border bg-background text-foreground",
  brew_day: "bg-primary-soft text-primary",
  fermenting: "bg-info-soft text-info",
  conditioning: "bg-primary-soft text-primary",
  completed: "bg-success-soft text-success",
};

export function StatusBadge({ batch, score }: { batch: Batch; score?: number | null }) {
  return (
    <span
      className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ${tone[batch.status]}`}
    >
      {statusLabel(batch, score)}
    </span>
  );
}
