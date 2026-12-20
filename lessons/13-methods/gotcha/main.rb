class Cart
  attr_reader :items, :total

  def initialize
    @items = 0
    @total = 0
  end

  def add(price)
    @items += 1
    @total += price
  end
end

cart = Cart.new
cart.add(12)
cart.add(3)
puts "items: #{cart.items} total: #{cart.total}"
