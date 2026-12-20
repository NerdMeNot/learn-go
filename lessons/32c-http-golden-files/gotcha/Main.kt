import com.sun.net.httpserver.HttpServer
import java.net.InetSocketAddress
import java.net.URI
import java.net.http.HttpClient
import java.net.http.HttpRequest
import java.net.http.HttpResponse

fun main() {
    val server = HttpServer.create(InetSocketAddress("127.0.0.1", 0), 0)
    server.createContext("/") { ex ->
        val body = """{"greeting":"hello"}""".toByteArray()
        ex.sendResponseHeaders(200, body.size.toLong())
        ex.responseBody.write(body)
        try {
            ex.responseHeaders.set("Content-Type", "application/json") // after the body
        } catch (e: RuntimeException) {
            println("handler: $e")
        }
        ex.close()
    }
    server.start()
    val res = HttpClient.newHttpClient().send(
        HttpRequest.newBuilder(URI.create("http://127.0.0.1:${server.address.port}/")).build(),
        HttpResponse.BodyHandlers.ofString(),
    )
    println("client gets Content-Type: " + res.headers().firstValue("Content-Type").orElse("(none)"))
    server.stop(0)
}
