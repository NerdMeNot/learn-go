class Counter
  attr_reader :n

  def initialize
    @lock = Mutex.new
    @n = 0
  end

  def inc # self is the object itself, never a copy
    @lock.synchronize { @n += 1 }
  end
end

c = Counter.new
4.times.map { Thread.new { 250.times { c.inc } } }.each(&:join)
puts "count: #{c.n}"
