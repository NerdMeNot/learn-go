#include <iostream>
#include <map>
#include <string>

// C++ has no HTTP library in its standard. A handler written as a function from a request
// to a response can be tested the way Go's httptest.NewRecorder tests one: call it.
struct Response {
    int status = 0;
    std::map<std::string, std::string> headers;
    std::string body;
};

Response greet(const std::map<std::string, std::string>& query) {
    auto it = query.find("name");
    if (it == query.end() || it->second.empty()) {
        return {400, {{"Content-Type", "text/plain"}}, "name is required\n"};
    }
    return {200, {{"Content-Type", "application/json"}}, "{\"greeting\":\"hello, " + it->second + "\"}"};
}

void check(const std::string& name, bool ok) { std::cout << (ok ? "ok" : "FAIL") << ": " << name << "\n"; }

int main() {
    Response res = greet({{"name", "Ada"}});
    check("greet status", res.status == 200);
    check("greet content type", res.headers["Content-Type"] == "application/json");
    check("greet body", res.body == "{\"greeting\":\"hello, Ada\"}");
    check("no name", greet({}).status == 400);
}
