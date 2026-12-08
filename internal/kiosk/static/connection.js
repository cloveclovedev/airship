// The connection of the page to the backend. The page opens a WebSocket to
// /ws of its own host and connects again 2 seconds after each close. While
// the WebSocket is not open, the page shows a notice. The page also shows the
// notice while the open WebSocket brings no message for 5 seconds, because
// the backend sends a "time" message every second. The page shows the
// backend time of each "time" message in Asia/Tokyo, with the name of the
// screen candidate. After a "hello" message,
// the page sends an "alive" message on that WebSocket at the interval that
// the "hello" message names, until the WebSocket closes. The page ignores
// every other message.

// OPEN is the readyState of an open WebSocket.
const OPEN = 1;

// maxDateMS is the largest distance in milliseconds from the Unix epoch that
// a Date can hold.
const maxDateMS = 8.64e15;

// retryDelay is the time in milliseconds from a close to the next connection.
const retryDelay = 2000;

// staleDelay is the time in milliseconds since the last message, or since the
// open, from which the page shows the notice on an open WebSocket.
const staleDelay = 5000;

// maxTimerDelay is the greatest delay in milliseconds of setInterval. A
// greater delay overflows, so the timer fires almost at once and again
// without a pause.
const maxTimerDelay = 2147483647;

// aliveMessage is the message that tells the backend that the page is alive.
const aliveMessage = JSON.stringify({ type: "alive" });

// candidateName is the name of this screen candidate at the end of the
// backend time line, so that the Maintainer can tell the two candidates
// apart on the display. It is a fixed text: the page does not detect the
// browser. Remove the name when the screen technology is decided.
const candidateName = "Chrome";

// checkInterval is the time in milliseconds between two checks of the time
// since the last message.
const checkInterval = 1000;

const formatter = new Intl.DateTimeFormat("ja-JP", {
  timeZone: "Asia/Tokyo",
  hour: "2-digit",
  minute: "2-digit",
  second: "2-digit",
  hourCycle: "h23",
});

// formatBackendTime returns the backend time line ("backend 18:20:15 Chrome")
// for the instant unixMS, in milliseconds since the Unix epoch, in
// Asia/Tokyo, with the name of the candidate.
export function formatBackendTime(unixMS) {
  const parts = {};
  for (const part of formatter.formatToParts(new Date(unixMS))) {
    parts[part.type] = part.value;
  }
  const hour = parts.hour.padStart(2, "0");
  const minute = parts.minute.padStart(2, "0");
  const second = parts.second.padStart(2, "0");
  return `backend ${hour}:${minute}:${second} ${candidateName}`;
}

// nextBackendLine returns the backend time line after the message data.
// A "time" message gives a new line. Any other message, a malformed message,
// or a binary message keeps the line as it is.
export function nextBackendLine(line, data) {
  if (typeof data !== "string") {
    return line;
  }
  let message;
  try {
    message = JSON.parse(data);
  } catch {
    return line;
  }
  if (message === null || typeof message !== "object" || message.type !== "time") {
    return line;
  }
  if (!Number.isSafeInteger(message.unix_ms) || Math.abs(message.unix_ms) > maxDateMS) {
    return line;
  }
  return formatBackendTime(message.unix_ms);
}

// aliveInterval returns the interval in milliseconds of the "alive" messages
// that the message data asks for. Only a "hello" message with a positive
// safe integer alive_interval_ms, up to the greatest delay of setInterval,
// gives an interval. Any other message gives undefined.
export function aliveInterval(data) {
  if (typeof data !== "string") {
    return undefined;
  }
  let message;
  try {
    message = JSON.parse(data);
  } catch {
    return undefined;
  }
  if (message === null || typeof message !== "object" || message.type !== "hello") {
    return undefined;
  }
  const interval = message.alive_interval_ms;
  if (!Number.isSafeInteger(interval) || interval <= 0 || interval > maxTimerDelay) {
    return undefined;
  }
  return interval;
}

// noticeVisible reports whether the page shows the notice for the readyState
// of its WebSocket and the time in milliseconds since the last message or
// since the open. readyState is undefined before the page creates one.
export function noticeVisible(readyState, msSinceLastMessage) {
  return readyState !== OPEN || msSinceLastMessage >= staleDelay;
}

// connect opens a WebSocket to env.url, and shows its state and its messages
// in env.notice and env.backend. env.WebSocket is the WebSocket class, and
// env.now returns the time in milliseconds of a monotonic clock. A test
// passes fakes for them.
export function connect(env) {
  const socket = new env.WebSocket(env.url);
  let lastMessage = env.now();
  const show = () => {
    env.notice.hidden = !noticeVisible(socket.readyState, env.now() - lastMessage);
  };
  show();
  const check = setInterval(show, checkInterval);
  // alive is the timer of the "alive" messages. It starts with a "hello"
  // message, and a later "hello" message replaces it.
  let alive;
  socket.addEventListener("open", () => {
    lastMessage = env.now();
    show();
  });
  socket.addEventListener("message", (event) => {
    lastMessage = env.now();
    env.backend.textContent = nextBackendLine(env.backend.textContent, event.data);
    const interval = aliveInterval(event.data);
    if (interval !== undefined) {
      clearInterval(alive);
      alive = setInterval(() => socket.send(aliveMessage), interval);
    }
    show();
  });
  // A failed connection fires error and then close, so close alone retries.
  socket.addEventListener("close", () => {
    clearInterval(check);
    clearInterval(alive);
    show();
    setTimeout(() => connect(env), retryDelay);
  });
}

// Connect only in a browser, so that a test can import the functions.
if (typeof document !== "undefined") {
  const scheme = location.protocol === "https:" ? "wss:" : "ws:";
  connect({
    url: `${scheme}//${location.host}/ws`,
    notice: document.getElementById("connection-notice"),
    backend: document.getElementById("backend-time"),
    WebSocket,
    now: () => performance.now(),
  });
}
