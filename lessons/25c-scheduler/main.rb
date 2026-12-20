def os_threads
  File.foreach("/proc/self/status") { |l| return l.split[1] if l.start_with?("Threads:") }
end

TASKS = 1000
start = Process.clock_gettime(Process::CLOCK_MONOTONIC)
asleep = Queue.new
threads = TASKS.times.map do
  Thread.new do
    asleep << true
    sleep 1 # waiting, not computing
  end
end
TASKS.times { asleep.pop }
puts "threads asleep: #{TASKS}"
puts "OS threads: #{os_threads}"
threads.each(&:join)
puts "all done in under 2s: #{Process.clock_gettime(Process::CLOCK_MONOTONIC) - start < 2}"
