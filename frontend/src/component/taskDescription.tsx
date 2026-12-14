import React from "react";
import { ChevronDownIcon, ChevronUpIcon } from "./icons";

interface FormattedTaskDescriptionProps {
  description: string;
  isExpanded?: boolean;
  onToggleExpand?: () => void;
  compact?: boolean; // For Miniboard or tight containers
  showToggle?: boolean;
  maxHeightClass?: string; // Optional custom max-height override
}

/**
 * Parses inline text for backtick code blocks (e.g. `TokenService` or `apps/api/jwt.go`)
 * and renders them with styled monospace badges.
 */
function renderInlineCode(text: string) {
  // Regex to split by `code` tokens
  const parts = text.split(/(`[^`]+`)/g);

  return parts.map((part, index) => {
    if (part.startsWith("`") && part.endsWith("`") && part.length > 2) {
      const codeContent = part.slice(1, -1);
      const isPath = codeContent.includes("/") || codeContent.includes("\\") || codeContent.includes(".");
      return (
        <code
          key={index}
          className={`px-1.5 py-0.5 mx-0.5 rounded font-mono font-medium border select-text transition-colors ${
            isPath
              ? "bg-slate-900 text-teal-300 border-teal-800/60 text-[10px]"
              : "bg-slate-900 text-emerald-300 border-emerald-800/60 text-[10px]"
          }`}
        >
          {codeContent}
        </code>
      );
    }
    return <span key={index}>{part}</span>;
  });
}

/**
 * Renders structured multi-line descriptions:
 * - Bullet points (- or * or •) become aligned list items with emerald bullet dots
 * - Numbered steps (1. ) become styled sequence badges
 * - Inline backtick code snippets become syntax badges
 * - Preserves line breaks and clean paragraph spacing
 * - Enforces strict bounded maximum height with internal scrolling so task cards maintain their size
 */
export default function FormattedTaskDescription({
  description,
  isExpanded = false,
  onToggleExpand,
  compact = false,
  showToggle = true,
}: FormattedTaskDescriptionProps) {
  if (!description || !description.trim()) {
    return null;
  }

  const lines = description.split("\n");
  const maxExpandedHeight = compact ? "130px" : "175px";
  const maxCollapsedHeight = compact ? "42px" : "54px";

  return (
    <div
      onClick={(e) => {
        if (!isExpanded && onToggleExpand) {
          onToggleExpand();
        }
      }}
      className={`relative flex flex-col w-full my-1.5 rounded-xl text-left select-text transition-all border ${
        compact
          ? "p-2 bg-slate-950/60 border-slate-800 hover:border-slate-700"
          : "p-2.5 bg-slate-950/70 border-slate-800 hover:border-slate-700"
      } ${!isExpanded ? "cursor-pointer" : ""}`}
      title={onToggleExpand ? (isExpanded ? undefined : "Click to expand details") : undefined}
    >
      {/* Description Content - Scrollable when expanded and strictly bounded */}
      <div
        onClick={(e) => {
          // Prevent accidental toggle when clicking, selecting text, or scrolling inside expanded view
          if (isExpanded) {
            e.stopPropagation();
          }
        }}
        style={{
          maxHeight: isExpanded ? maxExpandedHeight : maxCollapsedHeight,
          overflowY: isExpanded ? "auto" : "hidden",
        }}
        className={`w-full text-left transition-all ${
          isExpanded
            ? "space-y-1 custom-scrollbar pr-1.5"
            : "overflow-hidden text-slate-300"
        } ${compact ? "text-[10.5px]" : "text-xs"}`}
      >
        {isExpanded ? (
          // Rich Expanded View with structured lists and code pills
          lines.map((line, idx) => {
            const trimmed = line.trim();
            if (!trimmed) {
              return <div key={idx} className="h-1" />;
            }

            // Bullet list item (- or * or •)
            const bulletMatch = trimmed.match(/^[-*•]\s+(.*)$/);
            if (bulletMatch) {
              return (
                <div key={idx} className="flex items-start gap-1.5 pl-0.5 py-0.5 text-slate-300 leading-relaxed">
                  <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 mt-1.5 shrink-0" />
                  <span className="flex-1 min-w-0">{renderInlineCode(bulletMatch[1])}</span>
                </div>
              );
            }

            // Numbered list item (1. 2. etc.)
            const numberMatch = trimmed.match(/^(\d+)[.)]\s+(.*)$/);
            if (numberMatch) {
              return (
                <div key={idx} className="flex items-start gap-1.5 pl-0.5 py-0.5 text-slate-300 leading-relaxed">
                  <span className="text-[10px] font-mono font-bold text-amber-400 mt-0.5 shrink-0">
                    {numberMatch[1]}.
                  </span>
                  <span className="flex-1 min-w-0">{renderInlineCode(numberMatch[2])}</span>
                </div>
              );
            }

            // Regular paragraph line
            return (
              <p key={idx} className="text-slate-300 leading-relaxed py-0.5">
                {renderInlineCode(trimmed)}
              </p>
            );
          })
        ) : (
          // Collapsed Clean Preview with inline code badges and bounded line clamp
          <div
            style={{
              display: "-webkit-box",
              WebkitLineClamp: compact ? 2 : 3,
              WebkitBoxOrient: "vertical",
              overflow: "hidden",
            }}
            className="leading-relaxed text-slate-300"
          >
            {renderInlineCode(description)}
          </div>
        )}
      </div>

      {/* Subtle Expand/Collapse Indicator */}
      {showToggle && onToggleExpand && (
        <div className="flex justify-end mt-1 pt-0.5 border-t border-slate-900 text-[9.5px]">
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              onToggleExpand();
            }}
            className="inline-flex items-center gap-1 font-medium text-slate-500 hover:text-emerald-400 transition-colors cursor-pointer"
          >
            {isExpanded ? (
              <>
                <ChevronUpIcon className="w-3 h-3" />
                <span>Collapse</span>
              </>
            ) : (
              <>
                <ChevronDownIcon className="w-3 h-3" />
                <span>Expand</span>
              </>
            )}
          </button>
        </div>
      )}
    </div>
  );
}
