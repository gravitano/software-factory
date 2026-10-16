// The public site ships zero client-side JavaScript: pages are server-rendered
// HTML, search is a GET form and pagination is plain links. Enable hydration
// per page (`export const csr = true` in its +page.ts) when a page needs
// interactivity, e.g. a cart.
export const csr = false
