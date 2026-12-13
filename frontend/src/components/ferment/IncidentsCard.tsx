import { TriangleAlert } from "lucide-react";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, CardAction, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import type { IncidentState } from "../../api/types";
import { stageLabel } from "../../lib/format";
import { severityLabel } from "../brew/IncidentDialog";

/** The incidents of the fermentation and later stages, each an alert. */
export function IncidentsCard({ incidents, onAdd }: { incidents: IncidentState[]; onAdd: () => void }) {
  return (
    <Card role="region" aria-label="Ocorrências">
      <CardHeader>
        <CardTitle className="text-base">Ocorrências</CardTitle>
        <CardAction>
          <Button type="button" variant="link" size="sm" className="h-auto p-0" onClick={onAdd}>
            {incidents.length > 0 ? incidents.length : "+ Registrar"}
          </Button>
        </CardAction>
      </CardHeader>
      <CardContent className="flex flex-col gap-2.5">
        {incidents.length === 0 && <p className="text-[13px] text-muted-foreground">Nenhuma ocorrência. Registre qualquer problema ou foto do lote.</p>}
        {incidents.map((i) => (
          <Alert key={i.id} variant={i.severity === "high" ? "destructive" : "default"}>
            <TriangleAlert />
            <AlertTitle>{i.title}</AlertTitle>
            <AlertDescription>
              {i.day !== null ? `D${i.day}` : stageLabel(i.stage)}
              {i.description && ` · ${i.description}`} · {severityLabel[i.severity]}
              {i.photos.length > 0 && ` · ${i.photos.length} ${i.photos.length === 1 ? "foto" : "fotos"}`}
            </AlertDescription>
          </Alert>
        ))}
      </CardContent>
    </Card>
  );
}
