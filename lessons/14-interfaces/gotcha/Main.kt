class AgeError(message: String) : Exception(message)

fun checkAge(age: Int): AgeError? {
    if (age < 0 || age > 150) return AgeError("age $age is out of range")
    return null
}

fun validate(name: String, age: Int): Exception? {
    if (name.isEmpty()) return IllegalArgumentException("name is empty")
    if (age == 0) return null // the age is optional
    return checkAge(age)
}

fun main() {
    val err = validate("Ana", 30)
    if (err != null) {
        println("invalid: ${err.message}")
    } else {
        println("valid")
    }
}
