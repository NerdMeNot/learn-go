# Duck typing: any object with an area method will do, checked when called.
Rect = Struct.new(:w, :h) do
  def area = w * h
end

Circle = Struct.new(:r) do
  def area = Math::PI * r * r
end

def total(shapes) = shapes.sum(&:area)

shapes = [Rect.new(3, 4), Circle.new(1)]
shapes.each { |s| puts format("area: %.2f", s.area) }
puts format("total: %.2f", total(shapes))
