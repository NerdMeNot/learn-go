import com.sun.net.httpserver.HttpExchange
import com.sun.net.httpserver.HttpServer
import java.net.InetSocketAddress
import java.net.URI
import java.net.http.HttpClient
import java.net.http.HttpRequest
import java.net.http.HttpResponse

// The JDK's own server on a free port and its HttpClient: a real round trip, as Go's
// httptest.NewServer gives. (Ktor's testApplication is the usual tool in Kotlin.)
fun greet(ex: HttpExchange) {
    val name = ex.requestURI.query?.removePrefix("name=").orEmpty()
    val body: ByteArray
    if (name.isEmpty()) {
        body = "name is required\n".toByteArray()
        ex.sendResponseHeaders(400, body.size.toLong())
    } else {
        body = """{"greeting":"hello, $name"}""".toByteArray()
        ex.responseHeaders.set("Content-Type", "application/json")
        ex.sendResponseHeaders(200, body.size.toLong())
    }
    ex.responseBody.write(body)
    ex.close()
}

fun check(name: String, ok: Boolean) = println((if (ok) "ok" else "FAIL") + ": " + name)

fun main() {
    val server = HttpServer.create(InetSocketAddress("127.0.0.1", 0), 0)
    server.createContext("/greet", ::greet)
    server.start()
    val base = "http://127.0.0.1:${server.address.port}"
    val client = HttpClient.newHttpClient()
    fun get(path: String) = client.send(HttpRequest.newBuilder(URI.create(base + path)).build(), HttpResponse.BodyHandlers.ofString())

    var res = get("/greet?name=Ada")
    check("greet status", res.statusCode() == 200)
    check("greet content type", res.headers().firstValue("Content-Type").orElse("") == "application/json")
    check("greet body", res.body() == """{"greeting":"hello, Ada"}""")
    res = get("/greet")
    check("no name", res.statusCode() == 400)
    server.stop(0)
}
