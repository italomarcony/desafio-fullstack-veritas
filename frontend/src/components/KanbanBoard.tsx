import { useState } from 'react';
import { DragDropProvider } from '@dnd-kit/react';
import { useTasks } from '../hooks/useTasks';
import KanbanColumn from './KanbanColumn';
import Modal from './Modal';
import TaskForm from './TaskForm';
import Loading from './Loading';
import ErrorMessage from './ErrorMessage';
import type {
  Task,
  TaskStatus,
  CreateTaskInput,
  UpdateTaskInput,
} from '../types/task';

const COLUMNS: { status: TaskStatus; title: string }[] = [
  { status: 'todo', title: 'A Fazer' },
  { status: 'in_progress', title: 'Em Progresso' },
  { status: 'done', title: 'Concluídas' },
];

function KanbanBoard() {
  const {
    tasks,
    loading,
    error,
    createTask,
    updateTask,
    deleteTask,
    refresh,
  } = useTasks();

  const [isModalOpen, setIsModalOpen] = useState(false);
  const [editingTask, setEditingTask] = useState<Task | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  function handleOpenCreate() {
    setEditingTask(null);
    setIsModalOpen(true);
  }

  function handleOpenEdit(task: Task) {
    setEditingTask(task);
    setIsModalOpen(true);
  }

  function handleCloseModal() {
    setIsModalOpen(false);
    setEditingTask(null);
  }

  async function handleSubmit(
    data: CreateTaskInput | UpdateTaskInput,
  ) {
    setIsSubmitting(true);

    try {
      if (editingTask) {
        await updateTask(editingTask.id, data as UpdateTaskInput);
      } else {
        await createTask(data as CreateTaskInput);
      }

      handleCloseModal();
    } catch {
      // O erro já foi armazenado pelo hook useTasks.
      // O modal permanece aberto para nova tentativa.
    } finally {
      setIsSubmitting(false);
    }
  }

  async function handleDelete(task: Task) {
    const confirmed = window.confirm(
      `Excluir a tarefa "${task.title}"? Essa ação não pode ser desfeita.`,
    );

    if (!confirmed) {
      return;
    }

    try {
      await deleteTask(task.id);
    } catch {
      // O erro já foi armazenado pelo hook useTasks.
    }
  }

  async function handleMove(task: Task, newStatus: TaskStatus) {
    try {
      await updateTask(task.id, {
        title: task.title,
        description: task.description,
        status: newStatus,
      });
    } catch {
      // O erro já foi armazenado pelo hook useTasks.
    }
  }

  return (
    <DragDropProvider
      onDragEnd={(event) => {
        if (event.canceled) {
          return;
        }

        const sourceId = event.operation.source?.id;
        const targetId = event.operation.target?.id;

        if (!sourceId || !targetId) {
          return;
        }

        const task = tasks.find((item) => item.id === sourceId);

        if (!task || typeof targetId !== 'string') {
          return;
        }

        const targetStatus = targetId.replace('column-', '') as TaskStatus;

        const isValidStatus = COLUMNS.some(
          (column) => column.status === targetStatus,
        );

        if (!isValidStatus || task.status === targetStatus) {
          return;
        }

        void handleMove(task, targetStatus);
      }}
    >
      <div className="kanban-board">
        <header className="kanban-header">
          <h1>Mini Kanban de Tarefas</h1>

          <button
            type="button"
            className="btn btn-primary"
            onClick={handleOpenCreate}
          >
            Nova tarefa
          </button>
        </header>

        {error && <ErrorMessage message={error} onRetry={refresh} />}

        {loading ? (
          <Loading />
        ) : (
          <div className="kanban-columns">
            {COLUMNS.map((column) => (
              <KanbanColumn
                key={column.status}
                title={column.title}
                status={column.status}
                tasks={tasks.filter(
                  (task) => task.status === column.status,
                )}
                onEdit={handleOpenEdit}
                onDelete={handleDelete}
              />
            ))}
          </div>
        )}

        <Modal
          isOpen={isModalOpen}
          onClose={handleCloseModal}
          title={editingTask ? 'Editar tarefa' : 'Nova tarefa'}
        >
          <TaskForm
            initialTask={editingTask}
            onSubmit={handleSubmit}
            onCancel={handleCloseModal}
            isSubmitting={isSubmitting}
          />
        </Modal>
      </div>
    </DragDropProvider>
  );
}

export default KanbanBoard;