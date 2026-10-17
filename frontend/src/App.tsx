import { useState } from 'react';
import logo from './assets/images/logo-universal.png';
import './App.css';
import { Greet } from "../wailsjs/go/main/App";

import Viewport from './component/viewport';
import Sidebar from './component/sidebar';
import NewProjectModal from './component/newProjectModal';

function App() {
    const [projectModalOpen, setProjectModalOpen] = useState(false);
    const [isSidebarOpen, setIsSidebarOpen] = useState(false);
    const [resultText, setResultText] = useState("Please enter your name below 👇");
    const [name, setName] = useState('');
    const updateName = (e: any) => setName(e.target.value);
    const updateResultText = (result: string) => setResultText(result);

    function greet() {
        Greet(name).then(updateResultText);
    }

    return (
        <div id="App" className="relative h-screen w-screen bg-slate-900 text-white overflow-hidden">
            <Sidebar isOpen={isSidebarOpen} onToggle={() => setIsSidebarOpen((prev) => !prev)} />
            <Viewport isSidebarOpen={isSidebarOpen} />
            <button className="flex justify-center items-center font-bold absolute top-3 right-4 w-10 h-10 hover:text-black hover:bg-gray-100 border rounded-2xl bg-slate-900" onClick={() => { setProjectModalOpen(true) }}>
                +
            </button>
            <NewProjectModal modalOpen={projectModalOpen} onClose={() => { setProjectModalOpen(false) }} />
        </div>
    )
}

export default App
