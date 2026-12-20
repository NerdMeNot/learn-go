class Server
  attr_reader :addr, :timeout

  # Keyword arguments with defaults: Server.new("host", timeout: 5)
  def initialize(addr, timeout: 30)
    raise ArgumentError, "server: empty address" if addr.empty?

    @addr = addr
    @timeout = timeout
  end
end

s = Server.new("localhost:8080")
puts "server: #{s.addr} #{s.timeout}s"

begin
  Server.new("", timeout: 5)
rescue ArgumentError => e
  puts "error: #{e.message}"
end

b = +"" # a mutable string literal: no constructor call needed
b << "made by a literal, "
b << "ready"
puts b
