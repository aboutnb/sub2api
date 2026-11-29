/** Check account continuity locally; every request is still authenticated by the server. */
export function storedUserID(): number | null {
  try {
    const token = localStorage.getItem('auth_token')
    if (!token) return null
    const user = JSON.parse(localStorage.getItem('auth_user') || 'null')
    const claims = JSON.parse(atob(token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')))
    return Number.isSafeInteger(user?.id) && user.id > 0 && claims.user_id === user.id ? user.id : null
  } catch {
    return null
  }
}
