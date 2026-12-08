// Tests of the handling of a message and of the rule of the notice. Run them with all the kiosk tests:
//   scripts/test-kiosk.sh
// or alone with:
//   node --test internal/kiosk/test/connection.test.mjs
// The result is the same for every TZ, for example TZ=America/New_York.
import assert from "node:assert/strict";
import test from "node:test";

import { formatBackendTime, nextBackendLine, noticeVisible } from "../static/connection.js";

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

for (const s of states) {
  test(`the notice is ${s.visible ? "visible" : "hidden"} in the state ${s.name}`, () => {
    assert.equal(noticeVisible(s.readyState), s.visible);
  });
}
