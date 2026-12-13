import { BookOpen, Calculator, FlaskConical, List } from "lucide-react";
import type { ReactNode } from "react";
import { Link, NavLink, useLocation } from "react-router-dom";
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
  crumb,
  children,
}: {
  active: Active[];
  /** The name after "Receitas /" in the top bar, on a recipe's page. */
  crumb?: string;
  children: ReactNode;
}) {
  const { units } = useUnits();
  const path = useLocation().pathname;
  const inRecipes = path === "/" || path.startsWith("/recipes");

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
            className={`flex items-center gap-2.5 rounded-md px-3 py-2 ${inRecipes ? "bg-muted font-medium" : ""}`}
          >
            <BookOpen className="size-4" /> Receitas
          </NavLink>
          <NavLink
            to="/batches"
            className={({ isActive }) => `flex items-center gap-2.5 rounded-md px-3 py-2 ${isActive ? "bg-muted font-medium" : ""}`}
          >
            <FlaskConical className="size-4" />
            <span className="flex-1">Lotes</span>
            {active.length > 0 && <span className="font-mono text-xs text-muted-foreground">{active.length} ativos</span>}
          </NavLink>
          <NavLink
            to="/catalog"
            className={({ isActive }) => `flex items-center gap-2.5 rounded-md px-3 py-2 ${isActive ? "bg-muted font-medium" : ""}`}
          >
            <List className="size-4" /> Catálogos
          </NavLink>
          <Disabled icon={<Calculator className="size-4" />} label="Calculadoras" />
        </nav>

        {active.length > 0 && (
          <nav className="flex flex-col gap-0.5">
            <div className="px-3 pb-1 text-xs uppercase tracking-[0.06em] text-muted-foreground">
              Em andamento
            </div>
            {active.map(({ recipe, batch }) => (
              <Link key={batch.id} to={`/recipes/${recipe.id}`} className="flex items-center gap-2.5 px-3 py-2 hover:bg-muted">
                <span
                  className="size-2.5 rounded-sm"
                  style={{ backgroundColor: recipe.stats?.color.hex }}
                />
                <span className="flex-1 truncate">{recipe.name}</span>
                <span className="font-mono text-xs text-muted-foreground">
                  #{String(batch.number).padStart(2, "0")}
                </span>
              </Link>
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
          <nav aria-label="Navegação" className="flex gap-2.5 text-muted-foreground">
            <Link to="/">Receitas</Link>
            {crumb && (
              <>
                <span>/</span>
                <span className="text-foreground">{crumb}</span>
              </>
            )}
          </nav>
          <UnitToggle />
        </header>
        <main className="px-5 pb-32 pt-2 lg:px-8 lg:pb-16 lg:pt-12">{children}</main>
        <MobileTabBar />
      </div>
    </div>
  );
}
