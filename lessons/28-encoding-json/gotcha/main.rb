require "json"

Product = Struct.new(:name, :stock) # stock nil: we don't know it

products = [Product.new("mug", 0), Product.new("pen", 12)] # the mug is sold out
puts products.map { |p| p.to_h.compact }.to_json
