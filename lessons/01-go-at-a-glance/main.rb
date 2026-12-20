def greet(name)
  "Hello, " + name + "!"
end

def divide(a, b)
  [a / b, a % b]
end

puts greet("Ada")

total = 0
(1..4).each do |n|
  total += n
end
puts "total: #{total}"

q, r = divide(17, 5)
puts "17 / 5 = #{q} remainder #{r}"

names = ["Ada", "Grace"]
names.each_with_index do |name, i|
  if i > 0
    puts "then #{name}"
  else
    puts "first #{name}"
  end
end
