# A leak check: count the threads, start a watcher, stop it, count again.
before = Thread.list.size
events = Queue.new
watcher = Thread.new { while (e = events.pop) != :stop; end }
events << :stop # the watcher returns: nothing leaks
puts "leaked threads: #{Thread.list.size - before}"
watcher.join
