require "logger"

log = Logger.new($stderr, level: :info) # debug logging is off
ids = (1000...2000).to_a

before = GC.stat(:total_allocated_objects)
ids.each { |id| log.debug("processing order #{id}") } # the string is built first
puts "string argument, objects allocated per order: #{(GC.stat(:total_allocated_objects) - before) / ids.size}"

before = GC.stat(:total_allocated_objects)
ids.each { |id| log.debug { "processing order #{id}" } } # the block runs only if logged
puts "block argument, objects allocated per order: #{(GC.stat(:total_allocated_objects) - before) / ids.size}"
