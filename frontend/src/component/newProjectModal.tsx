import { useState } from "react";
import { SelectFolder } from "../../wailsjs/go/main/App.js";



interface NewProjectProps {
  modalOpen: boolean;
  onClose: () => void;
}

export default function NewProjectModal({ modalOpen, onClose }: NewProjectProps) {
  const [projectPath, setProjectPath] = useState<string>("");

  const handlePickFolder = async () => {
    try {
      const path = await SelectFolder();
      if (path) {
        setProjectPath(path);
        console.log("Selected Project Path:", path);
      }
    } catch (err) {
      console.error()
    }
  }

  return (
    <>
      <div onClick={onClose} className={`absolute flex justify-center items-center inset-0 bg-black/40 backdrop-blur-sm transition-all duration-500 ease-[cubic-bezier(0.16,1,0.3,1)] ${modalOpen ? 'opacity-100 pointer-events-auto' : 'opacity-0 pointer-events-none'}`}>
        <div onClick={(e) => { e.stopPropagation() }} className={`flex flex-col w-56 h-66 bg-slate-800 rounded-2xl pt-2 px-3 gap-2 shadow-xl transition-all duration-500 ease-[cubic-bezier(0.16,1,0.3,1)] ${modalOpen ? 'scale-100 opacity-100' : 'scale-95 opacity-0'
          }`}>
          <input className="bg-slate-700 rounded-xl p-1" placeholder="Name" />
          <div className="w-full flex items-center justify-end bg-slate-700 rounded-xl">
            <input value={projectPath} onChange={(e) => { e.target.value = projectPath }} className="w-full bg-transparent overflow-hidden text-ellipsis outline-none" placeholder="Project folder location" />
            <button onClick={handlePickFolder} className="border rounded-xl hover:bg-white hover:text-black p-1">browse</button>
          </div>
        </div>
      </div>
    </>
  )
}
