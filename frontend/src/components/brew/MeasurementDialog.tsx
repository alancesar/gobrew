import { useState } from "react";
import type { MeasurementBody } from "../../api/client";
import type { Measurement, Point } from "../../api/types";
import { useIsMobile } from "../../lib/useIsMobile";
import { fromLocalInput, toLocalInput } from "../../lib/datetime";
import { logStages, pointLabel, stageLabel, type UnitSystem } from "../../lib/format";
import {
  fromApiTemperature,
  defaultWCF,
  fromApiVolume,
  parseDecimal,
  sgFromBrix,
  temperatureUnit,
  toApiTemperature,
  toApiVolume,
  volumeUnit,
} from "../../lib/measure";
import { buttonGhost, buttonPrimary, Dialog, Field } from "../Dialog";
import { Input } from "../ui/input";
import { NativeSelect } from "../ui/native-select";

const points: Point[] = ["pre_boil", "post_boil", "original", "fermenter", "final"];

const text = (n: number | undefined, digits = 2) => (n === undefined ? "" : String(Number(n.toFixed(digits))).replace(".", ","));

/** Everything a field can hold, as typed. */
function initial(m: Measurement | undefined, stage: string, units: UnitSystem, point: Point | "") {
  return {
    stage: m?.stage ?? stage,
    takenAt: toLocalInput(m ? new Date(m.taken_at) : new Date()),
    point: (m?.point ?? point) as string,
    description: m?.description ?? "",
    volume: text(m?.volume_l === undefined ? undefined : fromApiVolume(m.volume_l, units)),
    temperature: text(m?.temperature_c === undefined ? undefined : fromApiTemperature(m.temperature_c, units), 1),
    ph: text(m?.ph, 2),
    gravity: text(m?.gravity, m?.gravity_unit === "brix" ? 1 : 3),
    gravityUnit: m?.gravity_unit ?? "sg",
  };
}

