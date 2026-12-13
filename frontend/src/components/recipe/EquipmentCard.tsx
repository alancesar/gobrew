import { useState } from "react";
import type { BitternessMethod, Equipment, Recipe } from "../../api/types";
import { fromApiVolume, parseDecimal, toApiVolume, volumeUnit } from "../../lib/measure";
import { useEquipment } from "../../lib/queries";
import { useUnits } from "../../lib/units";
import { buttonGhost, buttonPrimary, Dialog } from "../Dialog";
import { Input } from "../ui/input";
import { NativeSelect } from "../ui/native-select";

const methods: [BitternessMethod, string][] = [
  ["tinseth", "Tinseth"],
  ["rager", "Rager"],
  ["daniels", "Daniels"],
  ["garetz", "Garetz"],
];

const dec = (n: number) => String(Math.round(n * 100) / 100).replace(".", ",");

export function EquipmentCard({ recipe, save }: { recipe: Recipe; save: (r: Recipe) => void }) {
  const { units } = useUnits();
  const profiles = useEquipment();
  const [picking, setPicking] = useState(false);
  const eq = recipe.equipment;
  const vol = volumeUnit(units);
  const profileName = eq.name || profiles.data?.find((p) => p.id === eq.id)?.name || "personalizado";

  // Edits are kept as typed and stored on blur, once they parse.
  const [draft, setDraft] = useState<Record<string, string>>({});
  const shown = (key: string, value: string) => draft[key] ?? value;
  const clear = (key: string) => setDraft((d) => Object.fromEntries(Object.entries(d).filter(([k]) => k !== key)));
  const commit = (key: string, next: Equipment) => {
    clear(key);
    save({ ...recipe, equipment: next });
  };
  const num = (key: string, text: string, apply: (n: number) => Equipment, label: string, suffix: string, current: number) => (
    <label className="flex flex-col gap-1.5 text-[13px] font-medium">
      {label}
      <span className="flex h-10 items-center rounded-md border border-input px-3">
        <Input
          aria-label={label}
          inputMode="decimal"
          value={shown(key, text)}
          onChange={(e) => setDraft({ ...draft, [key]: e.target.value })}
          onBlur={() => {
            const n = parseDecimal(shown(key, text));
            if (!Number.isNaN(n) && n > 0 && n !== current) commit(key, apply(n));
            else clear(key);
          }}
          className="w-full bg-transparent font-mono text-sm outline-none"
        />
        <span className="font-mono text-xs text-muted-foreground">{suffix}</span>
      </span>
    </label>
  );

  return (
    <section className="rounded-xl border border-border" aria-label="Lote e equipamento">
      <div className="flex items-center justify-between px-5 py-4">
        <div>
          <h2 className="text-base font-semibold">Lote e equipamento</h2>
          <p className="text-[13px] text-muted-foreground">Perfil: {profileName}</p>
        </div>
        <button type="button" className={`${buttonGhost} h-8 px-3 text-[13px]`} onClick={() => setPicking(true)}>
          Trocar perfil
        </button>
      </div>
      <div className="grid grid-cols-5 gap-4 border-t border-border p-5">
        {num("batch", dec(fromApiVolume(eq.batch_size_l, units)), (n) => ({ ...eq, batch_size_l: toApiVolume(n, units) }), "Volume final", vol, fromApiVolume(eq.batch_size_l, units))}
        {num("pre", dec(fromApiVolume(eq.pre_boil_volume_l, units)), (n) => ({ ...eq, pre_boil_volume_l: toApiVolume(n, units) }), "Pré-fervura", vol, fromApiVolume(eq.pre_boil_volume_l, units))}
        {num("eff", dec(eq.efficiency * 100), (n) => ({ ...eq, efficiency: n / 100 }), "Eficiência", "%", eq.efficiency * 100)}
        {num("boil", String(eq.boil_time_min), (n) => ({ ...eq, boil_time_min: Math.round(n) }), "Fervura", "min", eq.boil_time_min)}
        <label className="flex flex-col gap-1.5 text-[13px] font-medium">
          Fórmula de IBU
          <NativeSelect
            aria-label="Fórmula de IBU"
            value={eq.bitterness_method}
            onChange={(e) => save({ ...recipe, equipment: { ...eq, bitterness_method: e.target.value as BitternessMethod } })}
            className="h-10"
          >
            {methods.map(([v, l]) => <option key={v} value={v}>{l}</option>)}
          </NativeSelect>
        </label>
      </div>
      {picking && (
        <Dialog open onClose={() => setPicking(false)} title="Trocar perfil de equipamento">
          {profiles.isPending ? (
            <p className="text-muted-foreground">Carregando…</p>
          ) : profiles.data && profiles.data.length > 0 ? (
            <ul className="flex flex-col gap-1">
              {profiles.data.map((p) => (
                <li key={p.id}>
                  <button
                    type="button"
                    onClick={() => { save({ ...recipe, equipment: p }); setPicking(false); }}
                    className={`flex w-full flex-col rounded-md px-3 py-2 text-left hover:bg-muted ${p.id === eq.id ? "bg-primary-soft" : ""}`}
                  >
                    <span className="font-medium">{p.name}</span>
                    <span className="text-xs text-muted-foreground">
                      {dec(fromApiVolume(p.batch_size_l, units))} {vol} · {Math.round(p.efficiency * 100)} % · {p.boil_time_min} min · {p.bitterness_method}
                    </span>
                  </button>
                </li>
              ))}
            </ul>
          ) : (
            <p className="text-muted-foreground">Nenhum perfil cadastrado.</p>
          )}
          <div className="flex justify-end">
            <button type="button" className={buttonPrimary} onClick={() => setPicking(false)}>Fechar</button>
          </div>
        </Dialog>
      )}
    </section>
  );
}
