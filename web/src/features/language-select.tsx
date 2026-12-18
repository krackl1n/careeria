import { Choice } from "@/components/choice";
import { runtimes, type Language } from "@/domain/languages";
export function LanguageSelect({
  options,
  value,
  onChange,
}: {
  options: Language[];
  value: Language;
  onChange: (l: Language) => void;
}) {
  return (
    <div className="my-3 flex flex-wrap items-center gap-3">
      <Choice
        label="Язык решения"
        className="w-56"
        value={value}
        onChange={onChange}
        options={options.map((l) => ({ value: l, label: runtimes[l].label }))}
      />
      <code className="whitespace-pre-wrap text-xs text-muted-foreground">
        {value === "javascript"
          ? "Ввод через readline(), вывод через console.log()"
          : value === "python"
            ? "Ввод через input(), вывод через print()"
            : "Чтение из stdin, вывод в stdout"}
      </code>
    </div>
  );
}
