// Tests of the handling of a message, of the rule of the notice, and of the connection. Run them with all the kiosk tests:
//   scripts/test-kiosk.sh
// or alone with:
//   node --test internal/kiosk/test/connection.test.mjs
// The result is the same for every TZ, for example TZ=America/New_York.
import assert from "node:assert/strict";
import test from "node:test";

import { connect, formatBackendTime, nextBackendLine, noticeVisible } from "../static/connection.js";

test("formatBackendTime shows the instant in Asia/Tokyo", () => {
  assert.equal(formatBackendTime(Date.parse("2026-12-07T09:20:15Z")), "backend 18:20:15");
  assert.equal(formatBackendTime(Date.parse("2026-12-07T15:00:00Z")), "backend 00:00:00");
  assert.equal(formatBackendTime(Date.parse("2026-12-07T00:05:05Z")), "backend 09:05:05");
  assert.equal(formatBackendTime(8.64e15), "backend 09:00:00");
});

test("a time message sets the backend time line", () => {
  const data = JSON.stringify({ type: "time", unix_ms: Date.parse("2026-12-07T09:20:15Z") });
  assert.equal(nextBackendLine("", data), "backend 18:20:15");
  assert.equal(nextBackendLine("backend 18:20:14", data), "backend 18:20:15");
});

const ignored = [
  { name: "an unknown type", data: JSON.stringify({ type: "hello", alive_interval_ms: 30000 }) },
  { name: "malformed JSON", data: "{not json" },
  { name: "JSON null", data: "null" },
  { name: "a JSON number", data: "42" },
  { name: "a time message with no unix_ms", data: JSON.stringify({ type: "time" }) },
  { name: "a time message with a string unix_ms", data: JSON.stringify({ type: "time", unix_ms: "1" }) },
  { name: "a time message with a fractional unix_ms", data: JSON.stringify({ type: "time", unix_ms: 1.5 }) },
  { name: "a time message with a unix_ms after the range of Date", data: JSON.stringify({ type: "time", unix_ms: 9e15 }) },
  { name: "a time message with a unix_ms before the range of Date", data: JSON.stringify({ type: "time", unix_ms: -9e15 }) },
  { name: "a binary message as a Blob", data: new Blob(['{"type":"time","unix_ms":0}']) },
  { name: "a binary message as an ArrayBuffer", data: new TextEncoder().encode('{"type":"time","unix_ms":0}').buffer },
];

for (const c of ignored) {
  test(`${c.name} keeps the backend time line`, () => {
    assert.equal(nextBackendLine("backend 18:20:15", c.data), "backend 18:20:15");
    assert.equal(nextBackendLine("", c.data), "");
  });
}

const states = [
  { name: "no WebSocket yet", readyState: undefined, visible: true },
  { name: "CONNECTING", readyState: 0, visible: true },
  { name: "OPEN", readyState: 1, visible: false },
  { name: "CLOSING", readyState: 2, visible: true },
  { name: "CLOSED", readyState: 3, visible: true },
];

// The ages in milliseconds since the last message. The notice of an open
// WebSocket appears at 5000.
const ages = [0, 4999, 5000, 60000];

for (const s of states) {
  for (const age of ages) {
    const visible = s.visible || age >= 5000;
    test(`the notice is ${visible ? "visible" : "hidden"} in the state ${s.name} ${age} ms after the last message`, () => {
      assert.equal(noticeVisible(s.readyState, age), visible);
    });
  }
}

// FakeSocket stands in for the WebSocket class. Each instance records itself
// in sockets, and a test fires its events.
class FakeSocket {
  constructor(url) {
    this.url = url;
    this.readyState = 0;
    this.listeners = {};
    sockets.push(this);
  }

  addEventListener(type, listener) {
    (this.listeners[type] ??= []).push(listener);
  }

  fire(type, event = {}) {
    for (const listener of this.listeners[type] ?? []) {
      listener(event);
    }
  }

  open() {
    this.readyState = 1;
    this.fire("open");
  }

  message(data) {
    this.fire("message", { data });
  }

  close() {
    this.readyState = 3;
    this.fire("close");
  }
}

let sockets = [];

// fakeEnv returns the environment of connect with fake elements, the fake
// WebSocket class, and Date.now as the clock, which the fake timers move.
function fakeEnv() {
  sockets = [];
  return {
    url: "ws://127.0.0.1:18093/ws",
    notice: { hidden: false },
    backend: { textContent: "" },
    WebSocket: FakeSocket,
    now: () => Date.now(),
  };
}

const timeMessage = JSON.stringify({ type: "time", unix_ms: Date.parse("2026-12-07T09:20:15Z") });

test("silence on an open WebSocket shows the notice, and the next message hides it", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "setInterval", "Date"], now: 0 });
  const env = fakeEnv();
  connect(env);
  assert.equal(sockets.length, 1);
  assert.equal(sockets[0].url, "ws://127.0.0.1:18093/ws");
  assert.equal(env.notice.hidden, false);

  sockets[0].open();
  assert.equal(env.notice.hidden, true);
  sockets[0].message(timeMessage);
  assert.equal(env.backend.textContent, "backend 18:20:15");

  t.mock.timers.tick(4999);
  assert.equal(env.notice.hidden, true);
  t.mock.timers.tick(1);
  assert.equal(env.notice.hidden, false);
  t.mock.timers.tick(60000);
  assert.equal(env.notice.hidden, false);

  sockets[0].message(JSON.stringify({ type: "hello", alive_interval_ms: 30000 }));
  assert.equal(env.notice.hidden, true);
  assert.equal(env.backend.textContent, "backend 18:20:15");
  assert.equal(sockets.length, 1);
});

test("silence from the open shows the notice", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "setInterval", "Date"], now: 0 });
  const env = fakeEnv();
  connect(env);
  t.mock.timers.tick(3000);
  sockets[0].open();
  assert.equal(env.notice.hidden, true);
  t.mock.timers.tick(4000);
  assert.equal(env.notice.hidden, true);
  t.mock.timers.tick(1000);
  assert.equal(env.notice.hidden, false);
  assert.equal(sockets.length, 1);
});

test("a close shows the notice and connects again 2 seconds later", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "setInterval", "Date"], now: 0 });
  const env = fakeEnv();
  connect(env);
  sockets[0].open();
  // The close at 500 ms puts the checks of the old WebSocket (1000, 2000,
  // 3000 ms) between the checks of the new one (3500, 4500 ms).
  t.mock.timers.tick(500);
  sockets[0].close();
  assert.equal(env.notice.hidden, false);
  t.mock.timers.tick(1999);
  assert.equal(sockets.length, 1);
  t.mock.timers.tick(1);
  assert.equal(sockets.length, 2);
  sockets[1].open();
  assert.equal(env.notice.hidden, true);
  // A check of the closed WebSocket would show the notice again at 3000 ms.
  t.mock.timers.tick(500);
  assert.equal(env.notice.hidden, true);
  t.mock.timers.tick(1000);
  assert.equal(env.notice.hidden, true);
});
