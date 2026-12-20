import com.sun.net.httpserver.HttpExchange
import com.sun.net.httpserver.HttpServer
import java.io.IOException
import java.net.InetSocketAddress
import java.net.URI
import java.net.http.HttpClient
import java.net.http.HttpRequest
import java.net.http.HttpResponse

fun send(ex: HttpExchange, status: Int, text: String) {
    val b = text.toByteArray()
    ex.sendResponseHeaders(status, b.size.toLong())
    ex.responseBody.write(b)
}

fun balance(ex: HttpExchange) {
    if (ex.requestHeaders.getFirst("Authorization") != "Bearer secret-token") {
        send(ex, 401, "unauthorized\n")
    }
    send(ex, 200, "balance: 1024.50\n")
    ex.close()
}

fun main() {
    val server = HttpServer.create(InetSocketAddress("127.0.0.1", 0), 0)
    server.createContext("/") { ex ->
        try {
            balance(ex)
        } catch (e: IOException) {
            println("server: $e")
            ex.close()
        }
    }
    server.start()
    HttpClient.newHttpClient().use { client ->
        val uri = URI.create("http://127.0.0.1:${server.address.port}/")
        val resp = client.send(HttpRequest.newBuilder(uri).build(), HttpResponse.BodyHandlers.ofString())
        println("status: ${resp.statusCode()}")
        println("body: ${resp.body().replace("\n", "\\n")}")
    }
    server.stop(0)
}
