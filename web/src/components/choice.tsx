"use client";

import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "./ui/select";

export function Choice<T extends string>({
  label,
  value,
  onChange,
  options,
  className,
  disabled,
  triggerRef,
  onBlur,
}: {
  label: string;
  value: T | "";
  onChange: (value: T) => void;
  options: readonly { value: T; label: string }[];
  className?: string;
  disabled?: boolean;
  triggerRef?: React.Ref<HTMLButtonElement>;
  onBlur?: () => void;
}) {
  return (
    <Select disabled={disabled} value={value} onValueChange={onChange}>
      <SelectTrigger
        ref={triggerRef}
        onBlur={onBlur}
        aria-label={label}
        className={className}
      >
        <SelectValue placeholder={label} />
      </SelectTrigger>
      <SelectContent className="max-w-[calc(100vw-2rem)]">
        {options.map((item) => (
          <SelectItem key={item.value} value={item.value}>
            {item.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
