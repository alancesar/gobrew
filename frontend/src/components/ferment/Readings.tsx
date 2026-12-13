import { Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardAction, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Reading } from "../../api/types";
import { instrument } from "../../lib/fermentation";
import { formatGravity, formatStamp, type UnitSystem } from "../../lib/format";
import { defaultWCF, formatTemperature } from "../../lib/measure";

const one = new Intl.NumberFormat("pt-BR", { minimumFractionDigits: 1, maximumFractionDigits: 1 });

/** The gravity readings, the latest first; a row opens the reading to edit. */
export function Readings({
  readings,
  wcf,
  units,
  onAdd,
  onEdit,
}: {
  readings: Reading[];
  wcf?: number;
  units: UnitSystem;
  onAdd: () => void;
  onEdit: (r: Reading) => void;
}) {
  const sorted = [...readings].sort((a, b) => b.day - a.day || b.taken_at.localeCompare(a.taken_at));

  return (
    <Card role="region" aria-label="Leituras" className="gap-0 py-0">
      <CardHeader className="border-b py-4">
        <CardTitle className="text-base">Leituras</CardTitle>
        <CardDescription>Refratômetro corrigido pela fórmula de Terrill · WCF {String(wcf ?? defaultWCF).replace(".", ",")}</CardDescription>
        <CardAction>
          <Button type="button" size="sm" onClick={onAdd}>
            <Plus data-icon="inline-start" /> Nova leitura
          </Button>
        </CardAction>
      </CardHeader>
      {sorted.length === 0 ? (
        <p className="px-6 py-6 text-sm text-muted-foreground">Nenhuma leitura ainda. Registre a gravidade a cada dia de fermentação.</p>
      ) : (
        <Table>
          <TableHeader className="bg-muted">
            <TableRow>
              <TableHead className="pl-6">Dia</TableHead>
              <TableHead>Data</TableHead>
              <TableHead className="max-md:hidden">Instrumento</TableHead>
              <TableHead className="text-right">Leitura</TableHead>
              <TableHead className="text-right">SG</TableHead>
              <TableHead className="text-right">Temp.</TableHead>
              <TableHead className="pr-6 max-md:hidden">Nota</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {sorted.map((r, i) => (
              <TableRow key={r.id} onClick={() => onEdit(r)} className={`h-12 cursor-pointer ${i === 0 ? "bg-primary-soft hover:bg-primary-soft" : ""}`}>
                <TableCell className="pl-6 font-mono font-semibold">D{r.day}</TableCell>
                <TableCell>{formatStamp(r.taken_at)}</TableCell>
                <TableCell className="text-muted-foreground max-md:hidden">{instrument(r)}</TableCell>
                <TableCell className="text-right font-mono">
                  {r.gravity === undefined ? "—" : r.gravity_unit === "brix" ? `${one.format(r.gravity)} °Bx` : formatGravity(r.gravity)}
                </TableCell>
                <TableCell className="text-right font-mono font-semibold">{formatGravity(r.sg)}</TableCell>
                <TableCell className="text-right font-mono">{r.temperature_c === undefined ? "—" : formatTemperature(r.temperature_c, units)}</TableCell>
                <TableCell className="pr-6 text-muted-foreground max-md:hidden">{r.description || "—"}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </Card>
  );
}
