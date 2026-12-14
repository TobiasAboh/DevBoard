import { useState, useEffect } from "react";
import { GetSettings, SaveSetting } from "../../wailsjs/go/main/App";
import { UpdateInfo } from "../types";
import {
  AlertTriangleIcon,
  ArrowUpCircleIcon,
  BellIcon,
  BotIcon,
  CheckCircleIcon,
  DownloadIcon,
  KeyboardIcon,
  LightbulbIcon,
  PictureInPictureIcon,
  RefreshCwIcon,
  SettingsIcon,
  XIcon,
  ZapIcon,
} from "./icons";

interface SettingsModalProps {
  modalOpen: boolean;
  appVersion?: string;
  updateInfo?: UpdateInfo | null;
  onCheckForUpdates?: () => Promise<UpdateInfo>;
  onOpenUpdateModal?: () => void;
  onClose: () => void;
  onSettingsSaved?: () => void;
}

interface ToggleSwitchProps {
  checked: boolean;
  onChange: (checked: boolean) => void;
  label: string;
  description?: string;
  activeColor?: string;
}

function ToggleSwitch({
  checked,
  onChange,
  label,
  description,
  activeColor = "bg-emerald-500",
}: ToggleSwitchProps) {
  return (
    <div
      onClick={() => onChange(!checked)}
      className="flex items-center justify-between gap-3 p-2.5 rounded-xl bg-slate-900/50 hover:bg-slate-900/80 border border-slate-700/50 hover:border-slate-600/70 cursor-pointer transition-all duration-200 select-none group"
    >
      <div className="flex flex-col min-w-0 pr-2">
        <span className="text-slate-200 font-semibold text-xs group-hover:text-white transition-colors">
          {label}
        </span>
        {description && (
          <span className="text-slate-400 text-[11px] leading-relaxed mt-0.5">
            {description}
          </span>
        )}
      </div>

      {/* Switch Track */}
      <button
        type="button"
        role="switch"
        aria-checked={checked}
        onClick={(e) => {
          e.stopPropagation();
          onChange(!checked);
        }}
        className={`relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-300 ease-in-out focus:outline-none ${
          checked ? activeColor : "bg-slate-700"
        }`}
      >
        {/* Switch Thumb / Knob */}
        <span
          className={`pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow-md ring-0 transition duration-300 ease-in-out ${
            checked ? "translate-x-5" : "translate-x-0"
          }`}
        />
      </button>
    </div>
  );
}

