import React from "react";
import { BrowserOpenURL } from "../../wailsjs/runtime/runtime";
import { UpdateInfo, UpdateProgress } from "../types";
import {
  AlertTriangleIcon,
  ArrowUpCircleIcon,
  CheckCircleIcon,
  DownloadIcon,
  ExternalLinkIcon,
  LoaderIcon,
  XIcon,
} from "./icons";

interface UpdateModalProps {
  modalOpen: boolean;
  updateInfo: UpdateInfo | null;
  progress: UpdateProgress | null;
  isUpdating: boolean;
  errorMessage?: string;
  onClose: () => void;
  onStartUpdate: () => void;
}

function formatBytes(bytes?: number): string {
  if (!bytes || bytes <= 0) return "";
  const mb = bytes / (1024 * 1024);
  if (mb >= 1) return `${mb.toFixed(1)} MB`;
  return `${Math.max(1, Math.round(bytes / 1024))} KB`;
}

function formatDate(iso?: string): string {
  if (!iso) return "";
  try {
    const d = new Date(iso);
    if (isNaN(d.getTime())) return "";
    return d.toLocaleDateString("en-US", {
      month: "short",
      day: "numeric",
      year: "numeric",
    });
  } catch {
    return "";
  }
}

function renderInlineMarkdown(text: string): React.ReactNode[] {
  // Matches **bold**, `code`, [label](url), or bare https:// URLs
  const tokenRegex = /(\*\*[^*]+\*\*|`[^`]+`|\[[^\]]+\]\(https?:\/\/[^)\s]+\)|https?:\/\/[^\s)]+)/g;
  const parts: React.ReactNode[] = [];
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  let key = 0;

  while ((match = tokenRegex.exec(text)) !== null) {
    if (match.index > lastIndex) {
      parts.push(<span key={key++}>{text.slice(lastIndex, match.index)}</span>);
    }

    const token = match[0];
    if (token.startsWith("**") && token.endsWith("**")) {
      parts.push(
        <strong key={key++} className="font-bold text-white">
          {token.slice(2, -2)}
        </strong>
      );
    } else if (token.startsWith("`") && token.endsWith("`")) {
      parts.push(
        <code
          key={key++}
          className="px-1.5 py-0.5 mx-0.5 rounded bg-slate-800 border border-slate-700 font-mono text-[11px] text-emerald-300"
        >
          {token.slice(1, -1)}
        </code>
      );
    } else if (token.startsWith("[")) {
      const linkMatch = token.match(/^\[([^\]]+)\]\((https?:\/\/[^)\s]+)\)$/);
      if (linkMatch) {
        const [, label, href] = linkMatch;
        parts.push(
          <button
            key={key++}
            type="button"
            onClick={() => BrowserOpenURL(href)}
            className="text-emerald-400 hover:text-emerald-300 underline decoration-emerald-500/50 underline-offset-2 font-medium break-all cursor-pointer"
          >
            {label}
          </button>
        );
      } else {
        parts.push(<span key={key++}>{token}</span>);
      }
    } else if (token.startsWith("http://") || token.startsWith("https://")) {
      const cleanUrl = token.replace(/[.,;!?]+$/, "");
      const trailing = token.slice(cleanUrl.length);
      parts.push(
        <button
          key={key++}
          type="button"
          onClick={() => BrowserOpenURL(cleanUrl)}
          className="text-emerald-400 hover:text-emerald-300 underline decoration-emerald-500/50 underline-offset-2 font-mono text-[11px] break-all cursor-pointer text-left"
        >
          {cleanUrl}
        </button>
      );
      if (trailing) {
        parts.push(<span key={key++}>{trailing}</span>);
      }
    } else {
      parts.push(<span key={key++}>{token}</span>);
    }

    lastIndex = match.index + token.length;
  }

  if (lastIndex < text.length) {
    parts.push(<span key={key++}>{text.slice(lastIndex)}</span>);
  }

  return parts;
}

function ReleaseNotesContent({ markdown }: { markdown: string }) {
  const lines = markdown.replace(/\r\n/g, "\n").split("\n");

  return (
    <div className="flex flex-col gap-1.5">
      {lines.map((rawLine, idx) => {
        const line = rawLine.trim();
        if (!line) {
          return <div key={idx} className="h-1" />;
        }

        // Headings (#, ##, ###)
        const headingMatch = line.match(/^#{1,3}\s+(.*)$/);
        if (headingMatch) {
          return (
            <h4
              key={idx}
              className="font-bold text-white text-xs tracking-wide mt-1 first:mt-0"
            >
              {renderInlineMarkdown(headingMatch[1])}
            </h4>
          );
        }

        // Bullet items (- or *)
        const bulletMatch = line.match(/^[-*]\s+(.*)$/);
        if (bulletMatch) {
          return (
            <div key={idx} className="flex items-start gap-2 pl-0.5 text-slate-300">
              <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 mt-1.5 shrink-0" />
              <span className="flex-1 min-w-0 break-words">
                {renderInlineMarkdown(bulletMatch[1])}
              </span>
            </div>
          );
        }

        return (
          <p key={idx} className="text-slate-300 break-words">
            {renderInlineMarkdown(line)}
          </p>
        );
      })}
    </div>
  );
}

export default function UpdateModal({
  modalOpen,
  updateInfo,
  progress,
  isUpdating,
  errorMessage,
  onClose,
  onStartUpdate,
}: UpdateModalProps) {
  if (!updateInfo) return null;

  const stage = progress?.stage || "";
  const percent = Math.min(100, Math.max(0, Math.round(progress?.percent || 0)));
  const effectiveError = errorMessage || (stage === "error" ? progress?.error : "");
  const isBusy =
    !effectiveError &&
    (isUpdating ||
      stage === "downloading" ||
      stage === "installing" ||
      stage === "restarting");
  const isReady = !effectiveError && stage === "ready";

  const handleOpenReleasePage = () => {
    if (updateInfo.releaseUrl) {
      BrowserOpenURL(updateInfo.releaseUrl);
    }
  };

  return (
    <div
      onClick={() => {
        if (!isBusy) onClose();
      }}
      className={`fixed inset-0 z-50 flex justify-center items-center bg-black/60 backdrop-blur-sm transition-all duration-300 ${
        modalOpen ? "opacity-100 pointer-events-auto" : "opacity-0 pointer-events-none"
      }`}
    >
      <div
        onClick={(e) => e.stopPropagation()}
        className={`relative flex flex-col gap-4 w-[480px] max-w-[92vw] bg-slate-800 border border-slate-700 rounded-2xl p-6 shadow-2xl transition-all duration-300 max-h-[85vh] overflow-hidden ${
          modalOpen ? "scale-100 opacity-100" : "scale-95 opacity-0"
        }`}
      >
        {/* Header */}
        <div className="flex justify-between items-start pb-3 border-b border-slate-700/70 shrink-0">
          <div className="flex items-center gap-2.5">
            <div className="w-9 h-9 rounded-xl bg-emerald-500/15 border border-emerald-500/40 flex items-center justify-center text-emerald-400 shrink-0">
              <ArrowUpCircleIcon className="w-5 h-5" />
            </div>
            <div>
              <h2 className="font-bold text-base text-white">Update Available</h2>
              <div className="flex items-center gap-1.5 text-xs text-slate-400 mt-0.5">
                <span className="font-mono text-slate-300">v{updateInfo.currentVersion}</span>
                <span>→</span>
                <span className="font-mono font-bold text-emerald-400">
                  v{updateInfo.latestVersion}
                </span>
                {updateInfo.assetSize > 0 && (
                  <>
                    <span className="text-slate-600">•</span>
                    <span className="font-mono text-[11px] text-slate-400">
                      {formatBytes(updateInfo.assetSize)}
                    </span>
                  </>
                )}
              </div>
            </div>
          </div>

          {!isBusy && (
            <button
              type="button"
              onClick={onClose}
              className="text-slate-400 hover:text-white p-1 rounded-lg hover:bg-slate-700 transition-colors"
              title="Close"
            >
              <XIcon className="w-4 h-4" />
            </button>
          )}
        </div>

        {/* Release Notes */}
        <div className="flex flex-col gap-1.5 min-h-0 flex-1">
          <div className="flex items-center justify-between text-[11px]">
            <span className="font-semibold text-slate-300 uppercase tracking-wider text-[10px]">
              Release Notes
            </span>
            <div className="flex items-center gap-2">
              {updateInfo.publishedAt && (
                <span className="text-slate-500">{formatDate(updateInfo.publishedAt)}</span>
              )}
              {updateInfo.releaseUrl && (
                <button
                  type="button"
                  onClick={handleOpenReleasePage}
                  className="inline-flex items-center gap-1 text-emerald-400 hover:text-emerald-300 font-semibold transition-colors"
                >
                  <span>GitHub</span>
                  <ExternalLinkIcon className="w-3 h-3" />
                </button>
              )}
            </div>
          </div>

          <div className="p-3.5 bg-slate-900/80 border border-slate-700/70 rounded-xl text-xs text-slate-300 leading-relaxed overflow-y-auto max-h-52 custom-scrollbar select-text">
            {updateInfo.releaseNotes ? (
              <ReleaseNotesContent markdown={updateInfo.releaseNotes} />
            ) : (
              <p>
                Devboard v{updateInfo.latestVersion} is ready to install with the latest
                improvements and fixes.
              </p>
            )}
          </div>
        </div>

        {/* Live Progress Panel */}
        {(isBusy || isReady) && (
          <div className="flex flex-col gap-2 p-3.5 bg-slate-900/80 border border-emerald-500/40 rounded-xl shrink-0">
            <div className="flex items-center justify-between text-xs">
              <span className="flex items-center gap-2 font-semibold text-emerald-300">
                {isReady ? (
                  <CheckCircleIcon className="w-4 h-4 text-emerald-400" />
                ) : (
                  <LoaderIcon className="w-4 h-4 animate-spin text-emerald-400" />
                )}
                <span>{progress?.message || "Preparing update..."}</span>
              </span>
              {stage === "downloading" && (
                <span className="font-mono text-[11px] font-bold text-emerald-400">
                  {percent}%
                </span>
              )}
            </div>

            <div className="w-full h-2 bg-slate-800 rounded-full overflow-hidden border border-slate-700/80">
              <div
                className="h-full bg-gradient-to-r from-emerald-500 to-teal-400 transition-all duration-200"
                style={{ width: `${stage === "downloading" ? percent : 100}%` }}
              />
            </div>

            {stage === "downloading" && progress && progress.total > 0 && (
              <div className="flex justify-between text-[10px] font-mono text-slate-400">
                <span>{updateInfo.assetName}</span>
                <span>
                  {formatBytes(progress.downloaded)} / {formatBytes(progress.total)}
                </span>
              </div>
            )}
          </div>
        )}

        {/* Error Box */}
        {effectiveError && (
          <div className="flex items-start gap-2 p-3 bg-rose-950/70 border border-rose-800/80 rounded-xl text-xs text-rose-200 shrink-0">
            <AlertTriangleIcon className="w-4 h-4 text-rose-400 mt-0.5" />
            <div className="flex flex-col gap-0.5 min-w-0">
              <span className="font-bold text-rose-300">Update failed</span>
              <span className="text-[11px] text-rose-200/90 break-words">{effectiveError}</span>
            </div>
          </div>
        )}

        {/* Footer Actions */}
        <div className="flex justify-end items-center gap-2 pt-2 border-t border-slate-700/70 shrink-0">
          <button
            type="button"
            disabled={isBusy}
            onClick={onClose}
            className="px-4 py-2 text-xs font-semibold text-slate-300 hover:text-white hover:bg-slate-700 rounded-xl transition-colors disabled:opacity-40"
          >
            {isReady ? "Close" : "Later"}
          </button>

          {!isReady && (
            <button
              type="button"
              disabled={isBusy || !updateInfo.assetUrl}
              onClick={onStartUpdate}
              className="inline-flex items-center gap-1.5 px-4 py-2 text-xs font-bold bg-emerald-500 hover:bg-emerald-400 text-slate-950 rounded-xl transition-all shadow-md shadow-emerald-500/20 disabled:opacity-50 active:scale-95"
              title={
                updateInfo.assetUrl
                  ? `Download and install ${updateInfo.assetName}`
                  : "No matching release asset found for this OS"
              }
            >
              {isBusy ? (
                <>
                  <LoaderIcon className="w-3.5 h-3.5 animate-spin" />
                  <span>
                    {stage === "restarting"
                      ? "Restarting..."
                      : stage === "installing"
                      ? "Installing..."
                      : "Updating..."}
                  </span>
                </>
              ) : (
                <>
                  <DownloadIcon className="w-3.5 h-3.5" />
                  <span>{effectiveError ? "Retry Update" : "Update Now"}</span>
                </>
              )}
            </button>
          )}
        </div>
      </div>
    </div>
  );
}
