import { Check } from "lucide-react";
import type { BoilRow } from "../../lib/brewDay";
import { nextRow } from "../../lib/brewDay";
import { formatClock, formatTimer } from "../../lib/format";

/** The boil additions of the recipe, to tick as they go in. */
export function BoilSchedule({
  rows,
  boilDone,
  running,
  seconds,
  busy,
  onToggle,
}: {
  rows: BoilRow[];
  boilDone: boolean;
  /** Whether the boil is in progress: only then is a row the next one. */
  running: boolean;
  /** Seconds on the boil timer, to tell a late addition. */
  seconds: number;
  busy: boolean;
  onToggle: (row: BoilRow) => void;
}) {
  const next = nextRow(rows);

  if (rows.length === 0) {
    return <p className="px-6 py-4 text-sm text-muted-foreground">A receita não tem adições na fervura.</p>;
  }

  return (
    <ul aria-label="Cronograma da fervura" className="flex flex-col py-2">
      {rows.map((r) => {
        const added = r.addedAt !== undefined;
        const isNext = running && r === next;
        const late = !added && running && seconds > r.mark;

        return (
          <li
            key={r.key}
            className={`flex items-center gap-4 px-6 py-3 ${isNext ? "border-l-[3px] border-primary bg-primary-soft" : ""}`}
          >
            <span className={`w-14 shrink-0 font-mono text-sm font-semibold ${isNext ? "text-primary" : added ? "text-muted-foreground" : ""}`}>
              {r.minute} min
            </span>
            <button
              type="button"
              role="checkbox"
              aria-checked={added}
              disabled={busy}
              onClick={() => onToggle(r)}
              aria-label={`${r.label}: ${added ? "desmarcar" : "marcar como adicionado"}`}
              className={`grid size-5 shrink-0 place-items-center rounded-full border-[1.5px] disabled:opacity-60 ${
                added ? "border-foreground bg-foreground text-white" : isNext ? "border-primary" : "border-border"
              }`}
            >
              {added && <Check className="size-[11px]" strokeWidth={3.5} />}
            </button>
            <span className={`min-w-0 flex-1 text-sm ${added ? "text-muted-foreground line-through" : isNext ? "font-medium" : ""}`}>{r.label}</span>
            <span
              className={`w-[120px] shrink-0 text-right font-mono text-xs ${
                late ? "font-semibold text-destructive" : isNext ? "font-semibold text-primary" : "text-muted-foreground"
              }`}
            >
              {added ? `adicionado ${formatClock(r.addedAt!)}` : late ? `atrasado · ${formatTimer(r.mark)}` : `em ${formatTimer(r.mark)}`}
            </span>
          </li>
        );
      })}
      <li className="flex items-center gap-4 px-6 py-3">
        <span className="w-14 shrink-0 font-mono text-sm font-semibold">0 min</span>
        <span
          aria-hidden
          className={`size-5 shrink-0 rounded-full border-[1.5px] ${boilDone ? "border-foreground bg-foreground" : "border-border"}`}
        />
        <span className={`min-w-0 flex-1 text-sm ${boilDone ? "text-muted-foreground line-through" : ""}`}>Desligar o fogo · concluir a fervura</span>
        <span className="w-[120px] shrink-0" />
      </li>
    </ul>
  );
}
