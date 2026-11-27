import i18n from "@/i18n";
import { ref } from "vue";

export interface OwnerScope {
  id: number;
  username: string;
  scope: string;
}

/** Normaliza um âmbito ("." / "" / "/a/") para a forma "/a" ou "/". */
export function normalizeScope(scope: string): string {
  const s = ("/" + (scope || "").replace(/^\.\/?/, "")).replace(/\/+/g, "/");
  return s.length > 1 ? s.replace(/\/$/, "") : "/";
}

function joinPath(base: string, p: string): string {
  return normalizeScope(base + "/" + p);
}

/**
 * Devolve o nome do proprietário de `path` (relativo ao âmbito de `me`):
 * o utilizador cujo âmbito (não raiz) contém o caminho, com o âmbito mais
 * longo a ganhar. Sem correspondência, o dono é o próprio utilizador ("Eu").
 */
export function ownerOf(
  path: string,
  me: { id: number; scope: string },
  users: OwnerScope[]
): string {
  const abs = joinPath(me.scope, path);
  let best: OwnerScope | null = null;
  let bestLen = -1;
  for (const u of users) {
    const scope = normalizeScope(u.scope);
    if (scope === "/") continue;
    if (abs === scope || abs.startsWith(scope + "/")) {
      if (scope.length > bestLen) {
        best = u;
        bestLen = scope.length;
      }
    }
  }
  if (!best || best.id === me.id) return i18n.global.t("nuvora.listing.me");
  return best.username;
}

/** Lista de utilizadores (só carregada para administradores). */
export const ownerScopes = ref<OwnerScope[]>([]);
let loading: Promise<void> | null = null;

export function loadOwnerScopes(
  fetcher: () => Promise<OwnerScope[]>
): Promise<void> {
  if (!loading) {
    loading = fetcher()
      .then((list) => {
        ownerScopes.value = list.map((u) => ({
          id: u.id,
          username: u.username,
          scope: u.scope,
        }));
      })
      .catch(() => {
        loading = null;
      });
  }
  return loading;
}

export function resetOwnerScopes() {
  ownerScopes.value = [];
  loading = null;
}
