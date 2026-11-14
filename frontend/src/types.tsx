
export interface Task {
  name: string;
  projectPath: string;
  description: string;
  isComplete: boolean;
}

export interface TaskListProps {
  tasks: Task[];
}
