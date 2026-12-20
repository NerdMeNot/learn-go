Player = Struct.new(:name, :score)

players = [Player.new("cy", 70), Player.new("ana", 90), Player.new("bo", 70), Player.new("di", 85)]
# Highest score first; equal scores by name.
players.sort_by! { |p| [-p.score, p.name] }
puts "ranked: #{players.map { |p| "#{p.name}:#{p.score}" }.join(" ")}"

scores = [70, 90, 70, 85].sort
puts "sorted: #{scores}"
i = scores.bsearch_index { |s| s >= 85 }
puts "85 at index #{i} #{scores[i] == 85}"
puts "has 100? #{scores.include?(100)}"
puts "min, max: #{scores.minmax.join(" ")}"
puts "unique: #{scores.uniq}"

ages = { "cy" => 41, "ana" => 30, "bo" => 25 }
puts "keys: #{ages.keys.sort}"
