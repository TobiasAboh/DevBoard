import { useState } from "react";
import { Project } from "../types";
import { SparklesIcon, XIcon } from "./icons";

interface NewTaskModalProps {
  modalOpen: boolean;
  activeProject?: Project | null;
  onClose: () => void;
  onCreateTask: (title: string, description: string, verificationCommand?: string) => void;
}

export default function NewTaskModal({
  modalOpen,
  activeProject,
  onClose,
  onCreateTask,
}: NewTaskModalProps) {
  const [title, setTitle] = useState<string>("");
  const [description, setDescription] = useState<string>("");
  const [verificationCommand, setVerificationCommand] = useState<string>("");
  const [error, setError] = useState<string>("");

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!title.trim()) {
      setError("Task title is required");
      return;
    }
    onCreateTask(title.trim(), description.trim(), verificationCommand.trim());
    setTitle("");
    setDescription("");
    setVerificationCommand("");
    setError("");
    onClose();
  };

  return (
    <div
      onClick={onClose}
      className={`fixed inset-0 z-50 flex justify-center items-center bg-black/50 backdrop-blur-sm transition-all duration-500 ease-[cubic-bezier(0.16,1,0.3,1)] ${
        modalOpen ? "opacity-100 pointer-events-auto" : "opacity-0 pointer-events-none"
      }`}
    >
      <div
        onClick={(e) => e.stopPropagation()}
        className={`relative flex flex-col gap-4 w-[450px] max-w-[90vw] bg-slate-800 border border-slate-700 rounded-2xl p-6 shadow-2xl transition-all duration-500 ease-[cubic-bezier(0.16,1,0.3,1)] ${
          modalOpen ? "scale-100 opacity-100" : "scale-95 opacity-0"
        }`}
      >
        <div className="flex justify-between items-center pb-2 border-b border-slate-700/60">
          <div className="flex items-center gap-2">
            <SparklesIcon className="w-5 h-5 text-emerald-400" />
            <div>
              <h2 className="font-bold text-lg text-white">New Task</h2>
              {activeProject && (
                <p className="text-xs text-slate-400">
                  in <span className="text-emerald-400 font-semibold">{activeProject.Name}</span>
                </p>
              )}
            </div>
          </div>
          <button
            onClick={onClose}
            className="text-slate-400 hover:text-white p-1 rounded-lg hover:bg-slate-700 transition-colors"
            title="Close"
          >
            <XIcon className="w-4 h-4" />
          </button>
        </div>

        {error && (
          <div className="text-xs text-rose-400 bg-rose-950/40 border border-rose-800/60 p-2 rounded-xl">
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} className="flex flex-col gap-3">
          <div>
            <label className="block text-xs font-semibold text-slate-300 mb-1">
              Task Title
            </label>
            <input
              className="w-full bg-slate-900 border border-slate-700 rounded-xl px-3 py-2 text-sm text-white placeholder-slate-500 outline-none focus:border-slate-400 transition-colors"
              placeholder="e.g. Implement JWT authentication"
              value={title}
              onChange={(e) => {
                setTitle(e.target.value);
                if (error) setError("");
              }}
              autoFocus
            />
          </div>

          <div>
            <label className="block text-xs font-semibold text-slate-300 mb-1">
              Description & Scope
            </label>
            <textarea
              rows={3}
              className="w-full bg-slate-900 border border-slate-700 rounded-xl px-3 py-2 text-sm text-white placeholder-slate-500 outline-none focus:border-slate-400 transition-colors resize-none no-scrollbar"
              placeholder="Describe the feature or fix and expected behavior..."
              value={description}
              onChange={(e) => setDescription(e.target.value)}
            />
          </div>

          <div>
            <div className="flex justify-between items-center mb-1">
              <label className="block text-xs font-semibold text-slate-300">
                Verification Command <span className="text-slate-500 font-normal">(optional)</span>
              </label>
              <span className="text-[10px] text-emerald-400/90 font-mono">
                auto-detects project build/test
              </span>
            </div>
            <input
              className="w-full bg-slate-900 border border-slate-700 rounded-xl px-3 py-2 text-xs font-mono text-white placeholder-slate-500 outline-none focus:border-slate-400 transition-colors"
              placeholder="e.g. go test ./... or npm test (leave blank for default)"
              value={verificationCommand}
              onChange={(e) => setVerificationCommand(e.target.value)}
            />
          </div>

          <div className="flex justify-end gap-2 pt-2">
            <button
              type="button"
              onClick={onClose}
              className="px-4 py-2 text-sm font-semibold text-slate-300 hover:text-white hover:bg-slate-700 rounded-xl transition-colors"
            >
              Cancel
            </button>
            <button
              type="submit"
              className="px-5 py-2 text-sm font-bold bg-white text-black hover:bg-slate-200 rounded-xl transition-colors shadow-sm"
            >
              Create Task
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
