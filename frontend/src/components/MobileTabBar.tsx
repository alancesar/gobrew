import { BookOpen, Calculator, FlaskConical, List, Plus } from "lucide-react";
import type { ReactNode } from "react";
import { NavLink } from "react-router-dom";

const soon = "Chega em uma próxima onda do app";

function Soon({ icon, label }: { icon: ReactNode; label: string }) {
  return (
    <span
      title={soon}
      aria-disabled
      className="flex w-16 shrink-0 flex-col items-center gap-[3px] text-muted-foreground opacity-60"
    >
      {icon}
      <span className="text-[11px] font-medium leading-[14px]">{label}</span>
    </span>
  );
}

/** The bottom navigation of the mobile layout. */
export function MobileTabBar() {
  return (
    <nav
      aria-label="Navegação"
      className="fixed inset-x-0 bottom-0 z-10 flex items-center justify-around border-t border-border bg-background/95 px-3 pb-[max(1.25rem,env(safe-area-inset-bottom))] pt-2.5 lg:hidden"
    >
      <NavLink
        to="/"
        className="flex w-16 shrink-0 flex-col items-center gap-[3px] text-foreground"
      >
        <BookOpen className="size-[22px]" />
        <span className="text-[11px] font-medium leading-[14px]">Receitas</span>
      </NavLink>
      <NavLink
        to="/batches"
        className={({ isActive }) =>
          `flex w-16 shrink-0 flex-col items-center gap-[3px] ${isActive ? "text-primary" : "text-muted-foreground"}`
        }
      >
        <FlaskConical className="size-[22px]" />
        <span className="text-[11px] font-medium leading-[14px]">Lotes</span>
      </NavLink>
      <NavLink
        to="/recipes/new"
        aria-label="Nova receita"
        className="grid size-[52px] shrink-0 place-items-center rounded-full bg-primary text-primary-foreground shadow-[0_4px_12px_rgba(180,83,9,0.35)]"
      >
        <Plus className="size-6" strokeWidth={2.5} />
      </NavLink>
      <Soon icon={<Calculator className="size-[22px]" />} label="Calcular" />
      <NavLink
        to="/catalog"
        className={({ isActive }) =>
          `flex w-16 shrink-0 flex-col items-center gap-[3px] ${isActive ? "text-primary" : "text-muted-foreground"}`
        }
      >
        <List className="size-[22px]" />
        <span className="text-[11px] font-medium leading-[14px]">Catálogo</span>
      </NavLink>
    </nav>
  );
}
