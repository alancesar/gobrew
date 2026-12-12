import { BookOpen, Calculator, FlaskConical, List } from "lucide-react";
import type { ReactNode } from "react";
import { NavLink } from "react-router-dom";
import type { Batch, Recipe } from "../api/types";
import { useUnits } from "../lib/units";
import { MobileTabBar } from "./MobileTabBar";
import { UnitToggle } from "./UnitToggle";

interface Active {
  recipe: Recipe;
  batch: Batch;
}

const soon = "Chega em uma próxima onda do app";

function Disabled({ icon, label, trailing }: { icon: ReactNode; label: string; trailing?: string }) {
  return (
    <span
      title={soon}
      aria-disabled
      className="flex items-center gap-2.5 rounded-md px-3 py-2 text-muted-foreground"
    >
      {icon}
      <span className="flex-1">{label}</span>
      {trailing && <span className="font-mono text-xs">{trailing}</span>}
    </span>
  );
}

export function AppShell({
  active,
  children,
}: {
  active: Active[];
  children: ReactNode;
}) {
  const { units } = useUnits();

  return (
    <div className="flex min-h-screen">
      <aside className="hidden w-60 shrink-0 flex-col gap-6 border-r border-border bg-sidebar px-3 py-5 lg:flex">
        <div className="flex items-center gap-2.5 px-2">
          <span className="grid size-7 place-items-center rounded-[7px] bg-foreground text-sm">🍺</span>
          <div className="leading-tight">
            <div className="text-[15px] font-semibold">gobrew</div>
            <div className="text-xs text-muted-foreground">Diário de bordo</div>
          </div>
        </div>

        <nav className="flex flex-col gap-0.5">
          <div className="px-3 pb-1 text-xs uppercase tracking-[0.06em] text-muted-foreground">
            Cervejaria
          </div>
          <NavLink
            to="/"
            className="flex items-center gap-2.5 rounded-md bg-muted px-3 py-2 font-medium"
          >
            <BookOpen className="size-4" /> Receitas
          </NavLink>
          <Disabled
            icon={<FlaskConical className="size-4" />}
            label="Lotes"
            trailing={active.length ? `${active.length} ativos` : undefined}
          />
          <Disabled icon={<List className="size-4" />} label="Catálogos" />
          <Disabled icon={<Calculator className="size-4" />} label="Calculadoras" />
        </nav>

        {active.length > 0 && (
          <nav className="flex flex-col gap-0.5">
            <div className="px-3 pb-1 text-xs uppercase tracking-[0.06em] text-muted-foreground">
              Em andamento
            </div>
            {active.map(({ recipe, batch }) => (
              <span key={batch.id} className="flex items-center gap-2.5 px-3 py-2">
                <span
                  className="size-2.5 rounded-sm"
                  style={{ backgroundColor: recipe.stats?.color.hex }}
                />
                <span className="flex-1 truncate">{recipe.name}</span>
                <span className="font-mono text-xs text-muted-foreground">
                  #{String(batch.number).padStart(2, "0")}
                </span>
              </span>
            ))}
          </nav>
        )}

        <div className="mt-auto flex items-center gap-2.5 border-t border-border px-2 pt-4">
          <span className="grid size-8 place-items-center rounded-full bg-primary-soft text-xs font-medium text-primary">
            AC
          </span>
          <div className="leading-tight">
            <div className="font-medium">Alan Cesar</div>
            <div className="text-xs text-muted-foreground">
              {units === "metric" ? "Métrico" : "Imperial"} · pt-BR
            </div>
          </div>
        </div>
      </aside>

      <div className="min-w-0 flex-1">
        <header className="hidden h-[52px] items-center justify-between border-b border-border px-8 lg:flex">
          <span className="text-muted-foreground">Receitas</span>
          <UnitToggle />
        </header>
        <main className="px-5 pb-32 pt-2 lg:px-8 lg:pb-16 lg:pt-12">{children}</main>
        <MobileTabBar />
      </div>
    </div>
  );
}
