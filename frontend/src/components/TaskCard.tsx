import type { Task, TaskStatus } from '../types/task';

interface TaskCardProps {
  task: Task;
  currentStatus: TaskStatus;
  onEdit: (task: Task) => void;
  onDelete: (task: Task) => void;
  onMove: (task: Task, newStatus: TaskStatus) => void;
}

const STATUS_LABELS: Record<TaskStatus, string> = {
  todo: 'A Fazer',
  in_progress: 'Em Progresso',
  done: 'Concluídas',
};

const STATUS_ORDER: TaskStatus[] = ['todo', 'in_progress', 'done'];

function TaskCard({ task, currentStatus, onEdit, onDelete, onMove }: TaskCardProps) {
  const otherStatuses = STATUS_ORDER.filter((s) => s !== currentStatus);

  return (
    <article className="task-card">
      <h3 className="task-card-title">{task.title}</h3>
      {task.description && <p className="task-card-description">{task.description}</p>}

      <div className="task-card-actions">
        <button type="button" onClick={() => onEdit(task)} aria-label={`Editar tarefa ${task.title}`}>
          Editar
        </button>

        {otherStatuses.map((status) => (
          <button
            key={status}
            type="button"
            onClick={() => onMove(task, status)}
            aria-label={`Mover ${task.title} para ${STATUS_LABELS[status]}`}
          >
            Mover para {STATUS_LABELS[status]}
          </button>
        ))}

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