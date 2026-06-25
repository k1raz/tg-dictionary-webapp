import type { AddWordDraft, ExamConfig, Exercise, ExerciseResult, LearnNewItem, Metrics, ReviewItem, ReviewQueueItem, SearchMode, SearchResult, TelegramUser, WordEntry } from "../types";

const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL ?? "").replace(/\/$/, "");

let telegramUser: TelegramUser | null = null;

export function setApiTelegramUser(user: TelegramUser | null | undefined) {
  telegramUser = user ?? null;
}

export async function listWords(): Promise<WordEntry[]> {
  return request<WordEntry[]>("/api/words");
}

export async function addWord(draft: AddWordDraft): Promise<WordEntry> {
  return request<WordEntry>("/api/words", {
    method: "POST",
    body: JSON.stringify({
      word: draft.word,
      translation: draft.translation,
      explanation: draft.explanation,
      example: draft.example,
      user_note: draft.note,
      level: draft.level,
      topic: draft.topic,
    }),
  });
}

export async function updateWord(wordId: string, patch: Partial<Pick<WordEntry, "translation" | "explanation" | "example" | "user_note" | "level" | "topic">>): Promise<WordEntry> {
  return request<WordEntry>(`/api/words/${wordId}`, {
    method: "PATCH",
    body: JSON.stringify(patch),
  });
}

export async function deleteWord(wordId: string): Promise<void> {
  await request<void>(`/api/words/${wordId}`, { method: "DELETE" });
}

export async function importWords(file: File, topic: string): Promise<{ imported: number; skipped: number; words: WordEntry[]; errors?: string[] }> {
  const formData = new FormData();
  formData.append("file", file);
  formData.append("topic", topic);
  return request<{ imported: number; skipped: number; words: WordEntry[]; errors?: string[] }>("/api/import/words", {
    method: "POST",
    body: formData,
  });
}

export async function searchWords(query: string, mode: SearchMode): Promise<SearchResult[]> {
  const params = new URLSearchParams({ q: query, mode, limit: "20" });
  return request<SearchResult[]>(`/api/search?${params.toString()}`);
}

export async function likeLexicalItem(itemId: string): Promise<{ word: WordEntry; already_exists: boolean }> {
  return request<{ word: WordEntry; already_exists: boolean }>(`/api/lexical/${itemId}/like`, {
    method: "POST",
    body: JSON.stringify({}),
  });
}

export async function generateLearnNewSession(config: ExamConfig): Promise<{ items: LearnNewItem[] }> {
  return request<{ items: LearnNewItem[] }>("/api/learn-new/generate", {
    method: "POST",
    body: JSON.stringify({
      count: config.questionsCount,
      difficulty: config.difficulty,
      topic: config.topic ?? "",
    }),
  });
}

export async function submitLearnNewAnswer(item: LearnNewItem, selectedTranslation: string, timedOut: boolean): Promise<{ is_correct: boolean; word: WordEntry; already_exists: boolean }> {
  return request<{ is_correct: boolean; word: WordEntry; already_exists: boolean }>("/api/learn-new/answer", {
    method: "POST",
    body: JSON.stringify({
      lexical_item_id: item.id,
      selected_translation: selectedTranslation,
      timed_out: timedOut,
    }),
  });
}

export async function generateExercise(config?: ExamConfig | null): Promise<Exercise> {
  return request<Exercise>("/api/exercises/generate", {
    method: "POST",
    body: JSON.stringify({
      mode: config?.mode ?? "mixed",
      difficulty: config?.difficulty ?? "",
      source: config?.source ?? "",
    }),
  });
}

export async function checkExercise(exercise: Exercise, answer: string): Promise<ExerciseResult> {
  return request<ExerciseResult>("/api/exercises/check", {
    method: "POST",
    body: JSON.stringify({
      exercise_id: exercise.id,
      type: exercise.type,
      answer,
      required_word: exercise.required_word,
      correct_answer: exercise.correct_answer ?? exercise.required_word,
    }),
  });
}

export async function completeExam(config: ExamConfig): Promise<void> {
  await request<void>("/api/exams/completed", {
    method: "POST",
    body: JSON.stringify({
      title: config.title,
      mode: config.mode,
      questions_count: config.questionsCount,
    }),
  });
}

export async function listDueReviews(): Promise<ReviewQueueItem[]> {
  return request<ReviewQueueItem[]>("/api/reviews/due?limit=50");
}

export async function getMetrics(): Promise<Metrics> {
  return request<Metrics>("/api/metrics");
}

export async function scheduleReview(wordId: string): Promise<ReviewItem> {
  return request<ReviewItem>(`/api/reviews/${wordId}/schedule`, {
    method: "POST",
    body: JSON.stringify({}),
  });
}

export async function scoreReview(reviewId: string, score: string): Promise<ReviewItem> {
  return request<ReviewItem>(`/api/reviews/${reviewId}/score`, {
    method: "POST",
    body: JSON.stringify({ score }),
  });
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers: Record<string, string> = {
    ...telegramHeaders(),
  };
  if (!(init.body instanceof FormData)) {
    headers["Content-Type"] = "application/json";
  }

  const response = await fetch(`${API_BASE_URL}${path}`, {
    ...init,
    headers: {
      ...headers,
      ...init.headers,
    },
  });

  if (response.status === 204) {
    return undefined as T;
  }

  const payload = await response.json().catch(() => null);
  if (!response.ok) {
    throw new Error(payload?.error ?? `API request failed: ${response.status}`);
  }
  return payload as T;
}

function telegramHeaders(): Record<string, string> {
  if (!telegramUser) {
    return {};
  }
  return {
    "X-Telegram-User-Id": String(telegramUser.id),
    "X-Telegram-Username": telegramUser.username ?? "",
    "X-Telegram-First-Name": telegramUser.first_name ?? "",
    "X-Telegram-Last-Name": telegramUser.last_name ?? "",
  };
}
