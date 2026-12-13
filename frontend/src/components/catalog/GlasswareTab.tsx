import { useState } from "react";
import type { Style } from "../../api/types";
import {
  glassLabel,
  glassNumber,
  glassSubtitle,
  groupColor,
  groupGlassware,
  srmColor,
  srmGradient,
  styleSrm,
  type GlassGroup,
} from "../../lib/glassware";
import { useGlassware, useStyles } from "../../lib/queries";
import { GlassSilhouette } from "./GlassSilhouette";

const eyebrow = "text-[11px] font-medium uppercase tracking-[0.06em] text-muted-foreground";
const count = (n: number) => `${n} ${n === 1 ? "estilo" : "estilos"}`;

function StyleLines({ styles }: { styles: Style[] }) {
  return (
    <ul className="mt-2.5 flex flex-col gap-0.5 text-xs text-muted-foreground">
      {styles.map((s) => (
        <li key={s.slug}>
          <span className="font-mono font-medium text-foreground">{s.id}</span> {s.name}
        </li>
      ))}
    </ul>
  );
}

function GlassCard({ group }: { group: GlassGroup }) {
  const { glass, styles } = group;

  return (
    <li className="flex gap-4 rounded-xl border border-border p-4" aria-label={glassLabel(glass)}>
      <span className="flex h-[148px] w-[76px] shrink-0 items-end justify-center rounded-lg bg-gradient-to-b from-[#FFFBF2] to-white pb-1.5">
        <GlassSilhouette slug={glass.slug} color={groupColor(styles)} />
      </span>
      <div className="min-w-0">
        <div className={eyebrow}>
          {String(glassNumber(glass.slug)).padStart(2, "0")} · {count(styles.length)}
        </div>
        <h3 className="mt-1 text-lg font-semibold leading-tight tracking-[-0.01em]">{glassLabel(glass)}</h3>
        <p className="text-xs text-muted-foreground">{glassSubtitle[glass.slug]}</p>
        <StyleLines styles={styles} />
      </div>
    </li>
  );
}

function SpareGlass({ group }: { group: GlassGroup }) {
  const { glass } = group;

  return (
    <li className="flex flex-col items-center gap-2 rounded-xl border border-border p-4 text-center" aria-label={glassLabel(glass)}>
      <span className="flex h-[148px] w-full items-end justify-center rounded-lg bg-gradient-to-b from-[#FFFBF2] to-white pb-1.5">
        <GlassSilhouette slug={glass.slug} color={groupColor([])} />
      </span>
      <div>
        <div className={eyebrow}>{String(glassNumber(glass.slug)).padStart(2, "0")} · sem estilo</div>
        <h3 className="mt-1 text-lg font-semibold leading-tight">{glassLabel(glass)}</h3>
        <p className="text-xs text-muted-foreground">{glassSubtitle[glass.slug]}</p>
      </div>
    </li>
  );
}

const oneDecimal = new Intl.NumberFormat("pt-BR", { maximumFractionDigits: 1 });

