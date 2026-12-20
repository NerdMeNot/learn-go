def divmod(a, b)
  [a / b, a % b] # an array, taken apart by the caller
end

def sum(*nums)
  nums.sum
end

def counter
  count = 0
  -> { count += 1 }
end

q, r = divmod(17, 5)
puts "17 / 5: #{q} remainder #{r}"

puts "sum: #{sum(1, 2, 3)} #{sum}"
nums = [4, 5, 6]
puts "sum of a slice: #{sum(*nums)}"

shout = :upcase.to_proc # a function is a value
puts "shout: #{shout.call('go')}"

nxt = counter
nxt.call
nxt.call
puts "count: #{nxt.call}"
