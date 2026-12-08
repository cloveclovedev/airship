// Tests of the hiding of the idle pointer. Run them with all the kiosk tests:
//   scripts/test-kiosk.sh
// or alone with:
//   node --test internal/kiosk/test/pointer.test.mjs
import assert from "node:assert/strict";
import test from "node:test";

import { hiddenClass, hidePointerWhenIdle } from "../static/pointer.js";

// FakeTarget stands in for the document. A test fires its events.
class FakeTarget {
  constructor() {
    this.listeners = {};
  }

  addEventListener(type, listener) {
    (this.listeners[type] ??= []).push(listener);
  }

  fire(type) {
    for (const listener of this.listeners[type] ?? []) {
      listener({});
    }
  }
}

// fakeRoot returns a stand-in for <html> with the classes of the template.
function fakeRoot() {
  const classes = new Set([hiddenClass]);
  return {
    classList: {
      add: (name) => classes.add(name),
      remove: (name) => classes.delete(name),
      contains: (name) => classes.has(name),
    },
  };
}

test("the pointer is hidden at the start, and a pointermove shows it", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const root = fakeRoot();
  const target = new FakeTarget();
  hidePointerWhenIdle(root, target);
  assert.equal(root.classList.contains(hiddenClass), true);

  target.fire("pointermove");
  assert.equal(root.classList.contains(hiddenClass), false);
});

test("the pointer hides 3000 ms after the last pointermove", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const root = fakeRoot();
  const target = new FakeTarget();
  hidePointerWhenIdle(root, target);

  target.fire("pointermove");
  t.mock.timers.tick(2999);
  assert.equal(root.classList.contains(hiddenClass), false);
  t.mock.timers.tick(1);
  assert.equal(root.classList.contains(hiddenClass), true);

  // A pointermove during the wait starts the 3000 ms again.
  target.fire("pointermove");
  t.mock.timers.tick(2000);
  target.fire("pointermove");
  t.mock.timers.tick(2999);
  assert.equal(root.classList.contains(hiddenClass), false);
  t.mock.timers.tick(1);
  assert.equal(root.classList.contains(hiddenClass), true);

  // The pointer stays hidden with no pointermove.
  t.mock.timers.tick(60000);
  assert.equal(root.classList.contains(hiddenClass), true);
});
