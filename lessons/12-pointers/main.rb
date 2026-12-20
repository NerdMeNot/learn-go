# No pointers: a method cannot rebind the caller's variable,
# so it returns the new value.
def double(n)
  n * 2
end

x = 21
puts "x: #{x}"
x = 22
puts "x after x = 22: #{x}"

x = double(x)
puts "x after x = double(x): #{x}"

none = nil
puts "none.nil?: #{none.nil?}"
