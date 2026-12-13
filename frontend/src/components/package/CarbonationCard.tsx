import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Card, CardAction, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Field, FieldLabel } from "@/components/ui/field";
import { NativeSelect } from "@/components/ui/native-select";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import type { CarbonationBody } from "../../api/client";
import type { CarbonationMethod, CarbonationReport, Sugar } from "../../api/types";
import type { UnitSystem } from "../../lib/format";
import {
  elevationUnit,
  formatMass,
  formatVolume,
  fromApiElevation,
  fromApiPressure,
  fromApiTemperature,
  fromApiVolume,
  pressureUnit,
  temperatureUnit,
  toApiElevation,
  toApiPressure,
  toApiTemperature,
  toApiVolume,
  verdictLabel,
  volumeUnit,
} from "../../lib/measure";
import { fieldText, optionalNumber, sugarLabel, sugarName } from "../../lib/packaging";
import { ConfirmDelete } from "../ferment/ConfirmDelete";
import { Ruler } from "../recipe/Vitals";
import { UnitField } from "./UnitField";

const two = new Intl.NumberFormat("pt-BR", { minimumFractionDigits: 2, maximumFractionDigits: 2 });

/** Step 2: the carbonation, forced in a keg or primed in the bottle, against the style's range. */
export function CarbonationCard({
  report,
  units,
  busy,
  failed,
  onSave,
  onDelete,
}: {
  report: CarbonationReport;
  units: UnitSystem;
  busy: boolean;
  failed: boolean;
  onSave: (body: CarbonationBody) => void;
  onDelete: () => void;
}) {
  const c = report.carbonation;
  const [method, setMethod] = useState<CarbonationMethod>(c?.method ?? "forced");
  const [f, setF] = useState(() => ({
    pressure: fieldText(c?.pressure_bar === null || c?.pressure_bar === undefined ? null : fromApiPressure(c.pressure_bar, units), 2),
    temperature: c?.method === "forced" && c.temperature_c !== null ? fieldText(fromApiTemperature(c.temperature_c, units), 1) : "",
    primeTemperature: c?.method === "priming" && c.temperature_c !== null ? fieldText(fromApiTemperature(c.temperature_c, units), 1) : "",
    elevation: fieldText(c?.elevation_m === null || c?.elevation_m === undefined ? null : fromApiElevation(c.elevation_m, units), 0),
    target: fieldText(c?.target_volumes, 2),
    sugar: (c?.sugar ?? "sucrose") as Sugar,
    volume: fieldText(c?.volume_l === null || c?.volume_l === undefined ? null : fromApiVolume(c.volume_l, units), 1),
    days: c?.days ? String(c.days) : "",
  }));
  const [invalid, setInvalid] = useState<string>();
  const set = (patch: Partial<typeof f>) => setF((prev) => ({ ...prev, ...patch }));
  const target = report.style_target;
  const placeholder = {
    elevation: report.elevation_m === null ? undefined : fieldText(fromApiElevation(report.elevation_m, units), 0),
    temperature: report.temperature_c === null ? undefined : fieldText(fromApiTemperature(report.temperature_c, units), 1),
    volume: report.volume_l === null ? undefined : fieldText(fromApiVolume(report.volume_l, units), 1),
    target: target ? fieldText((target.min + target.max) / 2, 2) : undefined,
  };

  const changeMethod = (next: string) => {
    setMethod(next as CarbonationMethod);
    setInvalid(undefined);
  };

  const submit = (e: React.FormEvent) => {
    e.preventDefault();

    const days = f.days.trim() === "" ? 0 : Number(f.days);
    const temperature = optionalNumber(method === "forced" ? f.temperature : f.primeTemperature);
    const elevation = optionalNumber(f.elevation);
    const volume = optionalNumber(f.volume);
    const pressure = optionalNumber(f.pressure);
    const volumes = optionalNumber(f.target);
    const typed = [pressure, temperature, elevation, volume, volumes];

    if (!Number.isInteger(days) || days < 0 || typed.some((n) => n !== undefined && Number.isNaN(n))) {
      setInvalid("Use só números, e dias inteiros.");
      return;
    }

    if (method === "forced") {
      if (pressure === undefined || temperature === undefined) {
        setInvalid("Informe a pressão e a temperatura da cerveja.");
        return;
      }

      setInvalid(undefined);
      onSave({
        method,
        pressure_bar: toApiPressure(pressure, units),
        temperature_c: toApiTemperature(temperature, units),
        elevation_m: elevation === undefined ? undefined : toApiElevation(elevation, units),
        days,
      });
      return;
    }

    if (volumes === undefined) {
      setInvalid("Informe o CO₂ alvo, em volumes.");
      return;
    }

    setInvalid(undefined);
    onSave({
      method,
      target_volumes: volumes,
      sugar: f.sugar,
      temperature_c: temperature === undefined ? undefined : toApiTemperature(temperature, units),
      volume_l: volume === undefined ? undefined : toApiVolume(volume, units),
      days,
    });
  };

  return (
    <Card role="region" aria-label="Carbonatar">
      <Tabs value={method} onValueChange={changeMethod} className="gap-4">
        <CardHeader className="max-sm:has-data-[slot=card-action]:grid-cols-1">
          <CardTitle className="text-base">2 · Carbonatar</CardTitle>
          <CardDescription>
            {target ? `Alvo do estilo: ${two.format(target.min)} – ${two.format(target.max)} vol de CO₂` : "Estilo sem alvo de carbonatação"}
          </CardDescription>
          <CardAction className="max-sm:col-start-1 max-sm:row-span-1 max-sm:row-start-3 max-sm:mt-2 max-sm:justify-self-stretch">
            <TabsList className="max-sm:w-full">
              <TabsTrigger value="forced">Barril · forçada</TabsTrigger>
              <TabsTrigger value="priming">Garrafa · priming</TabsTrigger>
            </TabsList>
          </CardAction>
        </CardHeader>
        <form onSubmit={submit} className="flex flex-col gap-4">
          <CardContent className="flex flex-col gap-4">
            <TabsContent value="forced" className="grid grid-cols-2 gap-4 lg:grid-cols-4">
              <UnitField id="carb-pressure" label="Pressão no regulador" unit={pressureUnit(units)} value={f.pressure} onChange={(pressure) => set({ pressure })} />
              <UnitField id="carb-temperature" label="Temperatura da cerveja" unit={temperatureUnit(units)} value={f.temperature} onChange={(temperature) => set({ temperature })} />
              <UnitField id="carb-elevation" label="Altitude" unit={elevationUnit(units)} value={f.elevation} placeholder={placeholder.elevation} onChange={(elevation) => set({ elevation })} />
              <UnitField id="carb-days" label="Tempo" unit="dias" inputMode="numeric" value={f.days} onChange={(days) => set({ days })} />
            </TabsContent>
            <TabsContent value="priming" className="grid grid-cols-2 gap-4 lg:grid-cols-3">
              <UnitField id="carb-target" label="CO₂ alvo" unit="vol" value={f.target} placeholder={placeholder.target} onChange={(target) => set({ target })} />
              <Field>
                <FieldLabel htmlFor="carb-sugar">Açúcar</FieldLabel>
                <NativeSelect id="carb-sugar" className="w-full" value={f.sugar} onChange={(e) => set({ sugar: e.target.value as Sugar })}>
                  {Object.entries(sugarLabel).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
                </NativeSelect>
              </Field>
              <UnitField id="carb-days-priming" label="Tempo" unit="dias" inputMode="numeric" value={f.days} onChange={(days) => set({ days })} />
              <UnitField id="carb-prime-temperature" label="Temperatura (opcional)" unit={temperatureUnit(units)} value={f.primeTemperature} placeholder={placeholder.temperature} onChange={(primeTemperature) => set({ primeTemperature })} />
              <UnitField id="carb-volume" label="Volume (opcional)" unit={volumeUnit(units)} value={f.volume} placeholder={placeholder.volume} onChange={(volume) => set({ volume })} />
            </TabsContent>
            {(invalid || failed) && <p role="alert" className="text-sm text-destructive">{invalid ?? "Não foi possível salvar a carbonatação."}</p>}
            <div className="flex items-center justify-end gap-2">
              {c && (
                <ConfirmDelete title="Remover a carbonatação?" description="Os dados da carbonatação serão apagados. Isso não pode ser desfeito." confirm="Remover" busy={busy} onConfirm={onDelete}>
                  <Button type="button" variant="ghost" className="mr-auto text-destructive hover:text-destructive">Remover</Button>
                </ConfirmDelete>
              )}
              <Button type="submit" disabled={busy}>Salvar carbonatação</Button>
            </div>
          </CardContent>
        </form>
      </Tabs>
      {report.volumes !== null && (
        <CardFooter className="flex-wrap gap-x-5 gap-y-2 bg-muted">
          <div className="flex items-baseline gap-2">
            <span className="font-mono text-2xl font-semibold leading-10 tracking-tight text-primary">{two.format(report.volumes)}</span>
            <span className="text-sm text-muted-foreground">vol de CO₂</span>
          </div>
          <div className="min-w-32 flex-1">
            <Ruler value={report.volumes} range={target ?? undefined} verdict={report.verdict} track="bg-border" />
          </div>
          {report.verdict !== "unknown" && (
            <span className={`text-[13px] font-medium ${report.verdict === "within" ? "text-success" : "text-destructive"}`}>{verdictLabel[report.verdict]}</span>
          )}
          {report.priming_sugar_g !== null && (
            <p className="basis-full text-[13px] text-muted-foreground">
              {formatMass(report.priming_sugar_g, units)} de {sugarName[(c?.sugar ?? f.sugar) as Sugar]}
              {report.volume_l !== null && ` para ${formatVolume(report.volume_l, units)}`}
              {report.residual_co2 !== null && ` · CO₂ residual ${two.format(report.residual_co2)} vol`}
            </p>
          )}
        </CardFooter>
      )}
    </Card>
  );
}
