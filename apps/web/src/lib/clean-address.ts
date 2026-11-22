/**
 * Replaces the address in the address bar and in the router's own copy of it.
 * Next.js keeps that copy and writes it back on its next state change, so a
 * replaceState that Next does not see would let a token, a code or an error
 * return to the address bar.
 */
export function cleanAddress(path: string) {
  // At once, before any request is made. Passing the current state keeps the
  // router's data and is ignored by its patched replaceState.
  window.history.replaceState(window.history.state, "", path);
  // After the effects of this render: the patch is installed by then, and a
  // state without the router's mark makes it take over the new address.
  window.setTimeout(() => {
    const { pathname, search, hash } = window.location;
    if (`${pathname}${search}${hash}` !== path) return;
    window.history.replaceState(null, "", path);
  }, 0);
}
