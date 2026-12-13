import { Button } from "@/components/ui/button";
import { Card, CardAction, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Progress } from "@/components/ui/progress";
import type { ConditioningReport } from "../../api/types";
import { formatDay, type UnitSystem } from "../../lib/format";
import { formatTemperature } from "../../lib/measure";
import { conditioningStatus, formatSpan } from "../../lib/packaging";

/** After packaging: how long the beer rests, at what temperature, and when it is ready. */
export function ConditioningCard({
  report,
  units,
  packaged,
  completed,
  busy,
  onEdit,
  onComplete,
}: {
  report: ConditioningReport;
  units: UnitSystem;
  /** Whether the batch has a packaging date, which is when conditioning starts. */
  packaged: boolean;
  completed: boolean;
  busy: boolean;
  onEdit: () => void;
  onComplete: () => void;
}) {
  const summary = [
    report.days > 0 && formatSpan(report.days),
    report.temperature_c !== null && formatTemperature(report.temperature_c, units),
    report.ready_on && (report.status === "done" ? `pronto desde ${formatDay(report.ready_on)}` : `pronto em ${formatDay(report.ready_on)}`),
    report.status === "current" && report.remaining_days ? `faltam ${formatSpan(report.remaining_days)}` : false,
  ].filter(Boolean);
  const progress = report.progress === null ? 0 : Math.min(100, Math.round(report.progress * 100));

  return (
    <Card role="region" aria-label="Condicionamento">
      <CardHeader>
        <CardTitle className="text-base">Condicionamento</CardTitle>
        <CardAction>
          <span className="font-mono text-xs text-muted-foreground">{conditioningStatus[report.status]}</span>
        </CardAction>
      </CardHeader>
      <CardContent className="flex flex-col gap-3">
        <Progress value={progress} aria-label="Progresso do condicionamento" className={report.status === "done" ? "[&>*]:bg-success" : undefined} />
        <p className="text-[13px] text-muted-foreground">
          {!packaged
            ? "O condicionamento começa na data do envase."
            : summary.length > 0
              ? summary.join(" · ")
              : "Defina a duração e a temperatura do condicionamento."}
        </p>
        {report.conditioning?.notes && <p className="text-[13px]">{report.conditioning.notes}</p>}
        <div className="flex flex-wrap items-center gap-2">
          <Button type="button" variant="outline" size="sm" disabled={!packaged} onClick={onEdit}>
            {report.conditioning ? "Editar" : "Definir"}
          </Button>
          {packaged && !completed && (
            <Button type="button" size="sm" disabled={busy} onClick={onComplete}>Concluir lote</Button>
          )}
        </div>
      </CardContent>
    </Card>
  );
}
