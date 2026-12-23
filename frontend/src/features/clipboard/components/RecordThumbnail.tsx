import { useState } from "react";
import {
  File,
  FileArchive,
  FileAudio,
  FileCode,
  FileCog,
  FileImage,
  FileSpreadsheet,
  FileText,
  FileVideo,
  Image,
  Presentation,
  Type,
} from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { cn } from "@/lib/utils";
import type { ClipboardRecord } from "../types";

const typeIcons: Record<string, LucideIcon> = { text: Type, image: Image, file: File };

type FileIconStyle = { icon: LucideIcon; className: string };

const fileIconStyles: Record<string, FileIconStyle> = {
  image: { icon: FileImage, className: "text-emerald-600" },
  pdf: { icon: FileText, className: "text-red-600" },
  document: { icon: FileText, className: "text-blue-600" },
  spreadsheet: { icon: FileSpreadsheet, className: "text-green-600" },
  presentation: { icon: Presentation, className: "text-orange-500" },
  archive: { icon: FileArchive, className: "text-amber-600" },
  audio: { icon: FileAudio, className: "text-fuchsia-600" },
  video: { icon: FileVideo, className: "text-rose-600" },
  code: { icon: FileCode, className: "text-violet-600" },
  executable: { icon: FileCog, className: "text-slate-600" },
};

const extensionStyles: Record<string, FileIconStyle> = {
  pdf: fileIconStyles.pdf,
  doc: fileIconStyles.document, docx: fileIconStyles.document, rtf: fileIconStyles.document, odt: fileIconStyles.document,
  txt: fileIconStyles.document, md: fileIconStyles.document, markdown: fileIconStyles.document, log: fileIconStyles.document,
  xls: fileIconStyles.spreadsheet, xlsx: fileIconStyles.spreadsheet, xlsm: fileIconStyles.spreadsheet, csv: fileIconStyles.spreadsheet,
  ods: fileIconStyles.spreadsheet, et: fileIconStyles.spreadsheet,
  ppt: fileIconStyles.presentation, pptx: fileIconStyles.presentation, pps: fileIconStyles.presentation, ppsx: fileIconStyles.presentation,
  odp: fileIconStyles.presentation, dps: fileIconStyles.presentation,
  jpg: fileIconStyles.image, jpeg: fileIconStyles.image, png: fileIconStyles.image, gif: fileIconStyles.image, bmp: fileIconStyles.image,
  webp: fileIconStyles.image, svg: fileIconStyles.image, ico: fileIconStyles.image, tif: fileIconStyles.image, tiff: fileIconStyles.image,
  heic: fileIconStyles.image, avif: fileIconStyles.image,
  zip: fileIconStyles.archive, rar: fileIconStyles.archive, "7z": fileIconStyles.archive, tar: fileIconStyles.archive,
  gz: fileIconStyles.archive, bz2: fileIconStyles.archive, xz: fileIconStyles.archive, tgz: fileIconStyles.archive,
  mp3: fileIconStyles.audio, wav: fileIconStyles.audio, flac: fileIconStyles.audio, aac: fileIconStyles.audio,
  ogg: fileIconStyles.audio, m4a: fileIconStyles.audio, wma: fileIconStyles.audio,
  mp4: fileIconStyles.video, avi: fileIconStyles.video, mkv: fileIconStyles.video, mov: fileIconStyles.video,
  wmv: fileIconStyles.video, flv: fileIconStyles.video, webm: fileIconStyles.video, m4v: fileIconStyles.video,
  js: fileIconStyles.code, ts: fileIconStyles.code, tsx: fileIconStyles.code, jsx: fileIconStyles.code, json: fileIconStyles.code,
  html: fileIconStyles.code, htm: fileIconStyles.code, css: fileIconStyles.code, scss: fileIconStyles.code, less: fileIconStyles.code,
  go: fileIconStyles.code, py: fileIconStyles.code, java: fileIconStyles.code, c: fileIconStyles.code, cpp: fileIconStyles.code,
  h: fileIconStyles.code, cs: fileIconStyles.code, php: fileIconStyles.code, rb: fileIconStyles.code, rs: fileIconStyles.code,
  sh: fileIconStyles.code, yaml: fileIconStyles.code, yml: fileIconStyles.code, xml: fileIconStyles.code, sql: fileIconStyles.code,
  exe: fileIconStyles.executable, msi: fileIconStyles.executable, bat: fileIconStyles.executable, cmd: fileIconStyles.executable, com: fileIconStyles.executable,
};

function getFileIcon(record: ClipboardRecord) {
  const source = record.paths?.[0] ?? record.preview;
  const name = source.split(/[\\/]/).pop() ?? "";
  const dotIndex = name.lastIndexOf(".");
  const extension = dotIndex > 0 ? name.slice(dotIndex + 1).toLowerCase() : "";
  return extensionStyles[extension] ?? { icon: File, className: "text-muted-foreground" };
}

type RecordThumbnailProps = {
  record: ClipboardRecord;
  compact?: boolean;
  showIcon?: boolean;
  onClick?: () => void;
  className?: string;
};

export function RecordThumbnail({ record, compact = false, showIcon = false, onClick, className }: RecordThumbnailProps) {
  const [failed, setFailed] = useState(false);
  const isFileRecord = record.type === "file";
  const fileIcon = isFileRecord ? getFileIcon(record) : null;
  const Icon = fileIcon?.icon ?? typeIcons[record.type] ?? File;
  const iconClassName = fileIcon?.className;
  const iconSize = compact ? "size-9" : "size-10";

  if (record.type === "image" && record.path && !failed) {
    const naturalWidth = record.width || 4;
    const naturalHeight = record.height || 3;
    const maxWidth = compact ? 152 : 208;
    const maxHeight = compact ? 40 : 52;
    const scale = Math.min(maxWidth / naturalWidth, maxHeight / naturalHeight);
    const width = Math.max(1, Math.round(naturalWidth * scale));
    const height = Math.max(1, Math.round(naturalHeight * scale));

    const image = (
      <img
        src={`/clipboard-thumbnail/${encodeURIComponent(record.id)}`}
        alt=""
        loading="lazy"
        decoding="async"
        width={width}
        height={height}
        className="h-full w-full object-contain"
        onError={() => setFailed(true)}
      />
    );

    const iconElement = showIcon ? (
      <div className={cn("flex shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground", iconSize)}>
        <Icon className="size-4" />
      </div>
    ) : null;

    const thumbnail = onClick ? (
      <button
        type="button"
        aria-label="查看原图"
        title="点击查看原图"
        onClick={onClick}
        style={{ width, height }}
        className={cn(
          "flex shrink-0 items-center justify-center overflow-hidden rounded-lg bg-muted outline-none transition-opacity hover:opacity-80 focus-visible:ring-2 focus-visible:ring-ring/50",
          className,
        )}
      >
        {image}
      </button>
    ) : (
      <div
        style={{ width, height }}
        className={cn("flex shrink-0 items-center justify-center overflow-hidden rounded-lg bg-muted", className)}
      >
        {image}
      </div>
    );

    if (!showIcon) return thumbnail;

    return (
      <>
        {iconElement}
        {thumbnail}
      </>
    );
  }

  return (
    <div className={cn("flex shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground", iconSize, className)}>
      <Icon className={cn("size-4", iconClassName)} />
    </div>
  );
}
