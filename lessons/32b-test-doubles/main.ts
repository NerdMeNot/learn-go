import { test, mock } from "node:test";
import assert from "node:assert/strict";

interface Mailer {
  send(to: string, subject: string): void;
}

function welcome(mailer: Mailer, users: string[]): void {
  for (const u of users) mailer.send(u, "Welcome!");
}

test("welcome", () => {
  const send = mock.fn((_to: string, _subject: string) => {}); // records each call
  welcome({ send }, ["ana@example.com", "bo@example.com"]);
  assert.deepEqual(send.mock.calls.map((c) => c.arguments[0]), ["ana@example.com", "bo@example.com"]);
});

test("stops at failure", () => {
  const send = mock.fn((_to: string, _subject: string) => {
    throw new Error("smtp: 421 try again later");
  });
  assert.throws(() => welcome({ send }, ["ana@example.com", "bo@example.com"]));
  assert.equal(send.mock.callCount(), 1);
});
