require "objspace"

# Ruby objects have no field layout you control: a Struct stores its members in order,
# each one a reference-sized slot.
Loose = Struct.new(:active, :id, :admin)
Tight = Struct.new(:id, :active, :admin)

loose = ObjectSpace.memsize_of(Loose.new(false, 1, false))
tight = ObjectSpace.memsize_of(Tight.new(1, false, false))
puts "Loose: #{loose} bytes"
puts "Tight: #{tight} bytes"
puts "same size, whatever the order: #{loose == tight}"
