# Python's standard library has WSGI: a handler is a function of (environ, start_response),
# so a test calls it directly, as Go's httptest.NewRecorder lets a test call a handler.
import json
import unittest
from urllib.parse import parse_qs
from wsgiref.util import setup_testing_defaults


def greet(environ, start_response):
    name = parse_qs(environ.get("QUERY_STRING", "")).get("name", [""])[0]
    if not name:
        start_response("400 Bad Request", [("Content-Type", "text/plain")])
        return [b"name is required\n"]
    start_response("200 OK", [("Content-Type", "application/json")])
    return [json.dumps({"greeting": "hello, " + name}).encode()]


def call(app, query):
    environ = {"PATH_INFO": "/greet", "QUERY_STRING": query}
    setup_testing_defaults(environ)
    seen = {}

    def start_response(status, headers):
        seen["status"], seen["headers"] = status, dict(headers)

    body = b"".join(app(environ, start_response))
    return seen["status"], seen["headers"], body


class GreetTest(unittest.TestCase):
    def test_greet(self):
        status, headers, body = call(greet, "name=Ada")
        self.assertEqual(status, "200 OK")
        self.assertEqual(headers["Content-Type"], "application/json")
        self.assertEqual(json.loads(body)["greeting"], "hello, Ada")

    def test_no_name(self):
        status, _, _ = call(greet, "")
        self.assertEqual(status, "400 Bad Request")


if __name__ == "__main__":
    unittest.main(verbosity=2)
