import { useQuery } from "@tanstack/react-query";
import { Plus, X } from "lucide-react";
import { useState } from "react";
import { api } from "../../api/client";
import type { CatalogFermentable, CatalogHop } from "../../api/types";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { emptyGrist, emptyHop, type GristRow, type HopRow } from "../../lib/calculators";
import { useUnits } from "../../lib/units";
import { massUnit } from "../../lib/measure";

const categories = ["Grain", "Adjunct", "Sugar", "Liquid Extract", "Dry Extract", "Fruit"];

/** Searches the catalog by name and lists a few matches to pick from. */
function Picker<T extends { slug: string; name: string }>({
  label,
  search,
  onPick,
}: {
  label: string;
  search: (text: string) => Promise<T[]>;
  onPick: (item: T) => void;
}) {
  const [text, setText] = useState("");
  const query = text.trim();
  const found = useQuery({ queryKey: ["picker", label, query], queryFn: () => search(query), enabled: query.length >= 2 });

  return (
    <div className="relative">
      <Input aria-label={label} placeholder={label} value={text} onChange={(e) => setText(e.target.value)} />
      {query.length >= 2 && found.data && found.data.length > 0 && (
        <ul className="absolute z-10 mt-1 max-h-52 w-full overflow-auto rounded-md border border-border bg-background shadow-md">
          {found.data.slice(0, 6).map((item) => (
            <li key={item.slug}>
              <button
                type="button"
                className="w-full px-3 py-1.5 text-left text-sm hover:bg-muted"
                onClick={() => {
                  onPick(item);
                  setText("");
                }}
              >
                {item.name}
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

const field = "font-mono";

/** Editable fermentable rows: category, amount, color in °L and PPG. */
export function GristEditor({ rows, onChange }: { rows: GristRow[]; onChange: (rows: GristRow[]) => void }) {
  const { units } = useUnits();
  const set = (i: number, patch: Partial<GristRow>) => onChange(rows.map((r, j) => (j === i ? { ...r, ...patch } : r)));

  return (
    <div className="flex flex-col gap-3">
      <Picker<CatalogFermentable>
        label="Buscar fermentável no catálogo"
        search={api.fermentables}
        onPick={(f) =>
          onChange([...rows.filter((r) => r.quantity !== "" || r.ppg !== ""), { ...emptyGrist(), category: f.category, lovibond: String(f.color_lovibond).replace(".", ","), ppg: String(f.ppg).replace(".", ",") }])
        }
      />
      {rows.map((r, i) => (
        <div key={i} role="group" aria-label={`Fermentável ${i + 1}`} className="grid grid-cols-2 gap-2 rounded-md border border-border p-3 sm:grid-cols-[1fr_1fr_1fr_1fr_auto]">
          <NativeSelect aria-label="Categoria" className="w-full" value={r.category} onChange={(e) => set(i, { category: e.target.value })}>
            {categories.map((c) => <option key={c}>{c}</option>)}
          </NativeSelect>
          <Input aria-label={`Quantidade (${massUnit(units)})`} placeholder={`Qtd. (${massUnit(units)})`} inputMode="decimal" className={field} value={r.quantity} onChange={(e) => set(i, { quantity: e.target.value })} />
          <Input aria-label="Cor (°L)" placeholder="Cor (°L)" inputMode="decimal" className={field} value={r.lovibond} onChange={(e) => set(i, { lovibond: e.target.value })} />
          <Input aria-label="PPG" placeholder="PPG" inputMode="decimal" className={field} value={r.ppg} onChange={(e) => set(i, { ppg: e.target.value })} />
          <Button type="button" variant="ghost" size="icon" aria-label="Remover fermentável" disabled={rows.length === 1} onClick={() => onChange(rows.filter((_, j) => j !== i))}>
            <X />
          </Button>
        </div>
      ))}
      <Button type="button" variant="outline" className="self-start" onClick={() => onChange([...rows, emptyGrist()])}>
        <Plus /> Fermentável
      </Button>
    </div>
  );
}

/** Editable hop rows: amount, alpha acids in percent, form, use and time. */
export function HopEditor({ rows, onChange }: { rows: HopRow[]; onChange: (rows: HopRow[]) => void }) {
  const { units } = useUnits();
  const set = (i: number, patch: Partial<HopRow>) => onChange(rows.map((r, j) => (j === i ? { ...r, ...patch } : r)));

  return (
    <div className="flex flex-col gap-3">
      <Picker<CatalogHop>
        label="Buscar lúpulo no catálogo"
        search={api.hops}
        onPick={(h) => {
          const alpha = h.alpha_acids ? ((h.alpha_acids.min + h.alpha_acids.max) / 2) * 100 : undefined;
          onChange([...rows.filter((r) => r.quantity !== "" || r.alpha !== ""), { ...emptyHop(), alpha: alpha === undefined ? "" : alpha.toFixed(1).replace(".", ",") }]);
        }}
      />
      {rows.map((r, i) => (
        <div key={i} role="group" aria-label={`Lúpulo ${i + 1}`} className="grid grid-cols-2 gap-2 rounded-md border border-border p-3 sm:grid-cols-[1fr_1fr_1fr_1fr_1fr_auto]">
          <Input aria-label={`Quantidade (${massUnit(units)})`} placeholder={`Qtd. (${massUnit(units)})`} inputMode="decimal" className={field} value={r.quantity} onChange={(e) => set(i, { quantity: e.target.value })} />
          <Input aria-label="Alfa (%)" placeholder="Alfa (%)" inputMode="decimal" className={field} value={r.alpha} onChange={(e) => set(i, { alpha: e.target.value })} />
          <NativeSelect aria-label="Forma" className="w-full" value={r.form} onChange={(e) => set(i, { form: e.target.value })}>
            <option value="pellet">Pellet</option>
            <option value="whole">Flor</option>
          </NativeSelect>
          <NativeSelect aria-label="Uso" className="w-full" value={r.application} onChange={(e) => set(i, { application: e.target.value })}>
            <option value="boil">Fervura</option>
            <option value="dry_hopping">Dry hop</option>
          </NativeSelect>
          <Input aria-label="Tempo (min)" placeholder="Tempo (min)" inputMode="numeric" className={field} value={r.duration} onChange={(e) => set(i, { duration: e.target.value })} />
          <Button type="button" variant="ghost" size="icon" aria-label="Remover lúpulo" disabled={rows.length === 1} onClick={() => onChange(rows.filter((_, j) => j !== i))}>
            <X />
          </Button>
        </div>
      ))}
      <Button type="button" variant="outline" className="self-start" onClick={() => onChange([...rows, emptyHop()])}>
        <Plus /> Lúpulo
      </Button>
    </div>
  );
}
