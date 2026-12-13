import { useState } from "react";
import { api } from "../../api/client";
import { Field, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { formatABV, formatGravity } from "../../lib/format";
import {
  elevationUnit, parseDecimal, pressureUnit, temperatureUnit, toApiElevation, toApiPressure,
  toApiTemperature, toApiVolume, volumeUnit,
} from "../../lib/measure";
import { useUnits } from "../../lib/units";
import { UnitField } from "../package/UnitField";
import { CalcCard, Figure } from "./shared";

const decimal = (text: string) => {
  const n = parseDecimal(text);

  return Number.isFinite(n) ? n : undefined;
};

const two = new Intl.NumberFormat("pt-BR", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
const one = new Intl.NumberFormat("pt-BR", { minimumFractionDigits: 1, maximumFractionDigits: 1 });

export function AlcoholForm() {
  const [og, setOG] = useState("");
  const [fg, setFG] = useState("");
  const [unit, setUnit] = useState<"sg" | "brix">("sg");
  const o = decimal(og);
  const f = decimal(fg);

  return (
    <CalcCard
      title="Álcool"
      request={o === undefined || f === undefined ? undefined : { og: o, fg: f, gravity_unit: unit }}
      call={api.alcohol}
      result={(r) => (
        <>
          <Figure label="ABV" value={formatABV(r.abv)} />
          <Figure label="ABW" value={formatABV(r.abw)} />
          <Figure label="Atenuação aparente" value={formatABV(r.attenuation)} />
        </>
      )}
    >
      <Field>
        <FieldLabel htmlFor="alc-unit">Leitura em</FieldLabel>
        <NativeSelect id="alc-unit" value={unit} onChange={(e) => setUnit(e.target.value as "sg" | "brix")}>
          <option value="sg">Densidade (SG)</option>
          <option value="brix">°Brix</option>
        </NativeSelect>
      </Field>
      <UnitField id="alc-og" label="Densidade inicial (OG)" unit={unit === "sg" ? "SG" : "°Bx"} placeholder={unit === "sg" ? "1,050" : "12,4"} value={og} onChange={setOG} />
      <UnitField id="alc-fg" label="Densidade final (FG)" unit={unit === "sg" ? "SG" : "°Bx"} placeholder={unit === "sg" ? "1,010" : "6,0"} value={fg} onChange={setFG} />
    </CalcCard>
  );
}

export function RefractometerForm() {
  const [og, setOG] = useState("");
  const [fg, setFG] = useState("");
  const [wcf, setWCF] = useState("");
  const o = decimal(og);
  const f = decimal(fg);
  const w = decimal(wcf);

  return (
    <CalcCard
      title="Refratômetro"
      request={
        o === undefined || (fg.trim() !== "" && f === undefined) || (wcf.trim() !== "" && w === undefined)
          ? undefined
          : { og_brix: o, fg_brix: f, wort_correction: w }
      }
      call={api.refractometer}
      result={(r) => (
        <>
          <Figure label="OG corrigida" value={formatGravity(r.og_sg)} />
          {r.fg_sg !== undefined && <Figure label="FG corrigida" value={formatGravity(r.fg_sg)} />}
        </>
      )}
    >
      <UnitField id="ref-og" label="Leitura inicial" unit="°Bx" placeholder="12,4" value={og} onChange={setOG} />
      <UnitField id="ref-fg" label="Leitura final (opcional)" unit="°Bx" placeholder="6,0" value={fg} onChange={setFG} />
      <Field>
        <FieldLabel htmlFor="ref-wcf">Fator de correção do mosto (opcional)</FieldLabel>
        <Input id="ref-wcf" inputMode="decimal" className="font-mono" placeholder="1,04" value={wcf} onChange={(e) => setWCF(e.target.value)} />
      </Field>
    </CalcCard>
  );
}

function ForcedForm() {
  const { units } = useUnits();
  const [pressure, setPressure] = useState("");
  const [temp, setTemp] = useState("");
  const [elevation, setElevation] = useState("");
  const p = decimal(pressure);
  const t = decimal(temp);
  const e = elevation.trim() === "" ? 0 : decimal(elevation);

  return (
    <CalcCard
      title="Carbonatação forçada"
      request={
        p === undefined || t === undefined || e === undefined
          ? undefined
          : { pressure_bar: toApiPressure(p, units), temperature_c: toApiTemperature(t, units), elevation_m: toApiElevation(e, units) }
      }
      call={api.forcedCarbonation}
      result={(r) => <Figure label="CO₂ dissolvido" value={`${two.format(r.volumes_co2)} vol`} />}
    >
      <UnitField id="forced-p" label="Pressão do regulador" unit={pressureUnit(units)} value={pressure} onChange={setPressure} />
      <UnitField id="forced-t" label="Temperatura da cerveja" unit={temperatureUnit(units)} value={temp} onChange={setTemp} />
      <UnitField id="forced-e" label="Altitude (opcional)" unit={elevationUnit(units)} placeholder="0" value={elevation} onChange={setElevation} />
    </CalcCard>
  );
}

function PrimingForm() {
  const { units } = useUnits();
  const [target, setTarget] = useState("");
  const [temp, setTemp] = useState("");
  const [vol, setVol] = useState("");
  const [sugar, setSugar] = useState<"sucrose" | "dextrose">("sucrose");
  const g = decimal(target);
  const t = decimal(temp);
  const v = decimal(vol);

  return (
    <CalcCard
      title="Priming em garrafa"
      request={
        g === undefined || t === undefined || v === undefined
          ? undefined
          : { target_volumes: g, temperature_c: toApiTemperature(t, units), volume_l: toApiVolume(v, units), sugar }
      }
      call={api.priming}
      result={(r) => (
        <>
          <Figure label="Açúcar" value={`${one.format(r.sugar_g)} g`} />
          <Figure label="CO₂ residual" value={`${two.format(r.residual_co2)} vol`} />
        </>
      )}
    >
      <UnitField id="prime-target" label="CO₂ desejado" unit="vol" placeholder="2,4" value={target} onChange={setTarget} />
      <UnitField id="prime-t" label="Maior temperatura da fermentação" unit={temperatureUnit(units)} value={temp} onChange={setTemp} />
      <UnitField id="prime-v" label="Volume de cerveja" unit={volumeUnit(units)} value={vol} onChange={setVol} />
      <Field>
        <FieldLabel htmlFor="prime-sugar">Açúcar</FieldLabel>
        <NativeSelect id="prime-sugar" value={sugar} onChange={(e) => setSugar(e.target.value as "sucrose" | "dextrose")}>
          <option value="sucrose">Sacarose (açúcar comum)</option>
          <option value="dextrose">Dextrose (glicose)</option>
        </NativeSelect>
      </Field>
    </CalcCard>
  );
}

export function CarbonationForm() {
  return (
    <Tabs defaultValue="forced" className="mt-6 gap-0">
      <TabsList aria-label="Método">
        <TabsTrigger value="forced">Barril · forçada</TabsTrigger>
        <TabsTrigger value="priming">Garrafa · priming</TabsTrigger>
      </TabsList>
      <TabsContent value="forced"><ForcedForm /></TabsContent>
      <TabsContent value="priming"><PrimingForm /></TabsContent>
    </Tabs>
  );
}
