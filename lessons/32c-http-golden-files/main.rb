# Ruby's standard library has no HTTP server since WEBrick left it (Ruby 3.0). Rack's
# convention needs no gem: a handler is a callable from an env hash to [status, headers, body],
# so a test calls it directly.
require "json"
require "uri"
require "minitest/autorun"

GREET = lambda do |env|
  name = URI.decode_www_form(env["QUERY_STRING"].to_s).to_h["name"]
  next [400, { "content-type" => "text/plain" }, ["name is required\n"]] if name.to_s.empty?

  [200, { "content-type" => "application/json" }, [JSON.generate(greeting: "hello, #{name}")]]
end

class GreetTest < Minitest::Test
  def test_greet
    status, headers, body = GREET.call("QUERY_STRING" => "name=Ada")
    assert_equal 200, status
    assert_equal "application/json", headers["content-type"]
    assert_equal "hello, Ada", JSON.parse(body.join)["greeting"]
  end

  def test_no_name
    status, = GREET.call("QUERY_STRING" => "")
    assert_equal 400, status
  end
end
