jobs = Queue.new
(1..10).each { |n| jobs << n }
jobs.close

results = Queue.new # unbounded: push never waits
workers = 3.times.map do
  Thread.new do
    while (n = jobs.pop)
      results << n * n
    end
  end
end

workers.each(&:join) # wait for the workers to finish...
sum = 0
sum += results.pop until results.empty? # ...then add up what they sent
puts "sum of squares: #{sum}"
