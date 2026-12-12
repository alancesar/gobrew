import { Camera, Plus } from "lucide-react";
import type { BrewReport, Recipe, StepState } from "../../api/types";
import { nextRow, type BoilRow } from "../../lib/brewDay";
import { formatDay, formatTimer, stageLabel } from "../../lib/format";
import { buttonPrimary } from "../Dialog";
import { StepTimer } from "./StepTimer";

/** The brew day on a phone: the step in progress, the next addition and two big actions. */
export function QuickBrew({
  recipe,
  number,
  brewedOn,
  brew,
  current,
  next,
  rows,
  boilRunning,
  boilSeconds,
  stepBusy,
  additionBusy,
  stepFailed,
  additionFailed,
  onStart,
  onComplete,
  onToggle,
  onMeasure,
  onIncident,
}: {
  recipe: Recipe;
  number: number;
  brewedOn?: string;
  brew: BrewReport;
  current?: StepState;
  next?: StepState;
  rows: BoilRow[];
  boilRunning: boolean;
  boilSeconds: number;
  stepBusy: boolean;
  additionBusy: boolean;
  stepFailed: boolean;
  additionFailed: boolean;
  onStart: (stage: string) => void;
  onComplete: () => void;
  onToggle: (row: BoilRow) => void;
  onMeasure: () => void;
  onIncident: () => void;
}) {
  const steps = brew.steps;
  const position = current ? steps.indexOf(current) + 1 : (brew.steps_done ?? 0);
  const upcoming = boilRunning ? nextRow(rows) : undefined;

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-col gap-3">
        <span className="self-start rounded-full bg-primary-soft px-2.5 py-0.5 text-xs font-medium text-primary">
          Lote #{String(number).padStart(2, "0")}
          {brewedOn && ` · ${formatDay(brewedOn)}`} · etapa {Math.min(position, steps.length)} de {steps.length}
        </span>
        <div role="progressbar" aria-label="Etapas" aria-valuenow={brew.steps_done ?? 0} aria-valuemin={0} aria-valuemax={steps.length} className="flex gap-1">
          {steps.map((s) => (
            <span key={s.stage} className={`h-1 flex-1 rounded-full ${s.status === "done" ? "bg-foreground" : s.status === "current" ? "bg-primary" : "bg-border"}`} />
          ))}
        </div>
      </div>

      {current ? (
        <StepTimer
          key={current.stage}
          compact
          step={current}
          number={position}
          plannedMinutes={current.stage === "boil" ? recipe.equipment.boil_time_min : undefined}
          busy={stepBusy}
          onComplete={onComplete}
        />
      ) : (
        <div className="flex flex-col gap-3 rounded-2xl bg-foreground p-5 text-white">
          <span className="text-xs font-medium uppercase tracking-[0.06em] text-white/60">
            {next ? "Nenhuma etapa em andamento" : "Brassagem concluída"}
          </span>
          <p className="text-xl font-semibold">{next ? `Próxima: ${stageLabel(next.stage)}` : "Tudo registrado"}</p>
          {next && (
            <button type="button" disabled={stepBusy} onClick={() => onStart(next.stage)} className="flex h-11 items-center justify-center rounded-md bg-white text-sm font-medium text-foreground disabled:opacity-60">
              Iniciar {stageLabel(next.stage).toLowerCase()}
            </button>
          )}
        </div>
      )}
      {stepFailed && <p role="alert" className="text-sm text-destructive">Não foi possível salvar a etapa.</p>}

      {upcoming && (
        <div className="flex items-center gap-3 rounded-xl border border-border p-3">
          <span className="grid size-14 shrink-0 place-items-center rounded-lg bg-primary-soft font-mono text-primary">
            <span className="text-lg font-semibold leading-none">{upcoming.minute}</span>
            <span className="text-[10px]">min</span>
          </span>
          <span className="flex min-w-0 flex-1 flex-col">
            <span className="truncate text-sm font-semibold">{upcoming.label.split(" · ").slice(0, 2).join(" · ")}</span>
            <span className="text-xs text-muted-foreground">
              {boilSeconds > upcoming.mark ? "Atrasada" : "Próxima adição"} em {formatTimer(upcoming.mark)}
            </span>
          </span>
          <button
            type="button"
            disabled={additionBusy}
            onClick={() => onToggle(upcoming)}
            aria-label={`Feito: ${upcoming.label}`}
            className="h-10 rounded-md bg-muted px-4 text-sm font-medium disabled:opacity-60"
          >
            Feito
          </button>
        </div>
      )}
      {additionFailed && <p role="alert" className="text-sm text-destructive">Não foi possível salvar a adição.</p>}

      <div className="grid grid-cols-2 gap-3">
        <button type="button" onClick={onMeasure} className={`${buttonPrimary} h-12 justify-center`}>
          <Plus className="size-4" /> Nova medição
        </button>
        <button type="button" onClick={onIncident} className="flex h-12 items-center justify-center gap-2 rounded-md border border-border text-sm font-medium hover:bg-muted">
          <Camera className="size-4" /> Ocorrência / foto
        </button>
      </div>
    </div>
  );
}
