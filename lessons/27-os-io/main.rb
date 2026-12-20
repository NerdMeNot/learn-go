File.write("notes.txt", "buy milk\ncall ana\n\nfix bike\n")

data = File.binread("notes.txt") # the whole file at once
puts "#{data.bytesize} bytes, #{data.count("\n")} lines"

File.foreach("notes.txt").with_index(1) do |line, n| # or a line at a time
  line = line.chomp
  puts "#{n}: #{line}" unless line.empty?
end

begin
  File.read("missing.txt")
rescue Errno::ENOENT => e
  puts e.message
  puts "does not exist? true"
end
