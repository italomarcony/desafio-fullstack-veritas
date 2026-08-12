import { useDraggable } from '@dnd-kit/react';
import type { Task, TaskStatus } from '../types/task';

interface TaskCardProps {
  task: Task;
  currentStatus: TaskStatus;
  onEdit: (task: Task) => void;
  onDelete: (task: Task) => void;
}

function TaskCard({
  task,
  currentStatus,
  onEdit,
  onDelete,
}: TaskCardProps) {
  const { ref } = useDraggable({
    id: task.id,
    data: {
      taskId: task.id,
      status: task.status,
    },
  });

  return (
    <article
      ref={ref}
      className={`task-card task-card-${currentStatus}`}
      aria-label={`Tarefa: ${task.title}. Arraste o card para mover entre colunas.`}
    >
      <span className="sr-only">
        Esta tarefa pode ser arrastada para outra coluna.
      </span>

      <h3 className="task-card-title">{task.title}</h3>

      {task.description && (
        <p className="task-card-description">{task.description}</p>
      )}

      <div className="task-card-actions">
        <button
          type="button"
          onClick={() => onEdit(task)}
          aria-label={`Editar tarefa ${task.title}`}
        >
          Editar
        </button>

        <button
          type="button"
          className="btn-danger"
          onClick={() => onDelete(task)}
          aria-label={`Excluir tarefa ${task.title}`}
        >
          Excluir
        </button>
      </div>
    </article>
  );
}

export default TaskCard;