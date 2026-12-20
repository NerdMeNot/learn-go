s = "héllo, 世界"
puts "bytes: #{s.bytesize}"
puts "characters: #{s.length}"
puts "upper: #{s.upcase}"
puts "has 世界: #{s.include?("世界")}"

"hé世".each_char.with_index { |c, i| puts "at #{i}: #{c}" } # i counts characters

built = +""
3.times { |n| built << "#{n};" }
puts "built: #{built}"
