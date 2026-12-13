import { useState } from "react";
import { api } from "../../api/client";
import { Field, FieldLabel } from "@/components/ui/field";
import { NativeSelect } from "@/components/ui/native-select";
import { Switch } from "@/components/ui/switch";
import { colorRequest, efficiencyRequest, emptyGrist, emptyHop, ibuRequest, type GristRow, type HopRow } from "../../lib/calculators";
import { colorLabel, formatABV, formatColor, formatIBU } from "../../lib/format";
import { elevationUnit, volumeUnit } from "../../lib/measure";
import { useUnits } from "../../lib/units";
import { BeerSwatch } from "../BeerSwatch";
import { UnitField } from "../package/UnitField";
import { CalcCard, Figure } from "./shared";
import { GristEditor, HopEditor } from "./Rows";

const ratio = new Intl.NumberFormat("pt-BR", { minimumFractionDigits: 2, maximumFractionDigits: 2 });

export function ColorForm() {
  const { units } = useUnits();
  const [batch, setBatch] = useState("");
  const [rows, setRows] = useState<GristRow[]>([emptyGrist()]);

  return (
    <CalcCard
      title="Cor"
      request={colorRequest(batch, rows, units)}
      call={api.color}
      result={({ color }) => (
        <div className="flex items-center gap-4">
          <BeerSwatch hex={color.hex} size={48} />
          <Figure label={colorLabel(units)} value={formatColor(color, units)} />
        </div>
      )}
    >
      <UnitField id="color-batch" label="Volume do lote" unit={volumeUnit(units)} value={batch} onChange={setBatch} />
      <GristEditor rows={rows} onChange={setRows} />
    </CalcCard>
  );
}

export function EfficiencyForm() {
  const { units } = useUnits();
  const [gravity, setGravity] = useState("");
  const [volume, setVolume] = useState("");
  const [preBoil, setPreBoil] = useState(false);
  const [rows, setRows] = useState<GristRow[]>([emptyGrist()]);

  return (
    <CalcCard
      title="Eficiência"
      request={efficiencyRequest(gravity, volume, preBoil, rows, units)}
      call={api.efficiency}
      result={(r) => <Figure label="Eficiência na panela" value={formatABV(r.efficiency)} />}
    >
      <UnitField id="eff-g" label="Densidade medida" unit="SG" placeholder="1,048" value={gravity} onChange={setGravity} />
      <UnitField id="eff-v" label="Volume do mosto" unit={volumeUnit(units)} value={volume} onChange={setVolume} />
      <Field orientation="horizontal">
        <Switch id="eff-pre" checked={preBoil} onCheckedChange={setPreBoil} />
        <FieldLabel htmlFor="eff-pre">Medida antes da fervura (pre-boil)</FieldLabel>
      </Field>
      <GristEditor rows={rows} onChange={setRows} />
    </CalcCard>
  );
}

const methods: [string, string][] = [
  ["tinseth", "Tinseth"],
  ["rager", "Rager"],
  ["daniels", "Daniels"],
  ["garetz", "Garetz"],
];

export function IbuForm() {
  const { units } = useUnits();
  const [method, setMethod] = useState("tinseth");
  const [gravity, setGravity] = useState("");
  const [boil, setBoil] = useState("");
  const [batch, setBatch] = useState("");
  const [elevation, setElevation] = useState("");
  const [rows, setRows] = useState<HopRow[]>([emptyHop()]);

  return (
    <CalcCard
      title="IBU"
      request={ibuRequest(method, gravity, boil, batch, elevation, rows, units)}
      call={api.ibu}
      result={(r) => (
        <>
          <Figure label="IBU" value={formatIBU(r.ibu)} />
          <Figure label="BU:GU" value={ratio.format(r.bu_gu)} />
          {r.per_hop.length > 1 && (
            <ul className="font-mono text-sm opacity-80">
              {r.per_hop.map((v, i) => <li key={i}>Lúpulo {i + 1}: {formatIBU(v)} IBU</li>)}
            </ul>
          )}
        </>
      )}
    >
      <Field>
        <FieldLabel htmlFor="ibu-method">Fórmula</FieldLabel>
        <NativeSelect id="ibu-method" value={method} onChange={(e) => setMethod(e.target.value)}>
          {methods.map(([v, l]) => <option key={v} value={v}>{l}</option>)}
        </NativeSelect>
      </Field>
      <UnitField id="ibu-g" label="Densidade do mosto na fervura" unit="SG" placeholder="1,050" value={gravity} onChange={setGravity} />
      <UnitField id="ibu-b" label="Volume ao fim da fervura" unit={volumeUnit(units)} value={boil} onChange={setBoil} />
      <UnitField id="ibu-s" label="Volume do lote" unit={volumeUnit(units)} value={batch} onChange={setBatch} />
      <UnitField id="ibu-e" label="Altitude (opcional, Garetz)" unit={elevationUnit(units)} placeholder="0" value={elevation} onChange={setElevation} />
      <HopEditor rows={rows} onChange={setRows} />
    </CalcCard>
  );
}

