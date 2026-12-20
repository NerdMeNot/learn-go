User = Struct.new(:name)
USERS = { "ana" => User.new("ana") }

def find(name) = USERS[name] # nil when there is no such user

puts find("ana").name
p find("bob")&.name # safe navigation gives nil
puts find("bob").name
