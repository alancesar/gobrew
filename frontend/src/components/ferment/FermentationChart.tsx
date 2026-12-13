import { CartesianGrid, ComposedChart, Line, ReferenceArea, ReferenceLine, XAxis, YAxis } from "recharts";
import {
  ChartContainer,
  ChartLegend,
  ChartLegendContent,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from "@/components/ui/chart";
import type { EventKind } from "../../api/types";
import { formatGravity, type UnitSystem } from "../../lib/format";
import type { Band, ChartPoint } from "../../lib/fermentation";
import { temperatureUnit } from "../../lib/measure";

const bandColor: Record<EventKind, string> = {
  pitch: "var(--color-muted-foreground)",
  krausen: "var(--color-muted-foreground)",
  dry_hop: "var(--color-success)",
  diacetyl_rest: "var(--color-primary)",
  cold_crash: "var(--color-info)",
};

/** Gravity (readings and projection) and temperature by day Dn, with the events as bands. */
export function FermentationChart({
  data,
  bands,
  today,
  units,
}: {
  data: ChartPoint[];
  bands: Band[];
  /** The day Dn of the last reading. */
  today?: number;
  units: UnitSystem;
}) {
  const config = {
    gravity: { label: "Gravidade", color: "var(--color-chart-1)" },
    projection: { label: "Projeção", color: "var(--color-chart-1)" },
    temperature: { label: `Temperatura (${temperatureUnit(units)})`, color: "var(--color-chart-2)" },
  } satisfies ChartConfig;
  const hasTemperature = data.some((p) => p.temperature !== undefined);
  const lastDay = Math.max(...data.map((p) => p.day), ...bands.map((b) => b.to), 1);
  // A tick every day, or every 2 or 5 days on a long curve, so the labels never touch.
  const step = lastDay <= 10 ? 1 : lastDay <= 20 ? 2 : 5;
  const ticks = Array.from({ length: Math.floor(lastDay / step) + 1 }, (_, i) => i * step);

  return (
    <ChartContainer config={config} className="aspect-auto h-60 w-full lg:h-[300px]">
      <ComposedChart data={data} margin={{ top: 26, right: 4, bottom: 0, left: 0 }}>
        <CartesianGrid vertical={false} />
        <XAxis
          dataKey="day"
          type="number"
          domain={[0, lastDay]}
          ticks={ticks}
          allowDecimals={false}
          tickFormatter={(d: number) => `D${d}`}
          tickLine={false}
          axisLine={false}
        />
        <YAxis
          yAxisId="gravity"
          domain={[(min: number) => Math.floor(min * 1000 - 3) / 1000, (max: number) => Math.ceil(max * 1000 + 3) / 1000]}
          tickFormatter={formatGravity}
          width={48}
          tickLine={false}
          axisLine={false}
        />
        {hasTemperature && (
          <YAxis
            yAxisId="temperature"
            orientation="right"
            domain={[(min: number) => Math.floor(min - 3), (max: number) => Math.ceil(max + 3)]}
            tickFormatter={(t: number) => `${Math.round(t)}°`}
            width={36}
            tickLine={false}
            axisLine={false}
          />
        )}
        {bands.map((b, i) => (
          <ReferenceArea
            key={b.id}
            yAxisId="gravity"
            x1={b.from}
            x2={b.to}
            fill={bandColor[b.kind]}
            fillOpacity={0.12}
            ifOverflow="extendDomain"
            label={{ value: b.label, position: "insideTop", dy: (i % 2) * 14, fontSize: 11, fill: "var(--color-muted-foreground)" }}
          />
        ))}
        {today !== undefined && (
          <ReferenceLine
            yAxisId="gravity"
            x={today}
            stroke="var(--color-muted-foreground)"
            strokeDasharray="3 3"
            label={{ value: `D${today} hoje`, position: "top", fontSize: 11, fill: "var(--color-foreground)" }}
          />
        )}
        <ChartTooltip
          content={
            <ChartTooltipContent
              labelFormatter={(_, payload) => `D${payload?.[0]?.payload?.day ?? ""}`}
              formatter={(value, name) => (
                <div className="flex w-full items-center justify-between gap-4">
                  <span className="text-muted-foreground">{config[name as keyof typeof config]?.label}</span>
                  <span className="font-mono font-medium">
                    {name === "temperature" ? `${Number(value).toFixed(1).replace(".", ",")}°` : formatGravity(Number(value))}
                  </span>
                </div>
              )}
            />
          }
        />
        <ChartLegend content={<ChartLegendContent />} />
        <Line
          yAxisId="gravity"
          dataKey="projection"
          stroke="var(--color-projection)"
          strokeDasharray="5 4"
          strokeOpacity={0.7}
          dot={false}
          activeDot={false}
          connectNulls
          isAnimationActive={false}
        />
        <Line
          yAxisId="gravity"
          dataKey="gravity"
          stroke="var(--color-gravity)"
          strokeWidth={2}
          dot={{ r: 3 }}
          connectNulls
          isAnimationActive={false}
        />
        {hasTemperature && (
          <Line
            yAxisId="temperature"
            dataKey="temperature"
            stroke="var(--color-temperature)"
            strokeWidth={2}
            dot={false}
            connectNulls
            isAnimationActive={false}
          />
        )}
      </ComposedChart>
    </ChartContainer>
  );
}
