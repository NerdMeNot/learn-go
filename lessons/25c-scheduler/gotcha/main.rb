counter = 0
threads = 2.times.map do
  Thread.new do
    1_000_000.times { counter += 1 } # read, add, write
  end
end
threads.each(&:join)
puts "counter: #{counter}"
