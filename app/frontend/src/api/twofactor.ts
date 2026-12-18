import { fetchJSON, fetchURL } from "./utils";

export interface TwoFactorStatus {
  enabled: boolean;
  recoveryLeft: number;
}

export interface TwoFactorSetup {
  secret: string;
  uri: string;
}

export interface TwoFactorEnabled {
  token: string;
  recoveryCodes: string[];
}

const post = (body: object): ApiOpts => ({
  method: "POST",
  body: JSON.stringify(body),
});

export function status() {
  return fetchJSON<TwoFactorStatus>("/api/2fa", {});
}

export function setup(currentPassword: string) {
  return fetchJSON<TwoFactorSetup>(
    "/api/2fa/setup",
    post({ current_password: currentPassword })
  );
}

export function enable(code: string) {
  return fetchJSON<TwoFactorEnabled>("/api/2fa/enable", post({ code }));
}

export async function disable(currentPassword: string, code: string) {
  await fetchURL(
    "/api/2fa/disable",
    post({ current_password: currentPassword, code })
  );
}
