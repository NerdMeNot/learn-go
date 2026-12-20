File.write("app.log", "start\n" + "x" * 100_000 + "\nend\n")

lines = 0
File.foreach("app.log") { lines += 1 }
puts "lines: #{lines}"
