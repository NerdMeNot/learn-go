stopping = false
Signal.trap("TERM") { stopping = true } # replaces the default (exit)

jobs = Queue.new
worker = Thread.new do # finishes the job in hand, then stops
  loop do
    n = jobs.pop(timeout: 0.01)
    if n.nil?
      if stopping
        puts "worker: stopping"
        break
      end
      next
    end
    sleep 0.05 # the job
    puts "worker: finished job #{n}"
  end
end

(1..3).each { |n| jobs << n }
Process.kill("TERM", Process.pid) # what Kubernetes or Ctrl-C would do

worker.join
puts "main: clean exit"
