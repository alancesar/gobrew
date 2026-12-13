import { Plus } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Progress } from "@/components/ui/progress";
import type { MaturationAdditionState, MaturationReport } from "../../api/types";
import type { UnitSystem } from "../../lib/format";
import { formatTemperature } from "../../lib/measure";
import { vesselLabel } from "./MaturationSheet";

const status = { pending: "Planejada", current: "Em andamento", done: "Concluída" } as const;
const one = new Intl.NumberFormat("pt-BR", { minimumFractionDigits: 1, maximumFractionDigits: 2 });
const amount = new Intl.NumberFormat("pt-BR", { maximumFractionDigits: 2 });

function additionAmount(a: MaturationAdditionState) {
  const unit = a.resolved_unit === "item" ? (a.resolved_amount === 1 ? "item" : "itens") : (a.resolved_unit ?? "");

  return `${amount.format(a.resolved_amount)} ${unit}`.trim();
}

/** The optional maturation: an invitation while off, the timeline and additions once on. */
export function Maturation({
  report,
  units,
  onSetup,
  onAddition,
  onEditAddition,
}: {
  report: MaturationReport;
  units: UnitSystem;
  onSetup: () => void;
  onAddition: () => void;
  onEditAddition: (a: MaturationAdditionState) => void;
}) {
  const m = report.maturation;

  if (!report.active) {
    return (
      <Card role="region" aria-label="Maturação" className="border-dashed ring-0 border">
        <CardHeader>
          <CardTitle className="text-base">Maturação</CardTitle>
          <CardAction><Badge variant="secondary">opcional</Badge></CardAction>
          <CardDescription className="pt-1.5">
            Ative para registrar trasfega, barril de madeira, adições (frutas, café, baunilha) e acompanhamento de pH em cervejas ácidas.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <Button type="button" variant="outline" className="w-full" onClick={onSetup}>Adicionar etapa de maturação</Button>
        </CardContent>
      </Card>
    );
  }

  return (
    <Card role="region" aria-label="Maturação">
      <CardHeader>
        <CardTitle className="text-base">Maturação</CardTitle>
        <CardAction><Badge variant="secondary">{status[report.status]}</Badge></CardAction>
        <CardDescription>
          {m
            ? [m.vessel && vesselLabel[m.vessel], m.barrel, m.temperature_c !== undefined && formatTemperature(m.temperature_c, units)].filter(Boolean).join(" · ")
            : "Etapa ainda não definida: vaso, duração e temperatura."}
        </CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        {report.progress !== null && (
          <div className="flex flex-col gap-1.5">
            <Progress value={Math.min(100, Math.round(report.progress * 100))} aria-label="Progresso da maturação" />
            <span className="text-xs text-muted-foreground">
              {report.elapsed_days} de {report.days} dias{report.remaining_days ? ` · faltam ${report.remaining_days}` : ""}
            </span>
          </div>
        )}
        {report.ph !== null && (
          <p className="text-sm">
            pH <span className="font-mono font-semibold">{one.format(report.ph)}</span>
            {report.ph_readings.length > 1 && <span className="text-muted-foreground"> · {report.ph_readings.length} leituras</span>}
          </p>
        )}
        <div className="flex flex-col gap-2">
          <div className="flex items-center justify-between">
            <span className="text-[13px] font-medium">Adições</span>
            <Button type="button" variant="link" size="sm" className="h-auto p-0" onClick={onAddition}>
              <Plus data-icon="inline-start" /> Adição
            </Button>
          </div>
          {report.additions.length === 0 ? (
            <p className="text-[13px] text-muted-foreground">Nenhuma adição ainda.</p>
          ) : (
            <ul className="flex flex-col gap-1.5">
              {report.additions.map((a) => (
                <li key={a.id}>
                  <button type="button" onClick={() => onEditAddition(a)} className="flex w-full items-baseline justify-between gap-2 text-left text-sm hover:underline">
                    <span>{a.resolved_name} <span className="text-muted-foreground">· {additionAmount(a)}</span></span>
                    <span className="font-mono text-xs text-muted-foreground">{a.removed_at ? `${a.contact_days} d` : "dentro"}</span>
                  </button>
                </li>
              ))}
            </ul>
          )}
        </div>
        {m?.notes && <p className="text-[13px] text-muted-foreground">{m.notes}</p>}
        <Button type="button" variant="outline" size="sm" className="self-start" onClick={onSetup}>{m ? "Editar etapa" : "Definir etapa"}</Button>
      </CardContent>
    </Card>
  );
}
