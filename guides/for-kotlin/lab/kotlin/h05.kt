// No error is null, and null is null.
class ValidationError(val field: String) : Exception("invalid $field")

fun validate(name: String): ValidationError? =
    if (name.isEmpty()) ValidationError("name") else null

fun main() {
    val err: Exception? = validate("ana")
    println("err == null: ${err == null}")
}
