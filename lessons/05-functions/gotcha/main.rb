def scale(*scores)
  top = scores.max
  scores.each_with_index { |s, i| scores[i] = s * 100 / top }
  scores
end

raw = [30, 45, 60]
pct = scale(*raw)
puts "pct: #{pct}"
puts "raw: #{raw}"
