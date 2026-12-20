ages = { "ana" => 30, "bo" => 25 }
ages["cy"] = 41

puts "ana: #{ages["ana"]}"
puts "zed: #{ages.fetch("zed", 0)}" # ages["zed"] would give nil

puts "zed there? #{ages.key?("zed")} #{ages.fetch("zed", 0)}"

ages.delete("bo")
puts "len: #{ages.size}"

ages.keys.sort.each do |name|
  puts "#{name} #{ages[name]}"
end
