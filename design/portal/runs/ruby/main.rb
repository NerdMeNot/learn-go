text = File.read("config.txt").strip
port = Integer(text.delete_prefix("port="))
puts "starting server on port #{port}"
