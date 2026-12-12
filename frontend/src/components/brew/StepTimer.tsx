import { Pause, Play } from "lucide-react";
import { useState } from "react";
import type { StepState } from "../../api/types";
import { buttonGhost } from "../Dialog";
import { elapsedSeconds } from "../../lib/brewDay";
import { formatBrewTime, formatTimer, stageLabel } from "../../lib/format";
import { useNow } from "../../lib/useNow";

/**
 * The step in progress with its timer. A pause lives only here: the API keeps
 * the start and completion of a step, not the breaks in between.
 */
export function StepTimer({
  step,
  number,
  plannedMinutes,
  busy,
  compact,
  onComplete,
}: {
  step: StepState;
  number: number;
  /** Planned length in minutes, when the step has one (the boil). */
  plannedMinutes?: number;
  busy: boolean;
  /** The dark, full-width card of the mobile layout. */
  compact?: boolean;
  onComplete: () => void;
}) {
  const [pausedAt, setPausedAt] = useState<number>();
  const [pausedMs, setPausedMs] = useState(0);
  const now = useNow(1000, pausedAt === undefined);
  const at = pausedAt ?? now;
  const seconds = elapsedSeconds(step.started_at, at, pausedMs);
  const planned = plannedMinutes ? plannedMinutes * 60 : undefined;
  const progress = planned ? Math.min(1, seconds / planned) : undefined;

  const toggle = () => {
    if (pausedAt === undefined) {
      setPausedAt(Date.now());
    } else {
      setPausedMs((ms) => ms + Date.now() - pausedAt);
      setPausedAt(undefined);
    }
  };

  if (compact) {
    return (
      <div className="flex flex-col gap-4 rounded-2xl bg-foreground p-5 text-white">
        <div className="flex items-center justify-between text-xs font-medium uppercase tracking-[0.06em] text-white/60">
          <span>{stageLabel(step.stage)}{pausedAt !== undefined && " · pausada"}</span>
          <span>{planned ? `${Math.floor(seconds / 60)} / ${plannedMinutes} min` : "sem meta de tempo"}</span>
        </div>
        <span aria-label="Tempo da etapa" className="font-mono text-[72px] font-semibold leading-none tracking-[-0.04em]">
          {formatTimer(seconds)}
        </span>
        {progress !== undefined && (
          <div role="progressbar" aria-valuenow={Math.round(progress * 100)} aria-valuemin={0} aria-valuemax={100} className="h-1.5 rounded-full bg-white/20">
            <div className="h-1.5 rounded-full bg-primary" style={{ width: `${progress * 100}%` }} />
          </div>
        )}
        <div className="flex gap-2">
          <button type="button" onClick={toggle} className="flex h-11 flex-1 items-center justify-center gap-2 rounded-md border border-white/30 text-sm font-medium">
            {pausedAt === undefined ? <><Pause className="size-4" /> Pausar</> : <><Play className="size-4" /> Retomar</>}
          </button>
          <button type="button" onClick={onComplete} disabled={busy} className="flex h-11 flex-[2] items-center justify-center rounded-md bg-white text-sm font-medium text-foreground disabled:opacity-60">
            Concluir etapa
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="flex items-center gap-6 border-b border-border p-6">
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <div className="text-[11px] font-medium uppercase tracking-[0.06em] text-primary">
          Etapa {number} · {stageLabel(step.stage)}
          {pausedAt !== undefined && " · pausada"}
        </div>
        <div className="flex items-baseline gap-2.5">
          <span aria-label="Tempo da etapa" className="font-mono text-[56px] font-semibold leading-none tracking-[-0.04em]">
            {formatTimer(seconds)}
          </span>
          <span className="text-[15px] text-muted-foreground">
            {planned ? `de ${formatBrewTime(planned)}` : "sem meta de tempo"}
          </span>
        </div>
        {progress !== undefined && (
          <div role="progressbar" aria-valuenow={Math.round(progress * 100)} aria-valuemin={0} aria-valuemax={100} className="mt-3 h-1.5 rounded-full bg-muted">
            <div className="h-1.5 rounded-full bg-primary" style={{ width: `${progress * 100}%` }} />
          </div>
        )}
      </div>
      <div className="flex flex-col gap-2">
        <button type="button" onClick={toggle} className={`${buttonGhost} h-10 justify-center`}>
          {pausedAt === undefined ? <><Pause className="size-4" /> Pausar</> : <><Play className="size-4" /> Retomar</>}
        </button>
        <button
          type="button"
          onClick={onComplete}
          disabled={busy}
          className="flex h-10 items-center justify-center rounded-md bg-foreground px-4 text-sm font-medium text-white hover:opacity-90 disabled:opacity-60"
        >
          Concluir etapa
        </button>
      </div>
    </div>
  );
}
