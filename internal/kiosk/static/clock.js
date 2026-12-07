// The clock of the page. It counts the time with the clock of the browser and
// shows it in Asia/Tokyo, whatever the time zone of the browser is.

const timeZone = "Asia/Tokyo";

const formatter = new Intl.DateTimeFormat("ja-JP", {
  timeZone,
  year: "numeric",
  month: "numeric",
  day: "numeric",
  weekday: "short",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});

// formatClock returns the time ("18:20") and the date ("2026年12月7日（月）")
// of the instant date in Asia/Tokyo.
export function formatClock(date) {
  const parts = {};
  for (const part of formatter.formatToParts(date)) {
    parts[part.type] = part.value;
  }
  const hour = parts.hour.padStart(2, "0");
  const minute = parts.minute.padStart(2, "0");
  return {
    time: `${hour}:${minute}`,
    date: `${parts.year}年${parts.month}月${parts.day}日（${parts.weekday}）`,
  };
}

// render shows the time of now on the page.
function render() {
  const { time, date } = formatClock(new Date());
  document.getElementById("clock-time").textContent = time;
  document.getElementById("clock-date").textContent = date;
}

// tick schedules itself for just after the next second starts, then renders
// the page. So the page renders once each second, and the minute changes on
// time. tick schedules first, so that a render that throws stops no clock.
function tick() {
  setTimeout(tick, 1000 - (Date.now() % 1000));
  render();
}

// Start the clock only in a browser, so that a test can import formatClock.
if (typeof document !== "undefined") {
  tick();
}
