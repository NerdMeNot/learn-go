Point = Struct.new(:x, :y)

p1 = Point.new(1, 2)
q = p1.dup # a copy; q = p1 would share one object
q.x = 10

puts "p: #{p1.inspect}"
puts "q: #{q.inspect}"
puts "p == Point.new(1, 2): #{p1 == Point.new(1, 2)}"
