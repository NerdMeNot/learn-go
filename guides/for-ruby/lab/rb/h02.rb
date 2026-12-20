p "8080".to_i
p "80a".to_i # to_i reads the leading digits and drops the rest

begin
  p Integer("80a")
rescue ArgumentError => e
  puts "bad port: #{e.message}"
end

# Forget the rescue, and the exception stops the program.
p Integer("80a")
puts "not reached"
