countries = ["Germany", "Netherlands", "United Kingdom"]
n = 1_000_000

plain = Array.new(n) { |i| countries[i % 3].dup } # a fresh String each, as reading a file would
puts "string objects, plain:    #{plain.map(&:object_id).uniq.size}"
interned = plain.map { |s| -s } # String#-@ returns the one frozen copy of an equal string
plain = nil
puts "string objects, interned: #{interned.map(&:object_id).uniq.size}"
puts "same country, same object: #{interned[0].equal?(interned[3])}"
