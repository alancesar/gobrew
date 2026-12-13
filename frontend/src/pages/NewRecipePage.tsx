import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { api } from "../api/client";
import { AppShell } from "../components/AppShell";
import { buttonGhost, buttonPrimary, Field } from "../components/Dialog";
import { useEquipment, useRecipeList, useStyles } from "../lib/queries";
import { emptyBody } from "../lib/recipeBody";
import { Input } from "../components/ui/input";
import { NativeSelect } from "../components/ui/native-select";

export function NewRecipePage() {
  const navigate = useNavigate();
  const client = useQueryClient();
  const list = useRecipeList("", "", "");
  const styles = useStyles();
  const profiles = useEquipment();
  const [name, setName] = useState("");
  const [style, setStyle] = useState("");
  const [profile, setProfile] = useState("");

  const chosen = profiles.data?.find((p) => String(p.id) === (profile || String(profiles.data?.[0]?.id)));
  const create = useMutation({
    mutationFn: () => api.createRecipe(emptyBody(name.trim(), style, chosen!)),
    onSuccess: async (r) => {
      await client.invalidateQueries();
      navigate(`/recipes/${r.id}`);
    },
  });

  return (
    <AppShell active={list.active}>
      <h1 className="text-3xl font-semibold tracking-[-0.03em]">Nova receita</h1>
      <form
        className="mt-6 flex max-w-xl flex-col gap-4 rounded-xl border border-border p-6"
        onSubmit={(e) => { e.preventDefault(); if (chosen && name.trim()) create.mutate(); }}
      >
        <Field label="Nome">
          <Input value={name} onChange={(e) => setName(e.target.value)} aria-label="Nome" autoFocus />
        </Field>
        <div className="flex gap-3">
          <Field label="Estilo">
            <NativeSelect value={style} onChange={(e) => setStyle(e.target.value)} aria-label="Estilo">
              <option value="">Sem estilo</option>
              {styles.data?.map((s) => <option key={s.slug} value={s.slug}>{s.id} · {s.name}</option>)}
            </NativeSelect>
          </Field>
          <Field label="Perfil de equipamento">
            <NativeSelect value={profile} onChange={(e) => setProfile(e.target.value)} aria-label="Perfil de equipamento">
              {profiles.data?.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}
            </NativeSelect>
          </Field>
        </div>
        {profiles.data?.length === 0 && (
          <p className="text-[13px] text-destructive">Cadastre um perfil de equipamento antes de criar uma receita.</p>
        )}
        {create.isError && <p role="alert" className="text-sm text-destructive">Não foi possível criar a receita.</p>}
        <div className="flex justify-end gap-2">
          <button type="button" className={buttonGhost} onClick={() => navigate("/")}>Cancelar</button>
          <button type="submit" className={buttonPrimary} disabled={!chosen || !name.trim() || create.isPending}>Criar receita</button>
        </div>
      </form>
    </AppShell>
  );
}
