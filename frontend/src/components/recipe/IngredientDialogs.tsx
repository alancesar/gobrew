import { useState } from "react";
import type {
  CatalogFermentable,
  CatalogHop,
  CatalogYeast,
  RecipeFermentable,
  RecipeHop,
  RecipeYeast,
} from "../../api/types";
import { useCatalogSearch } from "../../lib/queries";
import { parseDecimal } from "../../lib/measure";
import { buttonGhost, buttonPrimary, Dialog, field, Field } from "../Dialog";

const mid = (r?: { min: number; max: number }, fallback = 0) => (r ? (r.min + r.max) / 2 : fallback);

function Search<T extends { slug: string; name: string }>({
  kind,
  term,
  setTerm,
  detail,
  onPick,
}: {
  kind: "hops" | "fermentables" | "yeasts";
  term: string;
  setTerm: (t: string) => void;
  detail: (item: T) => string;
  onPick: (item: T) => void;
}) {
  const results = useCatalogSearch<T>(kind, term);

  return (
    <div className="flex flex-col gap-2">
      <input
        value={term}
        onChange={(e) => setTerm(e.target.value)}
        placeholder="Buscar no catálogo…"
        aria-label="Buscar no catálogo"
        className={field}
      />
      {results.data && results.data.length > 0 && (
        <ul className="max-h-40 overflow-auto rounded-md border border-border">
          {results.data.slice(0, 20).map((item) => (
            <li key={item.slug}>
              <button
                type="button"
                onClick={() => onPick(item)}
                className="flex w-full justify-between px-3 py-2 text-left text-sm hover:bg-muted"
              >
                <span className="font-medium">{item.name}</span>
                <span className="text-xs text-muted-foreground">{detail(item)}</span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

function Actions({ onCancel, label, disabled }: { onCancel: () => void; label: string; disabled?: boolean }) {
  return (
    <div className="flex justify-end gap-2 pt-1">
      <button type="button" className={buttonGhost} onClick={onCancel}>Cancelar</button>
      <button type="submit" className={buttonPrimary} disabled={disabled}>{label}</button>
    </div>
  );
}

export function FermentableDialog({
  initial,
  onSave,
  onClose,
}: {
  initial: RecipeFermentable | null | "new";
  onSave: (f: RecipeFermentable) => void;
  onClose: () => void;
}) {
  const editing = initial !== null && initial !== "new" ? initial : undefined;
  const [term, setTerm] = useState("");
  const [item, setItem] = useState<RecipeFermentable | undefined>(editing);
  const [grams, setGrams] = useState(editing ? String(editing.quantity_g) : "");
  const quantity = parseDecimal(grams);

  return (
    <Dialog open={initial !== null} onClose={onClose} title={editing ? "Editar fermentável" : "Adicionar fermentável"}>
      <form
        className="flex flex-col gap-3.5"
        onSubmit={(e) => {
          e.preventDefault();
          if (item && quantity > 0) onSave({ ...item, quantity_g: quantity });
        }}
      >
        {!editing && (
          <Search<CatalogFermentable>
            kind="fermentables"
            term={term}
            setTerm={setTerm}
            detail={(f) => `${f.country ?? ""} · ${f.color_lovibond} °L`}
            onPick={(f) =>
              setItem({
                slug: f.slug,
                name: f.name,
                country: f.country,
                category: f.category,
                quantity_g: 0,
                color_lovibond: f.color_lovibond,
                ppg: f.ppg,
                late_addition: false,
              })
            }
          />
        )}
        {item && <div className="rounded-md bg-muted px-3 py-2 text-sm font-medium">{item.name}</div>}
        <Field label="Peso (g)">
          <input className={`${field} font-mono`} value={grams} onChange={(e) => setGrams(e.target.value)} inputMode="decimal" />
        </Field>
        <Actions onCancel={onClose} label={editing ? "Salvar" : "Adicionar"} disabled={!item || !(quantity > 0)} />
      </form>
    </Dialog>
  );
}

export function HopDialog({
  initial,
  onSave,
  onClose,
}: {
  initial: RecipeHop | null | "new";
  onSave: (h: RecipeHop) => void;
  onClose: () => void;
}) {
  const editing = initial !== null && initial !== "new" ? initial : undefined;
  const [term, setTerm] = useState("");
  const [item, setItem] = useState<RecipeHop | undefined>(editing);
  const [grams, setGrams] = useState(editing ? String(editing.quantity_g) : "");
  const [application, setApplication] = useState<RecipeHop["application"]>(editing?.application ?? "boil");
  const [minutes, setMinutes] = useState(editing ? String(editing.duration) : "60");
  const quantity = parseDecimal(grams);

  return (
    <Dialog open={initial !== null} onClose={onClose} title={editing ? "Editar lúpulo" : "Adicionar lúpulo"}>
      <form
        className="flex flex-col gap-3.5"
        onSubmit={(e) => {
          e.preventDefault();
          if (item && quantity > 0) {
            onSave({ ...item, quantity_g: quantity, application, duration: Math.max(0, Math.round(parseDecimal(minutes) || 0)) });
          }
        }}
      >
        {!editing && (
          <Search<CatalogHop>
            kind="hops"
            term={term}
            setTerm={setTerm}
            detail={(h) => `${h.country ?? ""} · ${((h.alpha_acids?.min ?? 0) * 100).toFixed(1).replace(".", ",")}–${((h.alpha_acids?.max ?? 0) * 100).toFixed(1).replace(".", ",")} % AA`}
            onPick={(h) =>
              setItem({
                slug: h.slug,
                name: h.name,
                country: h.country,
                quantity_g: 0,
                alpha_acids: mid(h.alpha_acids, 0.05),
                form: "pellet",
                application,
                duration: 60,
              })
            }
          />
        )}
        {item && (
          <div className="rounded-md bg-muted px-3 py-2 text-sm">
            <span className="font-medium">{item.name}</span>{" "}
            <span className="text-muted-foreground">{(item.alpha_acids * 100).toFixed(1).replace(".", ",")} % AA</span>
          </div>
        )}
        <div className="flex gap-2">
          <Field label="Peso (g)">
            <input className={`${field} font-mono`} value={grams} onChange={(e) => setGrams(e.target.value)} inputMode="decimal" />
          </Field>
          <Field label="Uso">
            <select className={field} value={application} onChange={(e) => setApplication(e.target.value as RecipeHop["application"])}>
              <option value="boil">Fervura</option>
              <option value="dry_hopping">Dry hop</option>
            </select>
          </Field>
          <Field label={application === "boil" ? "Tempo (min)" : "Tempo (dias)"}>
            <input className={`${field} font-mono`} value={minutes} onChange={(e) => setMinutes(e.target.value)} inputMode="numeric" />
          </Field>
        </div>
        <Actions onCancel={onClose} label={editing ? "Salvar" : "Adicionar"} disabled={!item || !(quantity > 0)} />
      </form>
    </Dialog>
  );
}

export function YeastDialog({
  open,
  current,
  onSave,
  onClose,
}: {
  open: boolean;
  current: RecipeYeast;
  onSave: (y: RecipeYeast) => void;
  onClose: () => void;
}) {
  const [term, setTerm] = useState("");
  const [item, setItem] = useState<RecipeYeast | undefined>(current.name ? current : undefined);
  const [grams, setGrams] = useState(current.quantity_g ? String(current.quantity_g) : "");
  const [starter, setStarter] = useState(current.starter_volume_l ? String(current.starter_volume_l) : "");

  return (
    <Dialog open={open} onClose={onClose} title="Trocar levedura">
      <form
        className="flex flex-col gap-3.5"
        onSubmit={(e) => {
          e.preventDefault();
          if (item) {
            onSave({
              ...item,
              quantity_g: parseDecimal(grams) || 0,
              starter_volume_l: parseDecimal(starter) || 0,
            });
          }
        }}
      >
        <Search<CatalogYeast>
          kind="yeasts"
          term={term}
          setTerm={setTerm}
          detail={(y) => `${y.laboratory}${y.form ? ` · ${y.form}` : ""}`}
          onPick={(y) =>
            setItem({
              slug: y.slug,
              name: y.name,
              laboratory: y.laboratory,
              product: y.product,
              form: y.form ?? "dry",
              attenuation_min: y.attenuation?.min ?? 0.7,
              attenuation_max: y.attenuation?.max ?? 0.8,
              temperature_min_c: y.temperature_c?.min ?? 15,
              temperature_max_c: y.temperature_c?.max ?? 22,
              flocculation: y.flocculation ?? "medium",
            })
          }
        />
        {item && <div className="rounded-md bg-muted px-3 py-2 text-sm font-medium">{item.name}</div>}
        <div className="flex gap-2">
          <Field label="Quantidade (g)">
            <input className={`${field} font-mono`} value={grams} onChange={(e) => setGrams(e.target.value)} inputMode="decimal" />
          </Field>
          <Field label="Starter (L)">
            <input className={`${field} font-mono`} value={starter} onChange={(e) => setStarter(e.target.value)} inputMode="decimal" />
          </Field>
        </div>
        <Actions onCancel={onClose} label="Salvar" disabled={!item} />
      </form>
    </Dialog>
  );
}
