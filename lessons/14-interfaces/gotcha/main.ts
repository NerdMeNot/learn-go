class AgeError extends Error {}

function checkAge(age: number): AgeError | null {
  if (age < 0 || age > 150) {
    return new AgeError(`age ${age} is out of range`);
  }
  return null;
}

function validate(name: string, age: number): Error | null {
  if (name === "") {
    return new Error("name is empty");
  }
  if (age === 0) {
    return null; // the age is optional
  }
  return checkAge(age);
}

const err = validate("Ana", 30);
if (err !== null) {
  console.log("invalid:", err.message);
} else {
  console.log("valid");
}
