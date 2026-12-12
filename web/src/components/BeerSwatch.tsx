/** A glass filled with the recipe's color. */
export function BeerSwatch({ hex, size = 36 }: { hex?: string; size?: number }) {
  return (
    <span
      aria-hidden
      className="relative inline-block shrink-0 overflow-hidden rounded-md"
      style={{ width: size, height: size * 1.2, backgroundColor: hex ?? "#E7E5E4" }}
    >
      <span className="absolute inset-x-0 top-0 h-[14%] bg-[#fff7e6]" />
    </span>
  );
}
