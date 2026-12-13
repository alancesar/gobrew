import { TriangleAlert } from "lucide-react";
import { useState } from "react";
import { Link } from "react-router-dom";
import type { Batch, Measurement, Recipe } from "../../api/types";
import { api, type BatchBody } from "../../api/client";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { boilRows, brewMeasurements, currentStep, elapsedSeconds, nextStep } from "../../lib/brewDay";
import { today } from "../../lib/datetime";
import { useBatchLog, useBatchReport } from "../../lib/queries";
import { formatBrewTime, stageLabel } from "../../lib/format";
import { useLogbook } from "../../lib/useLogbook";
import { useNow } from "../../lib/useNow";
import { useIsMobile } from "../../lib/useIsMobile";
import { useUnits } from "../../lib/units";
import { buttonGhost, buttonPrimary } from "../Dialog";
import { batchBody } from "../recipe/ChecklistCard";
import { BoilSchedule } from "./BoilSchedule";
import { DayLog } from "./DayLog";
import { IncidentDialog, severityLabel } from "./IncidentDialog";
import { MeasurementDialog } from "./MeasurementDialog";
import { PendingCard } from "./PendingCard";
import { QuickBrew } from "./QuickBrew";
import { PlannedActual } from "./PlannedActual";
import { StepList } from "./StepList";
import { StepTimer } from "./StepTimer";

function Empty({ title, text, children }: { title: string; text: string; children?: React.ReactNode }) {
  return (
    <div className="flex flex-col items-center gap-3 rounded-lg border border-dashed border-ring py-20 text-center">
      <h2 className="text-lg font-semibold">{title}</h2>
      <p className="max-w-sm text-muted-foreground">{text}</p>
      {children}
    </div>
  );
}

/** Starts the brew day of a planned batch: it brews today. */
function StartBrewing({ batch }: { batch: Batch }) {
  const client = useQueryClient();
  const start = useMutation({
    mutationFn: () => api.updateBatch(batch.id, { ...batchBody(batch), brewed_on: today() } satisfies BatchBody),
    onSuccess: () => client.invalidateQueries(),
  });

  return (
    <Empty title={`Lote #${String(batch.number).padStart(2, "0")} ainda não foi brassado`} text="Ao iniciar, o lote passa a “Brassagem hoje” e as etapas ficam disponíveis.">
      <button type="button" className={buttonPrimary} onClick={() => start.mutate()} disabled={start.isPending}>Iniciar brassagem</button>
      {start.isError && <p role="alert" className="text-sm text-destructive">Não foi possível iniciar a brassagem.</p>}
    </Empty>
  );
}

export function BrewTab({ recipe, batch }: { recipe: Recipe; batch?: Batch }) {
  if (!batch) {
    return (
      <Empty title="Nenhum lote desta receita" text="Crie um lote para registrar o dia de brassagem.">
        <Link to="?tab=lotes" className={buttonGhost}>Ver lotes</Link>
      </Empty>
    );
  }

  if (batch.status === "planned") return <StartBrewing batch={batch} />;

  return <Brewing key={batch.id} recipe={recipe} batch={batch} />;
}

