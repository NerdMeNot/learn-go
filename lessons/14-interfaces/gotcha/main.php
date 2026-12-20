<?php
final class AgeError extends Exception {}

function checkAge(int $age): ?AgeError
{
    if ($age < 0 || $age > 150) {
        return new AgeError("age $age is out of range");
    }
    return null;
}

function validate(string $name, int $age): ?Exception
{
    if ($name === "") {
        return new InvalidArgumentException("name is empty");
    }
    if ($age === 0) {
        return null; // the age is optional
    }
    return checkAge($age);
}

$err = validate("Ana", 30);
if ($err !== null) {
    echo "invalid: ", $err->getMessage(), "\n";
} else {
    echo "valid\n";
}
