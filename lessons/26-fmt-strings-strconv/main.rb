Point = Struct.new(:x, :y)

p1 = Point.new(3, 4)
puts "#{p1.to_a.inspect} #{p1.inspect} #{p1.class}"
puts format("[%5.1f] [%-5s] [%05d] %p", 3.14159, "go", 42, "hi")

parts = "ana, 30 ,  Lisbon".split(",").map(&:strip)
puts "#{parts.length} #{parts.join('|')}"

age = Integer(parts[1])
puts "age: #{age + 1} nil"

begin
  Integer("thirty")
rescue ArgumentError => e
  puts "error: #{e.message}"
end

puts (0...3).map { |i| "#{i};" }.join