function Brewing({ recipe, batch }: { recipe: Recipe; batch: Batch }) {
  const { units } = useUnits();
  const report = useBatchReport(batch.id);
  const log = useBatchLog(batch.id);
  const { step, addition, measurement, removeMeasurement } = useLogbook(batch.id);
  const [editing, setEditing] = useState<Measurement | "new">();
  const [incident, setIncident] = useState(false);
  const mobile = useIsMobile();
  const now = useNow(1000, batch.status === "brew_day");

  if (report.isPending || log.isPending) return <p className="text-muted-foreground">Carregando…</p>;

  if (report.error || log.error || !report.data.brew) {
    return (
      <div className="flex flex-col items-center gap-3 py-24 text-center">
        <p role="alert" className="font-semibold text-destructive">Não foi possível carregar a brassagem.</p>
        <button type="button" className={buttonGhost} onClick={() => { report.refetch(); log.refetch(); }}>Tentar de novo</button>
      </div>
    );
  }

  const brew = report.data.brew;
  const steps = brew.steps;
  const current = currentStep(steps);
  const next = nextStep(steps);
  const boilMinutes = recipe.equipment.boil_time_min;
  const boil = steps.find((s) => s.stage === "boil");
  const rows = boilRows(brew.boil ?? [], recipe, units);
  const measurements = brewMeasurements(log.data.measurements);
  const takenPoints = new Set(log.data.measurements.flatMap((m) => (m.point && m.id !== (typeof editing === "object" ? editing.id : 0) ? [m.point] : [])));
  const brewIncidents = (report.data.incidents ?? []).filter((i) => steps.some((s) => s.stage === i.stage));
  const stamp = () => new Date().toISOString();
  const number = current ? steps.indexOf(current) + 1 : 0;
  const boilSeconds = boil?.status === "done" ? boilMinutes * 60 : elapsedSeconds(boil?.started_at, now);

  const startStep = (stage: string) => step.mutate([{ stage, body: { started_at: stamp() } }]);

  const completeStep = () => {
    if (!current) return;
    const at = stamp();
    const following = steps[steps.indexOf(current) + 1];
    step.mutate([
      { stage: current.stage, body: { started_at: current.started_at, completed_at: at } },
      ...(following?.status === "pending" ? [{ stage: following.stage, body: { started_at: at } }] : []),
    ]);
  };

  const hint = current
    ? current.stage === "boil"
      ? `${Math.floor(elapsedSeconds(current.started_at, now) / 60)} de ${boilMinutes} min`
      : formatBrewTime(elapsedSeconds(current.started_at, now))
    : undefined;

  const incidentsSection = brewIncidents.length > 0 && (
      <section aria-label="Ocorrências" className="flex flex-col gap-2.5 rounded-lg border border-border p-5">
        <h2 className="text-base font-semibold leading-5">Ocorrências</h2>
        <ul className="flex flex-col gap-2.5">
          {brewIncidents.map((i) => (
            <li key={i.id} className="flex flex-col gap-0.5 text-sm">
              <span className="font-medium">{i.title}</span>
              <span className="text-xs text-muted-foreground">
                {stageLabel(i.stage)} · {severityLabel[i.severity]}
                {i.photos.length > 0 && ` · ${i.photos.length} ${i.photos.length === 1 ? "foto" : "fotos"}`}
              </span>
            </li>
          ))}
        </ul>
      </section>
    );

  const dialogs = (
    <>
      {editing && (
        <MeasurementDialog
          measurement={editing === "new" ? undefined : editing}
          stage={current?.stage ?? "preparation"}
          units={units}
          takenPoints={takenPoints}
          wcf={batch.wort_correction}
          busy={measurement.isPending || removeMeasurement.isPending}
          failed={measurement.isError || removeMeasurement.isError}
          onClose={() => { measurement.reset(); removeMeasurement.reset(); setEditing(undefined); }}
          onSave={(body) => measurement.mutate({ id: editing === "new" ? undefined : editing.id, body }, { onSuccess: () => setEditing(undefined) })}
          onDelete={editing === "new" ? undefined : () => removeMeasurement.mutate(editing.id, { onSuccess: () => setEditing(undefined) })}
        />
      )}
      {incident && <IncidentDialog batchID={batch.id} stage={current?.stage ?? "preparation"} onClose={() => setIncident(false)} />}
    </>
  );

  if (mobile) {
    return (
      <div className="flex flex-col gap-6">
        <QuickBrew
          recipe={recipe}
          number={batch.number}
          brewedOn={batch.brewed_on}
          brew={brew}
          current={current}
          next={next}
          rows={rows}
          boilRunning={boil?.status === "current"}
          boilSeconds={boilSeconds}
          stepBusy={step.isPending}
          additionBusy={addition.isPending}
          stepFailed={step.isError}
          additionFailed={addition.isError}
          onStart={startStep}
          onComplete={completeStep}
          onToggle={(r) => addition.mutate({ kind: r.kind, index: r.index, addedAt: r.addedAt ? null : stamp() })}
          onMeasure={() => setEditing("new")}
          onIncident={() => setIncident(true)}
        />
        <PlannedActual brew={brew} units={units} />
        <PendingCard brew={brew} />
        <div className="overflow-x-auto"><DayLog measurements={measurements} units={units} onAdd={() => setEditing("new")} onEdit={setEditing} /></div>
        {incidentsSection}
        {dialogs}
      </div>
    );
  }

  return (
    <div className="grid items-start gap-6 lg:grid-cols-[248px_minmax(0,1fr)_272px]">
      <StepList steps={steps} done={brew.steps_done ?? 0} elapsedSeconds={brew.elapsed_seconds} currentHint={hint} busy={step.isPending} onStart={startStep} />

      <div className="flex min-w-0 flex-col gap-6">
        <section aria-label="Etapa atual" className="flex flex-col rounded-lg border border-border">
          {current ? (
            <StepTimer key={current.stage} step={current} number={number} plannedMinutes={current.stage === "boil" ? boilMinutes : undefined} busy={step.isPending} onComplete={completeStep} />
          ) : (
            <div className="flex items-center gap-6 border-b border-border p-6">
              <div className="flex-1">
                <div className="text-[11px] font-medium uppercase tracking-[0.06em] text-primary">
                  {next ? "Nenhuma etapa em andamento" : "Brassagem concluída"}
                </div>
                <p className="mt-1 text-lg font-semibold">
                  {next ? `Próxima: ${stageLabel(next.stage)}` : `Tempo total ${formatBrewTime(brew.elapsed_seconds)}`}
                </p>
              </div>
              {next && (
                <button type="button" className={buttonPrimary} disabled={step.isPending} onClick={() => startStep(next.stage)}>
                  Iniciar {stageLabel(next.stage).toLowerCase()}
                </button>
              )}
            </div>
          )}
          {step.isError && <p role="alert" className="px-6 pt-3 text-sm text-destructive">Não foi possível salvar a etapa.</p>}
          <BoilSchedule
            rows={rows}
            boilDone={boil?.status === "done"}
            running={boil?.status === "current"}
            seconds={boilSeconds}
            busy={addition.isPending}
            onToggle={(r) => addition.mutate({ kind: r.kind, index: r.index, addedAt: r.addedAt ? null : stamp() })}
          />
          {addition.isError && <p role="alert" className="px-6 pb-3 text-sm text-destructive">Não foi possível salvar a adição.</p>}
        </section>

        <DayLog measurements={measurements} units={units} onAdd={() => setEditing("new")} onEdit={setEditing} />
      </div>

      <div className="flex flex-col gap-6">
        <PlannedActual brew={brew} units={units} />
        <PendingCard brew={brew} />
        <button type="button" onClick={() => setIncident(true)} className="flex items-center gap-2.5 rounded-lg border border-dashed border-ring px-4 py-3.5 text-sm text-muted-foreground hover:bg-muted">
          <TriangleAlert className="size-4" /> Registrar ocorrência ou foto
        </button>
        {incidentsSection}
      </div>

      {dialogs}
    </div>
  );
}
