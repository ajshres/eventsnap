import { describe, expect, it, vi } from "vitest";
import { createOidcSession } from "./session";

type FakeUser = { id_token: string; expired: boolean };

function fakeUserManager(initial: FakeUser | null = null) {
  let user = initial;
  const loaded = new Set<(u: FakeUser) => void>();
  const unloaded = new Set<() => void>();
  return {
    signinRedirect: vi.fn(async () => {}),
    signinRedirectCallback: vi.fn(async () => user as FakeUser),
    getUser: vi.fn(async () => user),
    removeUser: vi.fn(async () => {
      user = null;
      unloaded.forEach((fn) => fn());
    }),
    signoutRedirect: vi.fn(async () => {}),
    events: {
      addUserLoaded: (fn: (u: FakeUser) => void) => void loaded.add(fn),
      addUserUnloaded: (fn: () => void) => void unloaded.add(fn),
    },
    load(u: FakeUser) {
      user = u;
      loaded.forEach((fn) => fn(u));
    },
  };
}

describe("OIDC session", () => {
  it("returns the ID token of a loaded user and notifies subscribers", () => {
    const um = fakeUserManager();
    const session = createOidcSession(um as never);
    const listener = vi.fn();
    session.subscribe(listener);
    expect(session.getToken()).toBeNull();
    um.load({ id_token: "idt-1", expired: false });
    expect(session.getToken()).toBe("idt-1");
    expect(listener).toHaveBeenCalled();
  });

  it("has no token when the user's token is expired", () => {
    const um = fakeUserManager();
    const session = createOidcSession(um as never);
    um.load({ id_token: "idt-old", expired: true });
    expect(session.getToken()).toBeNull();
  });

  it.each([
    ["google", "Google"],
    ["facebook", "Facebook"],
    ["microsoft", "Outlook"],
  ] as const)("signInWith(%s) starts the redirect with identity_provider %s", async (id, idp) => {
    const um = fakeUserManager();
    const session = createOidcSession(um as never);
    await session.signInWith(id);
    expect(um.signinRedirect).toHaveBeenCalledWith(
      expect.objectContaining({ extraQueryParams: { identity_provider: idp } }),
    );
  });

  it("signOut removes the user, logs out at the provider and leaves no token", async () => {
    const um = fakeUserManager({ id_token: "idt-1", expired: false });
    const session = createOidcSession(um as never);
    um.load({ id_token: "idt-1", expired: false });
    await session.signOut();
    expect(um.removeUser).toHaveBeenCalled();
    expect(um.signoutRedirect).toHaveBeenCalled();
    expect(session.getToken()).toBeNull();
  });

  it("restores a stored, unexpired user at startup and notifies subscribers", async () => {
    const um = fakeUserManager({ id_token: "idt-stored", expired: false });
    const session = createOidcSession(um as never);
    const listener = vi.fn();
    session.subscribe(listener);
    await vi.waitFor(() => expect(session.getToken()).toBe("idt-stored"));
    expect(listener).toHaveBeenCalled();
  });

  it("silent renew: a newly loaded user replaces the token and notifies", () => {
    const um = fakeUserManager();
    const session = createOidcSession(um as never);
    um.load({ id_token: "idt-1", expired: false });
    const listener = vi.fn();
    session.subscribe(listener);
    um.load({ id_token: "idt-2", expired: false });
    expect(session.getToken()).toBe("idt-2");
    expect(listener).toHaveBeenCalled();
  });

  it("an unloaded user leaves no token and notifies", async () => {
    const um = fakeUserManager();
    const session = createOidcSession(um as never);
    um.load({ id_token: "idt-1", expired: false });
    const listener = vi.fn();
    session.subscribe(listener);
    await um.removeUser();
    expect(session.getToken()).toBeNull();
    expect(listener).toHaveBeenCalled();
  });
});
