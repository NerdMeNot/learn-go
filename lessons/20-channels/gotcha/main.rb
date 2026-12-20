def check(name) = "#{name}: ok"

results = Thread::Queue.new
%w[ana ben].each { |name| results.push(check(name)) } # queue the result for later
results.close

while (r = results.pop)
  puts r
end
