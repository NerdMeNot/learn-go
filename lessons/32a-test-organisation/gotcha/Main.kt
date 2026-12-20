import kotlin.system.exitProcess

fun run(): Int {
    println("tests ran")
    return 0
}

fun main() {
    println("setup")
    try {
        exitProcess(run()) // calls System.exit: finally does not run
    } finally {
        println("teardown")
    }
}
