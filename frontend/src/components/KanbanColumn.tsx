import { useDroppable } from '@dnd-kit/react';
import type { Task, TaskStatus } from '../types/task';
import TaskCard from './TaskCard';

interface KanbanColumnProps {
  title: string;
  status: TaskStatus;
  tasks: Task[];
  onEdit: (task: Task) => void;
  onDelete: (task: Task) => void;
}

function KanbanColumn({
  title,
  status,
  tasks,
  onEdit,
  onDelete,
}: KanbanColumnProps) {
  const { ref } = useDroppable({
    id: `column-${status}`,
    data: {
      status,
    },
  });

  return (
    <section className="kanban-column" aria-label={title}>
      <div className="kanban-column-header">
        <h2>{title}</h2>

        <span
          className="task-count"
          aria-label={`${tasks.length} tarefas`}
        >
          {tasks.length}
        </span>
      </div>

      <div ref={ref} className="kanban-column-body">
        {tasks.length === 0 ? (
          <p className="empty-state">
            Arraste uma tarefa para esta coluna.
          </p>
        ) : (
          tasks.map((task) => (
            <TaskCard
              key={task.id}
              task={task}
              currentStatus={status}
              onEdit={onEdit}
              onDelete={onDelete}
            />
          ))
        )}
      </div>
    </section>
  );
}

export default KanbanColumn;