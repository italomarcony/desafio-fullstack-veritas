import type { Task, CreateTaskInput, UpdateTaskInput, ApiErrorResponse } from '../types/task';

const API_BASE_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080';

async function handleResponse<T>(response: Response): Promise<T> {
  if (response.status === 204) {
    return undefined as T;
  }

  const data = await response.json().catch(() => null);

  if (!response.ok) {
    const errorData = data as ApiErrorResponse | null;
    throw new Error(errorData?.error ?? `Erro inesperado (HTTP ${response.status})`);
  }

  return data as T;
}

export async function getTasks(status?: string): Promise<Task[]> {
  const url = status
    ? `${API_BASE_URL}/tasks?status=${encodeURIComponent(status)}`
    : `${API_BASE_URL}/tasks`;
  const response = await fetch(url);
  return handleResponse<Task[]>(response);
}

export async function getTask(id: string): Promise<Task> {
  const response = await fetch(`${API_BASE_URL}/tasks/${id}`);
  return handleResponse<Task>(response);
}

export async function createTask(input: CreateTaskInput): Promise<Task> {
  const response = await fetch(`${API_BASE_URL}/tasks`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  });
  return handleResponse<Task>(response);
}

export async function updateTask(id: string, input: UpdateTaskInput): Promise<Task> {
  const response = await fetch(`${API_BASE_URL}/tasks/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  });
  return handleResponse<Task>(response);
}

export async function deleteTask(id: string): Promise<void> {
  const response = await fetch(`${API_BASE_URL}/tasks/${id}`, {
    method: 'DELETE',
  });
  return handleResponse<void>(response);
}