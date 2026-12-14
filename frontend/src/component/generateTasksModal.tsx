import { useState } from "react";
import { Project, GeneratedTaskItem } from "../types";
import { GenerateDailyTasks } from "../../wailsjs/go/main/App";
import FormattedTaskDescription from "./taskDescription";
import {
  AlertTriangleIcon,
  ArrowLeftIcon,
  CheckIcon,
  LightbulbIcon,
  PencilIcon,
  SparklesIcon,
  XIcon,
} from "./icons";

interface GenerateTasksModalProps {
  modalOpen: boolean;
  activeProject: Project | null;
  onClose: () => void;
  onImportTasks: (tasks: GeneratedTaskItem[]) => Promise<void>;
  onOpenProjectModal?: () => void;
  onOpenSettings?: () => void;
}

export default function GenerateTasksModal({
  modalOpen,
  activeProject,
  onClose,
  onImportTasks,
  onOpenProjectModal,
  onOpenSettings,
}: GenerateTasksModalProps) {
  const [step, setStep] = useState<"input" | "review">("input");
  const [goal, setGoal] = useState("");
  const [isGenerating, setIsGenerating] = useState(false);
  const [isImporting, setIsImporting] = useState(false);
  const [errorMessage, setErrorMessage] = useState("");

  const [aiSummary, setAiSummary] = useState("");
  const [proposedTasks, setProposedTasks] = useState<GeneratedTaskItem[]>([]);
  const [editingDescIndices, setEditingDescIndices] = useState<Record<number, boolean>>({});

  const toggleEditingDesc = (index: number) => {
    setEditingDescIndices((prev) => ({ ...prev, [index]: !prev[index] }));
  };

  const resetState = () => {
    setStep("input");
    setGoal("");
    setIsGenerating(false);
    setIsImporting(false);
    setErrorMessage("");
    setAiSummary("");
    setProposedTasks([]);
  };

  const handleClose = () => {
    resetState();
    onClose();
  };

  const handleGenerate = async () => {
    if (!goal.trim()) {
      setErrorMessage("Please enter a goal or description of what you want to achieve.");
      return;
    }
    if (!activeProject) {
      setErrorMessage("No active project opened. Please open a project first.");
      return;
    }

    setErrorMessage("");
    setIsGenerating(true);
    try {
      const response = await GenerateDailyTasks(goal.trim());
      if (response && response.tasks && response.tasks.length > 0) {
        setAiSummary(response.summary || "Here is the recommended task breakdown for your goal:");
        setProposedTasks(
          response.tasks.map((t: any) => ({
            title: t.title || "Untitled Task",
            description: t.description || "",
            targetFiles: t.targetFiles || [],
            verificationCommand: t.verificationCommand || "",
            selected: true,
          }))
        );
        setStep("review");
      } else {
        setErrorMessage("AI was unable to generate tasks. Please provide more detail or check your Gemini API key in Settings.");
      }
    } catch (err: any) {
      console.error("Task generation error:", err);
      const msg =
        typeof err === "string"
          ? err
          : err?.message ||
            "Failed to generate tasks. Ensure your Gemini API Key is configured in Settings.";
      setErrorMessage(msg);
    } finally {
      setIsGenerating(false);
    }
  };

  const handleToggleTask = (index: number) => {
    setProposedTasks((prev) =>
      prev.map((t, idx) => (idx === index ? { ...t, selected: !t.selected } : t))
    );
  };

  const handleUpdateTaskTitle = (index: number, newTitle: string) => {
    setProposedTasks((prev) =>
      prev.map((t, idx) => (idx === index ? { ...t, title: newTitle } : t))
    );
  };

  const handleUpdateTaskDesc = (index: number, newDesc: string) => {
    setProposedTasks((prev) =>
      prev.map((t, idx) => (idx === index ? { ...t, description: newDesc } : t))
    );
  };

  const handleUpdateTaskCommand = (index: number, newCmd: string) => {
    setProposedTasks((prev) =>
      prev.map((t, idx) => (idx === index ? { ...t, verificationCommand: newCmd } : t))
    );
  };

  const handleImport = async () => {
    const selectedTasks = proposedTasks.filter((t) => t.selected);
    if (selectedTasks.length === 0) {
      setErrorMessage("Please select at least one task to import.");
      return;
    }

    setIsImporting(true);
    try {
      await onImportTasks(selectedTasks);
      handleClose();
    } catch (err: any) {
      console.error("Import error:", err);
      setErrorMessage(`Failed to import tasks: ${err}`);
    } finally {
      setIsImporting(false);
    }
  };

  const quickTemplates = [
    "Add new feature functions with input validation and unit tests",
    "Refactor codebase error handling, edge cases, and logging",
    "Implement comprehensive test suite covering all modules",
    "Add data parsing and validation utilities",
  ];

  return (
    <div
      onClick={handleClose}
      className={`fixed inset-0 z-50 flex justify-center items-center bg-black/60 backdrop-blur-sm transition-all duration-300 ${
        modalOpen ? "opacity-100 pointer-events-auto" : "opacity-0 pointer-events-none"
      }`}
    >
      <div
        onClick={(e) => e.stopPropagation()}
        className={`relative flex flex-col gap-4 w-[620px] max-w-[94vw] bg-slate-800 border border-slate-700 rounded-2xl p-4 sm:p-6 shadow-2xl transition-all duration-300 max-h-[88vh] overflow-hidden ${
          modalOpen ? "scale-100 opacity-100" : "scale-95 opacity-0"
        }`}
      >
        {/* Header */}
        <div className="flex justify-between items-center pb-2.5 border-b border-slate-700/80 shrink-0">
          <div className="flex items-center gap-2">
            <SparklesIcon className="w-4 h-4 text-emerald-400" />
            <h2 className="font-extrabold text-base text-white">Taskman</h2>
            {activeProject ? (
              <span className="text-[10px] font-mono text-emerald-400 bg-emerald-950/60 border border-emerald-800/60 px-2 py-0.5 rounded-full" title={activeProject.RootPath}>
                {activeProject.Name}
              </span>
            ) : (
              <span className="text-[10px] text-amber-400 bg-amber-950/60 border border-amber-800/60 px-2 py-0.5 rounded-full">
                No project opened
              </span>
            )}
          </div>
          <button
            type="button"
            onClick={handleClose}
            className="text-slate-400 hover:text-white p-1 rounded-lg hover:bg-slate-700 transition-colors"
            title="Close"
          >
            <XIcon className="w-4 h-4" />
          </button>
        </div>

        {/* Error Callout */}
        {errorMessage && (
          <div className="bg-rose-950/80 border border-rose-800/80 text-rose-300 px-3 py-2 rounded-xl text-xs flex items-center justify-between gap-2 shrink-0">
            <div className="flex items-center gap-2 min-w-0">
              <AlertTriangleIcon className="w-4 h-4 text-rose-400" />
              <span className="break-words">{errorMessage}</span>
            </div>
            <div className="flex items-center gap-1.5 shrink-0">
              {onOpenSettings && /api key|settings/i.test(errorMessage) && (
                <button
                  type="button"
                  onClick={() => {
                    onClose();
                    onOpenSettings();
                  }}
                  className="px-2 py-1 bg-rose-500/20 hover:bg-rose-500/30 text-rose-200 border border-rose-500/40 rounded-lg text-[11px] font-semibold transition-colors"
                >
                  Open Settings
                </button>
              )}
              <button
                type="button"
                onClick={() => setErrorMessage("")}
                className="text-rose-400 hover:text-rose-200 p-0.5 rounded transition-colors"
                title="Dismiss"
              >
                <XIcon className="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        )}

        {/* Content Body */}
        {step === "input" ? (
          <div className="flex flex-col gap-3 overflow-y-auto no-scrollbar flex-1 py-1">
            <textarea
              rows={5}
              autoFocus
              disabled={isGenerating}
              value={goal}
              onChange={(e) => setGoal(e.target.value)}
              placeholder="Describe what you want to achieve today (e.g. Implement user login with JWT auth, error handling, and unit tests)..."
              className="w-full bg-slate-900 border border-slate-700 rounded-xl p-3 text-xs text-white placeholder-slate-500 outline-none focus:border-emerald-500 transition-colors leading-relaxed disabled:opacity-50 resize-none"
            />

            {/* Quick Suggestion Chips */}
            <div className="flex items-center gap-1.5 flex-wrap">
              <span className="text-[10px] text-slate-500 font-medium">Suggestions:</span>
              {[
                "Add unit tests",
                "Refactor error handling",
                "Implement core service & types",
                "Add input validation",
              ].map((tpl, idx) => (
                <button
                  key={idx}
                  type="button"
                  disabled={isGenerating}
                  onClick={() => setGoal(tpl)}
                  className="px-2 py-0.5 bg-slate-900 hover:bg-slate-700 text-slate-400 hover:text-slate-200 border border-slate-700/60 rounded-md text-[10px] transition-colors"
                >
                  + {tpl}
                </button>
              ))}
            </div>

            {/* AI Loading State */}
            {isGenerating && (
              <div className="flex items-center justify-center p-3.5 bg-slate-900/60 border border-emerald-500/40 rounded-xl gap-2.5">
                <div className="w-4 h-4 rounded-full border-2 border-emerald-400 border-t-transparent animate-spin shrink-0" />
                <span className="text-xs font-semibold text-emerald-300">Generating tasks from codebase context...</span>
              </div>
            )}
          </div>
        ) : (
          /* Step 2: Review Generated Tasks */
          <div className="flex flex-col gap-2.5 overflow-y-auto no-scrollbar flex-1 pr-1">
            {/* Strategy Callout */}
            {aiSummary && (
              <div className="px-3 py-1.5 bg-emerald-950/30 border border-emerald-800/40 rounded-xl text-[11px] text-emerald-300 flex items-center gap-2 shrink-0">
                <LightbulbIcon className="w-3.5 h-3.5 text-emerald-400" />
                <span className="truncate">{aiSummary}</span>
              </div>
            )}

            {/* Header & Quick Selection */}
            <div className="flex justify-between items-center text-[11px] px-1 text-slate-400 font-medium">
              <span>Generated Tasks ({proposedTasks.filter((t) => t.selected).length}/{proposedTasks.length} selected)</span>
              <button
                type="button"
                onClick={() => {
                  const allSelected = proposedTasks.every((t) => t.selected);
                  setProposedTasks((prev) => prev.map((t) => ({ ...t, selected: !allSelected })));
                }}
                className="text-[10px] text-slate-400 hover:text-white transition-colors"
              >
                {proposedTasks.every((t) => t.selected) ? "Deselect All" : "Select All"}
              </button>
            </div>

            <div className="flex flex-col gap-2">
              {proposedTasks.map((t, idx) => (
                <div
                  key={idx}
                  className={`flex flex-col p-3 rounded-xl border transition-all ${
                    t.selected
                      ? "bg-slate-900/90 border-slate-700 shadow-sm"
                      : "bg-slate-900/40 border-slate-800 opacity-60"
                  }`}
                >
                  {/* Top Bar: Checkbox + Title Input */}
                  <div className="flex items-center gap-2">
                    <input
                      type="checkbox"
                      checked={t.selected}
                      onChange={() => handleToggleTask(idx)}
                      className="w-4 h-4 accent-emerald-500 rounded cursor-pointer shrink-0"
                    />
                    <input
                      type="text"
                      value={t.title}
                      onChange={(e) => handleUpdateTaskTitle(idx, e.target.value)}
                      className="w-full bg-transparent text-xs font-bold text-white outline-none focus:border-b border-emerald-500 pb-0.5 transition-colors"
                      placeholder="Task Title"
                    />
                  </div>

                  {/* Description Container with Preview & Edit Support */}
                  {editingDescIndices[idx] ? (
                    <div className="flex flex-col mt-2">
                      <div className="flex justify-between items-center mb-1 text-[10px] text-slate-400">
                        <span className="font-semibold text-slate-300">Edit Description:</span>
                        <button
                          type="button"
                          onClick={() => toggleEditingDesc(idx)}
                          className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-emerald-500/20 text-emerald-300 border border-emerald-500/40 font-bold hover:bg-emerald-500/30 transition-colors"
                        >
                          <span>Done</span>
                          <CheckIcon className="w-3 h-3" />
                        </button>
                      </div>
                      <textarea
                        rows={3}
                        value={t.description}
                        onChange={(e) => handleUpdateTaskDesc(idx, e.target.value)}
                        className="w-full bg-slate-950 border border-slate-700 rounded-lg p-2 text-xs text-slate-200 outline-none focus:border-emerald-500 transition-colors leading-relaxed font-mono"
                        placeholder="Task details and instructions..."
                      />
                    </div>
                  ) : (
                    <div className="relative mt-1">
                      <FormattedTaskDescription
                        description={t.description}
                        isExpanded={true}
                        compact={true}
                        showToggle={false}
                      />
                      <button
                        type="button"
                        onClick={() => toggleEditingDesc(idx)}
                        className="absolute top-1.5 right-1.5 text-slate-400 hover:text-white p-1 rounded bg-slate-800 border border-slate-700 transition-colors shadow-sm"
                        title="Edit text"
                      >
                        <PencilIcon className="w-3 h-3" />
                      </button>
                    </div>
                  )}

                  {/* Minimal Metadata Row */}
                  <div className="flex items-center justify-between gap-2 mt-2 pt-1.5 border-t border-slate-800 text-[10px] text-slate-400">
                    {t.targetFiles && t.targetFiles.length > 0 ? (
                      <div className="flex items-center gap-1 truncate flex-1 min-w-0">
                        <span className="text-slate-500">Files:</span>
                        <span className="font-mono text-slate-300 truncate">{t.targetFiles.join(", ")}</span>
                      </div>
                    ) : (
                      <div />
                    )}
                    <div className="flex items-center gap-1 shrink-0">
                      <span className="text-slate-500">Check:</span>
                      <input
                        type="text"
                        value={t.verificationCommand || ""}
                        onChange={(e) => handleUpdateTaskCommand(idx, e.target.value)}
                        placeholder="Default"
                        className="w-28 bg-slate-950 border border-slate-800 rounded px-1.5 py-0.5 font-mono text-[10px] text-emerald-300 outline-none focus:border-emerald-500 transition-colors"
                      />
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}

        {/* Footer Actions */}
        <div className="flex justify-between items-center pt-2.5 border-t border-slate-700/80 shrink-0">
          {step === "input" ? (
            <>
              <button
                type="button"
                onClick={handleClose}
                className="px-3.5 py-1.5 text-xs font-semibold text-slate-400 hover:text-white rounded-xl transition-colors"
              >
                Cancel
              </button>
              <button
                type="button"
                disabled={isGenerating || !activeProject || !goal.trim()}
                onClick={handleGenerate}
                className="flex items-center gap-1.5 px-4 py-1.5 text-xs font-bold bg-gradient-to-r from-emerald-500 to-teal-500 hover:from-emerald-400 hover:to-teal-400 text-slate-950 rounded-xl transition-all shadow-md shadow-emerald-500/20 disabled:opacity-50 disabled:cursor-not-allowed active:scale-95"
              >
                <SparklesIcon className="w-3.5 h-3.5" />
                <span>{isGenerating ? "Synthesizing..." : "Generate Tasks"}</span>
              </button>
            </>
          ) : (
            <>
              <button
                type="button"
                onClick={() => setStep("input")}
                disabled={isImporting}
                className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-semibold text-slate-400 hover:text-white rounded-xl transition-colors"
              >
                <ArrowLeftIcon className="w-3.5 h-3.5" />
                <span>Back</span>
              </button>
              <div className="flex items-center gap-2">
                <button
                  type="button"
                  onClick={handleClose}
                  disabled={isImporting}
                  className="px-3 py-1.5 text-xs font-semibold text-slate-400 hover:text-slate-200 rounded-xl transition-colors"
                >
                  Cancel
                </button>
                <button
                  type="button"
                  disabled={isImporting || proposedTasks.filter((t) => t.selected).length === 0}
                  onClick={handleImport}
                  className="flex items-center gap-1.5 px-4 py-1.5 text-xs font-bold bg-emerald-500 hover:bg-emerald-400 text-slate-950 rounded-xl transition-all shadow-md shadow-emerald-500/20 disabled:opacity-50 active:scale-95"
                >
                  <CheckIcon className="w-3.5 h-3.5" />
                  <span>
                    {isImporting
                      ? "Importing..."
                      : `Import ${proposedTasks.filter((t) => t.selected).length} Tasks`}
                  </span>
                </button>
              </div>
            </>
          )}
        </div>
      </div>
    </div>
  );
}
