import { baseURL } from "@/utils/constants";
import { StatusError } from "./utils";

/** Indica se ainda não existe nenhum utilizador (configuração inicial). */
export async function required(): Promise<boolean> {
  try {
    const res = await fetch(`${baseURL}/api/setup`);
    if (!res.ok) return false;
    const body = (await res.json()) as { required?: boolean };
    return body.required === true;
  } catch {
    return false;
  }
}

/** Cria o primeiro administrador e devolve o token de sessão. */
export async function createAdmin(
  code: string,
  username: string,
  password: string
): Promise<string> {
  const res = await fetch(`${baseURL}/api/setup`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ code, username, password }),
  });
  const body = await res.text();
  if (res.status !== 200) {
    throw new StatusError(
      body || `${res.status} ${res.statusText}`,
      res.status
    );
  }
  return body;
}