/** A new measurement or the edit of one: any of volume, temperature, pH and gravity. */
export function MeasurementDialog({
  measurement,
  stage,
  defaultPoint,
  units,
  takenPoints,
  wcf,
  busy,
  failed,
  onSave,
  onDelete,
  onClose,
}: {
  measurement?: Measurement;
  /** The step in progress, the default stage of a new measurement. */
  stage: string;
  /** The point a new measurement starts with, such as the final gravity. */
  defaultPoint?: Point;
  units: UnitSystem;
  /** Points another measurement already holds: each is measured once. */
  takenPoints: Set<string>;
  /** The refractometer's wort correction factor, to show the SG of a °Bx reading. */
  wcf?: number;
  busy: boolean;
  failed: boolean;
  onSave: (body: MeasurementBody) => void;
  onDelete?: () => void;
  onClose: () => void;
}) {
  const [f, setF] = useState(() => initial(measurement, stage, units, defaultPoint ?? ""));
  const [invalid, setInvalid] = useState<string>();
  const mobile = useIsMobile();
  const set = (patch: Partial<typeof f>) => setF((prev) => ({ ...prev, ...patch }));

  const submit = (e: React.FormEvent) => {
    e.preventDefault();

    const volume = parseDecimal(f.volume);
    const temperature = parseDecimal(f.temperature);
    const ph = parseDecimal(f.ph);
    const gravity = parseDecimal(f.gravity);
    const typed = [f.volume, f.temperature, f.ph, f.gravity];
    const parsed = [volume, temperature, ph, gravity];

    if (typed.some((t, i) => t.trim() !== "" && Number.isNaN(parsed[i]))) {
      setInvalid("Use só números nos valores.");
      return;
    }

    const takenAt = fromLocalInput(f.takenAt);
    if (!takenAt) {
      setInvalid("Informe a data e a hora.");
      return;
    }

    const description = f.description.trim() || (f.point ? pointLabel(f.point) : "");
    const hasValue = parsed.some((n) => !Number.isNaN(n));
    if (!description && !hasValue) {
      setInvalid("Descreva a medição ou informe um valor.");
      return;
    }

    setInvalid(undefined);
    onSave({
      stage: f.stage,
      taken_at: takenAt,
      point: f.point || undefined,
      description,
      volume_l: Number.isNaN(volume) ? undefined : toApiVolume(volume, units),
      temperature_c: Number.isNaN(temperature) ? undefined : toApiTemperature(temperature, units),
      ph: Number.isNaN(ph) ? undefined : ph,
      gravity: Number.isNaN(gravity) ? undefined : gravity,
      gravity_unit: Number.isNaN(gravity) ? undefined : (f.gravityUnit as "sg" | "brix"),
    });
  };

  const reading = parseDecimal(f.gravity);
  const preview = f.gravityUnit === "brix" && !Number.isNaN(reading) && reading > 0 ? sgFromBrix(reading, wcf ?? defaultWCF) : undefined;

  const details = (
    <>
      <div className="flex gap-3">
        <Field label="Etapa">
          <NativeSelect aria-label="Etapa" value={f.stage} onChange={(e) => set({ stage: e.target.value })}>
            {logStages.map((s) => <option key={s} value={s}>{stageLabel(s)}</option>)}
          </NativeSelect>
        </Field>
        <Field label="Hora">
          <Input aria-label="Hora" type="datetime-local" value={f.takenAt} onChange={(e) => set({ takenAt: e.target.value })} />
        </Field>
      </div>
      <Field label="Ponto da brassagem (opcional)">
        <NativeSelect aria-label="Ponto" value={f.point} onChange={(e) => set({ point: e.target.value })}>
          <option value="">Nenhum</option>
          {points.map((p) => (
            <option key={p} value={p} disabled={takenPoints.has(p) && p !== measurement?.point}>
              {pointLabel(p)}{takenPoints.has(p) && p !== measurement?.point ? " (já medido)" : ""}
            </option>
          ))}
        </NativeSelect>
      </Field>
      <Field label="Descrição">
        <Input aria-label="Descrição" value={f.description} onChange={(e) => set({ description: e.target.value })} placeholder="Ex.: Dough-in, pH da mostura" />
      </Field>
    </>
  );

  return (
    <Dialog open onClose={onClose} title={measurement ? "Editar medição" : "Nova medição"}>
      <form onSubmit={submit} className="flex flex-col gap-3.5">
        {mobile ? (
          <details className="flex flex-col gap-3.5 rounded-md border border-border px-3 py-2.5 [&[open]>summary]:mb-3.5">
            <summary className="cursor-pointer text-[13px] font-medium text-muted-foreground">Mais detalhes (etapa, hora, ponto, descrição)</summary>
            {details}
          </details>
        ) : details}
        <div className="flex gap-3">
          <Field label={`Volume (${volumeUnit(units)})`}>
            <Input aria-label="Volume" inputMode="decimal" value={f.volume} onChange={(e) => set({ volume: e.target.value })} />
          </Field>
          <Field label={`Temperatura (${temperatureUnit(units)})`}>
            <Input aria-label="Temperatura" inputMode="decimal" value={f.temperature} onChange={(e) => set({ temperature: e.target.value })} />
          </Field>
          <Field label="pH">
            <Input aria-label="pH" inputMode="decimal" value={f.ph} onChange={(e) => set({ ph: e.target.value })} />
          </Field>
        </div>
        <div className="flex gap-3 max-lg:order-first">
          <Field label="Gravidade">
            <Input aria-label="Gravidade" inputMode="decimal" value={f.gravity} onChange={(e) => set({ gravity: e.target.value })} className="max-lg:h-14 max-lg:font-mono max-lg:text-2xl" />
          </Field>
          <Field label="Leitura">
            <NativeSelect aria-label="Unidade da gravidade" value={f.gravityUnit} onChange={(e) => set({ gravityUnit: e.target.value as "sg" | "brix" })}>
              <option value="sg">Densímetro (SG)</option>
              <option value="brix">Refratômetro (°Bx)</option>
            </NativeSelect>
          </Field>
        </div>
        {preview !== undefined && (
          <p aria-label="SG corrigido" className="font-mono text-sm text-success">
            ≈ {preview.toFixed(3).replace(".", ",")} SG <span className="text-xs text-muted-foreground">÷ WCF {String(wcf ?? defaultWCF).replace(".", ",")}</span>
          </p>
        )}
        {(invalid || failed) && (
          <p role="alert" className="text-sm text-destructive">{invalid ?? "Não foi possível salvar a medição."}</p>
        )}
        <div className="flex items-center gap-2">
          {onDelete && (
            <button type="button" onClick={onDelete} disabled={busy} className="mr-auto text-[13px] text-destructive disabled:opacity-60">
              Excluir medição
            </button>
          )}
          <button type="button" className={`${buttonGhost} ml-auto`} onClick={onClose}>Cancelar</button>
          <button type="submit" className={buttonPrimary} disabled={busy}>Salvar</button>
        </div>
      </form>
    </Dialog>
  );
}
