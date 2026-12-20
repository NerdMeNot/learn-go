def words(s)
  s.split.map(&:downcase)
end

[["Go Test", ["go", "test"]], ["", []]].each do |given, want|
  got = words(given)
  puts "words(#{given.inspect}) = #{got}, want #{want}: same? #{got == want}"
end
