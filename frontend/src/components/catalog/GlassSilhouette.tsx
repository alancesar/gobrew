import { useId } from "react";

type Profile = [y: number, halfWidth: number][];

interface Spec {
  /** The bowl: half the width at each height, from the rim down. */
  profile?: Profile;
  /** A path of its own, for a glass that is not a solid of revolution. */
  path?: string;
  /** Where the liquid starts, from the top of a 132 high drawing. */
  liquidTop: number;
  /** Center of the bowl; the handle sits to its right. */
  center?: number;
  stem?: { from: number; to: number; half: number; foot: number };
  handle?: string;
}

const outline = (profile: Profile, cx: number) => {
  const left = profile.map(([y, r]) => `${(cx - r).toFixed(1)} ${y}`);
  const right = [...profile].reverse().map(([y, r]) => `${(cx + r).toFixed(1)} ${y}`);

  return `M ${[...left, ...right].join(" L ")} Z`;
};

/** The glasses of the catalog, drawn in a 72 × 132 box. */
const specs: Record<string, Spec> = {
  tumbler: { profile: [[10, 23], [122, 17]], liquidTop: 30 },
  pint: { profile: [[8, 23], [30, 23], [36, 25.5], [42, 23], [124, 16]], liquidTop: 34 },
  shaker: { profile: [[8, 25], [124, 17]], liquidTop: 28 },
  stange: { profile: [[10, 15], [124, 15]], liquidTop: 22 },
  weizen: { profile: [[8, 22], [40, 16], [70, 13.5], [96, 17], [122, 14]], liquidTop: 22 },
  pilsner: {
    profile: [[6, 21], [104, 9]],
    liquidTop: 18,
    stem: { from: 104, to: 118, half: 5, foot: 14 },
  },
  mug: {
    profile: [[16, 20], [124, 20]],
    center: 30,
    liquidTop: 34,
    handle: "M 50 38 H 58 C 68 38 68 92 58 92 H 50",
  },
  seidel: {
    profile: [[12, 22], [124, 22]],
    center: 30,
    liquidTop: 30,
    handle: "M 52 34 H 60 C 71 34 71 96 60 96 H 52",
  },
  flute: {
    profile: [[6, 11], [30, 10], [80, 7], [92, 3]],
    liquidTop: 14,
    stem: { from: 92, to: 118, half: 2.5, foot: 13 },
  },
  chalice: {
    profile: [[12, 26], [44, 28], [66, 20], [80, 7]],
    liquidTop: 24,
    stem: { from: 80, to: 114, half: 4, foot: 16 },
  },
  snifter: {
    profile: [[30, 12], [44, 22], [62, 27], [80, 21], [92, 8]],
    liquidTop: 58,
    stem: { from: 92, to: 116, half: 3.5, foot: 17 },
  },
  tulip: {
    profile: [[8, 17], [24, 15], [52, 24], [84, 10]],
    liquidTop: 40,
    stem: { from: 84, to: 116, half: 3.5, foot: 17 },
  },
  "ipa-glass": {
    profile: [[6, 25], [22, 16], [52, 22], [82, 9]],
    liquidTop: 30,
    stem: { from: 82, to: 116, half: 3.5, foot: 17 },
  },
  stemmed: {
    profile: [[10, 17], [50, 16], [76, 5]],
    liquidTop: 22,
    stem: { from: 76, to: 118, half: 3, foot: 16 },
  },
  "oversized-wine": {
    profile: [[8, 19], [40, 28], [66, 24], [84, 5]],
    liquidTop: 44,
    stem: { from: 84, to: 118, half: 3, foot: 17 },
  },
  taster: {
    profile: [[44, 16], [56, 26], [74, 29], [92, 22], [104, 8]],
    liquidTop: 62,
    stem: { from: 104, to: 118, half: 3, foot: 15 },
  },
  "beer-boot": {
    path: "M 14 8 H 40 V 82 C 40 92 58 94 64 108 C 68 120 60 126 52 126 H 14 Z",
    liquidTop: 26,
  },
};

const ink = "#221E1F";
const glass = "#FBFCFD";

/** A glass drawn in outline and filled with the color of the beer. */
export function GlassSilhouette({
  slug,
  color,
  width = 72,
}: {
  slug: string;
  color: string;
  width?: number;
}) {
  const id = useId();
  const spec = specs[slug] ?? specs.shaker;
  const cx = spec.center ?? 36;
  const body = spec.path ?? outline(spec.profile ?? [], cx);

  return (
    <svg
      aria-hidden
      viewBox="0 0 72 132"
      width={width}
      height={(width * 132) / 72}
      className="shrink-0"
      preserveAspectRatio="xMidYMax meet"
    >
      <defs>
        <clipPath id={id}>
          <path d={body} />
        </clipPath>
      </defs>
      {spec.stem && (
        <g fill={ink}>
          <rect x={cx - spec.stem.half} y={spec.stem.from - 2} width={spec.stem.half * 2} height={spec.stem.to - spec.stem.from + 2} />
          <rect x={cx - spec.stem.foot} y={spec.stem.to - 2} width={spec.stem.foot * 2} height={5} rx={2.5} />
        </g>
      )}
      {spec.handle && (
        <path d={spec.handle} fill="none" stroke={ink} strokeWidth={5} strokeLinecap="round" />
      )}
      <path d={body} fill={glass} />
      <g clipPath={`url(#${id})`}>
        <rect x={0} y={spec.liquidTop} width={72} height={132} fill={color} />
      </g>
      <path d={body} fill="none" stroke={ink} strokeWidth={3.5} strokeLinejoin="round" />
    </svg>
  );
}
