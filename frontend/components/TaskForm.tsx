"use client";

import { FormEvent, useState } from "react";
import { ApiError, Task, TaskPayload, TaskStatus, User } from "@/lib/api";

interface TaskFormProps {
  users: User[];
  initialTask: Task | null;
  onSubmit: (payload: TaskPayload) => Promise<void>;
  onCancel: () => void;
}

export default function TaskForm({
  users,
  initialTask,
  onSubmit,
  onCancel,
}: TaskFormProps) {
  const [title, setTitle] = useState(initialTask?.title ?? "");
  const [description, setDescription] = useState(initialTask?.description ?? "");
  const [status, setStatus] = useState<TaskStatus>(
    initialTask?.status ?? "todo"
  );
  const [deadline, setDeadline] = useState(initialTask?.deadline ?? "");
  const [assigneeId, setAssigneeId] = useState<string>(
    initialTask
      ? String(initialTask.assignee_id)
      : users.length > 0
        ? String(users[0].id)
        : ""
  );
  const [error, setError] = useState("");
  const [isSubmitting, setIsSubmitting] = useState(false);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");

    const trimmedTitle = title.trim();
    if (!trimmedTitle) {
      setError("Judul task wajib diisi");
      return;
    }
    if (trimmedTitle.length > 150) {
      setError("Judul task maksimal 150 karakter");
      return;
    }
    if (!deadline) {
      setError("Deadline wajib diisi");
      return;
    }
    const parsedAssigneeId = Number(assigneeId);
    if (!parsedAssigneeId) {
      setError("Assignee wajib dipilih");
      return;
    }

    setIsSubmitting(true);
    try {
      const trimmedDescription = description.trim();
      await onSubmit({
        title: trimmedTitle,
        description: trimmedDescription === "" ? null : trimmedDescription,
        status,
        deadline,
        assignee_id: parsedAssigneeId,
      });
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else {
        setError("Gagal menyimpan task");
      }
    } finally {
      setIsSubmitting(false);
    }
  }

  return (
    <section className="rounded-lg border border-slate-200 bg-white p-4 sm:p-5">
      <div className="flex items-center justify-between gap-2">
        <h2 className="text-base font-semibold text-slate-900">
          {initialTask ? "Edit Task" : "Tambah Task"}
        </h2>
        <button
          type="button"
          onClick={onCancel}
          disabled={isSubmitting}
          className="text-sm text-slate-600 hover:text-slate-900 disabled:opacity-50"
        >
          Batal
        </button>
      </div>

      {error && (
        <div
          role="alert"
          className="mt-3 rounded-md border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
        >
          {error}
        </div>
      )}

      <form onSubmit={handleSubmit} className="mt-4 space-y-4">
        <div>
          <label
            htmlFor="task-title"
            className="block text-sm font-medium text-slate-700"
          >
            Judul
          </label>
          <input
            id="task-title"
            type="text"
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            maxLength={150}
            required
            disabled={isSubmitting}
            placeholder="Contoh: Membuat halaman login"
            className="mt-1 block w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:outline-none disabled:bg-slate-100"
          />
        </div>

        <div>
          <label
            htmlFor="task-description"
            className="block text-sm font-medium text-slate-700"
          >
            Deskripsi (opsional)
          </label>
          <textarea
            id="task-description"
            rows={3}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            disabled={isSubmitting}
            placeholder="Tulis rincian task..."
            className="mt-1 block w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:outline-none disabled:bg-slate-100"
          />
        </div>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <div>
            <label
              htmlFor="task-status"
              className="block text-sm font-medium text-slate-700"
            >
              Status
            </label>
            <select
              id="task-status"
              value={status}
              onChange={(e) => setStatus(e.target.value as TaskStatus)}
              disabled={isSubmitting}
              className="mt-1 block w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:outline-none disabled:bg-slate-100"
            >
              <option value="todo">Todo</option>
              <option value="in_progress">In Progress</option>
              <option value="done">Done</option>
            </select>
          </div>

          <div>
            <label
              htmlFor="task-deadline"
              className="block text-sm font-medium text-slate-700"
            >
              Deadline
            </label>
            <input
              id="task-deadline"
              type="date"
              value={deadline}
              onChange={(e) => setDeadline(e.target.value)}
              required
              disabled={isSubmitting}
              className="mt-1 block w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:outline-none disabled:bg-slate-100"
            />
          </div>

          <div>
            <label
              htmlFor="task-assignee"
              className="block text-sm font-medium text-slate-700"
            >
              Assignee
            </label>
            <select
              id="task-assignee"
              value={assigneeId}
              onChange={(e) => setAssigneeId(e.target.value)}
              required
              disabled={isSubmitting || users.length === 0}
              className="mt-1 block w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:outline-none disabled:bg-slate-100"
            >
              {users.length === 0 && (
                <option value="">Daftar user kosong</option>
              )}
              {users.map((user) => (
                <option key={user.id} value={user.id}>
                  {user.name}
                </option>
              ))}
            </select>
          </div>
        </div>

        <div className="flex flex-wrap justify-end gap-2 pt-1">
          <button
            type="button"
            onClick={onCancel}
            disabled={isSubmitting}
            className="rounded-md border border-slate-300 bg-white px-4 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-60"
          >
            Batal
          </button>
          <button
            type="submit"
            disabled={isSubmitting || users.length === 0}
            className="rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-60"
          >
            {isSubmitting
              ? "Menyimpan..."
              : initialTask
                ? "Simpan Perubahan"
                : "Tambah Task"}
          </button>
        </div>
      </form>
    </section>
  );
}
