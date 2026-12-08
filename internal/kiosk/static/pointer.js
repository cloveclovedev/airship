// The pointer of the page. The page starts with the pointer hidden, because
// the template puts hiddenClass on <html>. A pointermove event shows the
// pointer at once. After idleDelay with no pointermove, the page hides the
// pointer again. The screen draws the pointer also with no pointing device,
// so the page must hide it.

// hiddenClass is the class of <html> that hides the pointer. clock.css gives
// every element of this class cursor: none.
export const hiddenClass = "pointer-hidden";

// idleDelay is the time in milliseconds from the last pointermove to the
// moment that the page hides the pointer.
const idleDelay = 3000;

// hidePointerWhenIdle removes hiddenClass from root on each pointermove event
// of target, and adds it again idleDelay after the last pointermove. A test
// passes fakes for root and target.
export function hidePointerWhenIdle(root, target) {
  let idle;
  target.addEventListener("pointermove", () => {
    root.classList.remove(hiddenClass);
    clearTimeout(idle);
    idle = setTimeout(() => root.classList.add(hiddenClass), idleDelay);
  });
}

// Start only in a browser, so that a test can import the function.
if (typeof document !== "undefined") {
  hidePointerWhenIdle(document.documentElement, document);
}
