import { Ellipsis, Plus } from "lucide-react";
import { useState } from "react";
import type { Recipe, RecipeFermentable, RecipeHop } from "../../api/types";
import { formatIBU } from "../../lib/format";
import { formatMass, formatTemperature } from "../../lib/measure";
import { replaceAt } from "../../lib/useSaveRecipe";
import { useUnits } from "../../lib/units";
import { buttonGhost } from "../Dialog";
import { FermentableDialog, HopDialog, YeastDialog } from "./IngredientDialogs";

const th = "px-2 py-2 text-xs font-medium text-muted-foreground";
const num = "text-right font-mono tabular-nums";
const card = "rounded-xl border border-border";

type Save = (next: Recipe) => void;

function Header({ title, meta, onAdd }: { title: string; meta?: string; onAdd?: () => void }) {
  return (
    <div className="flex items-center justify-between px-5 py-4">
      <div className="flex items-baseline gap-2.5">
        <h2 className="text-base font-semibold">{title}</h2>
        {meta && <span className="font-mono text-[13px] text-muted-foreground">{meta}</span>}
      </div>
      {onAdd && (
        <button type="button" className={`${buttonGhost} h-8 px-3 text-[13px]`} onClick={onAdd}>
          <Plus className="size-3.5" /> Adicionar
        </button>
      )}
    </div>
  );
}

function RowMenu({ onEdit, onRemove, label }: { onEdit?: () => void; onRemove: () => void; label: string }) {
  const [open, setOpen] = useState(false);

  return (
    <div className="relative w-5 shrink-0">
      <button
        type="button"
        aria-label={`Ações de ${label}`}
        aria-expanded={open}
        onClick={() => setOpen(!open)}
        className="text-muted-foreground"
      >
        <Ellipsis className="size-5" />
      </button>
      {open && (
        <div className="absolute right-0 z-10 mt-1 flex w-36 flex-col rounded-md border border-border bg-background p-1 text-[13px] shadow-md">
          {onEdit && (
            <button type="button" className="rounded px-2.5 py-2 text-left hover:bg-muted" onClick={() => { setOpen(false); onEdit(); }}>
              Editar
            </button>
          )}
          <button type="button" className="rounded px-2.5 py-2 text-left text-destructive hover:bg-muted" onClick={() => { setOpen(false); onRemove(); }}>
            Remover
          </button>
        </div>
      )}
    </div>
  );
}

/** Beer color for a malt rating in °L, a light-to-dark ramp. */
export function lovibondHex(l: number) {
  const stops: [number, [number, number, number]][] = [
    [0, [255, 230, 153]],
    [10, [222, 124, 0]],
    [40, [187, 81, 0]],
    [300, [61, 7, 8]],
  ];
  const i = stops.findIndex(([at]) => l <= at);
  if (i <= 0) return "#ffe699";
  const [a, ca] = stops[i - 1];
  const [b, cb] = stops[i];
  const t = (l - a) / (b - a);

  return `#${ca.map((c, k) => Math.round(c + (cb[k] - c) * t).toString(16).padStart(2, "0")).join("")}`;
}

