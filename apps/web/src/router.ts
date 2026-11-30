export type RouteName =
  | "pages"
  | "page-history"
  | "members"
  | "settings"
  | "admin"
  | "setup"
  | "sign-in"
  | "authorize"
  | "invite"
  | "report";

export interface RouteMatch {
  name: RouteName;
  params: Record<string, string>;
  query: URLSearchParams;
}

export function matchRoute(pathname: string, search = ""): RouteMatch {
  const clean = pathname.replace(/\/+$/, "") || "/";
  const query = new URLSearchParams(search.startsWith("?") ? search.slice(1) : search);

  if (clean === "/setup") return { name: "setup", params: {}, query };
  if (clean === "/sign-in") return { name: "sign-in", params: {}, query };
  if (clean === "/authorize") return { name: "authorize", params: {}, query };
  if (clean === "/report") return { name: "report", params: {}, query };
  if (clean === "/members") return { name: "members", params: {}, query };

  const inviteMatch = clean.match(/^\/invite\/([^/]+)$/);
  if (inviteMatch) {
    return { name: "invite", params: { invitationId: decodeURIComponent(inviteMatch[1]) }, query };
  }

  const histMatch = clean.match(/^\/pages\/([^/]+)\/history$/);
  if (histMatch) {
    return { name: "page-history", params: { id: decodeURIComponent(histMatch[1]) }, query };
  }

  const settingsMatch = clean.match(/^\/settings(?:\/([^/]+))?$/);
  if (settingsMatch) {
    if (settingsMatch[1] === "storage") {
      return { name: "admin", params: { section: "storage" }, query };
    }
    return { name: "settings", params: { tab: settingsMatch[1] || "general" }, query };
  }

  const adminMatch = clean.match(/^\/admin(?:\/([^/]+))?$/);
  if (adminMatch) {
    return { name: "admin", params: { section: adminMatch[1] || "overview" }, query };
  }

  return { name: "pages", params: {}, query };
}

export function buildQuery(params: Record<string, string | number | boolean | undefined | null>): string {
  const sp = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === null || v === "") continue;
    sp.set(k, String(v));
  }
  const s = sp.toString();
  return s ? `?${s}` : "";
}

type RouteListener = () => void;
const listeners = new Set<RouteListener>();

export function onRouteChange(fn: RouteListener): () => void {
  listeners.add(fn);
  return () => listeners.delete(fn);
}

export function navigate(href: string, replace = false): void {
  if (replace) {
    window.history.replaceState(null, "", href);
  } else {
    window.history.pushState(null, "", href);
  }
  for (const fn of listeners) fn();
}

if (typeof window !== "undefined") {
  window.addEventListener("popstate", () => {
    for (const fn of listeners) fn();
  });
}
