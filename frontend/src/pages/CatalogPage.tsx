import { useSearchParams } from "react-router-dom";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import type { CatalogKind } from "../api/types";
import { AppShell } from "../components/AppShell";
import { CatalogList } from "../components/catalog/CatalogList";
import { GlasswareTab } from "../components/catalog/GlasswareTab";
import { useRecipeList } from "../lib/queries";

const tabs: [string, string][] = [
  ["copos", "Copos"],
  ["estilos", "Estilos"],
  ["lupulos", "Lúpulos"],
  ["fermentaveis", "Fermentáveis"],
  ["leveduras", "Leveduras"],
];

const kinds: Record<string, CatalogKind> = {
  estilos: "styles",
  lupulos: "hops",
  fermentaveis: "fermentables",
  leveduras: "yeasts",
};

const tabTrigger =
  "flex-none rounded-none border-0 px-0 pb-2.5 pt-0 text-[15px] data-active:font-semibold";

export function CatalogPage() {
  const [params, setParams] = useSearchParams();
  const requested = params.get("tab") ?? "copos";
  const tab = tabs.some(([v]) => v === requested) ? requested : "copos";
  const list = useRecipeList("", "", "");

  return (
    <AppShell active={list.active} crumb="Catálogos">
      <h1 className="text-3xl font-semibold tracking-[-0.03em] lg:text-5xl">
        {tab === "copos" ? "Copos por estilo" : "Catálogos"}
      </h1>
      <Tabs
        value={tab}
        onValueChange={(v) => setParams(v === "copos" ? {} : { tab: v })}
        className="mt-6 gap-0"
      >
        <TabsList
          variant="line"
          aria-label="Catálogos"
          className="-mx-5 h-auto w-auto justify-start gap-6 overflow-x-auto rounded-none border-b border-border p-0 px-5 whitespace-nowrap lg:mx-0 lg:px-0"
        >
          {tabs.map(([value, label]) => (
            <TabsTrigger key={value} value={value} className={tabTrigger}>{label}</TabsTrigger>
          ))}
        </TabsList>
      </Tabs>
      {tab === "copos" ? <GlasswareTab /> : <CatalogList key={tab} kind={kinds[tab]} />}
    </AppShell>
  );
}
