class Celsius
  def initialize(value) = @value = value

  def to_s = "#{self}°C"
end

t = Celsius.new(21.5)
puts "now: #{t}"
