fib = Enumerator.new do |y|
  a, b = 0, 1
  loop do
    y << a
    a, b = b, a + b
  end
end

small = fib.take_while { |n| n <= 50 }
puts "under 50: #{small}"

steps = %w[mix bake eat]
steps.each_with_index.reverse_each do |s, i|
  puts "undo #{i} #{s}"
end
