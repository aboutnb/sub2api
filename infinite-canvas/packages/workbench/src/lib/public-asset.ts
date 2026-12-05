/** Resolve bundled public assets against the application's deployment directory. */
export function publicAsset(path: string, base = import.meta.env?.BASE_URL ?? "/") {
    return `${base.replace(/\/$/, "")}/${path.replace(/^\/+/, "")}`;
}
