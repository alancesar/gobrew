import { useMutation, useQueryClient } from "@tanstack/react-query";
import {
  api,
  type CarbonationBody,
  type ConditioningBody,
  type EventBody,
  type MaturationAdditionBody,
  type MaturationBody,
  type MeasurementBody,
  type PackagingBody,
  type StepBody,
  type TastingBody,
} from "../api/client";

/**
 * The writes of the brew-day logbook of a batch. Each one refreshes what the
 * screen reads: the log, the report and the batch lists.
 */
export function useLogbook(batchID: number) {
  const client = useQueryClient();
  const refresh = () => client.invalidateQueries();

  const step = useMutation({
    mutationFn: async (steps: { stage: string; body: StepBody }[]) => {
      for (const s of steps) await api.saveStep(batchID, s.stage, s.body);
    },
    onSuccess: refresh,
  });

  const addition = useMutation({
    mutationFn: (a: { kind: "hop" | "misc"; index: number; addedAt: string | null }) =>
      a.addedAt === null
        ? api.deleteAddition(batchID, a.kind, a.index)
        : api.saveAddition(batchID, a.kind, a.index, a.addedAt),
    onSuccess: refresh,
  });

  const measurement = useMutation({
    mutationFn: (m: { id?: number; body: MeasurementBody }) =>
      m.id === undefined ? api.addMeasurement(batchID, m.body) : api.updateMeasurement(batchID, m.id, m.body),
    onSuccess: refresh,
  });

  const removeMeasurement = useMutation({
    mutationFn: (id: number) => api.deleteMeasurement(batchID, id),
    onSuccess: refresh,
  });

  const event = useMutation({
    mutationFn: (e: { id?: number; body: EventBody }) =>
      e.id === undefined ? api.addEvent(batchID, e.body) : api.updateEvent(batchID, e.id, e.body),
    onSuccess: refresh,
  });

  const removeEvent = useMutation({
    mutationFn: (id: number) => api.deleteEvent(batchID, id),
    onSuccess: refresh,
  });

  const maturation = useMutation({
    mutationFn: (body: MaturationBody) => api.saveMaturation(batchID, body),
    onSuccess: refresh,
  });

  const removeMaturation = useMutation({
    mutationFn: () => api.deleteMaturation(batchID),
    onSuccess: refresh,
  });

  const maturationAddition = useMutation({
    mutationFn: (a: { id?: number; body: MaturationAdditionBody }) =>
      a.id === undefined
        ? api.addMaturationAddition(batchID, a.body)
        : api.updateMaturationAddition(batchID, a.id, a.body),
    onSuccess: refresh,
  });

  const removeMaturationAddition = useMutation({
    mutationFn: (id: number) => api.deleteMaturationAddition(batchID, id),
    onSuccess: refresh,
  });

  const carbonation = useMutation({
    mutationFn: (body: CarbonationBody) => api.saveCarbonation(batchID, body),
    onSuccess: refresh,
  });

  const removeCarbonation = useMutation({
    mutationFn: () => api.deleteCarbonation(batchID),
    onSuccess: refresh,
  });

  const packaging = useMutation({
    mutationFn: (body: PackagingBody) => api.savePackaging(batchID, body),
    onSuccess: refresh,
  });

  const removePackaging = useMutation({
    mutationFn: () => api.deletePackaging(batchID),
    onSuccess: refresh,
  });

  const conditioning = useMutation({
    mutationFn: (body: ConditioningBody) => api.saveConditioning(batchID, body),
    onSuccess: refresh,
  });

  const removeConditioning = useMutation({
    mutationFn: () => api.deleteConditioning(batchID),
    onSuccess: refresh,
  });

  const tasting = useMutation({
    mutationFn: (body: TastingBody) => api.saveTasting(batchID, body),
    onSuccess: refresh,
  });

  const removeTasting = useMutation({
    mutationFn: () => api.deleteTasting(batchID),
    onSuccess: refresh,
  });

  return {
    step,
    addition,
    measurement,
    removeMeasurement,
    event,
    removeEvent,
    maturation,
    removeMaturation,
    maturationAddition,
    removeMaturationAddition,
    carbonation,
    removeCarbonation,
    packaging,
    removePackaging,
    conditioning,
    removeConditioning,
    tasting,
    removeTasting,
  };
}
