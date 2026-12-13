import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { Sheet, SheetContent, SheetDescription, SheetFooter, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import { Textarea } from "@/components/ui/textarea";
import type { MaturationBody } from "../../api/client";
import type { Maturation } from "../../api/types";
import type { UnitSystem } from "../../lib/format";
import { useIsMobile } from "../../lib/useIsMobile";
import { fromApiTemperature, parseDecimal, temperatureUnit, toApiTemperature } from "../../lib/measure";
import { ConfirmDelete } from "./ConfirmDelete";

export const vesselLabel: Record<string, string> = {
  primary: "Fermentador primário",
  secondary: "Secundário (trasfega)",
  barrel: "Barril de madeira",
};

/** Sets up the optional maturation: vessel, barrel, dates, target days and temperature. */
export function MaturationSheet({
  maturation,
  units,
  busy,
  failed,
  onSave,
  onDelete,
  onClose,
}: {
  maturation: Maturation | null;
  units: UnitSystem;
  busy: boolean;
  failed: boolean;
  onSave: (body: MaturationBody) => void;
  onDelete: () => void;
  onClose: () => void;
}) {
  const [f, setF] = useState({
    vessel: maturation?.vessel ?? "secondary",
    barrel: maturation?.barrel ?? "",
    startedOn: maturation?.started_on ?? "",
    days: maturation?.days ? String(maturation.days) : "",
    temperature: maturation?.temperature_c === undefined ? "" : String(Number(fromApiTemperature(maturation.temperature_c, units).toFixed(1))).replace(".", ","),
    endedOn: maturation?.ended_on ?? "",
    notes: maturation?.notes ?? "",
  });
  const [invalid, setInvalid] = useState<string>();
  const mobile = useIsMobile();
  const set = (patch: Partial<typeof f>) => setF((prev) => ({ ...prev, ...patch }));

  const submit = (e: React.FormEvent) => {
    e.preventDefault();

    const temperature = parseDecimal(f.temperature);
    const days = f.days.trim() === "" ? 0 : Number(f.days);

    if (!Number.isInteger(days) || days < 0 || (f.temperature.trim() !== "" && Number.isNaN(temperature))) {
      setInvalid("Use só números nos dias e na temperatura.");
      return;
    }

    setInvalid(undefined);
    onSave({
      vessel: f.vessel,
      barrel: f.vessel === "barrel" ? f.barrel.trim() || undefined : undefined,
      started_on: f.startedOn || undefined,
      days: days || undefined,
      temperature_c: Number.isNaN(temperature) ? undefined : toApiTemperature(temperature, units),
      ended_on: f.endedOn || undefined,
      notes: f.notes.trim() || undefined,
    });
  };

  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent className="overflow-y-auto max-lg:max-h-[92dvh] max-lg:rounded-t-2xl lg:max-w-md" side={mobile ? "bottom" : "right"}>
        <SheetHeader>
          <SheetTitle>{maturation ? "Editar maturação" : "Adicionar etapa de maturação"}</SheetTitle>
          <SheetDescription>Trasfega, barril de madeira e acompanhamento depois da fermentação.</SheetDescription>
        </SheetHeader>
        <form onSubmit={submit} className="flex flex-col gap-4 px-4">
          <FieldGroup className="gap-3.5">
            <Field>
              <FieldLabel htmlFor="mat-vessel">Vaso</FieldLabel>
              <NativeSelect id="mat-vessel" className="w-full" value={f.vessel} onChange={(e) => set({ vessel: e.target.value as typeof f.vessel })}>
                {Object.entries(vesselLabel).map(([v, l]) => <option key={v} value={v}>{l}</option>)}
              </NativeSelect>
            </Field>
            {f.vessel === "barrel" && (
              <Field>
                <FieldLabel htmlFor="mat-barrel">Barril</FieldLabel>
                <Input id="mat-barrel" value={f.barrel} placeholder="Ex.: Carvalho francês, ex-bourbon" onChange={(e) => set({ barrel: e.target.value })} />
              </Field>
            )}
            <div className="flex gap-3">
              <Field>
                <FieldLabel htmlFor="mat-start">Início</FieldLabel>
                <Input id="mat-start" type="date" value={f.startedOn} onChange={(e) => set({ startedOn: e.target.value })} />
              </Field>
              <Field>
                <FieldLabel htmlFor="mat-days">Duração (dias)</FieldLabel>
                <Input id="mat-days" inputMode="numeric" value={f.days} onChange={(e) => set({ days: e.target.value })} />
              </Field>
            </div>
            <div className="flex gap-3">
              <Field>
                <FieldLabel htmlFor="mat-temp">Temperatura ({temperatureUnit(units)})</FieldLabel>
                <Input id="mat-temp" inputMode="decimal" value={f.temperature} onChange={(e) => set({ temperature: e.target.value })} />
              </Field>
              <Field>
                <FieldLabel htmlFor="mat-end">Fim (real)</FieldLabel>
                <Input id="mat-end" type="date" value={f.endedOn} onChange={(e) => set({ endedOn: e.target.value })} />
              </Field>
            </div>
            <Field>
              <FieldLabel htmlFor="mat-notes">Notas</FieldLabel>
              <Textarea id="mat-notes" rows={3} value={f.notes} onChange={(e) => set({ notes: e.target.value })} />
            </Field>
            {(invalid || failed) && <p role="alert" className="text-sm text-destructive">{invalid ?? "Não foi possível salvar a maturação."}</p>}
          </FieldGroup>
          <SheetFooter className="flex-row items-center p-0 pb-4">
            {maturation && (
              <ConfirmDelete title="Remover a maturação?" description="A etapa e as adições dela serão apagadas. Isso não pode ser desfeito." confirm="Remover" busy={busy} onConfirm={onDelete}>
                <Button type="button" variant="ghost" className="mr-auto text-destructive hover:text-destructive">Remover etapa</Button>
              </ConfirmDelete>
            )}
            <Button type="button" variant="outline" className="ml-auto" onClick={onClose}>Cancelar</Button>
            <Button type="submit" disabled={busy}>Salvar</Button>
          </SheetFooter>
        </form>
      </SheetContent>
    </Sheet>
  );
}
