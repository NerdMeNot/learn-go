const greeting = "hello";
const maxRetries = 3;

enum Weekday {
  Sunday, // numbered from 0, like iota
  Monday,
  Tuesday,
}

const KB = 1 << 10;
const MB = 1 << 20;
const GB = 1 << 30;

console.log(greeting, "- retries:", maxRetries);
console.log("Sunday:", Weekday.Sunday, "Tuesday:", Weekday.Tuesday);
console.log("KB:", KB, "MB:", MB, "GB:", GB);
