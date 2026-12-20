# CRuby's interpreter runs each call as a call, and every Point.new makes a heap object.
Point = Struct.new(:x, :y)

def new_point(x, y) = Point.new(x, y)

def use
  p = new_point(1, 2)
  p.x + p.y
end

use # warm up
before = GC.stat(:total_allocated_objects)
1000.times { use }
per_call = (GC.stat(:total_allocated_objects) - before) / 1000.0
puts "heap objects per call: #{per_call.round}"
