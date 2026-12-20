# A file's top level runs from top to bottom when it is first required.
# BASE has to come first: a constant used before its line is a NameError.
def trace(name, v)
  puts "set #{name} = #{v}"
  v
end

BASE = trace("base", 21)
TOTAL = trace("total", BASE * 2)

# Top-level code plays the part of Go's init.
puts "init: total is #{TOTAL}"

def main
  puts "main: total is #{TOTAL}"
end

main
