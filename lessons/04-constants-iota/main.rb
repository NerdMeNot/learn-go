GREETING = "hello" # reassigning a constant only warns
MAX_RETRIES = 3

module Weekday
  SUNDAY = 0
  MONDAY = 1
  TUESDAY = 2
end

KB = 1 << 10
MB = 1 << 20
GB = 1 << 30

puts "#{GREETING} - retries: #{MAX_RETRIES}"
puts "Sunday: #{Weekday::SUNDAY} Tuesday: #{Weekday::TUESDAY}"
puts "KB: #{KB} MB: #{MB} GB: #{GB}"
