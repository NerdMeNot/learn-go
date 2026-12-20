# Ruby has no declaration without a value; an unset instance variable reads as nil.
@count = nil
puts "count=#{@count.inspect} name=#{@name.inspect}"

n = 7
half = n / 2.0 # n / 2 would be integer division, 3
puts "half: #{half}"
puts "back to int: #{half.to_i}"
puts "as text: " + n.to_s + " items"
