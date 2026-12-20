import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;
import java.io.IOException;
import java.net.InetSocketAddress;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;

public class Main {
    static void send(HttpExchange ex, int status, String text) throws IOException {
        byte[] b = text.getBytes();
        ex.sendResponseHeaders(status, b.length);
        ex.getResponseBody().write(b);
    }

    static void balance(HttpExchange ex) throws IOException {
        if (!"Bearer secret-token".equals(ex.getRequestHeaders().getFirst("Authorization"))) {
            send(ex, 401, "unauthorized\n");
        }
        send(ex, 200, "balance: 1024.50\n");
        ex.close();
    }

    public static void main(String[] args) throws Exception {
        HttpServer server = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
        server.createContext("/", ex -> {
            try {
                balance(ex);
            } catch (IOException e) {
                System.out.println("server: " + e);
                ex.close();
            }
        });
        server.start();
        try (HttpClient client = HttpClient.newHttpClient()) {
            URI uri = URI.create("http://127.0.0.1:" + server.getAddress().getPort() + "/");
            HttpResponse<String> resp = client.send(HttpRequest.newBuilder(uri).build(), HttpResponse.BodyHandlers.ofString());
            System.out.println("status: " + resp.statusCode());
            System.out.println("body: " + resp.body().replace("\n", "\\n"));
        }
        server.stop(0);
    }
}
