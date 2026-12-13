import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Link } from "react-router-dom";
import { Alert, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";
import { Skeleton } from "@/components/ui/skeleton";
import { api } from "../../api/client";
import type { Batch, Recipe } from "../../api/types";
import { today } from "../../lib/datetime";
import { useBatchLog, useBatchReport } from "../../lib/queries";
import { useLogbook } from "../../lib/useLogbook";
import { useUnits } from "../../lib/units";
import { MeasurementDialog } from "../brew/MeasurementDialog";
import { batchBody } from "../recipe/ChecklistCard";
import { CarbonationCard } from "./CarbonationCard";
import { ConditioningCard } from "./ConditioningCard";
import { ConditioningDialog } from "./ConditioningDialog";
import { EndOfFermentation } from "./EndOfFermentation";
import { PackagingCard } from "./PackagingCard";
import { PackagingDialog } from "./PackagingDialog";
import { ResultCard } from "./ResultCard";
import { TastingCard } from "./TastingCard";
import { TastingDialog } from "./TastingDialog";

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

/** Packaging, carbonation, conditioning and tasting of the latest batch of the recipe version. */
export function PackageTab({ recipe, batch }: { recipe: Recipe; batch?: Batch }) {
  if (!batch) {
    return <Waiting title="Nenhum lote desta receita" text="Crie um lote para registrar o envase e a degustação." to="?tab=lotes" action="Ver lotes" />;
  }

  if (batch.status === "planned" || batch.status === "brew_day") {
    return (
      <Waiting
        title="O envase vem depois da fermentação"
        text="Faça a brassagem e acompanhe a fermentação; aqui você confirma a FG, carbonata, envasa e degusta."
        to="?tab=brassagem"
        action="Ir para a brassagem"
      />
    );
  }

  return <Packaging key={batch.id} recipe={recipe} batch={batch} />;
}

type Dialogs = "fg" | "packaging" | "conditioning" | "tasting" | undefined;

function Packaging({ recipe, batch }: { recipe: Recipe; batch: Batch }) {
  const { units } = useUnits();
  const client = useQueryClient();
  const report = useBatchReport(batch.id);
  const log = useBatchLog(batch.id);
  const logbook = useLogbook(batch.id);
  const [open, setOpen] = useState<Dialogs>();
  const refresh = () => client.invalidateQueries();
  const close = (...mutations: { reset: () => void }[]) => () => {
    mutations.forEach((m) => m.reset());
    setOpen(undefined);
  };

  const batchPatch = useMutation({
    mutationFn: (patch: { packaged_on?: string; completed_on?: string }) => api.updateBatch(batch.id, { ...batchBody(batch), ...patch }),
    onSuccess: refresh,
  });

  const pack = useMutation({
    mutationFn: async (v: { packagedOn: string; body: Parameters<typeof api.savePackaging>[1] }) => {
      if (v.packagedOn !== batch.packaged_on) await api.updateBatch(batch.id, { ...batchBody(batch), packaged_on: v.packagedOn });
      await api.savePackaging(batch.id, v.body);
    },
    onSuccess: refresh,
  });

  if (report.isPending || log.isPending) {
    return (
      <div className="flex flex-col gap-6" aria-label="Carregando o envase">
        <Skeleton className="h-36 w-full" />
        <Skeleton className="h-64 w-full" />
        <Skeleton className="h-64 w-full" />
      </div>
    );
  }

  const r = report.data;

  if (report.error || log.error || !r?.fermentation || !r.carbonation || !r.packaging || !r.conditioning || !r.result) {
    return (
      <Alert variant="destructive">
        <AlertTitle>Não foi possível carregar o envase.</AlertTitle>
        <Button type="button" variant="outline" size="sm" className="mt-2" onClick={() => { report.refetch(); log.refetch(); }}>Tentar de novo</Button>
      </Alert>
    );
  }

  const finalMeasurement = log.data.measurements.find((m) => m.point === "final");
  const takenPoints = new Set(log.data.measurements.flatMap((m) => (m.point && m.id !== finalMeasurement?.id ? [m.point] : [])));

  return (
    <div className="flex flex-col gap-6 lg:grid lg:grid-cols-[minmax(0,1fr)_320px] lg:items-start">
      <div className="contents lg:flex lg:min-w-0 lg:flex-col lg:gap-6">
        <div className="max-lg:order-1">
          <EndOfFermentation fermentation={r.fermentation} onRecord={() => setOpen("fg")} />
        </div>
        <div className="max-lg:order-2">
          <CarbonationCard
            key={r.carbonation.carbonation?.method ?? "none"}
            report={r.carbonation}
            units={units}
            busy={logbook.carbonation.isPending || logbook.removeCarbonation.isPending}
            failed={logbook.carbonation.isError || logbook.removeCarbonation.isError}
            onSave={(body) => logbook.carbonation.mutate(body)}
            onDelete={() => logbook.removeCarbonation.mutate()}
          />
        </div>
        <div className="max-lg:order-5">
          <TastingCard report={r.tasting} onEdit={() => setOpen("tasting")} />
        </div>
      </div>

      <div className="contents lg:flex lg:flex-col lg:gap-6">
        <div className="max-lg:order-6">
          <ResultCard result={r.result} number={batch.number} hex={recipe.stats?.color.hex} />
        </div>
        <div className="max-lg:order-3">
          <PackagingCard report={r.packaging} units={units} onEdit={() => setOpen("packaging")} />
        </div>
        <div className="max-lg:order-4">
          <ConditioningCard
            report={r.conditioning}
            units={units}
            packaged={Boolean(batch.packaged_on)}
            completed={batch.status === "completed"}
            busy={batchPatch.isPending}
            onEdit={() => setOpen("conditioning")}
            onComplete={() => batchPatch.mutate({ completed_on: today() })}
          />
        </div>
      </div>

      {open === "fg" && (
        <MeasurementDialog
          measurement={finalMeasurement}
          stage="fermentation"
          defaultPoint="final"
          units={units}
          takenPoints={takenPoints}
          wcf={batch.wort_correction}
          busy={logbook.measurement.isPending || logbook.removeMeasurement.isPending}
          failed={logbook.measurement.isError || logbook.removeMeasurement.isError}
          onClose={close(logbook.measurement, logbook.removeMeasurement)}
          onSave={(body) => logbook.measurement.mutate({ id: finalMeasurement?.id, body }, { onSuccess: () => setOpen(undefined) })}
          onDelete={finalMeasurement ? () => logbook.removeMeasurement.mutate(finalMeasurement.id, { onSuccess: () => setOpen(undefined) }) : undefined}
        />
      )}
      {open === "packaging" && (
        <PackagingDialog
          report={r.packaging}
          units={units}
          busy={pack.isPending || logbook.removePackaging.isPending}
          failed={pack.isError || logbook.removePackaging.isError}
          onClose={close(pack, logbook.removePackaging)}
          onSave={(packagedOn, body) => pack.mutate({ packagedOn, body }, { onSuccess: () => setOpen(undefined) })}
          onDelete={() => logbook.removePackaging.mutate(undefined, { onSuccess: () => setOpen(undefined) })}
        />
      )}
      {open === "conditioning" && (
        <ConditioningDialog
          report={r.conditioning}
          units={units}
          busy={logbook.conditioning.isPending || logbook.removeConditioning.isPending}
          failed={logbook.conditioning.isError || logbook.removeConditioning.isError}
          onClose={close(logbook.conditioning, logbook.removeConditioning)}
          onSave={(body) => logbook.conditioning.mutate(body, { onSuccess: () => setOpen(undefined) })}
          onDelete={() => logbook.removeConditioning.mutate(undefined, { onSuccess: () => setOpen(undefined) })}
        />
      )}
      {open === "tasting" && (
        <TastingDialog
          report={r.tasting}
          busy={logbook.tasting.isPending || logbook.removeTasting.isPending}
          failed={logbook.tasting.isError || logbook.removeTasting.isError}
          onClose={close(logbook.tasting, logbook.removeTasting)}
          onSave={(body) => logbook.tasting.mutate(body, { onSuccess: () => setOpen(undefined) })}
          onDelete={() => logbook.removeTasting.mutate(undefined, { onSuccess: () => setOpen(undefined) })}
        />
      )}
    </div>
  );
}
