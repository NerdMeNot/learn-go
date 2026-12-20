Point = Struct.new(:x, :y)

def new_point(x, y) = Point.new(x, y)

# Objects this thread allocated while running the block `calls` times.
def objects_per_call(calls)
  before = GC.stat(:total_allocated_objects)
  calls.times { yield }
  (GC.stat(:total_allocated_objects) - before) / calls
end

n = 7
kept = [] # outlives every call
puts "objects allocated per call:"
puts "  used and dropped: #{objects_per_call(100_000) { p = new_point(n, n); n = p.x + p.y - n }}"
puts "  stored in an array: #{objects_per_call(100_000) { kept << new_point(n, n) }}"
