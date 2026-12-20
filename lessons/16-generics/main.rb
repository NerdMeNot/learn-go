# No type parameters: any object with > works (duck typing).
def largest(xs)
  best = xs[0]
  xs[1..].each { |x| best = x if x > best }
  best
end

class Stack
  def initialize = @items = []
  def push(x) = @items.push(x)
  def pop = @items.pop
end

puts "largest int: #{largest([3, 9, 4])}"
puts "largest string: #{largest(%w[pear apple fig])}"

s = Stack.new
s.push("a")
s.push("b")
puts "pop: #{s.pop}"
s.pop
puts "pop on empty: #{s.pop.inspect}"
