"use client";

import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import ChatPanel from "@/components/ChatPanel";
import TaskForm from "@/components/TaskForm";
import {
  ApiError,
  Task,
  TaskPayload,
  TaskStatus,
  User,
  apiRequest,
  clearToken,
  getToken,
} from "@/lib/api";

export default function TasksPage() {
  const router = useRouter();
  const [tasks, setTasks] = useState<Task[]>([]);
  const [users, setUsers] = useState<User[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState("");
  const [actionError, setActionError] = useState("");

  const [isFormOpen, setIsFormOpen] = useState(false);
  const [editingTask, setEditingTask] = useState<Task | null>(null);
  const [updatingStatusId, setUpdatingStatusId] = useState<number | null>(null);
  const [deletingId, setDeletingId] = useState<number | null>(null);

  const redirectToLogin = useCallback(() => {
    clearToken();
    router.replace("/login");
  }, [router]);

  const loadData = useCallback(async () => {
    if (!getToken()) {
      redirectToLogin();
      return;
    }

    setIsLoading(true);
    setError("");
    try {
      const [taskList, userList] = await Promise.all([
        apiRequest<Task[]>("/tasks"),
        apiRequest<User[]>("/users"),
      ]);
      setTasks(taskList);
      setUsers(userList);
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        redirectToLogin();
        return;
      }
      setError(
        err instanceof ApiError ? err.message : "Gagal memuat data task"
      );
    } finally {
      setIsLoading(false);
    }
  }, [redirectToLogin]);

  useEffect(() => {
    if (!getToken()) {
      redirectToLogin();
      return;
    }

    let cancelled = false;
    async function fetchInitialData() {
      try {
        const [taskList, userList] = await Promise.all([
          apiRequest<Task[]>("/tasks"),
          apiRequest<User[]>("/users"),
        ]);
        if (!cancelled) {
          setTasks(taskList);
          setUsers(userList);
        }
      } catch (err) {
        if (cancelled) {
          return;
        }
        if (err instanceof ApiError && err.status === 401) {
          redirectToLogin();
          return;
        }
        setError(
          err instanceof ApiError ? err.message : "Gagal memuat data task"
        );
      } finally {
        if (!cancelled) {
          setIsLoading(false);
        }
      }
    }

    fetchInitialData();
    return () => {
      cancelled = true;
    };
  }, [redirectToLogin]);

  function handleOpenCreate() {
    setActionError("");
    setEditingTask(null);
    setIsFormOpen(true);
  }

  function handleOpenEdit(task: Task) {
    setActionError("");
    setEditingTask(task);
    setIsFormOpen(true);
  }

  function handleCloseForm() {
    setIsFormOpen(false);
    setEditingTask(null);
  }

  async function handleSaveTask(payload: TaskPayload) {
    try {
      if (editingTask) {
        await apiRequest<Task>(`/tasks/${editingTask.id}`, {
          method: "PUT",
          body: JSON.stringify(payload),
        });
      } else {
        await apiRequest<Task>("/tasks", {
          method: "POST",
          body: JSON.stringify(payload),
        });
      }
      handleCloseForm();
      await loadData();
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        redirectToLogin();
        return;
      }
      throw err;
    }
  }

  async function handleStatusChange(taskId: number, nextStatus: TaskStatus) {
    setActionError("");
    setUpdatingStatusId(taskId);
    try {
      const updated = await apiRequest<Task>(`/tasks/${taskId}/status`, {
        method: "PATCH",
        body: JSON.stringify({ status: nextStatus }),
      });
      setTasks((prev) =>
        prev.map((item) => (item.id === taskId ? updated : item))
      );
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        redirectToLogin();
        return;
      }
      setActionError(
        err instanceof ApiError ? err.message : "Gagal mengubah status task"
      );
    } finally {
      setUpdatingStatusId(null);
    }
  }

  async function handleDeleteTask(task: Task) {
    const confirmed = window.confirm(
      `Yakin ingin menghapus task "${task.title}"?`
    );
    if (!confirmed) {
      return;
    }

    setActionError("");
    setDeletingId(task.id);
    try {
      await apiRequest<void>(`/tasks/${task.id}`, {
        method: "DELETE",
      });
      setTasks((prev) => prev.filter((item) => item.id !== task.id));
      if (editingTask?.id === task.id) {
        handleCloseForm();
      }
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        redirectToLogin();
        return;
      }
      setActionError(
        err instanceof ApiError ? err.message : "Gagal menghapus task"
      );
    } finally {
      setDeletingId(null);
    }
  }

  return (
    <div className="min-h-screen bg-slate-50">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-4xl flex-wrap items-center justify-between gap-3 px-4 py-4">
          <h1 className="text-lg font-semibold text-slate-900">
            Task Management
          </h1>
          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={handleOpenCreate}
              className="rounded-md bg-blue-600 px-3 py-2 text-sm font-medium text-white hover:bg-blue-700"
            >
              + Tambah Task
            </button>
            <button
              type="button"
              onClick={redirectToLogin}
              className="rounded-md border border-slate-300 bg-white px-3 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50"
            >
              Keluar
            </button>
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-4xl space-y-5 px-4 py-6">
        {isFormOpen && (
          <TaskForm
            key={editingTask ? `edit-${editingTask.id}` : "create"}
            users={users}
            initialTask={editingTask}
            onSubmit={handleSaveTask}
            onCancel={handleCloseForm}
          />
        )}

        {actionError && (
          <div
            role="alert"
            className="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
          >
            {actionError}
          </div>
        )}

        {isLoading ? (
          <div className="rounded-lg border border-slate-200 bg-white p-6 text-center text-sm text-slate-600">
            Memuat daftar task...
          </div>
        ) : error ? (
          <div className="rounded-lg border border-red-200 bg-white p-6 text-center">
            <p className="text-sm text-red-700">{error}</p>
            <button
              type="button"
              onClick={loadData}
              className="mt-3 rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"
            >
              Coba Lagi
            </button>
          </div>
        ) : tasks.length === 0 ? (
          <div className="rounded-lg border border-slate-200 bg-white p-6 text-center">
            <p className="text-sm text-slate-600">
              Belum ada task. Klik tombol Tambah Task untuk membuat task baru.
            </p>
          </div>
        ) : (
          <ul className="space-y-3">
            {tasks.map((task) => (
              <li
                key={task.id}
                className="rounded-lg border border-slate-200 bg-white p-4"
              >
                <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
                  <div className="min-w-0 flex-1">
                    <h2 className="break-words text-base font-semibold text-slate-900">
                      {task.title}
                    </h2>
                    {task.description ? (
                      <p className="mt-1 whitespace-pre-line break-words text-sm text-slate-600">
                        {task.description}
                      </p>
                    ) : (
                      <p className="mt-1 text-sm text-slate-400">
                        Tidak ada deskripsi
                      </p>
                    )}
                    <div className="mt-3 flex flex-wrap gap-x-4 gap-y-1 text-xs text-slate-600">
                      <span>
                        <strong className="font-medium text-slate-700">
                          Assignee:
                        </strong>{" "}
                        {task.assignee.name}
                      </span>
                      <span>
                        <strong className="font-medium text-slate-700">
                          Deadline:
                        </strong>{" "}
                        {task.deadline}
                      </span>
                    </div>
                  </div>

                  <div className="flex flex-wrap items-center gap-2 sm:shrink-0">
                    <label className="sr-only" htmlFor={`status-${task.id}`}>
                      Status task
                    </label>
                    <select
                      id={`status-${task.id}`}
                      value={task.status}
                      onChange={(e) =>
                        handleStatusChange(
                          task.id,
                          e.target.value as TaskStatus
                        )
                      }
                      disabled={
                        updatingStatusId === task.id || deletingId === task.id
                      }
                      className="rounded-md border border-slate-300 bg-white px-2.5 py-1.5 text-sm text-slate-900 focus:border-blue-600 focus:outline-none disabled:bg-slate-100"
                    >
                      <option value="todo">Todo</option>
                      <option value="in_progress">In Progress</option>
                      <option value="done">Done</option>
                    </select>

                    <button
                      type="button"
                      onClick={() => handleOpenEdit(task)}
                      disabled={deletingId === task.id}
                      className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-60"
                    >
                      Edit
                    </button>

                    <button
                      type="button"
                      onClick={() => handleDeleteTask(task)}
                      disabled={deletingId === task.id}
                      className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium text-red-700 hover:bg-red-50 disabled:opacity-60"
                    >
                      {deletingId === task.id ? "Menghapus..." : "Hapus"}
                    </button>
                  </div>
                </div>
              </li>
            ))}
          </ul>
        )}

        <ChatPanel onUnauthorized={redirectToLogin} />
      </main>
    </div>
  );
}
