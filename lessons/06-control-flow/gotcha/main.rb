commands = %w[add add quit add]
added = 0
commands.each do |cmd|
  case cmd
  when "add"
    added += 1
  when "quit"
    puts "quitting"
    break # stop reading commands
  end
end
puts "added: #{added}"
