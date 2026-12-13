import { useSearchParams } from "react-router-dom";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { AppShell } from "../components/AppShell";
import { AlcoholForm, CarbonationForm, RefractometerForm } from "../components/calculators/Forms";
import { ColorForm, EfficiencyForm, IbuForm } from "../components/calculators/GristForms";
import { useRecipeList } from "../lib/queries";

const tabs: [string, string][] = [
  ["alcool", "Álcool"],
  ["refratometro", "Refratômetro"],
  ["carbonatacao", "Carbonatação"],
  ["ibu", "IBU"],
  ["cor", "Cor"],
  ["eficiencia", "Eficiência"],
];

const forms: Record<string, () => React.ReactNode> = {
  alcool: () => <AlcoholForm />,
  refratometro: () => <RefractometerForm />,
  carbonatacao: () => <CarbonationForm />,
  ibu: () => <IbuForm />,
  cor: () => <ColorForm />,
  eficiencia: () => <EfficiencyForm />,
};

const tabTrigger =
  "flex-none rounded-none border-0 px-0 pb-2.5 pt-0 text-[15px] data-active:font-semibold";

export function CalculatorsPage() {
  const [params, setParams] = useSearchParams();
  const requested = params.get("tab") ?? "alcool";
  const tab = requested in forms ? requested : "alcool";
  const list = useRecipeList("", "", "");

  return (
    <AppShell active={list.active} crumb="Calculadoras">
      <h1 className="text-3xl font-semibold tracking-[-0.03em] lg:text-5xl">Calculadoras</h1>
      <Tabs
        value={tab}
        onValueChange={(v) => setParams(v === "alcool" ? {} : { tab: v })}
        className="mt-6 gap-0"
      >
        <TabsList
          variant="line"
          aria-label="Calculadoras"
          className="-mx-5 h-auto w-auto justify-start gap-6 overflow-x-auto rounded-none border-b border-border p-0 px-5 whitespace-nowrap lg:mx-0 lg:px-0"
        >
          {tabs.map(([value, label]) => (
            <TabsTrigger key={value} value={value} className={tabTrigger}>{label}</TabsTrigger>
          ))}
        </TabsList>
      </Tabs>
      {forms[tab]()}
    </AppShell>
  );
}
