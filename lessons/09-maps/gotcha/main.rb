class Inventory
  attr_accessor :counts # declared, never made
end

inv = Inventory.new
puts "apples: #{inv.counts["apple"]}"
inv.counts["apple"] = 3
puts "apples: #{inv.counts["apple"]}"
