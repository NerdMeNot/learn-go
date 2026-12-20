Plan = Struct.new(:name, :days)

p_ = Plan.new("monthly", 30)
ms = p_.days * 24 * 60 * 60 * 1000
puts "trial length in ms: #{ms}"
