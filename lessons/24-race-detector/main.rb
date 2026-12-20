lock = Mutex.new
total = 0

# Four threads each add 1 to one shared total, 100,000 times.
threads = 4.times.map do
  Thread.new do
    100_000.times { lock.synchronize { total += 1 } }
  end
end
threads.each(&:join)
puts "total: #{total}"
