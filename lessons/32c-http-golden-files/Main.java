import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;
import java.io.IOException;
import java.net.InetSocketAddress;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;

// The JDK's own server (com.sun.net.httpserver) on a free port, and its HttpClient: a real
// round trip, as Go's httptest.NewServer gives. (Spring's MockMvc is the recorder's analogue.)
public class Main {
    static void greet(HttpExchange ex) throws IOException {
        String q = ex.getRequestURI().getQuery();
        String name = q != null && q.startsWith("name=") ? q.substring(5) : "";
        byte[] body;
        if (name.isEmpty()) {
            body = "name is required\n".getBytes();
            ex.sendResponseHeaders(400, body.length);
        } else {
            body = ("{\"greeting\":\"hello, " + name + "\"}").getBytes();
            ex.getResponseHeaders().set("Content-Type", "application/json");
            ex.sendResponseHeaders(200, body.length);
        }
        ex.getResponseBody().write(body);
        ex.close();
    }

    static void check(String name, boolean ok) {
        System.out.println((ok ? "ok" : "FAIL") + ": " + name);
    }

    public static void main(String[] args) throws Exception {
        HttpServer server = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
        server.createContext("/greet", Main::greet);
        server.start();
        String base = "http://127.0.0.1:" + server.getAddress().getPort();
        HttpClient client = HttpClient.newHttpClient();

        HttpResponse<String> res = client.send(HttpRequest.newBuilder(URI.create(base + "/greet?name=Ada")).build(),
            HttpResponse.BodyHandlers.ofString());
        check("greet status", res.statusCode() == 200);
        check("greet content type", res.headers().firstValue("Content-Type").orElse("").equals("application/json"));
        check("greet body", res.body().equals("{\"greeting\":\"hello, Ada\"}"));

        res = client.send(HttpRequest.newBuilder(URI.create(base + "/greet")).build(), HttpResponse.BodyHandlers.ofString());
        check("no name", res.statusCode() == 400);
        server.stop(0);
    }
}
