import type { ReactNode } from "react";
import type { LucideIcon } from "lucide-react";

export const settingControlClass =
  "h-8 shrink-0 rounded-lg border bg-card px-3 text-xs text-foreground outline-none transition-colors focus-visible:ring-2 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-60";

type SettingSectionProps = {
  title: string;
  subtitle?: string;
  icon?: LucideIcon;
  hint?: ReactNode;
  children: ReactNode;
};

export function SettingSection({ title, subtitle, icon: Icon, hint, children }: SettingSectionProps) {
  return (
    <section>
      <div className="overflow-hidden rounded-2xl border border-border/60 bg-card shadow-card">
        <div className="flex items-center gap-3 px-4 py-4">
          {Icon && (
            <div className="flex size-9 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground">
              <Icon className="size-4" />
            </div>
          )}
          <div className="min-w-0">
            <h2 className="text-sm font-semibold">{title}</h2>
            {subtitle && <p className="mt-0.5 text-xs text-muted-foreground">{subtitle}</p>}
          </div>
        </div>
        <div className="divide-y divide-border/60 border-t border-border/60">{children}</div>
      </div>
      {hint && <p className="mt-2 px-1 text-xs leading-relaxed text-muted-foreground">{hint}</p>}
    </section>
  );
}

type SettingRowProps = {
  label: string;
  description?: string;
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
