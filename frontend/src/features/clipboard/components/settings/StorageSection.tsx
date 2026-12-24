import { useEffect, useState } from "react";
import { FolderOpen, Image, RotateCcw } from "lucide-react";
import { StorageService } from "../../../../../bindings/cbgo/app";
import type { StorageInfo } from "../../../../../bindings/cbgo/app/models";
import { Button } from "@/components/ui/button";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { Select } from "@/components/ui/select";
import { errorMessage } from "../../utils";
import { cn } from "@/lib/utils";
import { SettingRow } from "./SettingLayout";

type PendingStorageChange =
  | { kind: "change"; path: string; hasDatabase: boolean }
  | { kind: "reset" };

type Feedback = {
  scope: "storage" | "format";
  message: string;
  error: boolean;
};

const imageFormatOptions = [
  { value: "png", label: "PNG" },
  { value: "jpeg", label: "JPEG" },
  { value: "bmp", label: "BMP" },
];

export function StorageSection() {
  const [storageInfo, setStorageInfo] = useState<StorageInfo | null>(null);
  const [storageBusy, setStorageBusy] = useState(false);
  const [imageFormat, setImageFormat] = useState("png");
  const [imageFormatBusy, setImageFormatBusy] = useState(false);
  const [feedback, setFeedback] = useState<Feedback | null>(null);
  const [pendingStorageChange, setPendingStorageChange] = useState<PendingStorageChange | null>(null);

  useEffect(() => {
    let active = true;
    void Promise.all([StorageService.GetStorageInfo(), StorageService.GetImageFormat()]).then(([info, format]) => {
      if (!active) return;
      setStorageInfo(info);
      setImageFormat(format || "png");
    }).catch((loadError) => {
      if (active) setFeedback({ scope: "storage", message: `读取本地存储设置失败：${errorMessage(loadError)}`, error: true });
    });
    return () => { active = false; };
  }, []);

  const changeImageFormat = async (nextFormat: string) => {
    if (imageFormatBusy || nextFormat === imageFormat) return;
    setImageFormatBusy(true);
    setFeedback(null);
    try {
      await StorageService.SetImageFormat(nextFormat);
      setImageFormat(nextFormat);
      setFeedback({ scope: "format", message: "图片格式已保存。", error: false });
    } catch (changeError) {
      setFeedback({ scope: "format", message: `保存图片格式失败：${errorMessage(changeError)}`, error: true });
    } finally {
      setImageFormatBusy(false);
    }
  };

  const chooseDataDirectory = async () => {
    if (storageBusy) return;
    setStorageBusy(true);
    setFeedback(null);
    try {
      const selected = await StorageService.PickDataDirectory();
      if (!selected) return;
      const info = await StorageService.InspectDataDirectory(selected);
      if (info.isCurrent) {
        setFeedback({ scope: "storage", message: "当前已使用该数据目录。", error: false });
        return;
      }
      setPendingStorageChange({ kind: "change", path: info.path, hasDatabase: info.hasDatabase });
    } catch (changeError) {
      setFeedback({ scope: "storage", message: `选择数据目录失败：${errorMessage(changeError)}`, error: true });
    } finally {
      setStorageBusy(false);
    }
  };

  const applyStorageChange = async () => {
    if (!pendingStorageChange) return;
    setStorageBusy(true);
    setFeedback(null);
    try {
      if (pendingStorageChange.kind === "change") {
        await StorageService.ChangeDataDirectory(pendingStorageChange.path);
      } else {
        await StorageService.ResetDataDirectory();
      }
      setPendingStorageChange(null);
      setFeedback({ scope: "storage", message: "数据目录已更新，正在重启应用…", error: false });
      await StorageService.RestartApplication();
    } catch (changeError) {
      setFeedback({ scope: "storage", message: `更改数据目录失败：${errorMessage(changeError)}`, error: true });
      setPendingStorageChange(null);
    } finally {
      setStorageBusy(false);
    }
  };

  const storageMessage: Feedback | null = feedback?.scope === "storage"
    ? feedback
    : storageInfo?.warning
      ? { scope: "storage", message: storageInfo.warning, error: true }
      : null;
  const formatMessage = feedback?.scope === "format" ? feedback : null;

  return (
    <>
      <SettingRow
        label="数据目录"
        icon={FolderOpen}
        description={(
          <>
            <span>{storageInfo?.dataDir || "读取中…"}</span>
            {storageMessage && (
              <span className={cn("mt-0.5 block", storageMessage.error && "text-destructive")}>{storageMessage.message}</span>
            )}
          </>
        )}
      >
        <div className="flex shrink-0 items-center gap-2">
          {storageInfo?.isCustom && (
            <Button
              variant="ghost"
              size="sm"
              className="text-muted-foreground hover:text-foreground"
              onClick={() => { setFeedback(null); setPendingStorageChange({ kind: "reset" }); }}
              disabled={storageBusy}
            >
              <RotateCcw className="size-3.5" />恢复默认
            </Button>
          )}
          <Button
            variant="outline"
            size="sm"
            className="min-w-28 shrink-0"
            onClick={() => { void chooseDataDirectory(); }}
            disabled={storageBusy || !storageInfo}
          >
            <FolderOpen className="size-3.5" />更改目录
          </Button>
        </div>
      </SettingRow>
      <SettingRow
        label="图片格式"
        icon={Image}
        description={(
          <>
            <span>PNG 无损支持透明，JPEG 体积更小；仅对之后捕获的图片生效</span>
            {formatMessage && (
              <span className={cn("mt-0.5 block", formatMessage.error && "text-destructive")}>{formatMessage.message}</span>
            )}
          </>
        )}
      >
        <Select
          ariaLabel="选择图片格式"
          className="w-28"
          value={imageFormat}
          options={imageFormatOptions}
          onChange={(next) => { void changeImageFormat(next); }}
          disabled={imageFormatBusy || !storageInfo}
        />
      </SettingRow>
      {pendingStorageChange && (
        <ConfirmDialog
          title={pendingStorageChange.kind === "reset" ? "恢复默认数据目录？" : "切换数据目录？"}
          description={pendingStorageChange.kind === "reset"
            ? "将把当前数据库和图片迁移到默认目录并自动重启，默认目录中原有的数据库会保留为 .bak 备份。"
            : pendingStorageChange.hasDatabase
              ? `目标目录 ${pendingStorageChange.path} 已包含剪切板数据，切换后将直接使用该目录中的历史记录，应用会自动重启。`
              : `将把当前数据库和图片迁移到 ${pendingStorageChange.path}，旧目录中的数据会保留，迁移完成后应用会自动重启。`}
          confirmLabel={pendingStorageChange.kind === "reset" ? "恢复并重启" : "切换并重启"}
          onConfirm={applyStorageChange}
          onClose={() => setPendingStorageChange(null)}
        />
      )}
    </>
  );
}
