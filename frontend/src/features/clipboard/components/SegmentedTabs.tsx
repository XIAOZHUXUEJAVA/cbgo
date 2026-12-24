import { useCallback, useLayoutEffect, useRef, useState } from "react";
import type { LucideIcon } from "lucide-react";
import { cn } from "@/lib/utils";

export type SegmentedTabOption<T extends string> = {
  value: T;
  label: string;
  count?: number;
  icon?: LucideIcon;
  activeIconClassName?: string;
};

type SegmentedTabsProps<T extends string> = {
  options: SegmentedTabOption<T>[];
  value: T;
  onChange: (value: T) => void;
  ariaLabel: string;
  size?: "sm" | "md";
  className?: string;
};

export function SegmentedTabs<T extends string>({
  options,
  value,
  onChange,
  ariaLabel,
  size = "md",
  className,
}: SegmentedTabsProps<T>) {
  const buttonRefs = useRef(new Map<string, HTMLButtonElement>());
  const [thumb, setThumb] = useState<{ left: number; width: number } | null>(null);

  const updateThumb = useCallback(() => {
    const button = buttonRefs.current.get(value);
    if (!button) return;
    setThumb({ left: button.offsetLeft, width: button.offsetWidth });
  }, [value]);

  const optionKey = options.map((option) => option.value).join("|");

  useLayoutEffect(() => {
    updateThumb();
    const observer = new ResizeObserver(updateThumb);
    buttonRefs.current.forEach((button) => observer.observe(button));
    return () => observer.disconnect();
  }, [updateThumb, optionKey]);

  const compact = size === "sm";

  return (
    <div
      className={cn(
        "relative inline-flex items-center gap-0.5 bg-muted/70 p-0.5",
        compact ? "rounded-lg" : "rounded-xl",
        className,
      )}
      role="tablist"
      aria-label={ariaLabel}
    >
      {thumb && (
        <span
          aria-hidden="true"
          className={cn(
            "absolute top-0.5 bottom-0.5 bg-card shadow-sm transition-[left,width] duration-200 ease-out",
            compact ? "rounded-md" : "rounded-lg",
          )}
          style={{ left: thumb.left, width: thumb.width }}
        />
      )}
      {options.map((option) => {
        const Icon = option.icon;
        const active = option.value === value;
        return (
          <button
            key={option.value}
            ref={(node) => {
              if (node) buttonRefs.current.set(option.value, node);
              else buttonRefs.current.delete(option.value);
            }}
            type="button"
            role="tab"
            aria-selected={active}
            onClick={() => onChange(option.value)}
            className={cn(
              "relative z-10 flex items-center gap-1 font-medium transition-colors",
              compact ? "rounded-md px-2 py-1 text-xs" : "rounded-lg px-3 py-1.5 text-xs",
              active ? "text-foreground" : "text-muted-foreground hover:text-foreground",
            )}
          >
            {Icon && <Icon className={cn("size-3", active && option.activeIconClassName)} />}
            {option.label}
            {option.count !== undefined && <span className="text-[11px] font-normal text-muted-foreground">{option.count}</span>}
          </button>
        );
      })}
    </div>
  );
}
