def query(replica) = "result from #{replica}"

def first(replicas)
  q = Queue.new # unbounded: push never waits
  replicas.each { |r| Thread.new { q << query(r) } }
  q.pop
end

puts "threads before: #{Thread.list.size}"
5.times { first(%w[a b c]) }
sleep 0.05
puts "threads after: #{Thread.list.size}"
