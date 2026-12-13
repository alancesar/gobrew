import { Search } from "lucide-react";
import { useState, type ReactNode } from "react";
import type {
  CatalogFermentable,
  CatalogHop,
  CatalogKind,
  CatalogYeast,
  Range,
  Style,
} from "../../api/types";
import { formatIBU, formatPercentRange } from "../../lib/format";
import { formatTemperature } from "../../lib/measure";
import { useCatalogList } from "../../lib/queries";
import { useUnits } from "../../lib/units";
import { CatalogDetail } from "./CatalogDetail";

type Item = Style | CatalogHop | CatalogFermentable | CatalogYeast;

interface Column<T> {
  /** One value to filter by, for the select above the list. */
  filter?: { label: string; values: (item: T) => string[] };
  title: (item: T) => ReactNode;
  detail: (item: T, units: ReturnType<typeof useUnits>["units"]) => ReactNode;
}

const percent = (r?: Range) => (r ? formatPercentRange(r) : "");
const join = (parts: (string | false | undefined)[]) => parts.filter(Boolean).join(" · ");

const columns: Record<CatalogKind, Column<never>> = {
  styles: {
    filter: { label: "Categoria", values: (s: Style) => [s.category] },
    title: (s: Style) => (
      <>
        <span className="mr-2 font-mono font-medium">{s.id}</span>
        {s.name}
      </>
    ),
    detail: (s: Style) =>
      join([
        s.bitterness && `${formatIBU(s.bitterness.min)}–${formatIBU(s.bitterness.max)} IBU`,
        s.alcohol_by_volume && percent(s.alcohol_by_volume),
      ]),
  },
  hops: {
    filter: { label: "Finalidade", values: (h: CatalogHop) => h.purposes ?? [] },
    title: (h: CatalogHop) => h.name,
    detail: (h: CatalogHop) =>
      join([h.country, h.alpha_acids && `α ${percent(h.alpha_acids)}`]),
  },
  fermentables: {
    filter: { label: "Categoria", values: (f: CatalogFermentable) => [f.category] },
    title: (f: CatalogFermentable) => f.name,
    detail: (f: CatalogFermentable) =>
      join([f.type, f.country, `${f.color_lovibond} °L`, `${f.ppg} PPG`]),
  },
  yeasts: {
    filter: { label: "Laboratório", values: (y: CatalogYeast) => [y.laboratory] },
    title: (y: CatalogYeast) => y.name,
    detail: (y: CatalogYeast, units) =>
      join([
        y.laboratory,
        y.product,
        y.attenuation && `${percent(y.attenuation)} atenuação`,
        y.temperature_c &&
          `${formatTemperature(y.temperature_c.min, units)}–${formatTemperature(y.temperature_c.max, units)}`,
      ]),
  },
};

const labels: Record<CatalogKind, string> = {
  styles: "estilo",
  hops: "lúpulo",
  fermentables: "fermentável",
  yeasts: "levedura",
};

/** Rows shown at once: the longest catalog has hundreds. */
const pageSize = 150;

const slugOf = (item: Item) => item.slug;

/** A read-only catalog: search, one filter and the sheet of each entry. */
export function CatalogList({ kind }: { kind: CatalogKind }) {
  const { units } = useUnits();
  const [search, setSearch] = useState("");
  const [filter, setFilter] = useState("");
  const [open, setOpen] = useState<string>();
  const column = columns[kind] as unknown as Column<Item>;

  const all = useCatalogList<Item>(kind, "");
  const found = useCatalogList<Item>(kind, search);
  const options = [...new Set((all.data ?? []).flatMap((i) => column.filter?.values(i) ?? []))].sort(
    (a, b) => a.localeCompare(b, "pt-BR", { numeric: true }),
  );
  const rows = (found.data ?? []).filter(
    (i) => !filter || (column.filter?.values(i) ?? []).includes(filter),
  );

  return (
    <div className="mt-6">
      <div className="flex flex-col gap-3 sm:flex-row">
        <label className="flex h-10 flex-1 items-center gap-2 rounded-[10px] bg-muted px-3">
          <Search className="size-4 shrink-0 text-muted-foreground" />
          <input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder={`Buscar ${labels[kind]}`}
            aria-label={`Buscar ${labels[kind]}`}
            className="w-full bg-transparent text-[15px] outline-none placeholder:text-muted-foreground"
          />
        </label>
        {column.filter && options.length > 1 && (
          <select
            aria-label={column.filter.label}
            value={filter}
            onChange={(e) => setFilter(e.target.value)}
            className="h-10 rounded-[10px] bg-muted px-3 text-sm"
          >
            <option value="">{column.filter.label} ▾</option>
            {options.map((o) => (
              <option key={o} value={o}>{o}</option>
            ))}
          </select>
        )}
      </div>

      {found.error ? (
        <p role="alert" className="py-16 text-center font-semibold text-destructive">
          Não foi possível carregar o catálogo.
        </p>
      ) : found.isPending ? (
        <p className="py-16 text-center text-muted-foreground">Carregando…</p>
      ) : rows.length === 0 ? (
        <p className="py-16 text-center text-muted-foreground">Nada encontrado. Tente outro nome.</p>
      ) : (
        <>
          <p className="py-3 text-xs text-muted-foreground">
            {rows.length > pageSize
              ? `Mostrando ${pageSize} de ${rows.length}; refine a busca para ver os demais.`
              : `${rows.length} ${rows.length === 1 ? "resultado" : "resultados"}`}
          </p>
          <ul className="overflow-hidden rounded-xl border border-border">
            {rows.slice(0, pageSize).map((item) => (
              <li key={slugOf(item)} className="border-b border-border last:border-0">
                <button
                  type="button"
                  onClick={() => setOpen(slugOf(item))}
                  className="flex w-full flex-col gap-0.5 px-4 py-3 text-left hover:bg-muted/60 sm:flex-row sm:items-center sm:gap-4"
                >
                  <span className="min-w-0 font-medium sm:w-1/3 sm:truncate">{column.title(item)}</span>
                  <span className="min-w-0 text-sm text-muted-foreground sm:flex-1 sm:truncate">
                    {column.detail(item, units)}
                  </span>
                </button>
              </li>
            ))}
          </ul>
        </>
      )}

      <CatalogDetail kind={kind} slug={open} onClose={() => setOpen(undefined)} />
    </div>
  );
}
