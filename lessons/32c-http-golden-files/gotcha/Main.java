import com.sun.net.httpserver.HttpServer;
import java.net.InetSocketAddress;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;

public class Main {
    public static void main(String[] args) throws Exception {
        HttpServer server = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
        server.createContext("/", ex -> {
            byte[] body = "{\"greeting\":\"hello\"}".getBytes();
            ex.sendResponseHeaders(200, body.length);
            ex.getResponseBody().write(body);
            try {
                ex.getResponseHeaders().set("Content-Type", "application/json"); // after the body
            } catch (RuntimeException e) {
                System.out.println("handler: " + e);
            }
            ex.close();
        });
        server.start();
        int port = server.getAddress().getPort();
        HttpResponse<String> res = HttpClient.newHttpClient().send(
            HttpRequest.newBuilder(URI.create("http://127.0.0.1:" + port + "/")).build(),
            HttpResponse.BodyHandlers.ofString());
        System.out.println("client gets Content-Type: " + res.headers().firstValue("Content-Type").orElse("(none)"));
        server.stop(0);
    }
}
