import com.sun.net.httpserver.HttpServer;
import java.net.InetSocketAddress;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.time.Duration;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

public class Main {
    public static void main(String[] args) throws Exception {
        HttpServer server = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0); // a free port
        Pattern hello = Pattern.compile("/hello/([^/]+)");
        server.createContext("/", ex -> {
            Matcher m = hello.matcher(ex.getRequestURI().getPath());
            boolean ok = ex.getRequestMethod().equals("GET") && m.matches();
            byte[] body = (ok ? "hello, " + m.group(1) + "\n" : "404 page not found\n").getBytes();
            ex.sendResponseHeaders(ok ? 200 : 404, body.length);
            ex.getResponseBody().write(body);
            ex.close();
        });
        server.start();

        try (HttpClient client = HttpClient.newBuilder().connectTimeout(Duration.ofSeconds(5)).build()) {
            for (String path : new String[] {"/hello/ana", "/bye"}) {
                URI uri = URI.create("http://127.0.0.1:" + server.getAddress().getPort() + path);
                HttpRequest req = HttpRequest.newBuilder(uri).timeout(Duration.ofSeconds(5)).build();
                HttpResponse<String> resp = client.send(req, HttpResponse.BodyHandlers.ofString());
                System.out.println(path + " -> " + resp.statusCode() + " " + resp.body().replace("\n", "\\n"));
            }
        }
        server.stop(0);
    }
}
