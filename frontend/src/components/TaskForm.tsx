import { useState, type FormEvent } from 'react';
import type { Task, TaskStatus, CreateTaskInput, UpdateTaskInput } from '../types/task';

interface TaskFormProps {
  initialTask: Task | null;
  onSubmit: (data: CreateTaskInput | UpdateTaskInput) => void | Promise<void>;
  onCancel: () => void;
  isSubmitting: boolean;
}

const STATUS_OPTIONS: { value: TaskStatus; label: string }[] = [
  { value: 'todo', label: 'A Fazer' },
  { value: 'in_progress', label: 'Em Progresso' },
  { value: 'done', label: 'Concluídas' },
];

function TaskForm({ initialTask, onSubmit, onCancel, isSubmitting }: TaskFormProps) {
  const [title, setTitle] = useState(initialTask?.title ?? '');
  const [description, setDescription] = useState(initialTask?.description ?? '');
  const [status, setStatus] = useState<TaskStatus>(initialTask?.status ?? 'todo');
  const [titleError, setTitleError] = useState<string | null>(null);

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    const trimmedTitle = title.trim();
    if (!trimmedTitle) {
      setTitleError('O título é obrigatório.');
      return;
    }
    setTitleError(null);

    onSubmit({
      title: trimmedTitle,
      description: description.trim(),
      status,
    });
  }

  return (
    <form onSubmit={handleSubmit} className="task-form">
      <div className="form-field">
        <label htmlFor="task-title">Título *</label>
        <input
          id="task-title"
          type="text"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          disabled={isSubmitting}
          autoFocus
        />
        {titleError && (
          <span className="field-error" role="alert">
            {titleError}
          </span>
        )}
      </div>

      <div className="form-field">
        <label htmlFor="task-description">Descrição</label>
        <textarea
          id="task-description"
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          disabled={isSubmitting}
          rows={3}
        />
      </div>

      <div className="form-field">
        <label htmlFor="task-status">Status</label>
        <select
          id="task-status"
          value={status}
          onChange={(e) => setStatus(e.target.value as TaskStatus)}
          disabled={isSubmitting}
        >
          {STATUS_OPTIONS.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
      </div>

      <div className="form-actions">
        <button type="button" onClick={onCancel} disabled={isSubmitting}>
          Cancelar
        </button>
        <button type="submit" className="btn btn-primary" disabled={isSubmitting}>
          {isSubmitting ? 'Salvando...' : 'Salvar'}
        </button>
      </div>
    </form>
  );
}

export default TaskForm;