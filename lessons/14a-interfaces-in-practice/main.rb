require "stringio"

# Duck typing: report needs something that responds to write.
# Nothing declares it; a missing method fails when it is called.
def report(w, items)
  items.each.with_index(1) { |item, i| w.write("#{i}. #{item}\n") }
end

items = ["plug", "socket"]

report($stdout, items)

sb = StringIO.new
report(sb, items)
puts "StringIO holds #{sb.string.inspect}"
