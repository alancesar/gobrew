import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ChevronLeft, Copy, Plus } from "lucide-react";
import { lazy, Suspense, useState } from "react";
import { Link, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { api, ApiError } from "../api/client";
import type { Recipe } from "../api/types";
import { AppShell } from "../components/AppShell";
import { buttonGhost, buttonPrimary, Dialog } from "../components/Dialog";
import { BeerSwatch } from "../components/BeerSwatch";
import { BrewTab } from "../components/brew/BrewTab";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { BatchList, NewBatchDialog } from "../components/recipe/BatchList";
import { ChecklistCard } from "../components/recipe/ChecklistCard";
import { EquipmentCard } from "../components/recipe/EquipmentCard";
import { FermentablesCard, HopsCard, MiscCard, NotesCard, YeastCard } from "../components/recipe/IngredientCards";
import { ColorCard, IbuMethodsCard, TimelineCard } from "../components/recipe/SideCards";
import { MobileSection } from "../components/recipe/MobileSection";
import { Vitals } from "../components/recipe/Vitals";
import { activeStatuses, statusLabel } from "../lib/format";
import { duplicateBody } from "../lib/recipeBody";
import { equipmentSummary, fermentablesSummary, hopsSummary, yeastSummary } from "../lib/recipes";
import { useUnits } from "../lib/units";
import { useBatches, useRecipe, useRecipeBatches, useRecipeVersions, useRecipeList } from "../lib/queries";
import { useSaveRecipe } from "../lib/useSaveRecipe";

// The chart library weighs most of the app: load it with the tab.
const FermentTab = lazy(() => import("../components/ferment/FermentTab").then((m) => ({ default: m.FermentTab })));
const PackageTab = lazy(() => import("../components/package/PackageTab").then((m) => ({ default: m.PackageTab })));

const tabTrigger =
  "h-auto flex-none rounded-none px-0 pt-0 pb-3 text-sm data-active:font-medium group-data-horizontal/tabs:after:bottom-0";

function Shell({ title, children }: { title?: string; children: React.ReactNode }) {
  const list = useRecipeList("", "", "");

  return (
    <AppShell active={list.active} crumb={title}>
      {children}
    </AppShell>
  );
}

function Loaded({ recipe }: { recipe: Recipe }) {
  const navigate = useNavigate();
  const client = useQueryClient();
  const [params, setParams] = useSearchParams();
  const tabParam = params.get("tab");
  const tab = tabParam === "lotes" || tabParam === "brassagem" || tabParam === "fermentacao" || tabParam === "envase" ? tabParam : "receita";
  const { units } = useUnits();
  const save = useSaveRecipe(recipe);
  const versions = useRecipeVersions(recipe.id);
  const own = useRecipeBatches(recipe.id);
  const all = useBatches();
  const [newBatch, setNewBatch] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);

  const originVersions = versions.data ?? [];
  const ids = new Set(originVersions.map((v) => v.id));
  const batches = (all.data ?? []).filter((b) => ids.has(b.recipe_id));
  const versionOf = new Map(originVersions.map((v) => [v.id, v.version]));
  const last = batches.reduce<(typeof batches)[number] | undefined>((best, b) => (!best || b.id > best.id ? b : best), undefined);
  const mine = own.data ?? [];
  const lastOfThis = mine.reduce<(typeof mine)[number] | undefined>((best, b) => (!best || b.id > best.id ? b : best), undefined);
  const checklistBatch = lastOfThis && lastOfThis.status === "planned" ? lastOfThis : undefined;
  const active = last && activeStatuses.includes(last.status) ? last : undefined;

  const duplicate = useMutation({
    mutationFn: () => api.createRecipe(duplicateBody(recipe)),
    onSuccess: async (copy) => {
      await client.invalidateQueries();
      navigate(`/recipes/${copy.id}`);
    },
  });
  const remove = useMutation({
    mutationFn: () => api.deleteRecipe(recipe.id),
    onSuccess: async () => {
      await client.invalidateQueries();
      navigate("/");
    },
  });
  const inUse = remove.error instanceof ApiError && remove.error.status === 409;

  return (
    <Shell title={recipe.name}>
      <Link to="/" aria-label="Voltar às receitas" className="-mb-1 flex items-center gap-1 text-base text-primary lg:hidden">
        <ChevronLeft className="size-5" /> Receitas
      </Link>
      <div className="mt-3 flex flex-col gap-4 lg:mt-0 lg:flex-row lg:items-end lg:justify-between">
        <div className="flex items-start justify-between gap-3">
          <div className="min-w-0">
          <div className="flex flex-wrap items-center gap-2.5 text-sm text-muted-foreground">
            {recipe.style && <span className="rounded-md border border-border px-2 py-0.5 font-mono text-xs text-foreground">{recipe.style.id}</span>}
            <span>{recipe.style ? recipe.style.name : "Sem estilo"}</span>
            {active && (
              <span className="rounded-full bg-info-soft px-2 py-0.5 text-xs font-medium text-info">
                Lote #{String(active.number).padStart(2, "0")} · {statusLabel(active)}
              </span>
            )}
          </div>
          <h1 className="mt-2 text-[32px] font-semibold leading-tight tracking-[-0.03em] lg:text-5xl">{recipe.name}</h1>
          </div>
          <span className="lg:hidden"><BeerSwatch hex={recipe.stats?.color.hex} size={32} /></span>
        </div>
        <div className="flex flex-wrap gap-2">
          {recipe.version > 1 || originVersions.length > 1 ? (
            <label className="flex items-center gap-2 text-[13px] text-muted-foreground">
              Versão
              <select
                aria-label="Versão"
                value={recipe.id}
                onChange={(e) => navigate(`/recipes/${e.target.value}`)}
                className="h-9 rounded-md border border-input bg-background px-2 font-mono text-[13px] text-foreground"
              >
                {[...originVersions].sort((a, b) => b.version - a.version).map((v) => (
                  <option key={v.id} value={v.id}>v{v.version}</option>
                ))}
              </select>
            </label>
          ) : null}
          <button type="button" className={buttonGhost} onClick={() => duplicate.mutate()} disabled={duplicate.isPending}>
            <Copy className="size-4" /> Duplicar
          </button>
          <button type="button" className={buttonPrimary} onClick={() => setNewBatch(true)}>
            <Plus className="size-4" /> Novo lote
          </button>
        </div>
      </div>

      <Tabs value={tab} onValueChange={(v) => setParams(v === "receita" ? {} : { tab: v })} className="mt-6 gap-0">
        <TabsList variant="line" aria-label="Seções" className="-mx-5 h-auto w-auto justify-start gap-6 overflow-x-auto rounded-none border-b border-border p-0 px-5 whitespace-nowrap lg:mx-0 lg:px-0">
          <TabsTrigger value="receita" className={tabTrigger}>Receita</TabsTrigger>
          <TabsTrigger value="brassagem" className={tabTrigger}>Brassagem</TabsTrigger>
          <TabsTrigger value="fermentacao" className={tabTrigger}>Fermentação</TabsTrigger>
          <TabsTrigger value="envase" className={tabTrigger}>Envase & degustação</TabsTrigger>
          <TabsTrigger value="lotes" className={tabTrigger}>
            Lotes <span className="font-mono text-xs text-muted-foreground">{batches.length}</span>
          </TabsTrigger>
        </TabsList>
      </Tabs>

      {versions.data && recipe.version < Math.max(...originVersions.map((v) => v.version)) && (
        <p className="mt-4 rounded-md bg-info-soft px-3 py-2 text-[13px] text-info">
          Você está vendo a v{recipe.version}; há versões mais novas desta receita.
        </p>
      )}
      {save.isError && <p role="alert" className="mt-4 text-sm text-destructive">Não foi possível salvar a receita.</p>}

      {tab === "brassagem" ? (
        <div className="mt-6"><BrewTab recipe={recipe} batch={lastOfThis} /></div>
      ) : tab === "fermentacao" ? (
        <div className="mt-6">
          <Suspense fallback={<p className="text-muted-foreground">Carregando…</p>}><FermentTab recipe={recipe} batch={lastOfThis} /></Suspense>
        </div>
      ) : tab === "envase" ? (
        <div className="mt-6">
          <Suspense fallback={<p className="text-muted-foreground">Carregando…</p>}><PackageTab recipe={recipe} batch={lastOfThis} /></Suspense>
        </div>
      ) : tab === "lotes" ? (
        <div className="mt-6"><BatchList batches={batches} versionOf={versionOf} /></div>
      ) : (
        <div className="mt-6 flex flex-col gap-6">
          {mine.length > 0 && (
            <p className="rounded-md bg-info-soft px-3 py-2 text-[13px] text-info">
              Esta versão tem lotes: salvar uma alteração cria a v{Math.max(...originVersions.map((v) => v.version), recipe.version) + 1}.
            </p>
          )}
          <Vitals recipe={recipe} />
          <div className="grid grid-cols-1 items-start gap-6 lg:grid-cols-[1fr_320px]">
            <div className="flex min-w-0 flex-col gap-6 max-lg:gap-0">
              <MobileSection title="Lote e equipamento" summary={equipmentSummary(recipe, units)}><EquipmentCard recipe={recipe} save={save.mutate} /></MobileSection>
              <MobileSection title="Fermentáveis" summary={fermentablesSummary(recipe, units)}><FermentablesCard recipe={recipe} save={save.mutate} /></MobileSection>
              <MobileSection title="Lúpulos" summary={hopsSummary(recipe, units)}><HopsCard recipe={recipe} save={save.mutate} /></MobileSection>
              <MiscCard recipe={recipe} save={save.mutate} />
              <div className="grid items-start gap-6 max-lg:gap-0 lg:grid-cols-2">
                <MobileSection title="Levedura" summary={yeastSummary(recipe)}><YeastCard recipe={recipe} save={save.mutate} /></MobileSection>
                {checklistBatch ? <ChecklistCard batch={checklistBatch} /> : <NotesCard recipe={recipe} save={save.mutate} />}
              </div>
              {checklistBatch && <NotesCard recipe={recipe} save={save.mutate} />}
            </div>
            <div className="flex flex-col gap-6">
              <ColorCard recipe={recipe} />
              <IbuMethodsCard recipe={recipe} />
              <TimelineCard batch={last} recipeID={recipe.id} />
              <button type="button" className="self-start text-[13px] text-destructive" onClick={() => { remove.reset(); setConfirmDelete(true); }}>
                Excluir receita
              </button>
            </div>
          </div>
        </div>
      )}

      {newBatch && (
        <NewBatchDialog recipeID={recipe.id} recipeName={recipe.name} nextNumber={mine.length ? Math.max(...mine.map((b) => b.number)) + 1 : 1} onClose={() => setNewBatch(false)} />
      )}
      {confirmDelete && (
        <Dialog open onClose={() => setConfirmDelete(false)} title={`Excluir “${recipe.name}”?`}>
          {inUse ? (
            <p role="alert" className="rounded-md border border-destructive bg-destructive-soft px-3 py-2 text-sm font-medium text-destructive">
              Receita com lotes não pode ser excluída.
            </p>
          ) : (
            <p className="text-sm text-muted-foreground">A receita será apagada. Isso não pode ser desfeito.</p>
          )}
          <div className="flex justify-end gap-2">
            <button type="button" className={buttonGhost} onClick={() => setConfirmDelete(false)}>Cancelar</button>
            {!inUse && (
              <button type="button" className="flex h-9 items-center rounded-md bg-destructive px-4 text-sm font-medium text-white disabled:opacity-60" onClick={() => remove.mutate()} disabled={remove.isPending}>
                Excluir
              </button>
            )}
          </div>
        </Dialog>
      )}
    </Shell>
  );
}

export function RecipePage() {
  const id = Number(useParams().id);
  const recipe = useRecipe(id);

  if (recipe.isPending) {
    return <Shell><p className="text-muted-foreground">Carregando…</p></Shell>;
  }

  if (recipe.error) {
    const missing = recipe.error instanceof ApiError && recipe.error.status === 404;

    return (
      <Shell>
        <div className="flex flex-col items-center gap-3 py-24 text-center">
          {missing ? (
            <>
              <span className="font-mono text-[13px] text-muted-foreground">404</span>
              <h1 className="text-2xl font-semibold">Receita não encontrada.</h1>
              <p className="text-muted-foreground">Ela pode ter sido excluída ou o endereço está errado.</p>
              <Link to="/" className={buttonPrimary}>Voltar às receitas</Link>
            </>
          ) : (
            <>
              <p role="alert" className="font-semibold text-destructive">Não foi possível carregar a receita.</p>
              <button type="button" className={buttonGhost} onClick={() => recipe.refetch()}>Tentar de novo</button>
            </>
          )}
        </div>
      </Shell>
    );
  }

  return <Loaded key={recipe.data.id} recipe={recipe.data} />;
}
