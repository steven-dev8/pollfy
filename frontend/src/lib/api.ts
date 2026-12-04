export interface Option {
  id: string;
  text?: string;
  starts_at?: string;
  ends_at?: string;
}
export interface Vote {
  id: number;
  option_id?: string;
  option_ids?: string[];
  name?: string;
}
export interface Poll {
  id: string;
  question: string;
  type: "text" | "schedule";
  timezone?: string;
  anonymous: boolean;
  allow_multiple: boolean;
  allow_multiple_choices?: boolean;
  expires_at: string | null;
  closed_at: string | null;
  created_at: string;
  options: Option[];
  status: "open" | "closed" | "expired";
  has_voted: boolean;
  editable: boolean;
  previous_vote?: Vote;
}
export interface Results {
  poll_id: string;
  status: Poll["status"];
  total: number;
  options: (Option & { count: number; names?: string[] })[];
}
export interface CreateInput {
  timezone?: string;
  question: string;
  type: Poll["type"];
  anonymous: boolean;
  allow_multiple: boolean;
  allow_multiple_choices?: boolean;
  expires_at: string | null;
  options: { text?: string; starts_at?: string; ends_at?: string }[];
}
export class APIError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
  ) {
    super(message);
  }
}
const apiOrigin = (import.meta.env.VITE_API_ORIGIN || "").replace(/\/$/, "");

async function request<T>(
  path: string,
  method = "GET",
  body?: unknown,
  token?: string,
): Promise<T> {
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 15000);
  try {
    const response = await fetch(`${apiOrigin}/api/polls${path}`, {
      method,
      credentials: "include",
      signal: controller.signal,
      headers: {
        ...(body ? { "Content-Type": "application/json" } : {}),
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      body: body ? JSON.stringify(body) : undefined,
    });
    if (response.status === 204) return undefined as T;
    const data = await response.json().catch(() => null);
    if (!response.ok)
      throw new APIError(
        response.status,
        data?.error?.code || "request_failed",
        data?.error?.message || "Não foi possível concluir. Tente novamente.",
      );
    if (!data) throw new Error("A API retornou uma resposta inesperada.");
    return data as T;
  } catch (error) {
    if (error instanceof APIError) throw error;
    throw new Error(
      "Não foi possível conectar. Confira sua conexão e tente novamente.",
    );
  } finally {
    clearTimeout(timeout);
  }
}
const path = (id: string) => `/${encodeURIComponent(id)}`;
export const api = {
  create: (body: CreateInput) =>
    request<{ id: string; admin_token: string }>("", "POST", body),
  poll: (id: string) => request<Poll>(path(id)),
  vote: (id: string, selection: string | string[], name?: string) =>
    request<Vote>(`${path(id)}/votes`, "POST", {
      ...(Array.isArray(selection)
        ? { option_ids: selection }
        : { option_id: selection }),
      ...(name !== undefined ? { name } : {}),
    }),
  results: (id: string, token?: string) =>
    request<Results>(`${path(id)}/results`, "GET", undefined, token),
  close: (id: string, token: string) =>
    request<void>(`${path(id)}/close`, "POST", undefined, token),
};
export function errorMessage(error: unknown): string {
  if (error instanceof APIError) {
    const messages: Record<string, string> = {
      poll_not_found: "Enquete não encontrada.",
      not_found: "Enquete não encontrada.",
      poll_closed: "Votação encerrada",
      results_hidden:
        "Os resultados ficam disponíveis após votar ou quando a votação terminar.",
      unauthorized:
        "Esse acesso de administração não é válido. Confira o link ou a chave.",
      invalid_request: "Confira os dados e tente novamente.",
      too_many_requests:
        "Muitas requisições. Aguarde antes de tentar novamente.",
      invalid_json: "Confira os dados e tente novamente.",
    };
    return (
      messages[error.code] ||
      (error.status === 400
        ? "Confira os dados e tente novamente."
        : "Não foi possível concluir. Tente novamente.")
    );
  }
  return "Não foi possível conectar. Confira sua conexão e tente novamente.";
}
export { dateLabel, optionLabel } from "./time";
export function adminToken(id: string) {
  try {
    return sessionStorage.getItem(`pollfy:admin:${id}`) || "";
  } catch {
    return "";
  }
}
export function saveAdminToken(id: string, token: string) {
  try {
    sessionStorage.setItem(`pollfy:admin:${id}`, token);
  } catch {
    /* The private link remains available in this view. */
  }
}
export const publicLink = (id: string) =>
  `${location.origin}/p/${encodeURIComponent(id)}`;
export const privateLink = (id: string, token: string) =>
  `${publicLink(id)}/admin#token=${encodeURIComponent(token)}`;
