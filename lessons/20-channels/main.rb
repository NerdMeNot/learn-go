def produce(text, out)
  text.split.each { |w| out.push(w) }
  out.close # Thread::Queue can be closed, like a Go channel
end

words = Thread::Queue.new
Thread.new { produce("share memory by communicating", words) }

while (w = words.pop) # pop returns nil once the queue is closed and empty
  puts "got: #{w}"
end

puts "after close: #{words.pop.inspect}, closed=#{words.closed?}"
