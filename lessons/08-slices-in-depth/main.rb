queue = []
queue.push("a", "b", "c")
puts "queue: #{queue} len: #{queue.length}"

next_item = queue.shift # drop the first element
puts "next: #{next_item} rest: #{queue}"

more = ["d", "e"]
queue.concat(more)
puts "queue: #{queue}"

backup = queue.dup
queue[0] = "B"
puts "queue: #{queue} backup: #{backup}"

queue.delete_at(1)
puts "after delete: #{queue}"