export function FermentablesCard({ recipe, save }: { recipe: Recipe; save: Save }) {
  const { units } = useUnits();
  const [dialog, setDialog] = useState<number | "new" | null>(null);
  const total = recipe.fermentables.reduce((sum, f) => sum + f.quantity_g, 0);
  const update = (list: RecipeFermentable[]) => save({ ...recipe, fermentables: list });

  return (
    <section className={card} aria-label="Fermentáveis">
      <Header title="Fermentáveis" meta={formatMass(total, units)} onAdd={() => setDialog("new")} />
      {recipe.fermentables.length === 0 ? (
        <p className="border-t border-border px-5 py-6 text-muted-foreground">Nenhum fermentável ainda.</p>
      ) : (
        <table className="w-full border-collapse">
          <thead>
            <tr className="border-y border-border bg-muted text-left">
              <th className={`${th} pl-5`}>Ingrediente</th>
              <th className={th}>Tipo</th>
              <th className={`${th} text-right`}>Peso</th>
              <th className={`${th} text-right`}>Cor</th>
              <th className={`${th} text-right`}>PPG</th>
              <th className={th}>% do grist</th>
              <th className={`${th} text-right`}>GU</th>
              <th className="w-12" />
            </tr>
          </thead>
          <tbody>
            {recipe.fermentables.map((f, i) => {
              const c = recipe.stats?.contributions[i];
              const share = (c?.weight_share ?? (total ? f.quantity_g / total : 0)) * 100;

              return (
                <tr key={`${f.name}-${i}`} className="border-b border-border last:border-0">
                  <td className="py-3 pl-5 pr-2">
                    <span className="flex items-center gap-2.5">
                      <span className="size-3.5 shrink-0 rounded-sm" style={{ backgroundColor: lovibondHex(f.color_lovibond) }} />
                      <span className="font-medium">{f.name}</span>
                      {(f.country || f.maltster) && (
                        <span className="text-xs text-muted-foreground">{[f.country, f.late_addition ? "fervura" : "mostura"].filter(Boolean).join(" · ")}</span>
                      )}
                    </span>
                  </td>
                  <td className="px-2 text-muted-foreground">{f.category}</td>
                  <td className={`px-2 ${num}`}>{formatMass(f.quantity_g, units)}</td>
                  <td className={`px-2 ${num}`}>{Math.round(f.color_lovibond)} °L</td>
                  <td className={`px-2 ${num}`}>{Math.round(f.ppg)}</td>
                  <td className="px-2">
                    <span className="flex items-center gap-2">
                      <span className="h-1 w-20 rounded-full bg-muted"><span className="block h-1 rounded-full bg-foreground" style={{ width: `${share}%` }} /></span>
                      <span className={`${num} w-9 text-xs`}>{Math.round(share)} %</span>
                    </span>
                  </td>
                  <td className={`px-2 ${num}`}>{c ? c.gravity_units.toFixed(1).replace(".", ",") : "–"}</td>
                  <td className="pr-5"><RowMenu label={f.name} onEdit={() => setDialog(i)} onRemove={() => update(replaceAt(recipe.fermentables, i, null))} /></td>
                </tr>
              );
            })}
          </tbody>
        </table>
      )}
      {dialog !== null && (
        <FermentableDialog
          key={String(dialog)}
          initial={dialog === "new" ? "new" : recipe.fermentables[dialog]}
          onClose={() => setDialog(null)}
          onSave={(f) => {
            update(dialog === "new" ? [...recipe.fermentables, f] : replaceAt(recipe.fermentables, dialog, f));
            setDialog(null);
          }}
        />
      )}
    </section>
  );
}

export function HopsCard({ recipe, save }: { recipe: Recipe; save: Save }) {
  const { units } = useUnits();
  const [dialog, setDialog] = useState<number | "new" | null>(null);
  const total = recipe.hops.reduce((sum, h) => sum + h.quantity_g, 0);
  const update = (list: RecipeHop[]) => save({ ...recipe, hops: list });
  const meta = recipe.stats ? `${formatMass(total, units)} · ${formatIBU(recipe.stats.ibu)} IBU` : formatMass(total, units);

  return (
    <section className={card} aria-label="Lúpulos">
      <Header title="Lúpulos" meta={meta} onAdd={() => setDialog("new")} />
      {recipe.hops.length === 0 ? (
        <p className="border-t border-border px-5 py-6 text-muted-foreground">Nenhum lúpulo ainda.</p>
      ) : (
        <table className="w-full border-collapse">
          <thead>
            <tr className="border-y border-border bg-muted text-left">
              <th className={`${th} pl-5`}>Variedade</th>
              <th className={th}>Forma</th>
              <th className={`${th} text-right`}>AA</th>
              <th className={`${th} text-right`}>Peso</th>
              <th className={th}>Uso</th>
              <th className={`${th} text-right`}>Tempo</th>
              <th className={`${th} text-right`}>IBU</th>
              <th className="w-12" />
            </tr>
          </thead>
          <tbody>
            {recipe.hops.map((h, i) => {
              const ibu = recipe.stats?.ibu_per_hop[i];
              const dry = h.application === "dry_hopping";

              return (
                <tr key={`${h.name}-${i}`} className="border-b border-border last:border-0">
                  <td className="py-3 pl-5 pr-2">
                    <span className="font-medium">{h.name}</span>{" "}
                    {h.country && <span className="text-xs text-muted-foreground">{h.country}</span>}
                  </td>
                  <td className="px-2 text-muted-foreground">{h.form === "whole" ? "Flor" : "Pellet"}</td>
                  <td className={`px-2 ${num}`}>{(h.alpha_acids * 100).toFixed(1).replace(".", ",")} %</td>
                  <td className={`px-2 ${num}`}>{formatMass(h.quantity_g, units)}</td>
                  <td className="px-2">
                    <span className={`rounded px-2 py-0.5 text-xs font-medium ${dry ? "bg-success-soft text-success" : "bg-muted"}`}>
                      {dry ? "Dry hop" : "Fervura"}
                    </span>
                  </td>
                  <td className={`px-2 ${num}`}>{h.duration} {dry ? "dias" : "min"}</td>
                  <td className={`px-2 font-semibold ${num}`}>{dry || ibu === undefined ? "—" : ibu.toFixed(1).replace(".", ",")}</td>
                  <td className="pr-5"><RowMenu label={h.name} onEdit={() => setDialog(i)} onRemove={() => update(replaceAt(recipe.hops, i, null))} /></td>
                </tr>
              );
            })}
          </tbody>
        </table>
      )}
      {dialog !== null && (
        <HopDialog
          key={String(dialog)}
          initial={dialog === "new" ? "new" : recipe.hops[dialog]}
          onClose={() => setDialog(null)}
          onSave={(h) => {
            update(dialog === "new" ? [...recipe.hops, h] : replaceAt(recipe.hops, dialog, h));
            setDialog(null);
          }}
        />
      )}
    </section>
  );
}

