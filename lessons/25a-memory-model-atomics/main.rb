# Ruby's core has no atomic integers (the concurrent-ruby gem does): a Mutex guards both.
class Stats
  attr_reader :requests, :slowest

  def initialize
    @lock = Mutex.new
    @requests = 0
    @slowest = 0
  end

  def observe(ms)
    @lock.synchronize do
      @requests += 1
      @slowest = ms if ms > @slowest
    end
  end
end

stats = Stats.new
threads = (0...4).map do |w|
  Thread.new do
    1000.times { |i| stats.observe((i * 7 + w * 13) % 997) } # made-up latencies, 0 to 996ms
  end
end
threads.each(&:join)
puts "requests: #{stats.requests}"
puts "slowest: #{stats.slowest} ms"
