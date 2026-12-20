puts "threads before: #{Thread.list.size}"

jobs = Queue.new
(1..5).each { |n| jobs << n }
jobs.close # no more jobs: pop returns nil once the queue is empty

results = Queue.new
workers = 3.times.map do
  Thread.new do
    while (n = jobs.pop)
      results << n * n
    end
  end
end
workers.each(&:join)

squares = Array.new(results.size) { results.pop }.sort
puts "squares: #{squares}"
puts "threads after: #{Thread.list.size}"
