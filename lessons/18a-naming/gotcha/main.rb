class Temp
  def initialize(celsius)
    @celsius = celsius
  end

  # Go's name for this method, in Ruby: puts never calls it.
  def String
    format("%.1f°C", @celsius)
  end
end

t = Temp.new(21.5)
puts "temperature: #{t}"
