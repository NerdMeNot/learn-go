def search(query)
  sleep 0.2 # a slow backend
  "results for #{query}"
end

def search_with_timeout(query, limit)
  q = Thread::Queue.new # no size limit: push never waits
  Thread.new { q.push(search(query)) }
  result = q.pop(timeout: limit) # nil when the time is up
  result ? [result, nil] : [nil, "search timed out"]
end

puts "threads at start: #{Thread.list.size}"
%w[go select timeout].each do |q|
  _, err = search_with_timeout(q, 0.05)
  puts "#{q}: #{err}"
end
sleep 1 # long after every search has finished
puts "threads a second later: #{Thread.list.size}"