export default function SettingsModal({
  modalOpen,
  appVersion = "0.1.4",
  updateInfo,
  onCheckForUpdates,
  onOpenUpdateModal,
  onClose,
  onSettingsSaved,
}: SettingsModalProps) {
  const [apiKey, setApiKey] = useState("");
  const [model, setModel] = useState("gemini-2.5-flash");
  const [notifyComplete, setNotifyComplete] = useState(true);
  const [notifyFailure, setNotifyFailure] = useState(true);
  const [notifySystem, setNotifySystem] = useState(true);
  const [notifySound, setNotifySound] = useState(true);
  const [miniboardOnVerify, setMiniboardOnVerify] = useState(false);
  const [autoCheckUpdates, setAutoCheckUpdates] = useState(true);
  const [triggerMode, setTriggerMode] = useState<"auto" | "manual">("auto");
  const [showKey, setShowKey] = useState(false);
  const [savedSuccess, setSavedSuccess] = useState(false);
  const [isSaving, setIsSaving] = useState(false);
  const [isCheckingUpdate, setIsCheckingUpdate] = useState(false);
  const [updateCheckStatus, setUpdateCheckStatus] = useState<
    "idle" | "up_to_date" | "available" | "error"
  >("idle");
  const [updateCheckMessage, setUpdateCheckMessage] = useState("");

  useEffect(() => {
    if (modalOpen) {
      GetSettings()
        .then((settings) => {
          if (settings) {
            setApiKey(settings["llm_api_key"] || "");
            setModel(settings["llm_model"] || "gemini-2.5-flash");
            setNotifyComplete(settings["notify_complete"] !== "false");
            setNotifyFailure(settings["notify_failure"] !== "false");
            setNotifySystem(settings["notify_system"] !== "false");
            setNotifySound(settings["notify_sound"] !== "false");
            setMiniboardOnVerify(settings["miniboard_on_verify"] === "true");
            setAutoCheckUpdates(settings["auto_check_updates"] !== "false");
            setTriggerMode((settings["verification_trigger_mode"] as "auto" | "manual") || "auto");
          }
        })
        .catch((err) => console.error("Failed to load settings:", err));
      setSavedSuccess(false);
      setUpdateCheckStatus(updateInfo?.available ? "available" : "idle");
      setUpdateCheckMessage(
        updateInfo?.available ? `Devboard v${updateInfo.latestVersion} is available` : ""
      );
    }
  }, [modalOpen, updateInfo]);

  const handleManualUpdateCheck = async () => {
    if (!onCheckForUpdates || isCheckingUpdate) return;
    setIsCheckingUpdate(true);
    setUpdateCheckStatus("idle");
    setUpdateCheckMessage("");
    try {
      const info = await onCheckForUpdates();
      if (info && info.available) {
        setUpdateCheckStatus("available");
        setUpdateCheckMessage(`Devboard v${info.latestVersion} is available`);
      } else {
        setUpdateCheckStatus("up_to_date");
        setUpdateCheckMessage(`You're on the latest version (v${info?.currentVersion || appVersion})`);
      }
    } catch (err: any) {
      setUpdateCheckStatus("error");
      setUpdateCheckMessage(
        typeof err === "string" ? err : err?.message || "Could not check for updates"
      );
    } finally {
      setIsCheckingUpdate(false);
    }
  };

  const handleSave = async () => {
    setIsSaving(true);
    try {
      await SaveSetting("llm_api_key", apiKey.trim());
      await SaveSetting("llm_model", model.trim());
      await SaveSetting("notify_complete", String(notifyComplete));
      await SaveSetting("notify_failure", String(notifyFailure));
      await SaveSetting("notify_system", String(notifySystem));
      await SaveSetting("notify_sound", String(notifySound));
      await SaveSetting("miniboard_on_verify", String(miniboardOnVerify));
      await SaveSetting("auto_check_updates", String(autoCheckUpdates));
      await SaveSetting("verification_trigger_mode", triggerMode);
      setSavedSuccess(true);
      onSettingsSaved?.();
      setTimeout(() => {
        setSavedSuccess(false);
        onClose();
      }, 700);
    } catch (err) {
      console.error("Failed to save settings:", err);
      alert(`Could not save settings: ${err}`);
    } finally {
      setIsSaving(false);
    }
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
        className={`relative flex flex-col gap-4 w-[500px] max-w-[92vw] bg-slate-800 border border-slate-700 rounded-2xl p-6 shadow-2xl transition-all duration-500 ease-[cubic-bezier(0.16,1,0.3,1)] max-h-[85vh] overflow-y-auto no-scrollbar ${
          modalOpen ? "scale-100 opacity-100" : "scale-95 opacity-0"
        }`}
      >
        {/* Header */}
        <div className="flex justify-between items-center pb-2 border-b border-slate-700/60">
          <div className="flex items-center gap-2.5">
            <SettingsIcon className="w-5 h-5 text-emerald-400" />
            <div>
              <h2 className="font-bold text-lg text-white">Devboard Settings</h2>
              <p className="text-xs text-slate-400">Configure AI provider, notifications & hotkeys</p>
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

        {savedSuccess && (
          <div className="bg-emerald-950/60 border border-emerald-800/80 text-emerald-300 px-3 py-2 rounded-xl text-xs flex items-center gap-2 font-medium">
            <CheckCircleIcon className="w-4 h-4 text-emerald-400" />
            <span>Settings saved successfully!</span>
          </div>
        )}

        <div className="flex flex-col gap-4 text-xs">
          {/* Section 1: AI Provider & API Key */}
          <div className="flex flex-col gap-2.5 p-3.5 bg-slate-900/60 border border-slate-700/60 rounded-xl">
            <div className="flex items-center justify-between">
              <span className="font-bold text-white text-sm flex items-center gap-2">
                <BotIcon className="w-4 h-4 text-emerald-400" />
                <span>AI & LLM Provider</span>
              </span>
              <span className="text-[10px] text-emerald-400 font-semibold px-2 py-0.5 bg-emerald-950/80 border border-emerald-800/80 rounded-md">
                Gemini API
              </span>
            </div>
            <p className="text-slate-400 text-[11px] leading-relaxed">
              Used for generating task implementation plans, checklist criteria, and diagnosing failed tests.
            </p>

            <div>
              <label className="block font-semibold text-slate-300 mb-1">
                Gemini API Key
              </label>
              <div className="flex items-center bg-slate-900 border border-slate-700 rounded-xl overflow-hidden focus-within:border-slate-400 transition-colors">
                <input
                  type={showKey ? "text" : "password"}
                  className="w-full px-3 py-2 bg-transparent text-white placeholder-slate-500 outline-none truncate"
                  placeholder="AIzaSy..."
                  value={apiKey}
                  onChange={(e) => setApiKey(e.target.value)}
                />
                <button
                  type="button"
                  onClick={() => setShowKey(!showKey)}
                  className="px-3 py-2 text-slate-400 hover:text-slate-200 text-[11px] font-semibold border-l border-slate-700"
                >
                  {showKey ? "Hide" : "Show"}
                </button>
              </div>
            </div>

            <div>
              <div className="flex items-center justify-between mb-1">
                <label className="font-semibold text-slate-300">
                  Model Name
                </label>
                <span className="text-[10px] text-slate-400">
                  Select a preset or enter custom model
                </span>
              </div>
              <input
                className="w-full bg-slate-900 border border-slate-700 rounded-xl px-3 py-2 text-white placeholder-slate-500 outline-none focus:border-slate-400 transition-colors font-mono text-xs"
                placeholder="gemini-2.5-flash"
                value={model}
                onChange={(e) => setModel(e.target.value)}
              />

              {/* Quick Model Presets */}
              <div className="flex flex-wrap gap-1.5 mt-2">
                {[
                  { id: "gemini-2.5-flash", label: "2.5 Flash (Default)", tip: "Fast, accurate, recommended default model" },
                  { id: "gemini-2.5-flash-lite", label: "2.5 Flash Lite", tip: "Highest throughput, lowest latency, avoids high-demand errors" },
                  { id: "gemini-2.5-pro", label: "2.5 Pro", tip: "Detailed multi-step reasoning for complex tasks" },
                  { id: "gemini-2.0-flash", label: "2.0 Flash", tip: "Lightweight fallback model" },
                ].map((preset) => {
                  const isSelected = model === preset.id;
                  return (
                    <button
                      key={preset.id}
                      type="button"
                      onClick={() => setModel(preset.id)}
                      className={`px-2 py-1 rounded-lg text-[10px] font-medium transition-all border ${
                        isSelected
                          ? "bg-emerald-950/80 border-emerald-500 text-emerald-300 shadow-sm"
                          : "bg-slate-900/60 border-slate-700/80 text-slate-400 hover:text-slate-200 hover:border-slate-600"
                      }`}
                      title={preset.tip}
                    >
                      {preset.label}
                    </button>
                  );
                })}
              </div>
              <p className="text-[10px] text-slate-400 mt-2 leading-relaxed flex items-start gap-1.5">
                <LightbulbIcon className="w-3.5 h-3.5 text-amber-400 mt-0.5" />
                <span>
                  <strong>High demand?</strong> If Google returns a <em>"high demand"</em> error, switch to <strong>gemini-2.5-flash-lite</strong> or <strong>gemini-2.0-flash</strong>. The app also automatically tries these fallbacks seamlessly.
                </span>
              </p>
            </div>
          </div>

          {/* Section 2: Verification Trigger Mode */}
          <div className="flex flex-col gap-2 p-3.5 bg-slate-900/60 border border-slate-700/60 rounded-xl">
            <span className="font-bold text-white text-sm flex items-center gap-2">
              <ZapIcon className="w-4 h-4 text-amber-400" />
              <span>Verification Trigger Mode</span>
            </span>
            <p className="text-slate-400 text-[11px]">
              Choose whether task evaluation triggers automatically on file save or manually by you.
            </p>

            <div className="flex flex-col gap-2 mt-1">
              <label
                className={`flex items-center gap-3 p-3 rounded-xl border cursor-pointer transition-all ${
                  triggerMode === "auto"
                    ? "bg-slate-800 border-emerald-500/80 shadow-sm"
                    : "bg-slate-900/40 border-slate-700/60 hover:bg-slate-800/40"
                }`}
              >
                <input
                  type="radio"
                  name="triggerMode"
                  value="auto"
                  checked={triggerMode === "auto"}
                  onChange={() => setTriggerMode("auto")}
                  className="w-4 h-4 accent-emerald-500 shrink-0 cursor-pointer"
                />
                <div className="flex flex-col justify-center">
                  <span className="text-white font-semibold text-xs leading-none">Automatic on file save</span>
                  <span className="text-slate-400 text-[11px] leading-relaxed mt-1">
                    Watches project files and runs verification whenever you save changes.
                  </span>
                </div>
              </label>

              <label
                className={`flex items-center gap-3 p-3 rounded-xl border cursor-pointer transition-all ${
                  triggerMode === "manual"
                    ? "bg-slate-800 border-emerald-500/80 shadow-sm"
                    : "bg-slate-900/40 border-slate-700/60 hover:bg-slate-800/40"
                }`}
              >
                <input
                  type="radio"
                  name="triggerMode"
                  value="manual"
                  checked={triggerMode === "manual"}
                  onChange={() => setTriggerMode("manual")}
                  className="w-4 h-4 accent-emerald-500 shrink-0 cursor-pointer"
                />
                <div className="flex flex-col justify-center">
                  <span className="text-white font-semibold text-xs leading-none">Manual only (Save tokens)</span>
                  <span className="text-slate-400 text-[11px] leading-relaxed mt-1">
                    Disables auto-verification on save. Runs only when you click "Verify" on a task card or press Alt+V (global).
                  </span>
                </div>
              </label>
            </div>
          </div>

          {/* Section 3: Notifications (Milestone 15) */}
          <div className="flex flex-col gap-2 p-3.5 bg-slate-900/60 border border-slate-700/60 rounded-xl">
            <span className="font-bold text-white text-sm flex items-center gap-2">
              <BellIcon className="w-4 h-4 text-blue-400" />
              <span>Notifications & Alerts</span>
            </span>
            <p className="text-slate-400 text-[11px]">
              Control alerts and desktop notifications when tasks finish background verification.
            </p>

            <div className="flex flex-col gap-2 mt-1">
              <ToggleSwitch
                checked={notifyComplete}
                onChange={setNotifyComplete}
                label="Task Completed Notifications"
                description="Notify when verification passes and task criteria are satisfied"
                activeColor="bg-emerald-500"
              />

              <ToggleSwitch
                checked={notifyFailure}
                onChange={setNotifyFailure}
                label="Task Failure & Error Alerts"
                description="Notify when test runs fail, syntax errors occur, or build breaks"
                activeColor="bg-rose-500"
              />

              <ToggleSwitch
                checked={notifySystem}
                onChange={setNotifySystem}
                label="Native Windows Desktop Toast"
                description="Pops up in Windows Action Center even when Devboard is minimized or unfocused"
                activeColor="bg-blue-500"
              />

              <ToggleSwitch
                checked={notifySound}
                onChange={setNotifySound}
                label="Audio Chime Feedback"
                description="Play subtle synthesized audio chime on task completion or failure"
                activeColor="bg-purple-500"
              />
            </div>
          </div>

          {/* Section 4: Miniboard & Floating Companion */}
          <div className="flex flex-col gap-2.5 p-3.5 bg-slate-900/60 border border-slate-700/60 rounded-xl">
            <div className="flex items-center justify-between">
              <div>
                <span className="font-bold text-white text-sm flex items-center gap-2">
                  <PictureInPictureIcon className="w-4 h-4 text-blue-400" />
                  <span>Miniboard Floating Companion</span>
                </span>
                <span className="text-slate-400 text-[11px] block">
                  Compact 3-task Kanban window that floats always-on-top in the corner
                </span>
              </div>
              <kbd className="px-2.5 py-1 bg-slate-800 border border-slate-600 rounded-lg text-emerald-300 font-mono text-xs font-bold shadow-sm">
                Alt + M
              </kbd>
            </div>

            <div className="mt-1">
              <ToggleSwitch
                checked={miniboardOnVerify}
                onChange={setMiniboardOnVerify}
                label="Auto-Open Miniboard on Verification"
                description="Automatically popup Miniboard when background verification starts"
                activeColor="bg-emerald-500"
              />
            </div>
          </div>

          {/* Section 5: Keyboard Shortcuts (Milestone 14) */}
          <div className="flex flex-col gap-2 p-3.5 bg-slate-900/60 border border-slate-700/60 rounded-xl">
            <span className="font-bold text-white text-sm flex items-center gap-2">
              <KeyboardIcon className="w-4 h-4 text-slate-300" />
              <span>Global Keyboard Shortcuts</span>
            </span>
            <div className="flex items-center justify-between mt-1">
              <div>
                <span className="text-slate-200 font-semibold block">Trigger Verification</span>
                <span className="text-slate-400 text-[11px] block">Run verification across projects from anywhere</span>
              </div>
              <kbd className="px-3 py-1.5 bg-slate-800 border border-slate-600 rounded-lg text-emerald-300 font-mono text-xs font-bold shadow-sm">
                Alt + V
              </kbd>
            </div>
            <div className="flex items-center justify-between mt-2 pt-2 border-t border-slate-800">
              <div>
                <span className="text-slate-200 font-semibold block">Toggle Miniboard</span>
                <span className="text-slate-400 text-[11px] block">Toggle floating compact 3-task window</span>
              </div>
              <kbd className="px-3 py-1.5 bg-slate-800 border border-slate-600 rounded-lg text-emerald-300 font-mono text-xs font-bold shadow-sm">
                Alt + M
              </kbd>
            </div>
          </div>

          {/* Section 6: Software Updates */}
          <div className="flex flex-col gap-2.5 p-3.5 bg-slate-900/60 border border-slate-700/60 rounded-xl">
            <div className="flex items-center justify-between">
              <span className="font-bold text-white text-sm flex items-center gap-2">
                <ArrowUpCircleIcon className="w-4 h-4 text-emerald-400" />
                <span>Software Updates</span>
              </span>
              <span className="text-[10px] text-slate-300 font-mono font-semibold px-2 py-0.5 bg-slate-800 border border-slate-700 rounded-md">
                v{appVersion}
              </span>
            </div>

            <ToggleSwitch
              checked={autoCheckUpdates}
              onChange={setAutoCheckUpdates}
              label="Automatically check for updates"
              description="Check GitHub Releases on startup and notify when a new version is available"
              activeColor="bg-emerald-500"
            />

            <div className="flex items-center justify-between gap-2 pt-1">
              <div className="flex items-center gap-1.5 text-[11px] min-w-0 flex-1">
                {updateCheckStatus === "up_to_date" && (
                  <span className="flex items-center gap-1.5 text-emerald-400 font-medium truncate">
                    <CheckCircleIcon className="w-3.5 h-3.5" />
                    <span className="truncate">{updateCheckMessage}</span>
                  </span>
                )}
                {updateCheckStatus === "available" && (
                  <span className="flex items-center gap-1.5 text-emerald-300 font-semibold truncate">
                    <ArrowUpCircleIcon className="w-3.5 h-3.5 text-emerald-400" />
                    <span className="truncate">{updateCheckMessage}</span>
                  </span>
                )}
                {updateCheckStatus === "error" && (
                  <span className="flex items-center gap-1.5 text-rose-400 truncate" title={updateCheckMessage}>
                    <AlertTriangleIcon className="w-3.5 h-3.5" />
                    <span className="truncate">{updateCheckMessage}</span>
                  </span>
                )}
                {updateCheckStatus === "idle" && (
                  <span className="text-slate-400 truncate">
                    Check GitHub Releases for newer builds
                  </span>
                )}
              </div>

              <div className="flex items-center gap-1.5 shrink-0">
                {updateInfo?.available && onOpenUpdateModal && (
                  <button
                    type="button"
                    onClick={onOpenUpdateModal}
                    className="inline-flex items-center gap-1.5 px-3 py-1.5 bg-emerald-500 hover:bg-emerald-400 text-slate-950 font-bold text-[11px] rounded-xl transition-colors"
                  >
                    <DownloadIcon className="w-3.5 h-3.5" />
                    <span>Update</span>
                  </button>
                )}
                {onCheckForUpdates && (
                  <button
                    type="button"
                    disabled={isCheckingUpdate}
                    onClick={handleManualUpdateCheck}
                    className="inline-flex items-center gap-1.5 px-3 py-1.5 bg-slate-800 hover:bg-slate-700 border border-slate-600 text-slate-200 font-semibold text-[11px] rounded-xl transition-colors disabled:opacity-50"
                  >
                    <RefreshCwIcon
                      className={`w-3.5 h-3.5 ${isCheckingUpdate ? "animate-spin text-emerald-400" : ""}`}
                    />
                    <span>{isCheckingUpdate ? "Checking..." : "Check Now"}</span>
                  </button>
                )}
              </div>
            </div>
          </div>
        </div>

        {/* Footer Actions */}
        <div className="flex justify-end gap-2 pt-2 border-t border-slate-700/60">
          <button
            type="button"
            onClick={onClose}
            className="px-4 py-2 text-sm font-semibold text-slate-300 hover:text-white hover:bg-slate-700 rounded-xl transition-colors"
          >
            Cancel
          </button>
          <button
            type="button"
            disabled={isSaving}
            onClick={handleSave}
            className="px-5 py-2 text-sm font-bold bg-white text-black hover:bg-slate-200 rounded-xl transition-colors shadow-sm disabled:opacity-50"
          >
            {isSaving ? "Saving..." : "Save Settings"}
          </button>
        </div>
      </div>
    </div>
  );
}
