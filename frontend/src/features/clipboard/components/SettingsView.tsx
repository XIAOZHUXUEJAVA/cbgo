import { AppearanceSection } from "./settings/AppearanceSection";
import { AutoCleanupSection } from "./settings/AutoCleanupSection";
import { DangerZoneSection } from "./settings/DangerZoneSection";
import { ShortcutSection } from "./settings/ShortcutSection";
import { StorageSection } from "./settings/StorageSection";
import type { MonthActivity } from "../types";

type SettingsViewProps = {
  months: MonthActivity[];
  onClearHistory: () => void;
  onClearMonth: (month: string, count: number) => void;
};

export function SettingsView({ months, onClearHistory, onClearMonth }: SettingsViewProps) {
  return (
    <div className="max-w-2xl space-y-7">
      <h1 className="text-xl font-semibold tracking-tight">设置</h1>
      <AppearanceSection />
      <ShortcutSection />
      <StorageSection />
      <AutoCleanupSection />
      <DangerZoneSection months={months} onClearHistory={onClearHistory} onClearMonth={onClearMonth} />
    </div>
  );
}
