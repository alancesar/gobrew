import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { api, uploadToStorage } from "../../api/client";
import { fromLocalInput, toLocalInput } from "../../lib/datetime";
import { logStages, stageLabel } from "../../lib/format";
import { buttonGhost, buttonPrimary, Dialog, Field } from "../Dialog";
import { Input } from "../ui/input";
import { NativeSelect } from "../ui/native-select";
import { Textarea } from "../ui/textarea";

export const severityLabel: Record<string, string> = { low: "Baixa", medium: "Média", high: "Alta" };

/**
 * Records an incident, then sends each photo: ask the API where to upload,
 * send the file to the storage, record it by its key. A photo that fails
 * leaves the incident saved, so a retry only sends the photos again.
 */
export function IncidentDialog({ batchID, stage, onClose }: { batchID: number; stage: string; onClose: () => void }) {
  const client = useQueryClient();
  const [f, setF] = useState({ stage, at: toLocalInput(new Date()), title: "", description: "", severity: "low" });
  const [files, setFiles] = useState<File[]>([]);
  const [invalid, setInvalid] = useState<string>();
  const [incidentID, setIncidentID] = useState<number>();
  const set = (patch: Partial<typeof f>) => setF((prev) => ({ ...prev, ...patch }));

  const save = useMutation({
    mutationFn: async () => {
      let id = incidentID;

      if (id === undefined) {
        const created = await api.addIncident(batchID, {
          stage: f.stage,
          occurred_at: fromLocalInput(f.at),
          title: f.title.trim(),
          description: f.description.trim(),
          severity: f.severity,
        });
        id = created.id;
        setIncidentID(id);
      }

      for (const file of files) {
        const upload = await api.requestPhotoUpload(batchID, id, file.type);
        await uploadToStorage(upload, file);
        await api.addPhoto(batchID, id, upload.key);
      }
    },
    onSuccess: async () => {
      await client.invalidateQueries();
      onClose();
    },
    onError: () => client.invalidateQueries(),
  });

  const submit = (e: React.FormEvent) => {
    e.preventDefault();

    if (incidentID === undefined && !f.title.trim()) {
      setInvalid("Dê um título à ocorrência.");
      return;
    }

    if (incidentID === undefined && !fromLocalInput(f.at)) {
      setInvalid("Informe a data e a hora.");
      return;
    }

    setInvalid(undefined);
    save.mutate();
  };

  return (
    <Dialog open onClose={onClose} title="Registrar ocorrência">
      <form onSubmit={submit} className="flex flex-col gap-3.5">
        <Field label="Título">
          <Input aria-label="Título" value={f.title} disabled={incidentID !== undefined} onChange={(e) => set({ title: e.target.value })} placeholder="Ex.: Boil-over na fervura" />
        </Field>
        <div className="flex gap-3">
          <Field label="Etapa">
            <NativeSelect aria-label="Etapa da ocorrência" value={f.stage} disabled={incidentID !== undefined} onChange={(e) => set({ stage: e.target.value })}>
              {logStages.map((s) => <option key={s} value={s}>{stageLabel(s)}</option>)}
            </NativeSelect>
          </Field>
          <Field label="Gravidade">
            <NativeSelect aria-label="Gravidade da ocorrência" value={f.severity} disabled={incidentID !== undefined} onChange={(e) => set({ severity: e.target.value })}>
              {Object.entries(severityLabel).map(([k, v]) => <option key={k} value={k}>{v}</option>)}
            </NativeSelect>
          </Field>
        </div>
        <Field label="Hora">
          <Input aria-label="Hora da ocorrência" type="datetime-local" value={f.at} disabled={incidentID !== undefined} onChange={(e) => set({ at: e.target.value })} />
        </Field>
        <Field label="Descrição">
          <Textarea aria-label="Descrição da ocorrência" value={f.description} disabled={incidentID !== undefined} onChange={(e) => set({ description: e.target.value })} rows={3} className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm outline-none focus:border-ring" />
        </Field>
        <Field label="Fotos">
          <Input
            aria-label="Fotos"
            type="file"
            accept="image/*"
            capture="environment"
            multiple
            onChange={(e) => setFiles(Array.from(e.target.files ?? []))}
            className="text-sm file:mr-3 file:h-8 file:rounded-md file:border file:border-border file:bg-background file:px-3 file:text-[13px]"
          />
        </Field>
        {(invalid || save.isError) && (
          <p role="alert" className="text-sm text-destructive">
            {invalid ?? (incidentID !== undefined ? "A ocorrência foi salva, mas uma foto não foi enviada. Tente de novo." : "Não foi possível salvar a ocorrência.")}
          </p>
        )}
        <div className="flex justify-end gap-2">
          <button type="button" className={buttonGhost} onClick={onClose}>{incidentID !== undefined ? "Fechar" : "Cancelar"}</button>
          <button type="submit" className={buttonPrimary} disabled={save.isPending}>
            {save.isPending ? "Enviando…" : incidentID !== undefined ? "Enviar fotos" : "Salvar"}
          </button>
        </div>
      </form>
    </Dialog>
  );
}
