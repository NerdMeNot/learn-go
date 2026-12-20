require "timeout"

def process(jobs)
  jobs.each { sleep 0.05 } # the work for one job
end

start = Process.clock_gettime(Process::CLOCK_MONOTONIC)
err = nil
begin
  Timeout.timeout(0.1) { process(Array.new(10)) }
rescue Timeout::Error => e
  err = e.message
end
puts "err: #{err.inspect}"
puts "stopped near the 100ms deadline: #{Process.clock_gettime(Process::CLOCK_MONOTONIC) - start < 0.2}"