/** The scale of beer colors, and a glass filled with each shade of a style. */
function ColorScale({ styles }: { styles: Style[] }) {
  const colored = styles.filter((s) => s.color);
  const [slug, setSlug] = useState("");
  const style = colored.find((s) => s.slug === slug) ?? colored.find((s) => s.id === "18B") ?? colored[0];
  if (!style?.color) return null;

  const { min, max } = style.color;
  const steps = 6;
  const shades = Array.from({ length: steps }, (_, i) => {
    const srm = min.srm + ((max.srm - min.srm) * i) / (steps - 1);
    return { srm, ebc: min.ebc + ((max.ebc - min.ebc) * i) / (steps - 1) };
  });
  const place = (srm: number) => `${(Math.min(40, Math.max(1, srm)) - 1) / 39 * 100}%`;
  const mean = styleSrm(style) ?? min.srm;

  return (
    <section aria-labelledby="cor-liquido" className="mt-12">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <div className={eyebrow}>Cor do líquido</div>
          <h2 id="cor-liquido" className="mt-1 text-2xl font-semibold tracking-[-0.02em]">
            A cerveja muda com o EBC calculado
          </h2>
        </div>
        <label className="flex items-center gap-2 text-sm text-muted-foreground">
          Estilo
          <select
            value={style.slug}
            onChange={(e) => setSlug(e.target.value)}
            className="h-9 max-w-[16rem] rounded-md border border-border bg-background px-2 text-sm text-foreground"
          >
            {colored.map((s) => (
              <option key={s.slug} value={s.slug}>{s.id} · {s.name}</option>
            ))}
          </select>
        </label>
      </div>

      <div className="relative mt-5 h-10">
        <div className="absolute inset-x-0 top-3 h-4 rounded-full" style={{ backgroundImage: srmGradient }} />
        <div
          className="absolute top-0 h-8 rounded-md border-2 border-foreground"
          style={{ left: place(min.srm), width: `max(${(max.srm - min.srm) / 39 * 100}%, 6px)` }}
        />
        <div className="absolute top-0 h-10 w-1 -translate-x-1/2 rounded-sm bg-foreground" style={{ left: place(mean) }} />
      </div>
      <div className="mt-1 flex justify-between font-mono text-[11px] text-muted-foreground">
        <span>1 SRM</span>
        <span>{style.id} · {oneDecimal.format(min.srm)}–{oneDecimal.format(max.srm)} SRM · {oneDecimal.format(min.ebc)}–{oneDecimal.format(max.ebc)} EBC</span>
        <span>40 SRM</span>
      </div>

      <ul className="mt-6 grid grid-cols-3 gap-4 sm:grid-cols-6">
        {shades.map(({ srm, ebc }) => (
          <li key={srm} className="flex flex-col items-center gap-2">
            <GlassSilhouette slug="pint" color={srmColor(srm)} width={56} />
            <div className="text-center font-mono text-[11px] leading-4 text-muted-foreground">
              <div className="text-xs font-medium text-foreground">{oneDecimal.format(ebc)} EBC</div>
              {oneDecimal.format(srm)} SRM
            </div>
          </li>
        ))}
      </ul>
    </section>
  );
}

/** Screen 09: every glass with the styles that recommend it. */
export function GlasswareTab() {
  const glassware = useGlassware();
  const styles = useStyles();

  if (glassware.isPending || styles.isPending) {
    return <p className="mt-8 text-muted-foreground">Carregando…</p>;
  }
  if (glassware.error || styles.error) {
    return <p role="alert" className="mt-8 text-destructive">Não foi possível carregar os copos.</p>;
  }

  const groups = groupGlassware(glassware.data, styles.data);
  const { fallback } = groups;

  return (
    <div className="mt-8">
      <p className="max-w-2xl text-sm text-muted-foreground">
        O card de cor no dashboard desenha o copo indicado pelo estilo BJCP da receita e o enche
        com a cor estimada. Estilos sem copo indicado usam o Shaker, o copo padrão.
      </p>

      <ul className="mt-6 grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {groups.withStyles.map((g) => (
          <GlassCard key={g.glass.slug} group={g} />
        ))}
      </ul>

      {groups.spare.length > 0 && (
        <section aria-labelledby="outros-copos" className="mt-12">
          <div className={eyebrow}>Catálogo · glassware</div>
          <h2 id="outros-copos" className="mt-1 text-2xl font-semibold tracking-[-0.02em]">Outros copos disponíveis</h2>
          <p className="mt-1 max-w-xl text-sm text-muted-foreground">
            Ainda sem estilo BJCP associado. Prontos para uso quando um estilo passar a indicar um
            destes copos em <code className="font-mono text-xs">glassware_id</code>.
          </p>
          <ul className="mt-5 grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5">
            {groups.spare.map((g) => (
              <SpareGlass key={g.glass.slug} group={g} />
            ))}
          </ul>
        </section>
      )}

      {fallback && (
        <section aria-label="Copo padrão" className="mt-8 flex flex-col gap-5 rounded-xl border border-dashed border-primary/30 bg-primary-soft/40 p-6 sm:flex-row">
          <GlassSilhouette slug={fallback.glass.slug} color={groupColor([])} />
          <div className="sm:w-80 sm:shrink-0">
            <div className={eyebrow}>Padrão · {count(fallback.styles.length)}</div>
            <h3 className="mt-1 text-xl font-semibold">{glassLabel(fallback.glass)}</h3>
            <p className="mt-1 text-sm text-muted-foreground">
              Caldereta · pint americano. Servido quando o estilo não indica copo
              (<code className="font-mono text-xs">glassware.is_default</code>) ou a receita ainda não tem estilo.
            </p>
          </div>
          <p className="text-xs leading-5 text-muted-foreground">
            {fallback.styles.map((s) => s.name).join(", ")}
          </p>
        </section>
      )}

      <ColorScale styles={styles.data} />
    </div>
  );
}
