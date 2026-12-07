// The connection of the page to the backend. The page opens a WebSocket to
// /ws of its own host and connects again 2 seconds after each close. While
// the WebSocket is not open, the page shows a notice. The page shows the
// backend time of each "time" message in Asia/Tokyo, and ignores every other
// message.

// OPEN is the readyState of an open WebSocket.
const OPEN = 1;

// maxDateMS is the largest distance in milliseconds from the Unix epoch that
// a Date can hold.
const maxDateMS = 8.64e15;

// retryDelay is the time in milliseconds from a close to the next connection.
const retryDelay = 2000;

const formatter = new Intl.DateTimeFormat("ja-JP", {
  timeZone: "Asia/Tokyo",
  hour: "2-digit",
  minute: "2-digit",
  second: "2-digit",
  hourCycle: "h23",
});

// formatBackendTime returns the backend time line ("backend 18:20:15") for
// the instant unixMS, in milliseconds since the Unix epoch, in Asia/Tokyo.
export function formatBackendTime(unixMS) {
  const parts = {};
  for (const part of formatter.formatToParts(new Date(unixMS))) {
    parts[part.type] = part.value;
  }
  const hour = parts.hour.padStart(2, "0");
  const minute = parts.minute.padStart(2, "0");
  const second = parts.second.padStart(2, "0");
  return `backend ${hour}:${minute}:${second}`;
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

// noticeVisible reports whether the page shows the notice for the readyState
// of its WebSocket. readyState is undefined before the page creates one.
export function noticeVisible(readyState) {
  return readyState !== OPEN;
}

// connect opens a WebSocket to /ws of the host of the page, and shows its
// state and its messages on the page.
function connect() {
  const notice = document.getElementById("connection-notice");
  const backend = document.getElementById("backend-time");
  const scheme = location.protocol === "https:" ? "wss:" : "ws:";
  const socket = new WebSocket(`${scheme}//${location.host}/ws`);
  const show = () => {
    notice.hidden = !noticeVisible(socket.readyState);
  };
  show();
  socket.addEventListener("open", show);
  socket.addEventListener("message", (event) => {
    backend.textContent = nextBackendLine(backend.textContent, event.data);
  });
  // A failed connection fires error and then close, so close alone retries.
  socket.addEventListener("close", () => {
    show();
    setTimeout(connect, retryDelay);
  });
}

// Connect only in a browser, so that a test can import the functions.
if (typeof document !== "undefined") {
  connect();
}
