def connect(host, port: 5432, timeout: 10.0)
  "#{host}:#{port} timeout=#{timeout}"
end

puts connect("db")
puts connect("db", timeout: 2.5)
