numbers = Enumerator.new do |y|
  begin
    (1..3).each do |i|
      puts "generator: yielding #{i}"
      y << i
    end
  ensure
    puts "generator: cleanup"
  end
end

numbers.each do |n|
  puts "loop got #{n}"
  break if n == 2
end
puts "after the loop"
puts "second loop over the same enumerator:"
numbers.each do |n|
  puts "loop got #{n}"
  break if n == 1
end
puts "pulling with next:"
puts numbers.next
puts numbers.next
puts "end of program"
