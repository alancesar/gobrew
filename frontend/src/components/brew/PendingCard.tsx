import type { BrewReport } from "../../api/types";
import { pendingGroups } from "../../lib/brewDay";

export function PendingCard({ brew }: { brew: BrewReport }) {
  const groups = pendingGroups(brew);

  return (
    <section aria-label="A registrar depois" className="flex flex-col gap-3 rounded-lg border border-border p-5">
      <h2 className="text-base font-semibold leading-5">A registrar depois</h2>
      {groups.length === 0 ? (
        <p className="text-sm text-muted-foreground">Tudo registrado.</p>
      ) : (
        <ul className="flex flex-col gap-2.5">
          {groups.map((g) => (
            <li key={g.step} className="flex gap-2.5">
              <span className="w-5 shrink-0 pt-px font-mono text-xs text-muted-foreground">{g.step}</span>
              <span className="text-sm">
                {g.strong && <span className="font-semibold">{g.strong}</span>}
                {g.text}
              </span>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
