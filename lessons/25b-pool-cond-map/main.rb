# A bounded queue: put waits while it is full, get waits while it is empty.
# (Ruby's own Thread::SizedQueue does this; here it is built from a ConditionVariable.)
class BoundedQueue
  attr_reader :items

  def initialize(limit)
    @lock = Mutex.new
    @not_full = ConditionVariable.new
    @not_empty = ConditionVariable.new
    @items = []
    @limit = limit
  end

  def put(item)
    @lock.synchronize do
      @not_full.wait(@lock) while @items.size == @limit # a loop: check again after waking
      @items << item
      @not_empty.signal
    end
  end

  def get
    @lock.synchronize do
      @not_empty.wait(@lock) while @items.empty?
      item = @items.shift
      @not_full.signal
      item
    end
  end
end

q = BoundedQueue.new(2)
sums = [0, 0]
threads = (0...2).map { |p| Thread.new { 50.times { |i| q.put(p * 100 + i) } } }
threads += (0...2).map { |c| Thread.new { 50.times { sums[c] += q.get } } }
threads.each(&:join)
puts "total of the 100 items: #{sums.sum}"
puts "left in the queue: #{q.items.size}"
