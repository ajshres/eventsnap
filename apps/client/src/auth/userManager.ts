import { UserManager, WebStorageStateStore } from "oidc-client-ts";

export function createUserManager() {
  return new UserManager({
    authority: import.meta.env.VITE_OIDC_AUTHORITY,
    client_id: import.meta.env.VITE_OIDC_CLIENT_ID,
    redirect_uri: `${globalThis.location.origin}/auth/callback`,
    post_logout_redirect_uri: `${globalThis.location.origin}/sign-in`,
    response_type: "code",
    scope: "openid email profile",
    userStore: new WebStorageStateStore({ store: globalThis.localStorage }),
    automaticSilentRenew: true,
  });
}
