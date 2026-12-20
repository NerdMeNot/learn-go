week = Array.new(7, 0) # Ruby arrays always grow; this one just starts with 7
week[0] = 3
puts "week: #{week} len: #{week.length}"

scores = [90, 85, 77]
scores << 60
puts "scores: #{scores} len: #{scores.length}"
puts "first two: #{scores[0, 2]}"
puts "last: #{scores[-1]}"

total = 0
scores.each { |s| total += s }
puts "total: #{total}"
