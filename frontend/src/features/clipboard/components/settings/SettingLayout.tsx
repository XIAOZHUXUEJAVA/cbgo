import type { ReactNode } from "react";
import type { LucideIcon } from "lucide-react";

export const settingControlClass =
  "h-8 shrink-0 rounded-lg border bg-card px-3 text-xs text-foreground outline-none transition-colors focus-visible:ring-2 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-60";

type SettingGroupProps = {
  title: string;
  children: ReactNode;
};

export function SettingGroup({ title, children }: SettingGroupProps) {
  return (
    <section className="space-y-2">
      <h2 className="px-1 text-xs font-medium text-muted-foreground">{title}</h2>
      <div className="divide-y divide-border/60 overflow-hidden rounded-2xl border border-border/60 bg-card shadow-card">
        {children}
      </div>
    </section>
  );
}

type SettingRowProps = {
  label: string;
  description?: ReactNode;
  icon?: LucideIcon;
  children?: ReactNode;
};

export function SettingRow({ label, description, icon: Icon, children }: SettingRowProps) {
  return (
    <div className="flex min-h-14 items-center justify-between gap-6 px-4 py-3">
      <div className="flex min-w-0 items-center gap-3">
        {Icon && <Icon className="size-4 shrink-0 text-muted-foreground" />}
        <div className="min-w-0">
          <div className="text-sm">{label}</div>
          {description && <div className="mt-0.5 break-all text-xs text-muted-foreground">{description}</div>}
        </div>
      </div>
      {children}
    </div>
  );
}
