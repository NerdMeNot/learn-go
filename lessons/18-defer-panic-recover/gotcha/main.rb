def process(items)
  count = 0
  items.each do |item|
    puts "item: #{item}"
    count += 1
  end
ensure
  puts "processed #{count} items"
end

process(%w[a b c])
