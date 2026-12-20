require "json"

tags = JSON.parse('["go", "web", "go", ["a", "b"]]')
puts "tags: #{tags.length}"
puts "unique: #{tags.uniq.inspect}"
