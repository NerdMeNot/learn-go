Handle = Struct.new(:name)

$registry = {} # every open handle, for a debug page
$cleaned = 0

def open_handle(name)
  h = Handle.new(name)
  $registry[name] = h
  ObjectSpace.define_finalizer(h, proc { $cleaned += 1 }) # runs when h is collected
  h
end

%w[a b c].each { |name| open_handle(name) } # used and dropped at once
GC.start
puts "handles cleaned up: #{$cleaned} of 3"
puts "still in the registry: #{$registry.size}"