export function MiscCard({ recipe, save }: { recipe: Recipe; save: Save }) {
  if (recipe.misc.length === 0) return null;

  return (
    <section className={card} aria-label="Outros ingredientes">
      <Header title="Outros ingredientes" />
      {recipe.misc.map((m, i) => (
        <div key={`${m.name}-${i}`} className="flex items-center gap-3 border-t border-border px-5 py-3">
          <span className="flex-1 font-medium">{m.name}</span>
          <span className="text-xs text-muted-foreground">{m.type}</span>
          <span className="rounded bg-muted px-2 py-0.5 text-xs">{m.use}</span>
          <span className={`${num} w-20 text-[13px]`}>{m.amount} {m.unit}</span>
          <span className={`${num} w-16 text-[13px]`}>{m.time} min</span>
          <RowMenu label={m.name} onRemove={() => save({ ...recipe, misc: replaceAt(recipe.misc, i, null) })} />
        </div>
      ))}
    </section>
  );
}

export function YeastCard({ recipe, save }: { recipe: Recipe; save: Save }) {
  const { units } = useUnits();
  const [open, setOpen] = useState(false);
  const y = recipe.yeast;
  const att = `${Math.round(((y.attenuation_min + y.attenuation_max) / 2) * 100)} %`;

  return (
    <section className={`${card} p-5`} aria-label="Levedura">
      <div className="flex items-center justify-between">
        <h2 className="text-base font-semibold">Levedura</h2>
        <div className="flex items-center gap-2">
          <span className="rounded border border-border px-2 py-0.5 text-xs">{y.form === "dry" ? "Seca" : "Líquida"}</span>
          <button type="button" className="text-[13px] font-medium text-primary" onClick={() => setOpen(true)}>
            Trocar
          </button>
        </div>
      </div>
      {y.name ? (
        <>
          <div className="mt-3 text-xl font-semibold">{y.name}</div>
          <div className="text-[13px] text-muted-foreground">{[y.laboratory, y.product].filter(Boolean).join(" · ")}</div>
          <dl className="mt-4 flex flex-wrap gap-x-6 gap-y-3 whitespace-nowrap border-t border-border pt-3.5">
            <div><dt className="text-xs text-muted-foreground">Atenuação</dt><dd className="font-mono">{att}</dd></div>
            <div><dt className="text-xs text-muted-foreground">Quantidade</dt><dd className="font-mono">{y.quantity_g ? formatMass(y.quantity_g, units) : "—"}</dd></div>
            <div>
              <dt className="text-xs text-muted-foreground">Faixa</dt>
              <dd className="font-mono">{formatTemperature(y.temperature_min_c, units).replace(/ ?°./, "")}–{formatTemperature(y.temperature_max_c, units)}</dd>
            </div>
            <div><dt className="text-xs text-muted-foreground">Starter</dt><dd className="font-mono">{y.starter_volume_l ? `${y.starter_volume_l} L` : "Não precisa"}</dd></div>
          </dl>
        </>
      ) : (
        <p className="mt-3 text-muted-foreground">Nenhuma levedura escolhida.</p>
      )}
      {open && <YeastDialog key="yeast" open current={y} onClose={() => setOpen(false)} onSave={(next) => { save({ ...recipe, yeast: next }); setOpen(false); }} />}
    </section>
  );
}

export function NotesCard({ recipe, save }: { recipe: Recipe; save: Save }) {
  const [text, setText] = useState(recipe.notes);

  return (
    <section className={`${card} p-5`} aria-label="Notas">
      <h2 className="text-base font-semibold">Notas</h2>
      <textarea
        aria-label="Notas da receita"
        value={text}
        onChange={(e) => setText(e.target.value)}
        onBlur={() => text !== recipe.notes && save({ ...recipe, notes: text })}
        rows={3}
        placeholder="Anotações sobre a receita"
        className="mt-2 w-full resize-y rounded-md bg-muted px-3 py-2 text-sm outline-none"
      />
    </section>
  );
}
