def describe(v)
  case v
  when nil then "nothing"
  when Integer then "int #{v}, doubled #{v * 2}"
  when String then "string \"#{v}\", #{v.bytesize} bytes"
  when Array then "slice of #{v.length} ints"
  else "something else: #{v}"
  end
end

[42, "héllo", [1, 2, 3], nil, 2.5].each { |v| puts describe(v) }

v = "hi"
puts "string? #{v.is_a?(String) ? v : ''} #{v.is_a?(String)}"
puts "int? #{v.is_a?(Integer) ? v : 0} #{v.is_a?(Integer)}"
