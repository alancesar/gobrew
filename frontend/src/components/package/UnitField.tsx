import { Field, FieldLabel } from "@/components/ui/field";
import { InputGroup, InputGroupAddon, InputGroupInput, InputGroupText } from "@/components/ui/input-group";

/** A numeric field with its unit at the end, such as "0,83 bar". */
export function UnitField({
  id,
  label,
  unit,
  value,
  placeholder,
  inputMode = "decimal",
  onChange,
}: {
  id: string;
  label: string;
  unit: string;
  value: string;
  placeholder?: string;
  inputMode?: "decimal" | "numeric";
  onChange: (value: string) => void;
}) {
  return (
    <Field>
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      <InputGroup>
        <InputGroupInput id={id} inputMode={inputMode} value={value} placeholder={placeholder} className="font-mono" onChange={(e) => onChange(e.target.value)} />
        <InputGroupAddon align="inline-end">
          <InputGroupText className="font-mono">{unit}</InputGroupText>
        </InputGroupAddon>
      </InputGroup>
    </Field>
  );
}
