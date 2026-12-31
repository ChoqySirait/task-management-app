"use client";

import { FormEvent, useState } from "react";
import { ApiError, ChatResponse, apiRequest } from "@/lib/api";

interface ChatMessage {
  id: number;
  role: "user" | "assistant";
  text: string;
}

interface ChatPanelProps {
  onUnauthorized: () => void;
}

export default function ChatPanel({ onUnauthorized }: ChatPanelProps) {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [input, setInput] = useState("");
  const [error, setError] = useState("");
  const [isSending, setIsSending] = useState(false);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const trimmed = input.trim();
    if (!trimmed || isSending) {
      return;
    }

    setError("");
    const userMessage: ChatMessage = {
      id: Date.now(),
      role: "user",
      text: trimmed,
    };
    setMessages((prev) => [...prev, userMessage]);
    setInput("");
    setIsSending(true);

    try {
      const result = await apiRequest<ChatResponse>("/chat", {
        method: "POST",
        body: JSON.stringify({ message: trimmed }),
      });
      setMessages((prev) => [
        ...prev,
        {
          id: Date.now() + 1,
          role: "assistant",
          text: result.reply,
        },
      ]);
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        onUnauthorized();
        return;
      }
      setError(
        err instanceof ApiError
          ? err.message
          : "Gagal mengirim pesan ke chatbot"
      );
    } finally {
      setIsSending(false);
    }
  }

  return (
    <section className="rounded-lg border border-slate-200 bg-white p-4 sm:p-5">
      <h2 className="text-base font-semibold text-slate-900">Asisten Task</h2>
      <p className="mt-1 text-xs text-slate-600">
        Tanyakan informasi seputar data task, misalnya task yang belum selesai,
        jumlah task selesai, deadline hari ini, atau assignee suatu task.
      </p>

      <div className="mt-3 max-h-64 space-y-2 overflow-y-auto rounded-md border border-slate-200 bg-slate-50 p-3">
        {messages.length === 0 ? (
          <p className="text-sm text-slate-500">
            Belum ada percakapan. Tulis pertanyaan di bawah ini.
          </p>
        ) : (
          messages.map((msg) => (
            <div
              key={msg.id}
              className={
                msg.role === "user"
                  ? "ml-6 rounded-md bg-blue-600 px-3 py-2 text-sm text-white"
                  : "mr-6 rounded-md border border-slate-200 bg-white px-3 py-2 text-sm text-slate-800"
              }
            >
              <p className="whitespace-pre-line break-words">{msg.text}</p>
            </div>
          ))
        )}
        {isSending && (
          <p className="text-xs text-slate-500">Sedang memproses jawaban...</p>
        )}
      </div>

      {error && (
        <div
          role="alert"
          className="mt-3 rounded-md border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
        >
          {error}
        </div>
      )}

      <form
        onSubmit={handleSubmit}
        className="mt-3 flex flex-col gap-2 sm:flex-row"
      >
        <label htmlFor="chat-input" className="sr-only">
          Pertanyaan untuk asisten task
        </label>
        <input
          id="chat-input"
          type="text"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          placeholder="Contoh: Tampilkan semua task yang belum selesai"
          disabled={isSending}
          className="flex-1 rounded-md border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:outline-none disabled:bg-slate-100"
        />
        <button
          type="submit"
          disabled={isSending || !input.trim()}
          className="rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-60"
        >
          {isSending ? "Mengirim..." : "Kirim"}
        </button>
      </form>
    </section>
  );
}
