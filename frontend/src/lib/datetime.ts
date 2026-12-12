/** A date as the value of a datetime-local input, in the local time zone. */
export function toLocalInput(d: Date) {
  const pad = (n: number) => String(n).padStart(2, "0");

  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/** The value of a datetime-local input as RFC 3339 in UTC; "" when empty or invalid. */
export function fromLocalInput(value: string) {
  const d = new Date(value);

  return value === "" || Number.isNaN(d.getTime()) ? "" : d.toISOString();
}

/** Today as "2025-11-28", in the local time zone. */
export const today = () => toLocalInput(new Date()).slice(0, 10);
