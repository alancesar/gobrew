import { Plus } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardAction, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import type { EventState, Recipe } from "../../api/types";
import { dayRange, eventLabel, statusLabel } from "../../lib/fermentation";
import { formatClock, type UnitSystem } from "../../lib/format";
import { formatMass, formatTemperature } from "../../lib/measure";

const dot: Record<EventState["status"], string> = {
  done: "bg-foreground border-foreground",
  current: "bg-background border-primary",
  pending: "bg-background border-ring",
};

function detail(e: EventState, recipe: Recipe, units: UnitSystem) {
  const parts: string[] = [];
  const hop = e.hop === undefined ? undefined : recipe.hops[e.hop];

  if (e.kind === "pitch") {
    if (recipe.yeast.name) parts.push(recipe.yeast.name);
    if (e.quantity_g) parts.push(formatMass(e.quantity_g, units));
    if (e.hydrated) parts.push("hidratado");
    if (e.generation && e.generation > 1) parts.push(`geração ${e.generation}`);
  }
  if (e.description) parts.push(e.description);
  if (hop) parts.push(`${hop.name} ${formatMass(e.quantity_g ?? hop.quantity_g, units)}`);
  if (e.temperature_c !== undefined && !e.description.includes(formatTemperature(e.temperature_c, units))) {
    parts.push(formatTemperature(e.temperature_c, units));
  }
  if (e.started_at) parts.push(`entrou às ${formatClock(e.started_at)}`);
  if (e.ended_at) parts.push(`saiu às ${formatClock(e.ended_at)}`);

  return parts.join(" · ");
}

/** The planned and done events on a timeline; "Registrar entrada" starts one now. */
export function Events({
  events,
  recipe,
  units,
  busy,
  onAdd,
  onEdit,
  onMark,
}: {
  events: EventState[];
  recipe: Recipe;
  units: UnitSystem;
  busy: boolean;
  onAdd: () => void;
  onEdit: (e: EventState) => void;
  /** Records the real start or end of an event, now. */
  onMark: (e: EventState, mark: "start" | "end") => void;
}) {
  const sorted = [...events].sort((a, b) => a.start_day - b.start_day || a.id - b.id);

  return (
    <Card role="region" aria-label="Eventos">
      <CardHeader>
        <CardTitle className="text-base">Eventos</CardTitle>
        <CardAction>
          <Button type="button" variant="link" size="sm" className="h-auto p-0" onClick={onAdd}>
            <Plus data-icon="inline-start" /> Evento
          </Button>
        </CardAction>
      </CardHeader>
      <CardContent>
        {sorted.length === 0 ? (
          <p className="text-sm text-muted-foreground">Nenhum evento. Planeje o krausen, o dry hop, o descanso de diacetil e o cold crash.</p>
        ) : (
          <ol className="flex flex-col">
            {sorted.map((e, i) => (
              <li key={e.id} className="relative flex gap-3 pb-4 last:pb-0">
                {i < sorted.length - 1 && <span aria-hidden className="absolute top-4 bottom-0 left-[5px] w-px bg-border" />}
                <span aria-hidden className={`z-10 mt-1.5 size-3 shrink-0 rounded-full border-2 ${dot[e.status]}`} />
                <div className="flex min-w-0 flex-1 flex-col gap-1">
                  <div className="flex items-baseline justify-between gap-2">
                    {e.kind === "pitch" ? (
                      <span className="font-medium">{eventLabel[e.kind]}</span>
                    ) : (
                      <button type="button" onClick={() => onEdit(e)} className="text-left font-medium hover:underline">{eventLabel[e.kind]}</button>
                    )}
                    <span className="font-mono text-xs text-muted-foreground">{dayRange(e)}</span>
                  </div>
                  <p className="text-[13px] text-muted-foreground">{detail(e, recipe, units) || statusLabel[e.status]}</p>
                  {e.kind !== "pitch" && !e.started_at && (
                    <Button type="button" variant="outline" size="sm" className="self-start" disabled={busy} onClick={() => onMark(e, "start")}>Registrar entrada</Button>
                  )}
                  {e.kind !== "pitch" && e.started_at && !e.ended_at && (
                    <Badge variant="secondary" className="w-fit">
                      {statusLabel[e.status]}
                      <Button type="button" variant="link" size="xs" className="h-auto p-0 pl-1" disabled={busy} onClick={() => onMark(e, "end")}>Registrar saída</Button>
                    </Badge>
                  )}
                </div>
              </li>
            ))}
          </ol>
        )}
      </CardContent>
    </Card>
  );
}
