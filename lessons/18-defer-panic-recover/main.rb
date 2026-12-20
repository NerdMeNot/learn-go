def process(name, data)
  puts "open #{name}"
  begin
    puts "lock"
    begin
      puts "fourth byte: #{data.byteslice(3).ord}" # byteslice past the end gives nil
    ensure
      puts "unlock"
    end
  rescue NoMethodError => e
    return "process #{name}: rescued: #{e.message}"
  ensure
    puts "close #{name}"
  end
  nil
end

puts "result: #{process("good.gif", "GIF89a").inspect}"
puts "result: #{process("bad.gif", "GI").inspect}"
