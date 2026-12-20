def save_report(total)
  sleep 0.05 # stands in for slow work
  puts "saved report: total #{total}"
end

total = [3, 4, 5].sum
Thread.new { save_report(total) } # save in the background
puts "total: #{total}"
