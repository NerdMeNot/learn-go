words = %w[pipelines go worker fan out in]
lock = Mutex.new
running = most = 0

shout = lambda do |word|
  lock.synchronize { running += 1; most = [most, running].max }
  sleep(word.length * 0.01) # the slow part
  lock.synchronize { running -= 1 }
  word.upcase
end

# Three worker threads take indexes from a queue and fill their own slots.
indexes = Queue.new
words.each_index { |i| indexes << i }
indexes.close
out = Array.new(words.size)
3.times.map do
  Thread.new do
    while (i = indexes.pop)
      out[i] = shout.(words[i])
    end
  end
end.each(&:join)

p out
puts "calls at once, at most: #{most}"
