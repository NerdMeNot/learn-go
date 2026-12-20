require "objspace"

def load(i) = (i % 256).chr * (1 << 20) # a 1 MiB file, read whole

def header(i) = load(i).byteslice(0, 64) # a new 64-byte string

headers = Array.new(100) { |i| header(i) }
GC.start
mb = ObjectSpace.memsize_of_all(String) >> 20
puts "headers kept: #{headers.size} x #{headers[0].bytesize} bytes"
puts "memory held by strings, under 10 MB: #{mb < 10}"
