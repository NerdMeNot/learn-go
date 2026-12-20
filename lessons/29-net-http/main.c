// C has no HTTP in its standard library. This uses POSIX sockets (not ISO C):
// a child process answers, the parent asks.
#include <arpa/inet.h>
#include <netinet/in.h>
#include <stdio.h>
#include <string.h>
#include <sys/socket.h>
#include <sys/wait.h>
#include <unistd.h>

static const char *paths[] = {"/hello/ana", "/bye"};

static void serve(int ln) {
    for (int i = 0; i < 2; i++) {
        int c = accept(ln, NULL, NULL);
        char req[1024] = {0}, path[256] = {0}, body[300], resp[512];
        read(c, req, sizeof req - 1);
        sscanf(req, "GET %255s", path);
        int ok = strncmp(path, "/hello/", 7) == 0 && strchr(path + 7, '/') == NULL;
        if (ok) snprintf(body, sizeof body, "hello, %s\n", path + 7);
        else snprintf(body, sizeof body, "404 page not found\n");
        int n = snprintf(resp, sizeof resp, "HTTP/1.1 %s\r\nContent-Length: %zu\r\nConnection: close\r\n\r\n%s",
                         ok ? "200 OK" : "404 Not Found", strlen(body), body);
        write(c, resp, n);
        close(c);
    }
}

int main(void) {
    int ln = socket(AF_INET, SOCK_STREAM, 0);
    struct sockaddr_in addr = {.sin_family = AF_INET, .sin_addr.s_addr = htonl(INADDR_LOOPBACK)};
    socklen_t len = sizeof addr;
    bind(ln, (struct sockaddr *)&addr, sizeof addr); // port 0: a free port
    listen(ln, 8);
    getsockname(ln, (struct sockaddr *)&addr, &len);

    pid_t pid = fork();
    if (pid == 0) {
        serve(ln);
        return 0;
    }
    for (int i = 0; i < 2; i++) {
        int s = socket(AF_INET, SOCK_STREAM, 0);
        connect(s, (struct sockaddr *)&addr, sizeof addr);
        char req[256], resp[1024] = {0};
        int n = snprintf(req, sizeof req, "GET %s HTTP/1.1\r\nHost: 127.0.0.1\r\n\r\n", paths[i]);
        write(s, req, n);
        size_t got = 0;
        ssize_t r;
        while ((r = read(s, resp + got, sizeof resp - 1 - got)) > 0) got += r;
        close(s);
        int status = 0;
        sscanf(resp, "HTTP/1.1 %d", &status);
        char *body = strstr(resp, "\r\n\r\n") + 4;
        body[strcspn(body, "\n")] = '\0';
        printf("%s -> %d %s\\n\n", paths[i], status, body);
    }
    waitpid(pid, NULL, 0);
    return 0;
}
