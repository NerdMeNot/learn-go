class Limiter
  def initialize(limit)
    @limit = limit
    @used = 0
  end

  def allow
    if @used < @limit
      @used += 1
      true
    else
      false
    end
  end
end

over = 0
1000.times do
  limiter = Limiter.new(100)
  admitted = [0] * 4
  threads = (0...4).map do |i|
    Thread.new { 100.times { admitted[i] += 1 if limiter.allow } }
  end
  threads.each(&:join)
  over += 1 if admitted.sum > 100
end
puts "rounds that let in more than 100 requests: #{over} of 1000"
