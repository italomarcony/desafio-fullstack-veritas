import { useCallback, useEffect, useState } from 'react';
import type { Task, CreateTaskInput, UpdateTaskInput } from '../types/task';
import * as api from '../services/api';

function getErrorMessage(err: unknown): string {
  if (err instanceof TypeError) {
    return 'Não foi possível conectar ao servidor. Verifique se o backend está em execução.';
  }
  if (err instanceof Error) {
    return err.message;
  }
  return 'Erro inesperado. Tente novamente.';
}

export function useTasks() {
  const [tasks, setTasks] = useState<Task[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const refresh = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await api.getTasks();
      setTasks(data);
    } catch (err) {
      setError(getErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    refresh();
  }, [refresh]);

  const createTask = useCallback(async (input: CreateTaskInput) => {
    setError(null);
    try {
      const newTask = await api.createTask(input);
      setTasks((prev) => [...prev, newTask]);
      return newTask;
    } catch (err) {
      setError(getErrorMessage(err));
      throw err;
    }
  }, []);

  const updateTask = useCallback(async (id: string, input: UpdateTaskInput) => {
    setError(null);
    try {
      const updated = await api.updateTask(id, input);
      setTasks((prev) => prev.map((t) => (t.id === id ? updated : t)));
      return updated;
    } catch (err) {
      setError(getErrorMessage(err));
      throw err;
    }
  }, []);

  const deleteTask = useCallback(async (id: string) => {
    setError(null);
    try {
      await api.deleteTask(id);
      setTasks((prev) => prev.filter((t) => t.id !== id));
    } catch (err) {
      setError(getErrorMessage(err));
      throw err;
    }
  }, []);

  return { tasks, loading, error, refresh, createTask, updateTask, deleteTask };
}