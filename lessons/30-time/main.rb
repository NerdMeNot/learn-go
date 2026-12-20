require "time"

start = Time.utc(2026, 11, 28, 15, 30, 0)
timeout = 90 # Time arithmetic counts in seconds
puts "timeout: #{timeout}s"

finish = start + timeout
puts "end: #{finish.strftime("%Y-%m-%d %H:%M:%S")}"
puts "RFC 3339: #{finish.iso8601}"

xmas = Time.strptime("2026-12-25 +0000", "%Y-%m-%d %z").utc
puts "until Christmas: #{(xmas - start) / 3600} hours"
puts "before? #{start < xmas}"
