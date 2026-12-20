Celsius = Struct.new(:degrees) do
  def fahrenheit
    degrees * 9 / 5.0 + 32
  end
end

class Counter
  def initialize(name)
    @name = name
    @n = 0
  end

  def describe
    "#{@name}=#{@n}"
  end

  def add(k)
    @n += k # methods always work on the object itself
  end
end

boiling = Celsius.new(100)
puts "boiling: #{boiling.fahrenheit.to_i}"

c = Counter.new("visits")
c.add(2)
c.add(3)
puts "counter: #{c.describe}"
