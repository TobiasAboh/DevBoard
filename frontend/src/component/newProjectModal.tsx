import { useState } from "react";
import { SelectFolder } from "../../wailsjs/go/main/App.js";



interface NewProjectProps {
  modalOpen: boolean;
  onClose: () => void;
  onCreateTask: (name: string, path: string, description: string) => void;
}

export default function NewProjectModal({ modalOpen, onClose, onCreateTask }: NewProjectProps) {
  const [newProject, setNewProject] = useState(true);
  const [taskName, setTaskName] = useState<string>("");
  const [projectPath, setProjectPath] = useState<string>("");
  const [taskDescription, setTaskDescription] = useState<string>("");


  const handleAddTask = () => {
    onCreateTask(taskName, projectPath, taskDescription);
    onClose();
    setTaskName("");
    setProjectPath("");
    setTaskDescription("");
    console.log("Task Added");
  }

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
        <div onClick={(e) => { e.stopPropagation() }} className={`flex flex-col relative gap-3 w-76 h-66 bg-slate-800 rounded-2xl pt-2 px-3 gap-2 shadow-xl transition-all duration-500 ease-[cubic-bezier(0.16,1,0.3,1)] ${modalOpen ? 'scale-100 opacity-100' : 'scale-95 opacity-0'
          }`}>
          <div className="flex justify-evenly items-center border rounded-xl">
            <div onClick={() => { setNewProject(true) }} className={`w-full hover:bg-white hover:text-black hover:cursor-pointer rounded-l-xl ${newProject ? 'bg-white text-black' : ''}`}>New Project</div>
            <div onClick={() => { setNewProject(false) }} className={`w-full hover:bg-white hover:text-black hover:cursor-pointer rounded-r-xl ${!newProject ? 'bg-white text-black' : ''}`}> Existing Project</div>
          </div>
          <div className={`flex flex-col justify-center items-center gap-3 transition-all duration-500 ease-[cubic-bezier(0.16,1,0.3,1)] ${newProject ? 'opacity-100' : 'opacity-0'}`}>
            <input className="w-full bg-slate-700 rounded-xl px-2 py-1" placeholder="Project Name" value={taskName} onChange={(e) => { setTaskName(e.target.value) }} />
            <div className="w-full flex items-center justify-end bg-slate-700 rounded-xl">
              <input className="w-full px-2 py-1 bg-transparent overflow-hidden text-ellipsis outline-none" value={projectPath} onChange={(e) => { e.target.value = projectPath }} placeholder="Project folder location" />
              <button onClick={handlePickFolder} className="border rounded-xl hover:bg-white hover:text-black p-1">browse</button>
            </div>
          </div>
          <div className={`flex flex-col gap-3 transition-all duration-500 ease-[cubic-bezier(0.16,1,0.3,1)] ${newProject ? '' : '-translate-y-20'}`}>
            <input className={`w-full bg-slate-700 rounded-xl px-2 py-1 `} placeholder="Task description" value={taskDescription} onChange={(e) => { setTaskDescription(e.target.value) }} />
            <div className="w-full flex items-center justify-end bg-slate-700 rounded-xl">
              <input className="w-full px-2 py-1 bg-transparent overflow-hidden text-ellipsis outline-none" placeholder="Select Project" />
              <button onClick={() => { }} className="border w-10 h-9 rounded-xl hover:bg-white hover:text-black p-1">v</button>
            </div>
          </div>
          <button className="absolute bottom-2 right-3 w-20 h-7 hover:bg-white hover:text-black rounded-xl bg-slate-700" onClick={handleAddTask}>Add</button>
        </div>
      </div>
    </>
  )
}
