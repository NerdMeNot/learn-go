numbers = Enumerator.new do |y|
  n = 0
  loop do
    y << n
    n += 1
  end
end

def first_even(numbers)
  numbers.each { |n| return n if n > 0 && n.even? } # leaves the enumerator unfinished
end

puts "threads before: #{Thread.list.size}"
3.times { p first_even(numbers) }
puts "threads after: #{Thread.list.size}"
