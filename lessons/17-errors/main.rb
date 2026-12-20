class OutOfRange < StandardError; end

def parse_port(s)
  n = Integer(s)
  raise OutOfRange, "parse port #{s.inspect}: port out of range" unless (1..65_535).cover?(n)
  n
rescue ArgumentError => e
  raise ArgumentError, "parse port #{s.inspect}: #{e.message}"
end

%w[8080 eighty 70000].each do |s|
  puts "port: #{parse_port(s)}"
rescue OutOfRange => e
  puts "out of range: #{e.message}"
rescue ArgumentError => e
  puts "error: #{e.message}"
end
