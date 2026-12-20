# The same measurement in Ruby: every Point.new is an object on the heap.
Point = Struct.new(:x, :y)
def new_point(x, y) = Point.new(x, y)

before = GC.stat(:total_allocated_objects)
1_000_000.times { |i| new_point(i, 2) }
puts "objects allocated per new_point: #{((GC.stat(:total_allocated_objects) - before) / 1_000_000.0).round}"
