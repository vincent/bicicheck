// Tiny history-API router.
export const route = $state({ path: location.pathname, search: location.search })

function sync() {
  route.path = location.pathname
  route.search = location.search
}

addEventListener('popstate', sync)

export function navigate(url) {
  const u = new URL(url, location.origin)
  if (u.pathname + u.search === location.pathname + location.search) return
  history.pushState({}, '', u.pathname + u.search)
  sync()
}
