def stamp(t)
  t.strftime("%Y-%m-%d %H:%M:%S") # %H: 24-hour; %I would be 12-hour
end

opened = Time.utc(2026, 11, 28, 9, 15)
closed = Time.utc(2026, 11, 28, 15, 30)
puts "opened: #{stamp(opened)}"
puts "closed: #{stamp(closed)}"
