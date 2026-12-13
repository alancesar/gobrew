import { Link } from "react-router-dom";
import { useState } from "react";
import { Alert, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";
import { Skeleton } from "@/components/ui/skeleton";
import type { Batch, EventState, MaturationAdditionState, Measurement, Recipe } from "../../api/types";
import { bands, chartData, lastReading } from "../../lib/fermentation";
import { useBatchLog, useBatchReport } from "../../lib/queries";
import { useLogbook } from "../../lib/useLogbook";
import { useUnits } from "../../lib/units";
import { IncidentDialog } from "../brew/IncidentDialog";
import { MeasurementDialog } from "../brew/MeasurementDialog";
import { AdditionDialog } from "./AdditionDialog";
import { EventDialog } from "./EventDialog";
import { Events } from "./Events";
import { FermentationChart } from "./FermentationChart";
import { IncidentsCard } from "./IncidentsCard";
import { Maturation } from "./Maturation";
import { MaturationSheet } from "./MaturationSheet";
import { Readings } from "./Readings";
import { Stats } from "./Stats";

function Waiting({ title, text, to, action }: { title: string; text: string; to: string; action: string }) {
  return (
    <Empty className="border border-dashed">
      <EmptyHeader>
        <EmptyTitle>{title}</EmptyTitle>
        <EmptyDescription>{text}</EmptyDescription>
      </EmptyHeader>
      <EmptyContent>
        <Button asChild variant="outline"><Link to={to}>{action}</Link></Button>
      </EmptyContent>
    </Empty>
  );
}

/** The fermentation and maturation of the latest batch of the recipe version. */
export function FermentTab({ recipe, batch }: { recipe: Recipe; batch?: Batch }) {
  if (!batch) {
    return <Waiting title="Nenhum lote desta receita" text="Crie um lote para acompanhar a fermentação." to="?tab=lotes" action="Ver lotes" />;
  }

  if (batch.status === "planned" || batch.status === "brew_day") {
    return (
      <Waiting
        title="A fermentação começa depois da brassagem"
        text="Meça a OG e registre a inoculação no dia de brassagem; as leituras aparecem aqui."
        to="?tab=brassagem"
        action="Ir para a brassagem"
      />
    );
  }

  return <Fermenting key={batch.id} recipe={recipe} batch={batch} />;
}

function Fermenting({ recipe, batch }: { recipe: Recipe; batch: Batch }) {
  const { units } = useUnits();
  const report = useBatchReport(batch.id);
  const log = useBatchLog(batch.id);
  const logbook = useLogbook(batch.id);
  const [reading, setReading] = useState<Measurement | "new">();
  const [event, setEvent] = useState<EventState | "new">();
  const [maturation, setMaturation] = useState(false);
  const [addition, setAddition] = useState<MaturationAdditionState | "new">();
  const [incident, setIncident] = useState(false);

  if (report.isPending || log.isPending) {
    return (
      <div className="flex flex-col gap-6" aria-label="Carregando a fermentação">
        <Skeleton className="h-28 w-full" />
        <Skeleton className="h-80 w-full" />
        <Skeleton className="h-64 w-full" />
      </div>
    );
  }

  const f = report.data?.fermentation;

  if (report.error || log.error || !f || !report.data) {
    return (
      <Alert variant="destructive">
        <AlertTitle>Não foi possível carregar a fermentação.</AlertTitle>
        <Button type="button" variant="outline" size="sm" className="mt-2" onClick={() => { report.refetch(); log.refetch(); }}>Tentar de novo</Button>
      </Alert>
    );
  }

  const last = lastReading(f.readings);
  const curve = chartData(f, units);
  const mat = report.data.maturation;
  const takenPoints = new Set(log.data.measurements.flatMap((m) => (m.point && (reading === "new" || reading === undefined || m.id !== reading.id) ? [m.point] : [])));
  const incidents = (report.data.incidents ?? []).filter((i) => ["fermentation", "maturation", "conditioning"].includes(i.stage));
  const eventRecord = event && event !== "new" ? log.data.events.find((e) => e.id === event.id) : undefined;
  const additionRecord = addition && addition !== "new" ? log.data.maturation_additions.find((a) => a.id === addition.id) : undefined;
  const close = (done: () => void, ...mutations: { reset: () => void }[]) => () => {
    mutations.forEach((m) => m.reset());
    done();
  };

  const mark = (e: EventState, which: "start" | "end") => {
    const now = new Date().toISOString();
    const rec = log.data.events.find((x) => x.id === e.id);
    if (!rec) return;

    logbook.event.mutate({
      id: e.id,
      body: {
        kind: rec.kind,
        start_day: rec.start_day,
        end_day: rec.end_day,
        started_at: which === "start" ? now : rec.started_at,
        ended_at: which === "end" ? now : rec.ended_at,
        description: rec.description,
        temperature_c: rec.temperature_c,
        hop: rec.hop,
        quantity_g: rec.quantity_g,
      },
    });
  };

  return (
    <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
      <div className="flex min-w-0 flex-col gap-6">
        <Stats report={report.data} last={last} units={units} />
        <Card role="region" aria-label="Curva de fermentação" className="gap-4">
          <div className="flex flex-col gap-0.5 px-6">
            <h2 className="text-base font-semibold leading-5">Curva de fermentação</h2>
            <p className="text-[13px] text-muted-foreground">Gravidade (leituras + projeção) e temperatura do fermentador</p>
          </div>
          <div className="px-3 lg:px-6">
            {curve.length === 0 ? (
              <p className="py-16 text-center text-sm text-muted-foreground">A curva aparece com a primeira leitura de gravidade.</p>
            ) : (
              <FermentationChart data={curve} bands={bands(f.events)} today={last?.day} units={units} />
            )}
          </div>
        </Card>
        <Readings readings={f.readings} wcf={batch.wort_correction} units={units} onAdd={() => setReading("new")} onEdit={setReading} />
      </div>

      <div className="flex flex-col gap-6">
        <Events
          events={f.events}
          recipe={recipe}
          units={units}
          busy={logbook.event.isPending}
          onAdd={() => setEvent("new")}
          onEdit={setEvent}
          onMark={mark}
        />
        {mat && <Maturation report={mat} units={units} onSetup={() => setMaturation(true)} onAddition={() => setAddition("new")} onEditAddition={setAddition} />}
        <IncidentsCard incidents={incidents} onAdd={() => setIncident(true)} />
      </div>

      {reading && (
        <MeasurementDialog
          measurement={reading === "new" ? undefined : reading}
          stage="fermentation"
          units={units}
          takenPoints={takenPoints}
          wcf={batch.wort_correction}
          busy={logbook.measurement.isPending || logbook.removeMeasurement.isPending}
          failed={logbook.measurement.isError || logbook.removeMeasurement.isError}
          onClose={close(() => setReading(undefined), logbook.measurement, logbook.removeMeasurement)}
          onSave={(body) => logbook.measurement.mutate({ id: reading === "new" ? undefined : reading.id, body }, { onSuccess: () => setReading(undefined) })}
          onDelete={reading === "new" ? undefined : () => logbook.removeMeasurement.mutate(reading.id, { onSuccess: () => setReading(undefined) })}
        />
      )}
      {event && (
        <EventDialog
          event={eventRecord}
          recipe={recipe}
          units={units}
          busy={logbook.event.isPending || logbook.removeEvent.isPending}
          failed={logbook.event.isError || logbook.removeEvent.isError}
          onClose={close(() => setEvent(undefined), logbook.event, logbook.removeEvent)}
          onSave={(body) => logbook.event.mutate({ id: eventRecord?.id, body }, { onSuccess: () => setEvent(undefined) })}
          onDelete={eventRecord ? () => logbook.removeEvent.mutate(eventRecord.id, { onSuccess: () => setEvent(undefined) }) : undefined}
        />
      )}
      {maturation && (
        <MaturationSheet
          maturation={mat?.maturation ?? null}
          units={units}
          busy={logbook.maturation.isPending || logbook.removeMaturation.isPending}
          failed={logbook.maturation.isError || logbook.removeMaturation.isError}
          onClose={close(() => setMaturation(false), logbook.maturation, logbook.removeMaturation)}
          onSave={(body) => logbook.maturation.mutate(body, { onSuccess: () => setMaturation(false) })}
          onDelete={() => logbook.removeMaturation.mutate(undefined, { onSuccess: () => setMaturation(false) })}
        />
      )}
      {addition && (
        <AdditionDialog
          addition={additionRecord}
          recipe={recipe}
          busy={logbook.maturationAddition.isPending || logbook.removeMaturationAddition.isPending}
          failed={logbook.maturationAddition.isError || logbook.removeMaturationAddition.isError}
          onClose={close(() => setAddition(undefined), logbook.maturationAddition, logbook.removeMaturationAddition)}
          onSave={(body) => logbook.maturationAddition.mutate({ id: additionRecord?.id, body }, { onSuccess: () => setAddition(undefined) })}
          onDelete={additionRecord ? () => logbook.removeMaturationAddition.mutate(additionRecord.id, { onSuccess: () => setAddition(undefined) }) : undefined}
        />
      )}
      {incident && <IncidentDialog batchID={batch.id} stage="fermentation" onClose={() => setIncident(false)} />}
    </div>
  );
}
