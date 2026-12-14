import { useState } from "react";
import { SelectFolder } from "../../wailsjs/go/main/App.js";
import { FolderOpenIcon, LoaderIcon, XIcon } from "./icons";

interface NewProjectModalProps {
  modalOpen: boolean;
  onClose: () => void;
  onOpenProject: (name: string, path: string) => Promise<void> | void;
}

export default function NewProjectModal({ modalOpen, onClose, onOpenProject }: NewProjectModalProps) {
  const [projectName, setProjectName] = useState<string>("");
  const [projectPath, setProjectPath] = useState<string>("");
  const [error, setError] = useState<string>("");
  const [isOpening, setIsOpening] = useState<boolean>(false);

  const handlePickFolder = async () => {
    setError("");
    try {
      const path = await SelectFolder();
      if (path) {
        setProjectPath(path);
        // Extract the folder base name as default project name if not yet set
        const normalized = path.replace(/\\/g, "/");
        const parts = normalized.split("/").filter(Boolean);
        const baseName = parts[parts.length - 1] || "My Project";
        if (!projectName.trim()) {
          setProjectName(baseName);
        }
      }
    } catch (err: any) {
      setError(err?.message || "Failed to select folder");
    }
  };

  const handleOpen = async () => {
    if (isOpening) return;
    if (!projectPath.trim()) {
      setError("Please select a project folder location");
      return;
    }
    const name = projectName.trim() || "Untitled Project";
    setError("");
    setIsOpening(true);
    try {
      await onOpenProject(name, projectPath.trim());
      setProjectName("");
      setProjectPath("");
      setError("");
      onClose();
    } catch (err: any) {
      const msg = typeof err === "string" ? err : err?.message || String(err);
      setError(msg || "Could not open project");
    } finally {
      setIsOpening(false);
    }
  };

  return (
    <div
      onClick={() => {
        if (!isOpening) onClose();
      }}
      className={`fixed inset-0 z-50 flex justify-center items-center bg-black/50 backdrop-blur-sm transition-all duration-500 ease-[cubic-bezier(0.16,1,0.3,1)] ${
        modalOpen ? "opacity-100 pointer-events-auto" : "opacity-0 pointer-events-none"
      }`}
    >
      <div
        onClick={(e) => e.stopPropagation()}
        className={`relative flex flex-col gap-4 w-96 max-w-[90vw] bg-slate-800 border border-slate-700 rounded-2xl p-6 shadow-2xl transition-all duration-500 ease-[cubic-bezier(0.16,1,0.3,1)] ${
          modalOpen ? "scale-100 opacity-100" : "scale-95 opacity-0"
        }`}
      >
        <div className="flex justify-between items-center pb-2 border-b border-slate-700/60">
          <div className="flex items-center gap-2">
            <FolderOpenIcon className="w-5 h-5 text-emerald-400" />
            <h2 className="font-bold text-lg text-white">Open Project</h2>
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

        <div className="flex flex-col gap-3">
          <div>
            <label className="block text-xs font-semibold text-slate-300 mb-1">
              Project Folder Location
            </label>
            <div className="flex items-center bg-slate-900 border border-slate-700 rounded-xl overflow-hidden focus-within:border-slate-400 transition-colors">
              <input
                className="w-full px-3 py-2 bg-transparent text-sm text-white placeholder-slate-500 outline-none truncate"
                value={projectPath}
                onChange={(e) => setProjectPath(e.target.value)}
                placeholder="C:/projects/my-app"
              />
              <button
                type="button"
                onClick={handlePickFolder}
                className="px-3 py-2 bg-slate-700 hover:bg-slate-600 text-xs font-semibold text-white transition-colors border-l border-slate-700"
              >
                Browse
              </button>
            </div>
          </div>

          <div>
            <label className="block text-xs font-semibold text-slate-300 mb-1">
              Project Display Name
            </label>
            <input
              className="w-full bg-slate-900 border border-slate-700 rounded-xl px-3 py-2 text-sm text-white placeholder-slate-500 outline-none focus:border-slate-400 transition-colors"
              placeholder="e.g. My Awesome App"
              value={projectName}
              onChange={(e) => setProjectName(e.target.value)}
            />
          </div>
        </div>

        <div className="flex justify-end gap-2 pt-2">
          <button
            type="button"
            disabled={isOpening}
            onClick={onClose}
            className="px-4 py-2 text-sm font-semibold text-slate-300 hover:text-white hover:bg-slate-700 rounded-xl transition-colors disabled:opacity-50"
          >
            Cancel
          </button>
          <button
            type="button"
            disabled={isOpening}
            onClick={handleOpen}
            className="inline-flex items-center gap-1.5 px-5 py-2 text-sm font-bold bg-white text-black hover:bg-slate-200 rounded-xl transition-colors shadow-sm disabled:opacity-60"
          >
            {isOpening ? (
              <>
                <LoaderIcon className="w-4 h-4 animate-spin" />
                <span>Opening...</span>
              </>
            ) : (
              <span>Open Project</span>
            )}
          </button>
        </div>
      </div>
    </div>
  );
}
