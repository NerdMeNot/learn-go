# Parse a number from input, and report the failure.
["42", "forty-two"].each do |s|
  n = Integer(s)
  puts "#{s.inspect}: got #{n}"
rescue ArgumentError => e
  puts "#{s.inspect}: failed: #{e.message}"
end

# to_i never raises: it gives 0 instead.
p "forty-two".to_i
