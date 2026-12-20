class Sharder
  def initialize(n)
    raise ArgumentError, "sharder: need at least one shard" if n < 1

    @n = n
  end

  def shard(key) = key % @n
end

class Cache
  attr_reader :sharder # @sharder is never set
end

s = Sharder.new(4)
puts "shard: #{s.shard(10)}"
c = Cache.new
puts "shard: #{c.sharder.shard(10)}"
