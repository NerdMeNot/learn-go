def atoi(s)
  [Integer(s), nil]
rescue ArgumentError => e
  [0, e]
end

def sum(fields)
  total = 0
  err = nil
  fields.each do |f|
    n, err = atoi(f) # the block sees the method's err and assigns it
    break if err

    total += n
  end
  [total, err]
end

total, err = sum(%w[10 20 x 5])
puts "total: #{total}"
puts "err: #{err.inspect}"
