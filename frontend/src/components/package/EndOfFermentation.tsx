import { ArrowRight, Check, Plus } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import type { FermentationReport, Reading } from "../../api/types";
import { instrument } from "../../lib/fermentation";
import { formatGravity, formatStamp } from "../../lib/format";

const box = "flex min-w-0 flex-col gap-1.5 rounded-lg p-3.5 text-left";

function ReadingBox({ reading }: { reading: Reading | null }) {
  return (
    <div className={`${box} bg-muted`}>
      <span className="truncate text-xs text-muted-foreground">
        {reading ? `D${reading.day} · ${formatStamp(reading.taken_at).split(" · ")[0]} · ${instrument(reading).toLowerCase()}` : "Sem leitura"}
      </span>
      <span className="font-mono text-2xl font-semibold leading-8">{reading ? formatGravity(reading.sg) : "—"}</span>
    </div>
  );
}

/** Step 1: the two latest readings that show the fermentation is over, and the final gravity. */
export function EndOfFermentation({
  fermentation,
  onRecord,
}: {
  fermentation: FermentationReport;
  /** Opens the final-gravity measurement, new or recorded. */
  onRecord: () => void;
}) {
  const { stability, final_gravity: fg } = fermentation;
  const enough = stability.previous !== null && stability.latest !== null;

  return (
    <Card role="region" aria-label="Confirmar o fim da fermentação">
      <CardHeader>
        <CardTitle className="text-base">1 · Confirmar o fim da fermentação</CardTitle>
        <CardDescription>Duas leituras até 0,5 ponto uma da outra, com pelo menos 2 dias de intervalo</CardDescription>
        <CardAction>
          {stability.stable ? (
            <Badge variant="secondary" className="bg-success-soft text-success">
              <Check data-icon="inline-start" /> Estável
            </Badge>
          ) : (
            <Badge variant="secondary">{enough ? "Ainda caindo" : "Leituras insuficientes"}</Badge>
          )}
        </CardAction>
      </CardHeader>
      <CardContent className="grid items-center gap-3 sm:grid-cols-[1fr_auto_1fr_1fr]">
        <ReadingBox reading={stability.previous} />
        <ArrowRight aria-hidden className="size-5 text-muted-foreground max-sm:hidden" />
        <ReadingBox reading={stability.latest} />
        {fg.actual === null ? (
          <div className={`${box} items-start border border-dashed`}>
            <span className="text-xs text-muted-foreground">FG prevista {formatGravity(fg.planned)}</span>
            <Button type="button" size="sm" onClick={onRecord}>
              <Plus data-icon="inline-start" /> Registrar FG
            </Button>
          </div>
        ) : (
          <button type="button" aria-label="Editar a FG registrada" onClick={onRecord} className={`${box} border-2 border-foreground`}>
            <span className="text-xs text-muted-foreground">FG registrada · prevista {formatGravity(fg.planned)}</span>
            <span className="font-mono text-2xl font-semibold leading-8">{formatGravity(fg.actual)}</span>
          </button>
        )}
      </CardContent>
    </Card>
  );
}
