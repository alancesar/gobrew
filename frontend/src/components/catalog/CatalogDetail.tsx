import type { ReactNode } from "react";
import type {
  CatalogFermentable,
  CatalogHop,
  CatalogKind,
  CatalogYeast,
  Range,
  Style,
} from "../../api/types";
import { formatGravity, formatIBU, formatPercentRange } from "../../lib/format";
import { formatTemperature } from "../../lib/measure";
import { useCatalogItem } from "../../lib/queries";
import { useUnits } from "../../lib/units";
import { Dialog } from "../Dialog";

type Entry = Style & CatalogHop & CatalogFermentable & CatalogYeast;

function Row({ label, children }: { label: string; children?: ReactNode }) {
  if (children === undefined || children === null || children === "" || children === false) return null;

  return (
    <div className="flex gap-3 text-sm">
      <dt className="w-28 shrink-0 text-muted-foreground">{label}</dt>
      <dd className="min-w-0 flex-1">{children}</dd>
    </div>
  );
}

function Text({ label, children }: { label: string; children?: string }) {
  if (!children) return null;

  return (
    <section>
      <h3 className="text-[11px] font-medium uppercase tracking-[0.06em] text-muted-foreground">{label}</h3>
      <p className="mt-1 text-sm leading-6">{children}</p>
    </section>
  );
}

const span = (r: Range | undefined, format: (n: number) => string, unit = "") =>
  r ? `${format(r.min)}–${format(r.max)}${unit}` : undefined;
const spanPercent = (r?: Range) => (r ? formatPercentRange(r) : undefined);
const list = (items?: string[]) => (items && items.length > 0 ? items.join(", ") : undefined);

/** The sheet of one catalog entry, read by slug when it opens. */
export function CatalogDetail({
  kind,
  slug,
  onClose,
}: {
  kind: CatalogKind;
  slug?: string;
  onClose: () => void;
}) {
  const { units } = useUnits();
  const item = useCatalogItem<Entry>(kind, slug);
  const e = item.data;
  const degrees = (r?: Range) => r && `${formatTemperature(r.min, units)}–${formatTemperature(r.max, units)}`;

  return (
    <Dialog open={!!slug} onClose={onClose} title={e?.name ?? "Catálogo"}>
      {item.error ? (
        <p role="alert" className="text-destructive">Não foi possível carregar a ficha.</p>
      ) : !e ? (
        <p className="text-muted-foreground">Carregando…</p>
      ) : (
        <>
          <dl className="flex flex-col gap-1.5">
            {kind === "styles" && (
              <>
                <Row label="Código">{e.id}</Row>
                <Row label="Categoria">{e.category}</Row>
                <Row label="OG">{span(e.og, formatGravity)}</Row>
                <Row label="FG">{span(e.fg, formatGravity)}</Row>
                <Row label="Amargor">{span(e.bitterness, formatIBU, " IBU")}</Row>
                <Row label="ABV">{spanPercent(e.alcohol_by_volume)}</Row>
                <Row label="Cor">{e.color && `${e.color.min.srm}–${e.color.max.srm} SRM · ${e.color.min.ebc.toFixed(1)}–${e.color.max.ebc.toFixed(1)} EBC`}</Row>
                <Row label="Copo">{e.glassware?.name}</Row>
                <Row label="Origem">{e.country}</Row>
                <Row label="Tags">{list(e.tags)}</Row>
              </>
            )}
            {kind === "hops" && (
              <>
                <Row label="Origem">{e.country}</Row>
                <Row label="Alfa-ácidos">{spanPercent(e.alpha_acids)}{e.alpha_level && ` · ${e.alpha_level}`}</Row>
                <Row label="Beta-ácidos">{spanPercent(e.beta_acids)}</Row>
                <Row label="Finalidade">{list(e.purposes)}</Row>
                <Row label="Sabores">{list(e.flavors?.map((f) => f.name))}</Row>
                <Row label="Substitutos">{list(e.substitutes)}</Row>
                <Row label="Combina com">{list(e.pairings)}</Row>
                <Row label="Outros nomes">{list(e.alt_names)}</Row>
              </>
            )}
            {kind === "fermentables" && (
              <>
                <Row label="Categoria">{e.category}</Row>
                <Row label="Tipo">{e.type}</Row>
                <Row label="Origem">{e.country}</Row>
                <Row label="Cor">{`${e.color_lovibond} °L`}</Row>
                <Row label="Extrato">{`${e.ppg} PPG`}</Row>
              </>
            )}
            {kind === "yeasts" && (
              <>
                <Row label="Laboratório">{e.laboratory}</Row>
                <Row label="Produto">{e.product}</Row>
                <Row label="Tipo">{e.type}</Row>
                <Row label="Forma">{e.form}</Row>
                <Row label="Atenuação">{spanPercent(e.attenuation)}</Row>
                <Row label="Temperatura">{degrees(e.temperature_c)}</Row>
                <Row label="Floculação">{e.flocculation}</Row>
                <Row label="Tolerância">{e.alcohol_tolerance}</Row>
                <Row label="Outros nomes">{list(e.alt_names)}</Row>
              </>
            )}
          </dl>
          <Text label="Descrição">{e.description}</Text>
          <Text label="Impressão geral">{e.overall_impression}</Text>
          <Text label="Aroma">{e.aroma}</Text>
          <Text label="Aparência">{e.appearance}</Text>
          <Text label="Sabor">{e.flavor}</Text>
          <Text label="Sensação na boca">{e.mouthfeel}</Text>
          <Text label="Exemplos comerciais">{list(e.commercial_examples)}</Text>
        </>
      )}
    </Dialog>
  );
}
