import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardAction, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import type { PackagingReport } from "../../api/types";
import type { UnitSystem } from "../../lib/format";
import { formatVolume } from "../../lib/measure";
import { formatBottleSize, formatDate } from "../../lib/packaging";

function Row({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="flex items-center justify-between gap-3 text-sm">
      <dt className="text-muted-foreground">{label}</dt>
      <dd className="font-mono">{children}</dd>
    </div>
  );
}

/** Step 3: the date, the keg, the bottles and the losses of the packaging. */
export function PackagingCard({ report, units, onEdit }: { report: PackagingReport; units: UnitSystem; onEdit: () => void }) {
  const p = report.packaging;
  const bottles = p && p.bottle_count > 0;
  const empty = !report.packaged_on && !p;

  return (
    <Card role="region" aria-label="Envasar">
      <CardHeader>
        <CardTitle className="text-base">3 · Envasar</CardTitle>
        <CardAction>
          <Button type="button" variant="outline" size="sm" onClick={onEdit}>{empty ? "Envasar" : "Editar"}</Button>
        </CardAction>
      </CardHeader>
      <CardContent>
        {empty ? (
          <p className="text-[13px] text-muted-foreground">Registre a data, o barril, as garrafas e as perdas do envase.</p>
        ) : (
          <dl className="flex flex-col gap-2.5">
            {report.packaged_on && <Row label="Data">{formatDate(report.packaged_on)}{report.day !== null && <span className="text-muted-foreground"> · D{report.day}</span>}</Row>}
            {p?.keg_volume_l != null && <Row label="Barril">{formatVolume(p.keg_volume_l, units)}</Row>}
            {bottles && (
              <Row label={p.bottle_size_l == null ? "Garrafas" : `Garrafas ${formatBottleSize(p.bottle_size_l, units)}`}>
                {p.bottle_count} un{report.bottle_volume_l !== null && ` · ${formatVolume(report.bottle_volume_l, units)}`}
              </Row>
            )}
            {report.losses_l !== null && <Row label="Perdas">{formatVolume(report.losses_l, units)}</Row>}
            {p?.label && (
              <div className="flex items-center justify-between gap-3 text-sm">
                <span className="text-muted-foreground">Etiqueta do lote</span>
                <Badge variant="outline" className="font-mono">{p.label}</Badge>
              </div>
            )}
          </dl>
        )}
      </CardContent>
    </Card>
  );
}
