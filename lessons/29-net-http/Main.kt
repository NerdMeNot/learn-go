import com.sun.net.httpserver.HttpServer
import java.net.InetSocketAddress
import java.net.URI
import java.net.http.HttpClient
import java.net.http.HttpRequest
import java.net.http.HttpResponse
import java.time.Duration

fun main() {
    val server = HttpServer.create(InetSocketAddress("127.0.0.1", 0), 0) // a free port
    val hello = Regex("/hello/([^/]+)")
    server.createContext("/") { ex ->
        val m = hello.matchEntire(ex.requestURI.path)
        val ok = ex.requestMethod == "GET" && m != null
        val body = (if (ok) "hello, ${m.groupValues[1]}\n" else "404 page not found\n").toByteArray()
        ex.sendResponseHeaders(if (ok) 200 else 404, body.size.toLong())
        ex.responseBody.write(body)
        ex.close()
    }
    server.start()

    HttpClient.newBuilder().connectTimeout(Duration.ofSeconds(5)).build().use { client ->
        for (path in listOf("/hello/ana", "/bye")) {
            val uri = URI.create("http://127.0.0.1:${server.address.port}$path")
            val req = HttpRequest.newBuilder(uri).timeout(Duration.ofSeconds(5)).build()
            val resp = client.send(req, HttpResponse.BodyHandlers.ofString())
            println("$path -> ${resp.statusCode()} ${resp.body().replace("\n", "\\n")}")
        }
    }
    server.stop(0)
}
