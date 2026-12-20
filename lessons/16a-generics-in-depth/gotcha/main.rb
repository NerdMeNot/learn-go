class Celsius
  attr_reader :value

  def set(s)
    @value = Float(s)
  end
end

# Ruby passes the class, and cls.new makes each object.
def parse_all(cls, xs)
  xs.map { |s| cls.new.tap { |o| o.set(s) } }
end

p parse_all(Celsius, ["21.5", "19"]).map(&:value)
