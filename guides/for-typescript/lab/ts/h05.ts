// No error is null, and null is null.
class ValidationError extends Error {}

function validate(name: string): ValidationError | null {
  return name === "" ? new ValidationError("invalid name") : null;
}

const err: Error | null = validate("ana");
console.log("err === null:", err === null);
