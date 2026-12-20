const start = new Date(Date.UTC(2026, 10, 28, 15, 30, 0)); // months count from 0
const timeoutMs = 90 * 1000; // durations are plain numbers of milliseconds
console.log("timeout:", timeoutMs, "ms");

const end = new Date(start.getTime() + timeoutMs);
console.log("end:", end.toISOString().slice(0, 19).replace("T", " "));
console.log("RFC 3339:", end.toISOString());

const xmas = new Date("2026-12-25"); // a date-only string is read as UTC
console.log("until Christmas:", (xmas.getTime() - start.getTime()) / 3_600_000, "hours");
console.log("before?", start.getTime() < xmas.getTime());
