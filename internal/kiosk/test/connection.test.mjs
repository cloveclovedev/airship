// Tests of the handling of a message, of the rule of the notice, of the alive messages, and of the connection. Run them with all the kiosk tests:
//   scripts/test-kiosk.sh
// or alone with:
//   node --test internal/kiosk/test/connection.test.mjs
// The result is the same for every TZ, for example TZ=America/New_York.
import assert from "node:assert/strict";
import test from "node:test";

import { aliveInterval, connect, formatBackendTime, nextBackendLine, noticeVisible } from "../static/connection.js";

test("formatBackendTime shows the instant in Asia/Tokyo and the name of the candidate", () => {
  assert.equal(formatBackendTime(Date.parse("2026-12-07T09:20:15Z")), "backend 18:20:15 Chrome");
  assert.equal(formatBackendTime(Date.parse("2026-12-07T15:00:00Z")), "backend 00:00:00 Chrome");
  assert.equal(formatBackendTime(Date.parse("2026-12-07T00:05:05Z")), "backend 09:05:05 Chrome");
  assert.equal(formatBackendTime(8.64e15), "backend 09:00:00 Chrome");
});

test("a time message sets the backend time line", () => {
  const data = JSON.stringify({ type: "time", unix_ms: Date.parse("2026-12-07T09:20:15Z") });
  assert.equal(nextBackendLine("", data), "backend 18:20:15 Chrome");
  assert.equal(nextBackendLine("backend 18:20:14 Chrome", data), "backend 18:20:15 Chrome");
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
    assert.equal(nextBackendLine("backend 18:20:15 Chrome", c.data), "backend 18:20:15 Chrome");
    assert.equal(nextBackendLine("", c.data), "");
  });
}

test("a hello message gives its interval of alive messages", () => {
  assert.equal(aliveInterval(JSON.stringify({ type: "hello", alive_interval_ms: 10000 })), 10000);
  assert.equal(aliveInterval(JSON.stringify({ type: "hello", alive_interval_ms: 1 })), 1);
  assert.equal(aliveInterval(JSON.stringify({ type: "hello", alive_interval_ms: 2147483647 })), 2147483647);
});

const noInterval = [
  { name: "a hello message with no alive_interval_ms", data: JSON.stringify({ type: "hello" }) },
  { name: "a hello message with a zero alive_interval_ms", data: JSON.stringify({ type: "hello", alive_interval_ms: 0 }) },
  { name: "a hello message with a negative alive_interval_ms", data: JSON.stringify({ type: "hello", alive_interval_ms: -10000 }) },
  { name: "a hello message with a fractional alive_interval_ms", data: JSON.stringify({ type: "hello", alive_interval_ms: 1.5 }) },
  { name: "a hello message with a string alive_interval_ms", data: JSON.stringify({ type: "hello", alive_interval_ms: "10000" }) },
  { name: "a hello message with a null alive_interval_ms", data: JSON.stringify({ type: "hello", alive_interval_ms: null }) },
  { name: "a hello message with an alive_interval_ms above the greatest delay of setInterval", data: JSON.stringify({ type: "hello", alive_interval_ms: 2147483648 }) },
  { name: "a hello message with an alive_interval_ms above the safe integers", data: JSON.stringify({ type: "hello", alive_interval_ms: 2 ** 53 }) },
  { name: "a time message", data: JSON.stringify({ type: "time", unix_ms: 10000, alive_interval_ms: 10000 }) },
  { name: "malformed JSON", data: "{not json" },
  { name: "JSON null", data: "null" },
  { name: "a binary message", data: new TextEncoder().encode('{"type":"hello","alive_interval_ms":10000}').buffer },
];

for (const c of noInterval) {
  test(`${c.name} gives no interval of alive messages`, () => {
    assert.equal(aliveInterval(c.data), undefined);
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
    this.sent = [];
    sockets.push(this);
  }

  addEventListener(type, listener) {
    (this.listeners[type] ??= []).push(listener);
  }

  send(data) {
    this.sent.push(data);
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
  assert.equal(env.backend.textContent, "backend 18:20:15 Chrome");

  t.mock.timers.tick(4999);
  assert.equal(env.notice.hidden, true);
  t.mock.timers.tick(1);
  assert.equal(env.notice.hidden, false);
  t.mock.timers.tick(60000);
  assert.equal(env.notice.hidden, false);

  sockets[0].message(JSON.stringify({ type: "hello", alive_interval_ms: 30000 }));
  assert.equal(env.notice.hidden, true);
  assert.equal(env.backend.textContent, "backend 18:20:15 Chrome");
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

const aliveText = JSON.stringify({ type: "alive" });

test("after a hello message, the page sends one alive message at each interval until the close", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "setInterval", "Date"], now: 0 });
  const env = fakeEnv();
  connect(env);
  sockets[0].open();
  t.mock.timers.tick(250);
  sockets[0].message(JSON.stringify({ type: "hello", alive_interval_ms: 700 }));
  sockets[0].message(timeMessage);

  t.mock.timers.tick(699);
  assert.deepEqual(sockets[0].sent, []);
  t.mock.timers.tick(1);
  assert.deepEqual(sockets[0].sent, [aliveText]);
  t.mock.timers.tick(699);
  assert.deepEqual(sockets[0].sent, [aliveText]);
  t.mock.timers.tick(1);
  assert.deepEqual(sockets[0].sent, [aliveText, aliveText]);
  t.mock.timers.tick(700);
  assert.deepEqual(sockets[0].sent, [aliveText, aliveText, aliveText]);
  assert.equal(typeof sockets[0].sent[0], "string");

  sockets[0].close();
  t.mock.timers.tick(10000);
  assert.equal(sockets[0].sent.length, 3);
  // The new connection sends nothing before its own hello message.
  assert.equal(sockets.length, 2);
  sockets[1].open();
  t.mock.timers.tick(10000);
  assert.deepEqual(sockets[1].sent, []);
});

test("hello messages with no valid interval start no alive message", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "setInterval", "Date"], now: 0 });
  const env = fakeEnv();
  connect(env);
  sockets[0].open();
  sockets[0].message(JSON.stringify({ type: "hello", alive_interval_ms: 0 }));
  sockets[0].message(JSON.stringify({ type: "hello", alive_interval_ms: "700" }));
  for (let i = 0; i < 10; i++) {
    sockets[0].message(timeMessage);
    t.mock.timers.tick(1000);
  }
  assert.deepEqual(sockets[0].sent, []);
});

test("a second hello message replaces the interval, and a hello message with no interval keeps it", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "setInterval", "Date"], now: 0 });
  const env = fakeEnv();
  connect(env);
  sockets[0].open();
  sockets[0].message(JSON.stringify({ type: "hello", alive_interval_ms: 1000 }));
  t.mock.timers.tick(1500);
  assert.equal(sockets[0].sent.length, 1);

  sockets[0].message(JSON.stringify({ type: "hello", alive_interval_ms: 300 }));
  t.mock.timers.tick(299);
  assert.equal(sockets[0].sent.length, 1);
  t.mock.timers.tick(1);
  assert.equal(sockets[0].sent.length, 2);
  // The old interval would send at 2000 ms.
  t.mock.timers.tick(200);
  assert.equal(sockets[0].sent.length, 2);
  t.mock.timers.tick(100);
  assert.equal(sockets[0].sent.length, 3);

  sockets[0].message(JSON.stringify({ type: "hello", alive_interval_ms: -1 }));
  t.mock.timers.tick(300);
  assert.equal(sockets[0].sent.length, 4);
  assert.ok(sockets[0].sent.every((data) => data === aliveText));
});
