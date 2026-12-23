import type { ReactNode } from "react";

export function SettingSection({ title, hint, children }: { title: string; hint?: ReactNode; children: ReactNode }) {
  return (
    <section>
      <h2 className="mb-2 px-1 text-sm font-semibold">{title}</h2>
      <div className="divide-y divide-border/60 overflow-hidden rounded-xl border border-border/60 bg-card">{children}</div>
      {hint && <p className="mt-2 px-1 text-xs leading-relaxed text-muted-foreground">{hint}</p>}
    </section>
  );
}

export function SettingRow({ label, description, children }: { label: string; description?: string; children?: ReactNode }) {
  return (
    <div className="flex min-h-14 items-center justify-between gap-6 px-4 py-3">
      <div className="min-w-0">
        <div className="text-sm">{label}</div>
        {description && <div className="mt-0.5 break-all text-xs text-muted-foreground">{description}</div>}
      </div>
      {children}
    </div>
  );
}
