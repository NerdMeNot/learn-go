3.times { |i| print i, " " }
puts

n = 1
n *= 3 while n < 100
puts "n: #{n}"

%w[go is fun].each_with_index { |word, i| puts "#{i} #{word}" }

if (size = "gopher".length) > 5
  puts "long word: #{size}"
end

%w[sat mon].each do |day|
  case day
  when "sat", "sun" then puts "#{day} weekend"
  else puts "#{day} weekday"
  end
end
