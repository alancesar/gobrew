import { Check } from "lucide-react";
import type { StepState } from "../../api/types";
import { formatBrewTime, formatClock, stageLabel } from "../../lib/format";
import { stageHint } from "../../lib/brewDay";

export function StepList({
  steps,
  done,
  elapsedSeconds,
  currentHint,
  busy,
  onStart,
}: {
  steps: StepState[];
  done: number;
  elapsedSeconds: number;
  /** The sub-line of the step in progress, such as "28 de 60 min". */
  currentHint?: string;
  busy: boolean;
  onStart: (stage: string) => void;
}) {
  return (
    <section aria-label="Dia de brassagem" className="flex flex-col gap-1 rounded-lg border border-border px-3 py-4">
      <div className="flex justify-between px-2 pb-3 pt-1">
        <h2 className="text-[11px] font-medium uppercase tracking-[0.06em] text-muted-foreground">Dia de brassagem</h2>
        <span className="font-mono text-xs text-muted-foreground">
          {done}/{steps.length}
          {elapsedSeconds > 0 && ` · ${formatBrewTime(elapsedSeconds)}`}
        </span>
      </div>
      <ol className="flex flex-col gap-1">
        {steps.map((s, i) => {
          const current = s.status === "current";
          const finished = s.status === "done";
          const clock = finished ? s.completed_at : s.started_at;

          const body = (
            <>
              <span
                className={`grid size-6 shrink-0 place-items-center rounded-full ${
                  finished ? "bg-foreground text-white" : current ? "bg-primary text-white" : "border-[1.5px] border-border text-muted-foreground"
                }`}
              >
                {finished ? <Check className="size-3" strokeWidth={3.5} /> : <span className="font-mono text-xs font-semibold">{i + 1}</span>}
              </span>
              <span className="flex min-w-0 flex-1 flex-col text-left">
                <span className={`text-sm leading-[18px] ${finished ? "font-medium" : current ? "font-semibold" : "text-muted-foreground"}`}>
                  {stageLabel(s.stage)}
                </span>
                {(finished || current) && (
                  <span className={`text-xs ${current ? "text-primary" : "text-muted-foreground"}`}>
                    {current && currentHint ? currentHint : stageHint[s.stage]}
                  </span>
                )}
              </span>
              {clock && <span className={`font-mono text-xs ${current ? "text-primary" : "text-muted-foreground"}`}>{formatClock(clock)}</span>}
            </>
          );

          const row = `flex w-full items-center gap-3 rounded-md p-2 ${current ? "bg-primary-soft" : ""}`;

          return (
            <li key={s.stage}>
              {s.status === "pending" ? (
                <button
                  type="button"
                  aria-label={`Iniciar ${stageLabel(s.stage)}`}
                  title="Iniciar esta etapa"
                  disabled={busy}
                  onClick={() => onStart(s.stage)}
                  className={`${row} hover:bg-muted disabled:opacity-60`}
                >
                  {body}
                </button>
              ) : (
                <div aria-current={current ? "step" : undefined} className={row}>{body}</div>
              )}
            </li>
          );
        })}
      </ol>
    </section>
  );
}
