import { Button } from "@/components/ui/button";
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import type { TastingReport } from "../../api/types";
import { formatDay, formatScore } from "../../lib/format";
import { formatSpan, scoreCriteria } from "../../lib/packaging";

const score = new Intl.NumberFormat("pt-BR", { maximumFractionDigits: 1 });

/** Five segments, each full, half or empty. */
function Segments({ value }: { value: number | null }) {
  return (
    <div className="flex flex-1 gap-1" role="img" aria-label={value === null ? "sem nota" : `${score.format(value)} de 5`}>
      {[0, 1, 2, 3, 4].map((i) => {
        const fill = Math.min(1, Math.max(0, (value ?? 0) - i));

        return (
          <span key={i} className="relative h-2 flex-1 overflow-hidden rounded-sm bg-muted">
            <span className="absolute inset-y-0 left-0 bg-primary" style={{ width: `${fill * 100}%` }} />
          </span>
        );
      })}
    </div>
  );
}

/** Step 4: the scores, the overall mark and the notes of the tasting. */
export function TastingCard({ report, onEdit }: { report: TastingReport; onEdit: () => void }) {
  const t = report.tasting;
  const when = [
    report.tasted_on && formatDay(report.tasted_on),
    report.days_after_packaging !== null && `${formatSpan(report.days_after_packaging)} após o envase`,
  ].filter(Boolean).join(" · ");

  return (
    <Card role="region" aria-label="Degustação">
      <CardHeader>
        <CardTitle className="text-base">4 · Degustação</CardTitle>
        <CardDescription>{t ? when || "Sem data" : "Avalie a cerveja quando for servida."}</CardDescription>
        <CardAction className="flex items-center gap-3">
          {report.overall !== null && (
            <span className="font-mono text-4xl font-semibold leading-none tracking-tight">
              {formatScore(report.overall)}<span className="ml-1 text-base font-normal text-muted-foreground">/ 5</span>
            </span>
          )}
          <Button type="button" variant="outline" size="sm" onClick={onEdit}>{t ? "Editar" : "Avaliar"}</Button>
        </CardAction>
      </CardHeader>
      {t && (
        <CardContent className="grid gap-6 md:grid-cols-[minmax(0,1fr)_minmax(0,1.2fr)]">
          <ul className="flex flex-col gap-3">
            {scoreCriteria.map(({ key, label }) => (
              <li key={key} className="flex items-center gap-3 text-sm">
                <span className="w-28 shrink-0">{label}</span>
                <Segments value={t[key]} />
                <span className="w-8 text-right font-mono text-[13px] text-muted-foreground">{t[key] === null ? "—" : score.format(t[key])}</span>
              </li>
            ))}
          </ul>
          <div className="flex flex-col gap-3">
            <div className="flex flex-col gap-1.5">
              <span className="text-[13px] font-medium">Impressões</span>
              <p className="text-sm leading-normal">{t.impressions || <span className="text-muted-foreground">Sem anotações.</span>}</p>
            </div>
            {t.next_time && (
              <div className="flex flex-col gap-1.5">
                <span className="text-[13px] font-medium">Na próxima vez</span>
                <p className="rounded-md bg-primary-soft px-3 py-2.5 text-sm leading-normal">{t.next_time}</p>
              </div>
            )}
          </div>
        </CardContent>
      )}
    </Card>
  );
}
