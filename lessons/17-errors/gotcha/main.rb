def load_config(path)
  File.binread(path)
rescue SystemCallError => e
  raise e.class, "load config: #{e.message}" # a new exception of the same class
end

begin
  data = load_config("app.json")
  puts "config: #{data.bytesize} bytes"
rescue Errno::ENOENT
  puts "no config file, using defaults"
end
