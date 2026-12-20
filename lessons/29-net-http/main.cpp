// C++ has no HTTP (or sockets) in its standard library. This uses POSIX sockets:
// a child process answers, the parent asks.
#include <arpa/inet.h>
#include <netinet/in.h>
#include <sys/socket.h>
#include <sys/wait.h>
#include <unistd.h>

#include <iostream>
#include <regex>
#include <string>

static std::string answer(const std::string &request) {
    std::smatch m;
    std::string body = "404 page not found\n", status = "404 Not Found";
    if (std::regex_search(request, m, std::regex("^GET /hello/([^/ ]+) "))) {
        body = "hello, " + m[1].str() + "\n";
        status = "200 OK";
    }
    return "HTTP/1.1 " + status + "\r\nContent-Length: " + std::to_string(body.size()) +
           "\r\nConnection: close\r\n\r\n" + body;
}

int main() {
    const std::string paths[] = {"/hello/ana", "/bye"};
    int ln = socket(AF_INET, SOCK_STREAM, 0);
    sockaddr_in addr{};
    addr.sin_family = AF_INET;
    addr.sin_addr.s_addr = htonl(INADDR_LOOPBACK);
    socklen_t len = sizeof addr;
    bind(ln, reinterpret_cast<sockaddr *>(&addr), sizeof addr); // port 0: a free port
    listen(ln, 8);
    getsockname(ln, reinterpret_cast<sockaddr *>(&addr), &len);

    pid_t pid = fork();
    if (pid == 0) {
        for (int i = 0; i < 2; i++) {
            int c = accept(ln, nullptr, nullptr);
            char buf[1024] = {};
            read(c, buf, sizeof buf - 1);
            std::string resp = answer(buf);
            write(c, resp.data(), resp.size());
            close(c);
        }
        return 0;
    }
    for (const auto &path : paths) {
        int s = socket(AF_INET, SOCK_STREAM, 0);
        connect(s, reinterpret_cast<sockaddr *>(&addr), sizeof addr);
        std::string req = "GET " + path + " HTTP/1.1\r\nHost: 127.0.0.1\r\n\r\n";
        write(s, req.data(), req.size());
        std::string resp;
        char buf[512];
        for (ssize_t r; (r = read(s, buf, sizeof buf)) > 0;) resp.append(buf, r);
        close(s);
        std::string body = resp.substr(resp.find("\r\n\r\n") + 4);
        body.pop_back();
        std::cout << path << " -> " << resp.substr(9, 3) << " " << body << "\\n\n";
    }
    waitpid(pid, nullptr, 0);
}
