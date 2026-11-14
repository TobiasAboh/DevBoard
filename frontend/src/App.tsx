import { useState, useEffect } from 'react';
import logo from './assets/images/logo-universal.png';
import './App.css';
import { Greet } from "../wailsjs/go/main/App";
import { Task } from './types';
import Viewport from './component/viewport';
import Sidebar from './component/sidebar';
import NewProjectModal from './component/newProjectModal';



function App() {
    const [projectModalOpen, setProjectModalOpen] = useState(false);
    const [isSidebarOpen, setIsSidebarOpen] = useState(false);
    const [tasks, setTask] = useState<Task[]>([]);




    const handleCreateTask = (name: string, path: string, description: string) => {
        setTask((prevTasks) => [
            ...prevTasks, { name: name, projectPath: path, description: description, isComplete: false }
        ])
    }

    useEffect(() => {
        let prevWidth = window.innerWidth;
        const handleResize = () => {
            const currentWidth = window.innerWidth;
            if (currentWidth < 700 && prevWidth >= 700) {
                setIsSidebarOpen(false);
            }
            prevWidth = currentWidth;
        };

        if (window.innerWidth < 700) {
            setIsSidebarOpen(false);
        }

        window.addEventListener('resize', handleResize);
        return () => window.removeEventListener('resize', handleResize);
    }, []);

    return (<div id="App" className="relative h-screen w-screen bg-slate-900 text-white overflow-hidden"> <Sidebar isOpen={isSidebarOpen} onToggle={() => setIsSidebarOpen((prev) => !prev)} />
        <Viewport isSidebarOpen={isSidebarOpen} tasks={tasks} />
        <button className="flex justify-center items-center font-bold absolute top-3 right-4 w-10 h-10 hover:text-black hover:bg-gray-100 border rounded-2xl bg-slate-900" onClick={() => { setProjectModalOpen(true) }}>
            +
        </button>
        <NewProjectModal modalOpen={projectModalOpen} onClose={() => { setProjectModalOpen(false) }} onCreateTask={handleCreateTask} />
    </div>
    )
}

export default App
