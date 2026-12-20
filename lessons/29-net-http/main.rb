require "net/http"
require "socket"

# Ruby's standard library has an HTTP client but, since Ruby 3.0, no HTTP server
# (WEBrick became a separate gem). This answers requests by hand on a TCP socket.
server = TCPServer.new("127.0.0.1", 0)
port = server.addr[1]
Thread.new do
  loop do
    conn = server.accept
    path = conn.gets.split[1]
    while (line = conn.gets) && line != "\r\n"; end # skip the headers
    status, body = path =~ %r{\A/hello/([^/]+)\z} ? [200, "hello, #{$1}\n"] : [404, "404 page not found\n"]
    conn.write "HTTP/1.1 #{status} X\r\nContent-Length: #{body.bytesize}\r\nConnection: close\r\n\r\n#{body}"
    conn.close
  end
end

["/hello/ana", "/bye"].each do |path|
  http = Net::HTTP.new("127.0.0.1", port)
  http.read_timeout = 5
  resp = http.get(path)
  puts "#{path} -> #{resp.code} #{resp.body.inspect}"
end
