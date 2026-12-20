count = 0
threads = 2.times.map do
  Thread.new { 1_000_000.times { count += 1 } }
end
threads.each(&:join)
p count
